> 注：v1.3.0 起前端改为 1:1 复刻改造版 VoiceTransl 的 Web 界面（`web/index.html` + `web/bridge.js`），CrychicUI 原生界面已移除；本文档保留为早期开发计划记录。

# asmrTransl 开发计划与验收标准

本文档在实现开始前制定，作为开发与交付的依据。asmrTransl 是 VoiceTransl 的彻底重构版本：
后端用 Go + MyGo 框架重写，前端页面用 CrychicUI 组件实现。

## 1. 需求核对

| 编号 | 硬性约束 | 落地方式 |
| --- | --- | --- |
| C1 | 后端使用 Go 语言与 mygo 框架 | 整个应用是 MyGo 原生 UI 桌面应用；后端逻辑为 Go 包，窗口、对话框、通知、打开路径等桌面能力通过 mygo 框架调用 |
| C2 | 前端页面使用 CrychicUI 组件，严格遵循其规范 | 页面全部由 `github.com/ELY-Open-Source/CrychicUI` 组件拼装；颜色只用 `s.Palette`、间距用 `kit.Space`、不改写组件外观、不引入其他 UI 方案 |
| C3 | 源码新建并保存在 `F:\VoiceTransl\asmrTransl` | 本目录即仓库根 |
| C4 | 新下载的 Go 工具链、依赖包与工具统一放在 `F:\Develop` 下新建独立文件夹 | 全部落在 `F:\Develop\asmrTransl-env`（Go 1.27.5 工具链、GOPATH/GOMODCACHE/GOCACHE、NSIS、CrychicUI 源码副本） |
| C5 | GitHub 新建 `asmrTransl` 项目，上传完整源码，Release 上传安装包 | `railgun20001mobai-cmyk/asmrTransl`，Release 附 Windows 安装包 |
| C6 | 目录清晰、前后端结构完整、可本地运行、含 README | 见第 2 节目录规划与第 8 节 README |

功能范围沿用原版 VoiceTransl 与此前二次开发前端的信息架构：
工作台、任务队列、词典、模型、工具（人声分离 / 视频切片 / 字幕合成 / 音频合成 / 字幕总结）、日志、设置、关于，外加底部控制台。

## 2. 目录规划

```text
asmrTransl/
├── README.md                 项目说明：结构、运行、依赖位置、环境配置
├── mygo.json                 应用名、标识、版本、打包配置
├── go.mod / go.sum           Go 模块（mygo + CrychicUI）
├── main.go                   入口：装配后端服务与窗口
├── resources/icon.png        应用图标
├── docs/PLAN.md              本文件
├── backend/                  后端：纯 Go 逻辑，不依赖任何 UI 包
│   ├── config/               配置模型与持久化
│   ├── logging/              分级日志总线、落盘、过滤
│   ├── tools/                外部程序探测与进程执行（ffmpeg/ffprobe/yt-dlp/ASR/llama）
│   ├── subtitle/             SRT / LRC 解析与生成、时间轴
│   ├── dict/                 术语表、翻译前替换、翻译后校正、提示词
│   ├── translate/            OpenAI 兼容翻译客户端、本地 llama-server 管理
│   ├── asr/                  听写：外部 ASR 命令与在线转写接口
│   ├── media/                音频提取、视频切片、字幕合成、音频合成、人声分离
│   ├── pipeline/             单任务管线编排（阶段、进度、取消）
│   ├── task/                 任务队列与并发调度
│   └── app/                  应用服务门面，供前端调用；桌面能力经 mygo 实现
└── frontend/                 前端：CrychicUI 页面
    ├── state.go              视图状态（signals）
    ├── shell.go              应用框架、导航、控制台
    ├── workbench.go          工作台
    ├── queue.go              任务队列
    ├── dictionary.go         词典
    ├── models.go             模型
    ├── tools.go              工具
    ├── logs.go               日志
    ├── settings.go           设置
    └── about.go              关于
```

## 3. 后端重构

按原版能力逐项落到 Go 包：

1. 配置：JSON 持久化到用户数据目录，涵盖输入输出、听写、翻译、输出格式、工具路径、外观。
2. 工具探测：按「配置路径 → 程序目录 → PATH」顺序查找 ffmpeg、ffprobe、yt-dlp、ASR 可执行文件、llama-server，缺失时给出明确报错。
3. 管线阶段：下载（yt-dlp）→ 音频提取（ffmpeg）→ 人声分离（可选）→ 听写（ASR）→ 翻译 → 字幕生成（SRT/LRC，原文/译文/双语）→ 视频合成（可选）。
4. 翻译：统一走 OpenAI 兼容接口；本地模型通过拉起 llama-server 提供同接口；术语表、前替换、后校正、提示词在请求前后生效。
5. 工具页：人声分离、视频切片、字幕合成、音频合成、字幕总结各自独立命令。
6. 任务队列：等待 / 进行中 / 已完成 / 失败 / 已取消状态机，可调并发数，支持取消与清理中间文件。
7. 日志：分级（ALL/INFO/WARNING/ERROR）、环形缓冲、落盘、详细日志开关。
8. 事件：后端用回调 +  goroutine，前端用 `c.Post` 回到主线程写 signal。

## 4. 前端页面实现

- 页面只用 CrychicUI 组件：`layout`、`typography`、`button`、`input`、`choice`、`feedback`、`navigation`、`data`、`files`、`overlay`、`display`、`form`。
- 结构变化用 `ui.Show` / `ui.For` / `ui.Dynamic`；状态放 signal，由后端事件驱动。
- 外观完全交给 CrychicUI 与 MyGo 主题：不写死颜色、不加渐变、不自绘控件、不改组件圆角与间距。
- 图标用 `icon` 包的 Lucide 图标，音效用组件自带音效。

## 5. 前后端联调

- `frontend` 只依赖 `backend/app` 的服务接口；`backend` 不 import 任何 `ui` 包。
- 后端事件（任务状态、进度、日志）通过 `app.Service` 的订阅回调推给前端，前端在 `c.Post` 中写入 signal。
- 视图测试用 `ui.NewTester` 在无窗口条件下跑页面，验证点击与文本。

## 6. 依赖路径检查

- `go env GOROOT/GOPATH/GOMODCACHE/GOCACHE` 全部指向 `F:\Develop\asmrTransl-env`。
- mygo 构建时下载的 NSIS 通过 `LOCALAPPDATA` 重定向到 `F:\Develop\asmrTransl-env`。
- 仓库内不提交工具链、模块缓存与构建产物。

## 7. 本地运行验证

1. `go vet ./...` 与 `go test ./...` 通过。
2. `go tool mygo vet .` 通过。
3. `go tool mygo dev` 能启动窗口（人工确认界面可用）。
4. `go tool mygo build` 产出 Windows 可执行文件与安装包。

## 8. README 编写

README 面向使用者和贡献者，说明：项目是什么、目录结构、运行方式（开发与构建）、依赖位置（`F:\Develop\asmrTransl-env`）与环境配置、外部工具（ffmpeg / yt-dlp / ASR / llama）如何配置、常见问题。

## 9. GitHub 上传检查

- 仓库 `railgun20001mobai-cmyk/asmrTransl` 为公开仓库，`main` 分支含完整源码。
- `.gitignore` 排除构建产物、缓存与本地配置。
- Release 附 Windows 安装包，Release 说明写清版本与改动。

## 10. 验收标准

| 编号 | 验收项 | 判据 |
| --- | --- | --- |
| A1 | 后端为 Go + mygo | `go.mod` 依赖 `github.com/egoist/mygo`；窗口、对话框、通知经 mygo 调用；后端包无 UI 依赖 |
| A2 | 前端为 CrychicUI | `frontend` 全部 import `github.com/ELY-Open-Source/CrychicUI/*`；无 HTML/CSS/JS 前端；无自绘控件与硬编码颜色 |
| A3 | 源码位置 | 仓库根为 `F:\VoiceTransl\asmrTransl` |
| A4 | 依赖位置 | 新下载内容仅出现在 `F:\Develop\asmrTransl-env` |
| A5 | 目录与结构 | 与第 2 节一致，前后端分层清晰 |
| A6 | 可本地运行 | 第 7 节四项验证全部通过 |
| A7 | 功能完整 | 工作台、队列、词典、模型、工具、日志、设置、关于、控制台均可操作，后端对应能力齐备 |
| A8 | README | 覆盖结构、运行方式、依赖位置、环境配置 |
| A9 | GitHub | 仓库已创建并推送完整源码；Release 含安装包 |
| A10 | 无半成品 | 无 TODO 占位、无空函数、无未接线页面；自检逐条通过 |

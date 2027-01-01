# asmrTransl

离线 AI 视频字幕生成与翻译工具。asmrTransl 是 [VoiceTransl](https://github.com/shinnpuru/VoiceTransl) 的重构版本：
后端用 Go 与 [MyGo](https://github.com/egoist/mygo) 框架重写，界面用 [CrychicUI](https://github.com/ELY-Open-Source/CrychicUI) 组件实现，
窗口由 MyGo 在 GPU 上直接绘制，没有 HTML、JavaScript 或 WebView。

## 功能

- 从视频下载（yt-dlp）、音频提取（ffmpeg）、人声分离、听写打轴、字幕翻译到视频合成与字幕总结，一条流水线走完。
- 听写：本地 CrispASR（Qwen3-ASR 与强制对齐）或兼容 OpenAI 的在线转写接口。
- 翻译：兼容 OpenAI 的在线接口，或本地 llama-server 提供的模型。
- 词典：术语表、翻译前替换、翻译后校正与补充提示词。
- 输出：SRT 或 LRC，原文、译文或双语，文件命名与原版一致。
- 工具页：人声分离、视频切片、字幕合成（硬字幕 / 软字幕）、音频合成、字幕总结。
- 任务队列：按状态分栏的任务看板（等待中 / 进行中 / 已结束），支持取消与清理；日志分级显示并写入日志文件。
- 历史看板：KPI 概览（全部 / 已完成 / 失败 / 平均耗时）、每次任务与工具运行的结果、输出、耗时与错误，右侧可按状态、类型与关键字筛选，并有一键重新运行。
- 侧栏把功能分成三组：创作（工作台、历史看板、任务队列）、资产（词典、模型、工具）、系统（日志、设置、关于）。
- 页面采用“主工作列 + 右侧看板列”的双栏布局：工作台右侧是当前方案、任务队列与最近完成；历史看板右侧是筛选与类型分布；模型页右侧是外部程序状态网格与模型目录；工具、日志、设置、关于各有对应的状态与操作卡片。
- 动效统一来自 CrychicUI 的动效组件与 MyGo 的过渡：页面滑入、卡片依次到场、列表滚动显现、KPI 数字滚动与趋势图绘制；动画帧跟随显示器刷新率，在 120 Hz 屏幕上按 120 帧运行。

## 目录结构

```text
asmrTransl/
├── main.go                入口：装配后端服务与窗口
├── mygo.json              应用名、标识、版本与打包配置
├── go.mod / go.sum        Go 模块（mygo + CrychicUI）
├── resources/icon.png     应用图标
├── docs/PLAN.md           开发计划与验收标准
├── backend/               后端：纯 Go 逻辑，不依赖任何界面包
│   ├── app/               服务门面、工具任务、桌面能力（经 mygo）
│   ├── asr/               听写：本地命令与在线接口
│   ├── config/            设置模型与持久化
│   ├── dict/              术语表、替换、校正与提示词
│   ├── history/           历史记录：完成的运行与输出
│   ├── logging/           分级日志、落盘与订阅
│   ├── media/             ffmpeg 与人声分离命令
│   ├── pipeline/          单个输入的完整流水线
│   ├── subtitle/          SRT / LRC / VTT 读写
│   ├── task/              任务队列与并发调度
│   ├── tools/             外部程序查找与进程执行
│   └── translate/         翻译客户端与本地模型服务
└── frontend/              前端：CrychicUI 页面
    ├── state.go           页面状态
    ├── actions.go         页面动作
    ├── motion.go          动效标准：页面进入与各处动效的约定
    ├── scaffold.go        页面骨架：页头、主列 + 右侧看板列、卡片标题与响应式字段行
    ├── fields.go          带可见标签的表单控件
    ├── shell.go           应用框架、分组导航、状态栏与控制台
    ├── workbench.go       工作台
    ├── history.go         历史看板
    ├── queue.go           任务队列
    ├── dictionary.go      词典
    ├── models.go          模型
    ├── tools.go           工具
    ├── logs.go            日志
    ├── settings.go        设置
    └── about.go           关于
```

## 环境与依赖位置

本项目把工具链、依赖缓存与构建期下载的工具统一放在 `F:\Develop\asmrTransl-env`：

| 内容 | 位置 |
| --- | --- |
| Go 1.27.5 工具链 | `F:\Develop\asmrTransl-env\toolchain\go` |
| 模块缓存（GOPATH / GOMODCACHE） | `F:\Develop\asmrTransl-env\gopath` |
| 构建缓存（GOCACHE） | `F:\Develop\asmrTransl-env\gocache` |
| mygo 构建时下载的 NSIS | `F:\Develop\asmrTransl-env\localappdata\mygo` |
| CrychicUI 源码副本（查阅用） | `F:\Develop\asmrTransl-env\src\CrychicUI` |
| 环境变量脚本 | `F:\Develop\asmrTransl-env\goenv.sh` |

在 Git Bash 里加载环境：

```bash
source /f/Develop/asmrTransl-env/goenv.sh
go version    # go version go1.27.5 windows/amd64
```

脚本设置的变量：

```text
GOROOT=F:\Develop\asmrTransl-env\toolchain\go
GOPATH=F:\Develop\asmrTransl-env\gopath
GOMODCACHE=F:\Develop\asmrTransl-env\gopath\pkg\mod
GOCACHE=F:\Develop\asmrTransl-env\gocache
PATH=工具链与 GOPATH\bin 置前
```

构建 Windows 安装包时把 `LOCALAPPDATA` 指向 `F:\Develop\asmrTransl-env\localappdata`，NSIS 就下载到这里。

Go 依赖：MyGo `v1.0.0-beta.15`、CrychicUI `v1.1.1`，版本写在 `go.mod` 里。

## 运行方式

开发（改动 Go 文件后自动重建并重启）：

```bash
source /f/Develop/asmrTransl-env/goenv.sh
cd /f/VoiceTransl/asmrTransl
go tool mygo dev
```

检查与测试：

```bash
go vet ./...
go tool mygo vet .
go test ./...
```

构建（产出可执行文件与 Windows 安装包到 `build/`）：

```bash
export LOCALAPPDATA="F:/Develop/asmrTransl-env/localappdata"
go tool mygo build
```

## 外部程序与模型

模型与外部程序按“设置里的路径 → 模型目录 → 程序所在目录 → 系统 PATH”的顺序查找。

**模型目录**写在设置的 `modelDirs` 里，默认直接指向本机已安装的 VoiceTransl（`F:\VoiceTransl\VoiceTransl-v1.31-win-cuda\_internal`）：

| 类别 | 默认模型目录 | 内容 |
| --- | --- | --- |
| CrispASR 听写 | `...\_internal\crispasr` | `crispasr.exe` 与 `*.gguf` 模型；文件名含 `aligner` 或 `alignment` 的是对齐模型 |
| llama-server 翻译 | `...\_internal\llama` | `llama-server.exe` 与 `*.gguf` 模型 |
| 人声分离 | `...\_internal\separate` | `separate.exe` 与分离模型 |
| ffmpeg | `...\_internal\ffmpeg` | `ffmpeg.exe`、`ffprobe.exe` |

模型搬到本程序目录后，把 `config.json` 里的 `modelDirs` 清空即可回退到程序目录下的 `crispasr/`、`llama/`、`separate/`、`ffmpeg/`。
yt-dlp 没有默认目录，放在 `bin/` 或系统 PATH 中：

| 程序 | 位置 | 说明 |
| --- | --- | --- |
| ffmpeg / ffprobe | 模型目录的 `ffmpeg` 或 `ffmpeg/` | 音频提取、切片、合成 |
| yt-dlp | `bin/` 或 PATH | 下载链接与 BV 号 |
| CrispASR | 模型目录的 `crispasr` 或 `crispasr/crispasr.exe` | 听写 |
| llama-server | 模型目录的 `llama` 或 `llama/llama-server.exe` | 本地翻译 |
| 人声分离程序 | 模型目录的 `separate` 或 `separate/separate.exe` | 人声分离 |

缺少某个程序时，模型页的“外部程序”和“模型目录”会写明位置与未找到的原因，任务会在日志里给出原因。
命令模板与原版一致，可在工作台与模型页改写；占位符说明见 `docs/PLAN.md` 与代码注释。

## 数据位置

设置、词典、历史、日志与缓存放在 MyGo 的用户数据目录（Windows 上是 `%AppData%\asmrTransl`）：

- `config.json`：设置（含模型目录）
- `dict/`：术语表、替换、校正与提示词
- `history.json`：历史看板的数据
- `logs/asmrTransl.log`：日志文件
- `cache/`：处理中的中间文件
- `output/`：未设置输出文件夹时的默认输出位置

## 与原版的差异

- 界面从 PyQt 换成 MyGo 原生界面，组件来自 CrychicUI。
- 翻译不再依赖 GalTransl 的项目模式，改为内置的翻译客户端：在线走兼容 OpenAI 的接口，本地走 llama-server，
  术语表、替换、校正与提示词在请求前后生效。
- 听写、下载、合成、切片、分离与总结仍调用同样的外部程序，命令模板与输出文件命名保持不变。

## 常见问题

**任务报“未找到 ffmpeg”。** 在设置里把 ffmpeg 的完整路径填上，或把 ffmpeg 放进模型目录的 `ffmpeg` 文件夹（默认是已安装 VoiceTransl 的那一个）。

**听写报“未选择对齐模型”。** CrispASR 的工作流需要对齐模型，确认 `crispasr` 模型目录里有文件名含 `aligner` 的 `.gguf`，然后点“刷新列表”。

**在线接口返回 401。** 在模型页填写 API Key；接口地址需要带 `/v1` 这样的版本前缀。

**界面显示不出模型。** 模型页的“刷新列表”会重新读取模型目录；模型目录本身在模型页下方可以查看和打开。

## 界面设计参考

- **组件与布局语言**：CrychicUI 自带的 `layout`（`Board`、`Responsive`、`AutoGrid`、`PageHeader`、`Card` 等）与 `dashboard` 包（`WelcomeBanner`、`KPIGrid`、`Queue`、`ActivityFeed`、`StatusGrid`、`Traffic`）以及其 Gallery 中的 dashboard 示例组合方式，页面全部由这些组件拼装，不引入其他 UI 方案，颜色只用 `s.Palette` 语义色。
- **仪表盘布局惯例**：参考 Linear、Vercel Dashboard 一类工具界面的信息组织——侧栏分组导航、页头右上角放主操作、主工作列配右侧状态看板列；参考 GitHub Projects 与 Notion 看板的状态分栏任务卡；参考 Apple HIG 的克制用色与清晰层级。
- **排版与可读性**：按 CrychicUI `typography` 的层级组织（页标题 1.6rem > 卡片标题 1.1rem > 正文 > 0.85rem 说明）；每个字段只保留一行必要说明，操作集中在页头右上角，减少上下堆叠。

## 许可

本项目沿用原版 VoiceTransl 的 GPLv3 许可，见 [LICENSE](LICENSE)。
界面组件 CrychicUI 与框架 MyGo 同为 MIT 许可。

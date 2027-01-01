# asmrTransl（native-ui 分支）

离线 AI 视频字幕生成与翻译工具。从 **v2.0.0 / native-ui 分支**起，界面改用
[MyGo](https://github.com/egoist/mygo) 的**原生 UI**（Go + GPU 直接绘制），不再加载 WebView2；
页面分类、布局、配色、字号与交互按 main 分支的 WebView 版本一比一重做。后端仍为 Go，
原版 [VoiceTransl](https://github.com/shinnpuru/VoiceTransl) 仅作为功能实现的参考。

- `main` 分支：WebView2 版本（v1.7.x），源码与 Release 仍在。
- `native-ui` 分支：原生 UI 版本（v2.0.0），本文档描述这一分支。

## 功能

- 工作台：选择文件 / 拖入文件 / 粘贴视频链接或 BV 号；听写 + 翻译 / 仅听写 / 仅翻译；输出原文、译文或双语，SRT / LRC；队列进度、阶段、控制台与输出目录。
- 任务队列：按状态筛选、搜索、打开输出目录、重新加入队列、移除；运行中可取消。
- 词典：术语表、翻译前替换、翻译后校正、附加提示词与提示词处理方式；保存到数据目录的 `dict/`。
- 模型：听写模型 / 强制对齐 / 听写后端、翻译（在线接口或本地 llama.cpp 模型）、人声分离 UVR 模型；支持听写、本地翻译与在线接口自检、刷新列表、打开模型文件夹、编辑启动参数。
- 工具：人声分离、视频切片、字幕合成（硬字幕 / 软字幕与字体）、音频合成、字幕总结。
- 日志：完整日志、级别过滤、详细日志开关；设置：通用 / 外观 / 存储 / 翻译 / 高级。
- 交互：左侧栏滚轮循环切换菜单、选中高亮平滑滑动；底部控制台展开 / 收起带高度过渡；主题（浅色 / 深色 / 跟随系统）与 6 种强调色；`Ctrl+K` 搜索、`Ctrl+L` 控制台、`Ctrl+,` 设置。
- 设置自动保存（`webui.json`）；主题、强调色与“减少透明度”偏好保存在 `data/native-ui.json`；完成后可自动关机。
- 入口收敛：搜索固定在侧栏顶部，设置与日志走侧栏导航，控制台只保留底部栏，输出文件夹全局只保留侧栏底部入口；标题栏仅保留引擎状态与主题切换，左右留白与下方内容对齐。

## 目录结构

```text
asmrTransl/
├── main.go                入口：便携目录、服务与桥接、MyGo 原生窗口（Content: ui.View）
├── portable.go            便携模式：确定 data/ 与 output/ 位置，搬迁旧版 %AppData% 数据
├── mygo.json              应用名、标识、版本与打包配置（无 frontendDist）
├── go.mod / go.sum        Go 模块（仅依赖 mygo）
├── resources/icon.png     应用图标
├── docs/PLAN.md           早期开发计划与验收标准
├── frontend/              原生 UI（本分支新增）
│   ├── theme.go           配色令牌、字体、主题构建（浅色 / 深色 / 自定义强调色）
│   ├── icons.go           39 个线性图标（与 WebView 版内联 SVG 同源，解析为 ui.SVG）
│   ├── state.go           状态信号与动作：复用 backend/bridge，轮询 Poll、队列推进、自动保存
│   ├── components.go      按钮、分段控件、下拉、开关、步进器、输入框、状态徽标等
│   ├── shell.go           窗口外壳：顶部标题栏、侧栏（滚轮切换 + 滑动高亮）、底部控制台
│   ├── workbench.go       工作台
│   ├── queue.go           任务队列与队列行 / 更多菜单
│   ├── dictionary.go      词典
│   ├── models.go          模型
│   ├── tools.go           工具（5 个面板）
│   ├── logs.go            日志
│   ├── settings.go        设置（5 个分类）
│   ├── about.go           关于页（应用图标内嵌）
│   └── frontend_test.go   视图渲染、截图（ASMR_SHOTS）与交互测试
├── web/                   main 分支的 WebView 页面，仅作视觉对照，不参与构建、不嵌入二进制
└── backend/
    ├── bridge/            桥接层：状态、设置、队列、主流水线、工具与自检（原生与 WebView 共用）
    ├── app/               服务门面：配置、词典、日志、模型列表与桌面能力
    ├── asr/               听写：本地 CrispASR 与在线接口
    ├── config/            设置模型与持久化（模型目录默认指向已安装的 VoiceTransl）
    ├── dict/              术语表、替换、校正与提示词
    ├── history/           运行记录
    ├── logging/           分级日志
    ├── media/             ffmpeg、人声分离与合成命令
    ├── pipeline/          单个输入的下载 → 提取 → 听写 → 翻译 → 写字幕流水线
    ├── subtitle/          SRT / LRC / VTT 读写
    ├── task/              任务队列与并发调度
    ├── tools/             外部程序查找与进程执行
    └── translate/         翻译客户端与本地 llama-server 管理
```

## 环境与依赖位置

工具链、依赖缓存与构建期下载的工具统一放在 `F:/Develop/asmrTransl-env`：

| 内容 | 位置 |
| --- | --- |
| Go 1.27.5 工具链 | `F:/Develop/asmrTransl-env/toolchain/go` |
| 模块缓存（GOPATH / GOMODCACHE） | `F:/Develop/asmrTransl-env/gopath` |
| 构建缓存（GOCACHE） | `F:/Develop/asmrTransl-env/gocache` |
| mygo 构建时下载的 NSIS | `F:/Develop/asmrTransl-env/localappdata/mygo` |
| 环境变量脚本 | `F:/Develop/asmrTransl-env/goenv.sh` |

```bash
source /f/Develop/asmrTransl-env/goenv.sh
go version    # go version go1.27.5 windows/amd64
```

Go 依赖只有 MyGo `v1.0.0-beta.15`。原生 UI 使用 MyGo 的 `ui` / `style` 包，
Windows 上由 Direct3D 11 绘制，**不需要 WebView2 Runtime**，也不再使用 CrychicUI。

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

渲染界面截图（开发辅助，输出到指定目录）：

```bash
ASMR_SHOTS=F:/VoiceTransl/asmrTransl/build/shots go test ./frontend -run TestScreenshots
```

构建（产出可执行文件与 Windows 安装包到 `build/windows-amd64/`）：

```bash
export LOCALAPPDATA="F:/Develop/asmrTransl-env/localappdata"
go tool mygo build
```

## 原生界面说明

- 窗口由 `mygo.NewWindow(WindowOptions{Content: ui.View(func() { frontend.Root(state) })})` 创建，
  没有页面与 WebView；`main.go` 不再嵌入 `web/`，也不再设置 `WEBVIEW2_USER_DATA_FOLDER` 或注入浏览器参数。
- 后端复用 `backend/bridge`：原生界面调用同一套 `State` / `ApplySettings` / `SetQueue` / `StartCore` / `StartTool` /
  `PickFiles` / `PickDir` / `OpenPath` / `RefreshModels` / `ClearCache` / `TestModel` / `SaveDictionaries` / `Poll`，
  以 180 ms 间隔轮询 `Poll` 接收状态与详细日志，队列阶段、控制台输出与 WebView 版一致；`webui.json` 与词典文件格式不变。
- 配色、字号、圆角、间距与阴影取自 WebView 版 CSS 令牌，写成 `s.LightDark(浅色, 深色)` 自适应颜色并填入自定义
  `ui.Theme`；`frontend/theme.go` 可一处调整。
- 缩放对齐：原 WebView 版把系统缩放取整后放大页面（175% 屏按 200% 绘制），原生界面在根视图用
  `c.SetZoom(round(scale)/scale)` 复现同一 CSS 像素与 DIP 的比例，因此 175% / 200% 屏上的字号与控件物理尺寸一致。
- 响应式断点与 WebView 版相同：≤1180 逻辑像素时侧栏 224、内容边距 22；默认窗口下与 WebView 版布局一致。
- 图标由 `web/index.html` 里的内联 SVG 符号生成（`frontend/icons.go`），关于页图标使用 `resources/icon.png`
  （复制为 `frontend/icon.png` 供 `go:embed`）。
- 原生界面没有浏览器滚动条：内容滚动使用 MyGo `ui.ScrollView`，滚动条样式遵循 MyGo 主题。

## 内存占用

空闲实测（Windows 11，同一台机器，启动后静置；口径为“专用工作集” Working Set - Private，避免共享 DLL 被重复计算）：

| 版本 | 进程数 | 专用工作集 |
| --- | --- | --- |
| 改造版（Python + PyQt5 + QtWebEngine） | 3 | 290.6 MB |
| `main` v1.7.1（Go + MyGo + WebView2） | 7 | 108.9 MB |
| `native-ui` v2.0.0（Go + MyGo 原生 UI） | 1 | 约 49–58 MB |

原生版只有一个 `asmrTransl.exe` 进程，不再有 `msedgewebview2.exe` 的浏览器、GPU、渲染与工具进程；
相比 WebView 版专用工作集约减半，相比改造版约为五分之一。实测会随窗口是否最小化、页面内容、字体缓存与显卡驱动略有浮动（刚启动空闲约 49 MB，窗口还原并交互后约 58 MB）。
原生版未设置额外的 GC / 内存上限，界面由 GPU 绘制；如果后续需要进一步压低，可在 `frontend` 中减少同时驻留的页面元素。

## 外部程序与模型

模型与外部程序按“设置里的路径 → 模型目录 → 程序所在目录 → 系统 PATH”的顺序查找。

**模型目录**写在 `config.json` 的 `modelDirs` 里，默认指向本机已安装的 VoiceTransl
（`F:/VoiceTransl/VoiceTransl-v1.31-win-cuda/_internal`）；界面中的“打开模型文件夹”与路径显示都读取这些目录：

| 类别 | 默认模型目录 | 内容 |
| --- | --- | --- |
| CrispASR 听写 | `...\_internal\crispasr` | `crispasr.exe` 与 `*.gguf` 模型；文件名含 `aligner` 或 `alignment` 的是对齐模型 |
| llama-server 翻译 | `...\_internal\llama` | `llama-server.exe` 与 `*.gguf` 模型 |
| 人声分离 | `...\_internal\separate` | `separate.exe` 与分离模型（`.onnx`） |
| ffmpeg | `...\_internal\ffmpeg` | `ffmpeg.exe`、`ffprobe.exe` |

yt-dlp 没有默认目录，放在 `bin/` 或系统 PATH 中。缺少某个程序时，模型页会显示“缺失”，任务会在控制台给出原因。

## 数据位置（绿色版）

程序不往系统盘写应用数据：所有配置与产出都放在程序所在的项目文件夹里（可执行文件在 `build/windows-amd64` 时为仓库根目录，
否则为可执行文件所在目录）。整个文件夹可以直接拷走。

```text
asmrTransl/                 ← 程序所在的项目文件夹（安装版为安装目录）
├── build/windows-amd64/    ← 程序本体
├── data/                   ← 程序数据目录（设置、词典、日志、缓存）
│   ├── config.json         后端基础设置（工具路径、模型目录）
│   ├── webui.json          界面设置、词典文本与队列
│   ├── native-ui.json      原生界面偏好（主题、强调色、减少透明度）
│   ├── history.json        任务历史
│   ├── dict/               术语表、翻译前替换、翻译后校正、提示词
│   ├── logs/               webui.log（界面日志）与 asmrTransl.log（后端日志）
│   ├── cache/              处理中的中间文件
│   └── cache2/、local/     MyGo 与运行时的缓存
└── output/                 默认产出目录（字幕、下载的视频、切片与合成结果）
```

- 原生版不再生成 `data/webview2/`；从 WebView 版升级时，该目录可手动删除。
- 首次启动新版本时，若旧版在 `%AppData%\asmrTransl` 留有数据，会自动搬到 `data/` 与 `output/` 并改写其中的路径，
  旧的 `%LocalAppData%\asmrTransl` 随之删除；构建时在临时目录里的探测运行不会触发搬迁。
- 如果程序放在只读目录（如 Program Files），`data/` 无法创建时会退回 `%AppData%\asmrTransl`。
- 设置页「存储」显示输出目录、程序数据目录与模型根目录，可直接打开。
- 模型与外部程序可指向任意目录（`config.json` 的 `modelDirs`），不需要搬进项目文件夹。

## 与参考实现的差异

- 界面与交互按 main 分支的 WebView 版重做；窗口宿主从 WebView2 改为 MyGo 原生 UI，后端不变。
- 翻译不依赖 GalTransl：在线走兼容 OpenAI 的接口，本地拉起 llama-server；术语表、前后替换与附加提示词照旧生效。
- 听写、下载、合成、切片、分离与总结仍调用同样的外部程序，输出命名沿用原版。
- 模型页的“打开模型目录”与设置页的“模型根目录”指向 `modelDirs` 里 crispasr / llama / separate 的共同上级目录（默认 `...\_internal`）。
- 字幕字体下拉读取系统已安装的全部字体（359 项，排序与原版一致），默认值与选项文案同原版。
- 并发翻译（0 为串行）、完成后关机、使用输入目录、听写句子长度与思考参数均已生效；按分钟分段与提示词“覆盖”模式目前只保存设置，不改变运行策略。
- 原生版的“减少透明度”会保存偏好，但原生绘制没有毛玻璃背景，因此不改变视觉；WebView 版的毛玻璃效果在原生版中本来就是纯色近似。
- 滚动条由 MyGo 原生绘制，粗细与外观与 WebView 版的自定义细滚动条略有差别；窗口边缘仍使用系统标题栏 + 应用内顶部栏，与 WebView 版一致。

## 常见问题

**界面打不开或显示异常。** 原生界面直接用 GPU 绘制，确认显卡驱动正常；可先运行 `go tool mygo dev` 查看日志。

**任务报“未找到 ffmpeg”。** 在设置页或 `config.json` 填入工具路径，或把 ffmpeg 放进模型目录的 `ffmpeg` 文件夹。

**听写报“未选择对齐模型”。** CrispASR 的工作流需要对齐模型，确认 `crispasr` 目录里有文件名含 `aligner` 的 `.gguf`，然后点“刷新列表”。

**在线接口返回 401。** 在设置 → 翻译里填写 API Key；接口地址需要带 `/v1` 这样的版本前缀。

## 许可

本项目沿用原版 VoiceTransl 的 GPLv3 许可，见 [LICENSE](LICENSE)。
框架 MyGo 为 MIT 许可。

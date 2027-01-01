# asmrTransl

离线 AI 视频字幕生成与翻译工具。界面与用户改造过的 VoiceTransl Web 前端一一对应
（`web/index.html`，八个视图：工作台、任务队列、词典、模型、工具、日志、设置、关于），
窗口由 [MyGo](https://github.com/egoist/mygo) 创建并通过系统 WebView2 显示，后端全部用 Go 重写；
原版 [VoiceTransl](https://github.com/shinnpuru/VoiceTransl) 仅作为功能实现的参考。

## 功能

- 工作台：选择文件 / 拖入文件 / 粘贴视频链接或 BV 号；听写 + 翻译 / 仅听写 / 仅翻译；输出原文、译文或双语，SRT / LRC；队列进度、阶段、控制台与输出目录。
- 任务队列：按状态筛选、搜索、打开输出目录、重新加入队列；运行中可取消。
- 词典：术语表、翻译前替换、翻译后校正、附加提示词与提示词处理方式；保存到数据目录的 `dict/`。
- 模型：听写模型 / 强制对齐 / 听写后端、翻译（在线接口或本地 llama.cpp 模型）、人声分离 UVR 模型；支持听写、本地翻译与在线接口自检、刷新列表、打开模型文件夹。
- 工具：人声分离、视频切片、字幕合成（硬字幕 / 软字幕与字体）、音频合成、字幕总结。
- 日志：完整日志、级别过滤、详细日志开关；设置：外观 / 透明度 / 强调色、存储、翻译接口、高级参数。
- 设置自动保存（`webui.json`），主题与强调色保存在页面本地存储中；完成后可自动关机。
- 交互：鼠标位于左侧栏时可用滚轮循环切换菜单，选中高亮平滑滑动（首尾循环淡入）；底部控制台展开与收起带高度过渡动画。
- 入口收敛：搜索固定在侧栏顶部，设置与日志走侧栏导航，控制台只保留底部栏（Ctrl+L 仍可切换），输出文件夹全局只保留侧栏底部入口；标题栏仅保留引擎状态与主题切换。标题栏右侧与内容区共用同一水平留白，左侧与侧栏对齐。

## 目录结构

```text
asmrTransl/
├── main.go                入口：嵌入 web 资源、绑定桥接对象、创建 WebView 窗口；便携目录与数据迁移
├── portable.go            便携模式：确定 data/ 与 output/ 位置，搬迁旧版 %AppData% 数据
├── mygo.json              应用名、标识、版本与打包配置（frontendDist: web）
├── go.mod / go.sum        Go 模块（仅依赖 mygo）
├── resources/icon.png     应用图标
├── docs/PLAN.md           早期开发计划与验收标准
├── web/
│   ├── index.html         界面：复刻改造版 VoiceTransl 页面，品牌、关于页与说明文案按本项目重写
│   └── bridge.js          把页面的 QWebChannel 风格 window.vtBridge 接到 MyGo 运行时
└── backend/
    ├── bridge/            桥接层：状态、设置、队列、主流水线、工具与自检
    ├── app/               服务门面：配置、词典、日志、模型列表与桌面能力
    ├── asr/               听写：本地 CrispASR 与在线接口
    ├── config/            设置模型与持久化（模型目录默认指向已安装的 VoiceTransl）
    ├── dict/              术语表、替换、校正与提示词
    ├── history/           运行记录（供后端使用）
    ├── logging/           分级日志
    ├── media/             ffmpeg、人声分离与合成命令
    ├── pipeline/          单个输入的下载 → 提取 → 听写 → 翻译 → 写字幕流水线
    ├── subtitle/          SRT / LRC / VTT 读写
    ├── task/              任务队列与并发调度
    ├── tools/             外部程序查找与进程执行
    └── translate/         翻译客户端与本地 llama-server 管理
```

## 环境与依赖位置

工具链、依赖缓存与构建期下载的工具统一放在 `F:\Develop\asmrTransl-env`：

| 内容 | 位置 |
| --- | --- |
| Go 1.27.5 工具链 | `F:\Develop\asmrTransl-env\toolchain\go` |
| 模块缓存（GOPATH / GOMODCACHE） | `F:\Develop\asmrTransl-env\gopath` |
| 构建缓存（GOCACHE） | `F:\Develop\asmrTransl-env\gocache` |
| mygo 构建时下载的 NSIS | `F:\Develop\asmrTransl-env\localappdata\mygo` |
| 环境变量脚本 | `F:\Develop\asmrTransl-env\goenv.sh` |

```bash
source /f/Develop/asmrTransl-env/goenv.sh
go version    # go version go1.27.5 windows/amd64
```

构建 Windows 安装包时把 `LOCALAPPDATA` 指向 `F:\Develop\asmrTransl-env\localappdata`，NSIS 就下载到这里。

Go 依赖只有 MyGo `v1.0.0-beta.15`（界面不再使用 CrychicUI，原生 UI 与相关依赖已移除）。
Windows 上需要系统自带的 WebView2 Runtime（Windows 11 默认包含）。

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

## 界面与桥接

- 页面来自改造版 VoiceTransl 的 `webui/web/index.html`，布局、分类与交互保持一致；
  品牌字样由“聆译”改为 `asmrTransl`，页脚引擎信息由 PyQt5 改为 Go；标题栏的原头像已移除、右侧操作区改为贴右对齐，
  “关于”页按本项目重写（能做什么、使用提示、链接，图标使用应用图标），设置页与词典页的路径说明改为绿色版的 `data/` 与 `output/`。
- 模型就绪状态由页面里同一个判断函数给出，侧栏引擎卡片、标题栏状态、工作台任务设置与模型页四张卡片始终一致。
- 原页面通过 QtWebChannel 调用 `window.vtBridge`（方法末参数为回调，另有 `messages` 与 `taskState` 两个信号）。
  `web/bridge.js` 用 MyGo 运行时 `window.mygo` 重建了同一个对象：调用转发到 Go 的 `Bridge` 绑定对象，
  并以 180 ms 间隔轮询 `Bridge.Poll` 取回消息与任务状态；窗口级文件拖放经 `mygo:file-drop` 事件转给页面的 `window.vtAddPaths`。
- 桥接方法：`State`、`ApplySettings`、`SetQueue`、`StartCore`、`Cancel`、`StartTool`、`PickFiles`、`PickDir`、
  `OpenPath`、`OpenExternal`、`RefreshModels`、`ClearCache`、`TestModel`、`SaveDictionaries`、`Poll`。
- 页面状态变化由 Go 发出与参考版相同的中文状态文本，队列行按这些文本推进阶段与进度（提取 → 听写 → 翻译 → 合成）。

## 内存占用

- 去掉了旧的原生 UI 框架 CrychicUI 与 `frontend/` 包，可执行文件从约 19 MB 降到约 12.6 MB。
- WebView2 由 `main.go` 传入精简参数：单渲染进程、JavaScript 堆上限 64 MB、关闭更新检查与后台网络、关闭不用的内置 UI 功能。
- Go 侧设置 32 MB 软内存上限、GC 百分比 50，窗口就绪后归还启动时占用的内存。

空闲实测（Windows 11，同一台机器，启动后静置 12 秒；口径为“专用工作集” Working Set - Private，避免共享 DLL 被重复计算）：

| 部分 | 改造版（Python + PyQt5 + QtWebEngine） | 本版（Go + MyGo + WebView2） |
| --- | --- | --- |
| 宿主进程 | python.exe 264.1 MB | asmrTransl.exe 12.6 MB |
| 渲染进程 | 21.5 MB | 22.8 MB |
| 浏览器 / GPU | 在宿主进程内 | 32.3 MB + 29.9 MB |
| 工具 / 崩溃处理 | 5.0 MB | 5.6 + 3.2 + 2.4 MB |
| **合计** | **290.6 MB / 3 个进程** | **108.9 MB / 7 个进程** |

本版约为改造版的 37%，少约 182 MB。差别来自三点：宿主从 Python 解释器加 PyQt5 换成单个 Go 可执行文件；
渲染复用系统已安装的 WebView2 Runtime，不再随应用加载整套 QtWebEngine；WebView2 把浏览器、GPU、渲染拆成独立进程，
单个进程都不大，且只保留一个渲染进程、JS 堆上限 64 MB。
（若按“工作集”含共享页面统计，两版合计分别约 465 MB 与 399 MB，同样受共享 DLL 重复计入影响，比较时以专用工作集为准。）

## 外部程序与模型

模型与外部程序按“设置里的路径 → 模型目录 → 程序所在目录 → 系统 PATH”的顺序查找。

**模型目录**写在 `config.json` 的 `modelDirs` 里，默认指向本机已安装的 VoiceTransl
（`F:\VoiceTransl\VoiceTransl-v1.31-win-cuda\_internal`）；界面中的“打开模型文件夹”与路径显示都读取这些目录：

| 类别 | 默认模型目录 | 内容 |
| --- | --- | --- |
| CrispASR 听写 | `...\_internal\crispasr` | `crispasr.exe` 与 `*.gguf` 模型；文件名含 `aligner` 或 `alignment` 的是对齐模型 |
| llama-server 翻译 | `...\_internal\llama` | `llama-server.exe` 与 `*.gguf` 模型 |
| 人声分离 | `...\_internal\separate` | `separate.exe` 与分离模型（`.onnx`） |
| ffmpeg | `...\_internal\ffmpeg` | `ffmpeg.exe`、`ffprobe.exe` |

yt-dlp 没有默认目录，放在 `bin/` 或系统 PATH 中。缺少某个程序时，模型页会显示“缺失”，任务会在控制台给出原因。

## 数据位置（绿色版）

程序不往系统盘写任何东西：所有配置与产出都放在程序所在的项目文件夹里（可执行文件在 `build/windows-amd64` 时为仓库根目录，
否则为可执行文件所在目录）。整个文件夹可以直接拷走。

```text
asmrTransl/                 ← 程序所在的项目文件夹（安装版为安装目录）
├── build/windows-amd64/    ← 程序本体
├── data/                   ← 程序数据目录（设置、词典、日志、缓存、浏览器配置）
│   ├── config.json         后端基础设置（工具路径、模型目录）
│   ├── webui.json          页面的设置、词典文本与队列
│   ├── history.json        任务历史
│   ├── dict/               术语表、翻译前替换、翻译后校正、提示词
│   ├── logs/               webui.log（界面日志）与 asmrTransl.log（后端日志）
│   ├── cache/              处理中的中间文件
│   ├── cache2/、local/     MyGo 与运行时的缓存
│   └── webview2/           WebView2 浏览器配置（相当于旧版的 LocalAppData 目录）
└── output/                 默认产出目录（字幕、下载的视频、切片与合成结果）
```

- 首次启动新版本时，若旧版在 `%AppData%\asmrTransl` 留有数据，会自动搬到 `data/` 与 `output/` 并改写其中的路径，
  旧的 `%LocalAppData%\asmrTransl` 随之删除；构建时在临时目录里的探测运行不会触发搬迁。
- 如果程序放在只读目录（如 Program Files），`data/` 无法创建时会退回 `%AppData%\asmrTransl`。
- 设置页「存储」显示输出目录、程序数据目录与模型根目录，可直接打开。
- 模型与外部程序可指向任意目录（`config.json` 的 `modelDirs`），不需要搬进项目文件夹。

## 与参考实现的差异

- 界面与交互按改造版 VoiceTransl 一比一复刻；后端从 Python/PyQt5 换成 Go + MyGo，窗口宿主为 WebView2。
- 翻译不依赖 GalTransl：在线走兼容 OpenAI 的接口，本地拉起 llama-server；术语表、前后替换与附加提示词照旧生效。
- 听写、下载、合成、切片、分离与总结仍调用同样的外部程序，输出命名沿用原版。
- 模型页的“打开模型目录”与设置页的“模型根目录”指向 `modelDirs` 里 crispasr / llama / separate 的共同上级目录（默认 `...\_internal`）。
- 页面缩放与参考版一致：Qt 会把系统缩放比例取整（如 175% 按 200% 绘制），界面按同一比例缩放，字号、图标与控件大小与原版相同；字幕字体下拉同样读取系统已安装的全部字体，选项文案与默认值也与原版一致。
- 任务设置里的并发翻译（0 为串行）、完成后关机、使用输入目录、听写句子长度与思考参数均已生效；按分钟分段与提示词“覆盖”模式目前只保存设置，不改变运行策略。

## 常见问题

**界面空白。** 确认系统装有 WebView2 Runtime；若自定义了 `WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS`，请清空后再试。

**任务报“未找到 ffmpeg”。** 在 `webui.json` 对应的设置页填入工具路径，或把 ffmpeg 放进模型目录的 `ffmpeg` 文件夹。

**听写报“未选择对齐模型”。** CrispASR 的工作流需要对齐模型，确认 `crispasr` 目录里有文件名含 `aligner` 的 `.gguf`，然后点“刷新列表”。

**在线接口返回 401。** 在设置 → 翻译里填写 API Key；接口地址需要带 `/v1` 这样的版本前缀。

## 许可

本项目沿用原版 VoiceTransl 的 GPLv3 许可，见 [LICENSE](LICENSE)。
框架 MyGo 为 MIT 许可。

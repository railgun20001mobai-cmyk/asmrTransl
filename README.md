# asmrTransl 聆译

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
- 任务队列：可调并发数，支持取消与清理；日志分级显示并写入日志文件。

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
    ├── shell.go           应用框架、导航与控制台
    ├── workbench.go       工作台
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

程序按“设置里的路径 → 程序所在目录 → 系统 PATH”的顺序查找外部程序。把它们放在程序目录（开发时是仓库根目录）的这些位置：

| 程序 | 位置 | 说明 |
| --- | --- | --- |
| ffmpeg / ffprobe | `ffmpeg/` | 音频提取、切片、合成 |
| yt-dlp | `bin/` 或 PATH | 下载链接与 BV 号 |
| CrispASR | `crispasr/crispasr.exe` | 听写；模型为同目录的 `*.gguf`，文件名含 `aligner` 或 `alignment` 的是对齐模型 |
| llama-server | `llama/llama-server.exe` | 本地翻译；模型为同目录的 `*.gguf` |
| 人声分离程序 | `separate/separate.exe` | 模型为同目录的 `*.onnx` 等 |

缺少某个程序时，模型页的“外部程序”会写明未找到，任务会在日志里给出原因。
命令模板与原版一致，可在工作台与模型页改写；占位符说明见 `docs/PLAN.md` 与代码注释。

## 数据位置

设置、词典、日志与缓存放在 MyGo 的用户数据目录（Windows 上是 `%AppData%\asmrTransl`）：

- `config.json`：设置
- `dict/`：术语表、替换、校正与提示词
- `logs/asmrTransl.log`：日志文件
- `cache/`：处理中的中间文件
- `output/`：未设置输出文件夹时的默认输出位置

## 与原版的差异

- 界面从 PyQt 换成 MyGo 原生界面，组件来自 CrychicUI。
- 翻译不再依赖 GalTransl 的项目模式，改为内置的翻译客户端：在线走兼容 OpenAI 的接口，本地走 llama-server，
  术语表、替换、校正与提示词在请求前后生效。
- 听写、下载、合成、切片、分离与总结仍调用同样的外部程序，命令模板与输出文件命名保持不变。

## 常见问题

**任务报“未找到 ffmpeg”。** 把 ffmpeg 放到程序目录的 `ffmpeg` 文件夹，或在设置页填它的完整路径。

**听写报“未选择对齐模型”。** CrispASR 的工作流需要对齐模型，把文件名含 `aligner` 的 `.gguf` 放进 `crispasr` 文件夹后点“刷新列表”。

**在线接口返回 401。** 在模型页填写 API Key；接口地址需要带 `/v1` 这样的版本前缀。

**界面显示不出模型。** 模型页的“刷新列表”会重新读取上述文件夹。

## 许可

本项目沿用原版 VoiceTransl 的 GPLv3 许可，见 [LICENSE](LICENSE)。
界面组件 CrychicUI 与框架 MyGo 同为 MIT 许可。

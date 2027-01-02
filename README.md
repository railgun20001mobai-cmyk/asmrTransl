# asmrTransl

离线 AI 视频字幕生成与翻译工具。界面使用 [MyGo](https://github.com/egoist/mygo) 的
**原生 UI**（Go + GPU 直接绘制），不依赖 WebView2；后端为 Go，
原版 [VoiceTransl](https://github.com/shinnpuru/VoiceTransl) 仅作为功能实现的参考。
自 v2.0.0 起原生 UI 为主干实现，早期 WebView 页面已移除。v2.1.0 起吸收
[VoiceTransl-Fix-WinCUDA](https://github.com/loopcc/VoiceTransl-Fix-WinCUDA) 相对原版的功能修复与稳定性改进（见下文）；v2.2.0 在模型页加入显存建议与外部下载页入口。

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

## 功能改进（对齐 VoiceTransl-Fix-WinCUDA）

参考 fork 相对原版 [VoiceTransl](https://github.com/shinnpuru/VoiceTransl) 的修复，按现有 Go + MyGo 原生架构实现：

| 改进 | 本项目的实现 | 对应 fork 的参考项 |
| --- | --- | --- |
| Sakura / 翻译专模空译文 | 本地 loopback 接口在“思考”关闭时，对 sakura / galtransl / honyaku / translate-gemma 模型不注入 `chat_template_kwargs.enable_thinking=false`；通用推理模型与在线接口行为不变。`backend/translate/client.go` | 1.1 修复 Qwen3 Sakura 空译文 |
| 旧配置听写长度碎片 | 载入配置时把历史遗留的 `asrLength` 1–5 归零；`normalize` 不再让 1–5 生效。新增默认勾选的“沿用参数文件”开关（`asrUseParam`），默认不向 CrispASR 传 `--max-len`。 | 1.2 听写被切成 3 字碎片、1.33 沿用参数文件锁 |
| VAD 权重缺失直接退出 | 本地听写前检查 `crispasr/cache/firered-vad.gguf`，缺失时按 hf-mirror 直连/代理 → HuggingFace 代理/直连顺序下载，`.part` 原子替换，全部失败时给出可手动下载的地址；支持 `VOICETRANSL_VAD_URL` 覆盖。`backend/asr/vad.go` | 1.3 VAD 缺失自动补齐 |
| 编码异常打断整批 | 新增容错解码 `subtitle.DecodeText`：UTF-16 BOM、UTF-8 BOM、按行裁掉行尾截断的 UTF-8、Windows 下 GB18030/GBK/CP932/Big5 回退，任何情况都不抛异常；子进程输出行同样清洗。`backend/subtitle/decode*.go`、`backend/tools/tools.go` | 1.5 gb18030 一个字节打死整批 |
| 串行重复加载翻译模型 + 显存让位 | 整批任务共享同一个 llama-server（`translate.Pool`）：加载一次、批次结束停止；听写启动前用 `nvidia-smi` 判断显存，小于 24 GB 或空闲显存不足以同时容纳听写（约 14 GB 门槛）时先释放常驻翻译模型，翻译时按需重载。`backend/translate/pool.go`、`backend/pipeline/pipeline.go`、`backend/bridge/runner.go` | 1.7 串行重载 12 GB 模型、显存自适应 |
| 单文件失败中断整批 | 主批次中单个文件失败只记录错误并标记该行，继续处理后续文件；全部结束时汇总“成功/失败”数量，不再中止整批。`backend/bridge/runner.go`、`frontend/state.go` | 1.5 编码容错“永不中断批次”的延伸 |
| Cohere 句级字幕 | 识别后端为 `cohere` / `cohere_v2` 或模型名含 `cohere-transcribe` 时，去掉 `--split-on-punct` 并加 `--output-json-full`；用 JSON 词级时间戳按句末标点重建句级字幕，缺少 JSON 时按字数比例切分原文。`backend/asr/segment.go` | 1.56 Cohere 句级字幕重建 |
| 听写/翻译进度 | CrispASR 命令追加 `--print-progress`，解析 `progress = NN%` 更新队列行进度；翻译仍按批上报。顺带修正 CrispASR `--output-file` 需传无扩展名 basename 的调用（原实现传 `.srt` 会拿不到字幕）。`backend/asr/asr.go`、`backend/pipeline/pipeline.go`、`frontend/state.go` | 1.6 任务进度面板、ASR 进度上报 |
| 单条字幕极端重复 | 移植 fork 的 `collapse_repetitions`：连续重复短单元压到 4 次，逗号/顿号/空格分隔的重复压到 3 次；仅在听写结果上应用，不改用户自备字幕。`backend/asr/repetition.go` | 1.48 单条字幕极端重复压缩 |
| 不保留原始字幕 | 新增“不保留原始字幕”开关（默认开启，`discardOriginal`）：翻译写出成品后删除听写生成的原文 `.srt`；用户自备的 SRT、复用的旁挂字幕以及仅听写/输出原文的运行永不删除。`backend/pipeline/pipeline.go`、`backend/config/config.go` | 1.4 翻译完成后不保存原始字幕 |
| 按目标语言命名 | 新增“以目标语言命名字幕”开关（默认关闭，`nameByTargetLang`）：译文文件名由 `xxx.tg.srt` 改为 `xxx.zh.srt` / `xxx.zh-tw.srt`（LRC 同理），原文与 `.combine` 名称不变。 | 1.30 以目标语言命名字幕文件 |
| 本地翻译模型双向匹配 | 新增 PLaMo 本地翻译器选项；翻译器切换时自动选择匹配模型，模型切换时自动切换翻译器；载入历史错配组合时自动纠正。Sakura 优先 v1.5 IQ4_XS，其次 v2；绑定 PLaMo 用 PLaMo 文件、其余用 llamacpp 文件。`backend/bridge/bridge.go`、`backend/bridge/actions.go`、`frontend/state.go`、`frontend/shell.go` | 1.25 本地翻译器与离线模型双向同步、1.20 自动匹配 |
| Sakura v2 请求格式 | 识别文件名含 `sakura` 且带 `v2` 段的模型：不发送 system 消息，改为单条 user 指令；v1.x 等模型保持原 system+user 格式。`backend/translate/translate.go`、`model.go` | 1.31 Sakura v2.0beta1 请求格式 |
| PLaMo / Hy-MT3 / TranslateGemma 兼容 | 本地翻译器新增 `plamo（PLaMo 本地翻译模型）`，走 `/v1/completions` + PFML3 模板逐句翻译，保留最近 4 组上文；Hy-MT3 / TranslateGemma 自动改用简化 JSONL 提示词与解析；llama-server 启动参数按模型族自动补 `--no-jinja --chat-template gemma|chatml` 与 `-c 8192`（用户模板已写则不覆盖）。 | 1.52 PLaMo、1.28 Hy-MT3/TranslateGemma 扩展 |
| 默认单实例 | 默认用 Windows 命名互斥体限制同一程序目录只运行一个实例（按目录区分，不影响其他副本），重复启动弹出提示并退出；在“工作台 → 高级选项”勾选“允许同时运行多个实例”（`allowMultiInstance`）后多开。非 Windows 平台不限制。`singleinstance*.go`、`main.go` | 1.16 默认单实例运行 |

| 显存建议与下载页 | 模型页读取一次 `nvidia-smi` 显示显卡型号与显存；≥11 GB 按 fork 规则建议 Sakura 14B IQ4_XS + Qwen3-ASR + Qwen3 对齐 + VAD（≥13 GB 用 f16 对齐与 q8_0 听写，否则 q4_k）；7–11 GB（如 8 GB 的 RTX 4060 Laptop）建议 Sakura 7B Qwen2.5 IQ4_XS + qwen3-asr q4_k + q4_k 对齐 + VAD；<7 GB 不建议本地组合。每条列出文件名、目标目录、大小与“已就绪/未找到”，并提供 ModelScope / hf-mirror / HuggingFace 下载页按钮；只打开浏览器，不自动下载。选择新的听写模型时自动匹配可用的 CrispASR 后端。`backend/translate/gpu.go`、`backend/bridge/bridge.go`、`frontend/models.go` | 1.9/1.20 按显存推荐模型（精简为建议 + 外链） |

未移植的 fork 功能（与现有架构无关或属于独立子系统）：模型自动下载器与评测分数表（本项目的模型页只给显存建议与外部下载页链接，下载由浏览器完成）、faster-whisper（CT2）听写引擎及旧 whisper.cpp 下线、Haas-ja 官方 GGUF 自动转换（因此听写建议选用 0.8.28 运行时可直接运行的 Qwen3-ASR）、Qt 的 4K 300% 窗口/标题栏偏移与托盘最小化修复；现有默认“输出目标=原文”保持不变，新增的输出选项均为可选开关。

## 目录结构

```text
asmrTransl/
├── main.go                入口：便携目录、服务与桥接、MyGo 原生窗口（Content: ui.View）
├── portable.go            便携模式：确定 data/ 与 output/ 位置，搬迁旧版 %AppData% 数据
├── mygo.json              应用名、标识、版本与打包配置（无 frontendDist）
├── go.mod / go.sum        Go 模块（仅依赖 mygo）
├── resources/icon.png     应用图标
├── docs/PLAN.md           早期开发计划与验收标准
├── frontend/              原生 UI
│   ├── theme.go           配色令牌、字体、主题构建（浅色 / 深色 / 自定义强调色）
│   ├── icons.go           39 个线性图标（解析为 ui.SVG）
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
└── backend/
    ├── bridge/            控制层：状态、设置、队列、主流水线、工具与自检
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
  由 Direct3D 11 直接绘制，没有 WebView、HTML 或 JavaScript。
- 控制层在 `backend/bridge`：原生界面调用同一套 `State` / `ApplySettings` / `SetQueue` / `StartCore` / `StartTool` /
  `PickFiles` / `PickDir` / `OpenPath` / `RefreshModels` / `ClearCache` / `TestModel` / `SaveDictionaries` / `Poll`，
  以 180 ms 间隔轮询 `Poll` 接收状态与详细日志；`webui.json` 与词典文件格式不变。
- 配色、字号、圆角、间距与阴影写成 `s.LightDark(浅色, 深色)` 自适应颜色并填入自定义 `ui.Theme`；
  `frontend/theme.go` 可一处调整。
- 缩放：根视图用 `c.SetZoom(round(scale)/scale)` 把系统缩放取整后的像素比例折算为 CSS 像素与 DIP 的比值，
  175% / 200% 屏上的字号与控件物理尺寸与早期排版一致。
- 响应式断点：≤1180 逻辑像素时侧栏 224、内容边距 22；≤860 时侧栏收窄为图标列。
- 图标定义在 `frontend/icons.go`；关于页图标使用 `resources/icon.png`（复制为 `frontend/icon.png` 供 `go:embed`）。
- 内容滚动使用 MyGo `ui.ScrollView`，滚动条由 MyGo 绘制。

## 内存占用

空闲实测（Windows 11，同一台机器，启动后静置；口径为“专用工作集” Working Set - Private，避免共享 DLL 被重复计算）：

| 版本 | 进程数 | 专用工作集 |
| --- | --- | --- |
| 改造版（Python + PyQt5 + QtWebEngine） | 3 | 290.6 MB |
| v1.7.1（Go + MyGo + WebView2） | 7 | 108.9 MB |
| v2.x（Go + MyGo 原生 UI） | 1 | 约 49–58 MB |

当前版本只有一个 `asmrTransl.exe` 进程，没有浏览器、GPU、渲染与工具子进程；
相比早期 WebView 实现专用工作集约减半，相比改造版约为五分之一。实测会随窗口是否最小化、页面内容、字体缓存与显卡驱动略有浮动（刚启动空闲约 49 MB，窗口还原并交互后约 58 MB）。
界面由 GPU 绘制；如果后续需要进一步压低内存，可在 `frontend` 中减少同时驻留的页面元素。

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
│   ├── logs/               界面日志与 asmrTransl.log（后端日志）
│   ├── cache/              处理中的中间文件
│   └── cache2/、local/     MyGo 与运行时的缓存
└── output/                 默认产出目录（字幕、下载的视频、切片与合成结果）
```

- 首次启动新版本时，若旧版在 `%AppData%\asmrTransl` 留有数据，会自动搬到 `data/` 与 `output/` 并改写其中的路径，
  旧的 `%LocalAppData%\asmrTransl` 随之删除；构建时在临时目录里的探测运行不会触发搬迁。
- 如果程序放在只读目录（如 Program Files），`data/` 无法创建时会退回 `%AppData%\asmrTransl`。
- 设置页「存储」显示输出目录、程序数据目录与模型根目录，可直接打开。
- 模型与外部程序可指向任意目录（`config.json` 的 `modelDirs`），不需要搬进项目文件夹。

## 与参考实现的差异

- 界面为 MyGo 原生 UI（Go + GPU 绘制），布局与交互沿用改造版 VoiceTransl 的信息架构。
- 翻译不依赖 GalTransl：在线走兼容 OpenAI 的接口，本地拉起 llama-server；术语表、前后替换与附加提示词照旧生效。
- 听写、下载、合成、切片、分离与总结仍调用同样的外部程序，输出命名沿用原版。
- 模型页的“打开模型目录”与设置页的“模型根目录”指向 `modelDirs` 里 crispasr / llama / separate 的共同上级目录（默认 `...\_internal`）。
- 字幕字体下拉读取系统已安装的全部字体（359 项，排序与原版一致），默认值与选项文案同原版。
- 并发翻译（0 为串行）、完成后关机、使用输入目录、听写句子长度与思考参数均已生效；按分钟分段与提示词“覆盖”模式目前只保存设置，不改变运行策略。
- “减少透明度”会保存偏好，但原生绘制没有毛玻璃背景，因此不改变视觉。
- 滚动条由 MyGo 原生绘制；窗口边缘使用系统标题栏 + 应用内顶部栏。
- 相对 VoiceTransl-Fix-WinCUDA：模型页提供显存建议与下载页链接，但不含自动下载器、评测分数表；未包含 faster-whisper 引擎与 Haas GGUF 自动转换；原生窗口不涉及 Qt 的 4K 标题栏/托盘最小化修复。其余翻译兼容、听写稳定性、本地模型复用、输出选项与单实例运行已按上表实现。

## 常见问题

**界面打不开或显示异常。** 原生界面直接用 GPU 绘制，确认显卡驱动正常；可先运行 `go tool mygo dev` 查看日志。

**任务报“未找到 ffmpeg”。** 在设置页或 `config.json` 填入工具路径，或把 ffmpeg 放进模型目录的 `ffmpeg` 文件夹。

**听写报“未选择对齐模型”。** CrispASR 的工作流需要对齐模型，确认 `crispasr` 目录里有文件名含 `aligner` 的 `.gguf`，然后点“刷新列表”。

**在线接口返回 401。** 在设置 → 翻译里填写 API Key；接口地址需要带 `/v1` 这样的版本前缀。

## 许可

本项目沿用原版 VoiceTransl 的 GPLv3 许可，见 [LICENSE](LICENSE)。
框架 MyGo 为 MIT 许可。

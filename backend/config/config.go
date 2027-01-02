// Package config keeps the app's settings and writes them to disk.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Tools holds the paths of the external programs the pipeline runs. An
// empty path makes the app look the program up in its own directory and
// then on PATH.
type Tools struct {
	FFmpeg   string `json:"ffmpeg"`
	FFprobe  string `json:"ffprobe"`
	YTDLP    string `json:"ytdlp"`
	ASR      string `json:"asr"`
	Llama    string `json:"llama"`
	Separate string `json:"separate"`
}

// ModelDirs holds the folders the programs and their models are read
// from. They let the app work with models that live in another install;
// an empty folder makes it look in its own directory.
type ModelDirs struct {
	FFmpeg   string `json:"ffmpeg"`
	ASR      string `json:"asr"`
	Llama    string `json:"llama"`
	Separate string `json:"separate"`
}

// DefaultModelRoot is the install whose models the app uses until the
// model folders are moved here.
const DefaultModelRoot = `F:\VoiceTransl\VoiceTransl-v1.31-win-cuda\_internal`

// DefaultModelDirs returns the model folders of the installed
// VoiceTransl build.
func DefaultModelDirs() ModelDirs {
	return ModelDirs{
		FFmpeg:   DefaultModelRoot + `\ffmpeg`,
		ASR:      DefaultModelRoot + `\crispasr`,
		Llama:    DefaultModelRoot + `\llama`,
		Separate: DefaultModelRoot + `\separate`,
	}
}

// Config is everything the user can set.
type Config struct {
	Version int `json:"version"`

	// Input and output.
	OutputDir         string `json:"outputDir"`
	UseInputDir       bool   `json:"useInputDir"`
	CleanIntermediate bool   `json:"cleanIntermediate"`
	Concurrency       int    `json:"concurrency"`

	// What a run does: "both", "transcribe" or "translate".
	ProcessMode string `json:"processMode"`

	// Transcription.
	ASRMode           string `json:"asrMode"`
	ASRLanguage       string `json:"asrLanguage"`
	ASRSentenceLength int    `json:"asrSentenceLength"`
	ASRModel          string `json:"asrModel"`
	ASRAligner        string `json:"asrAligner"`
	ASRBackend        string `json:"asrBackend"`
	ASRArgs           string `json:"asrArgs"`
	ASRONlineModel    string `json:"asrOnlineModel"`
	VAD               bool   `json:"vad"`

	// Translation.
	TranslatorMode string  `json:"translatorMode"`
	TargetLanguage string  `json:"targetLanguage"`
	APIBaseURL     string  `json:"apiBaseUrl"`
	APIKey         string  `json:"apiKey"`
	APIModel       string  `json:"apiModel"`
	LocalModel     string  `json:"localModel"`
	LlamaArgs      string  `json:"llamaArgs"`
	GPULayers      int     `json:"gpuLayers"`
	BatchSize      int     `json:"batchSize"`
	Temperature    float64 `json:"temperature"`
	Proxy          string  `json:"proxy"`
	Thinking       bool    `json:"thinking"`

	// Output shape: content is "original", "translated" or "bilingual";
	// format is "srt" or "lrc".
	OutputContent  string `json:"outputContent"`
	SubtitleFormat string `json:"subtitleFormat"`
	// DiscardOriginalSubtitle removes the subtitle produced by ASR after
	// the translated files are written. Subtitles supplied by the user
	// (input .srt or an existing sidecar) are never removed.
	DiscardOriginalSubtitle bool `json:"discardOriginalSubtitle"`
	// NameByTargetLang names translated files with the target language
	// code (xxx.zh.srt) instead of the default xxx.tg.srt.
	NameByTargetLang bool `json:"nameByTargetLang"`
	// LocalTranslator is the chosen local translator family (for example
	// "plamo（PLaMo 本地翻译模型）") so the pipeline knows which protocol
	// the loaded model expects.
	LocalTranslator string `json:"localTranslator"`

	// Vocal separation.
	SeparateModel      string `json:"separateModel"`
	SeparateArgs       string `json:"separateArgs"`
	SeparateInPipeline bool   `json:"separateInPipeline"`

	// Appearance and logs.
	Theme      string `json:"theme"`
	VerboseLog bool   `json:"verboseLog"`
	LogFilter  string `json:"logFilter"`

	SummarizePrompt string `json:"summarizePrompt"`

	Tools     Tools     `json:"tools"`
	ModelDirs ModelDirs `json:"modelDirs"`
}

// DefaultASRArgs is the CrispASR command template the app starts with.
const DefaultASRArgs = "$crispasr_executable --backend $backend --model $model_file --aligner-model $aligner_file " +
	"--force-aligner --language $language --output-srt --output-file $output_file --file $input_file " +
	"--split-on-punct --vad --vad-model firered --vad-threshold 0.3 --vad-min-silence-duration-ms 200 " +
	"--max-new-tokens 96 --frequency-penalty 0.8"

// DefaultLlamaArgs is the llama-server command template the app starts with.
const DefaultLlamaArgs = "llama/llama-server -m llama/$model_file -ngl $num_layers --port $port"

// DefaultSummarizePrompt asks for a short timeline summary.
const DefaultSummarizePrompt = "请为以下内容创建一个带有时间戳（mm:ss格式）的粗略摘要，不多于10个事件。\n" +
	"请关注关键事件和重要时刻，并确保所有时间戳都采用分钟:秒钟格式。"

// Default returns the settings a fresh install starts with.
func Default() Config {
	return Config{
		Version:                 1,
		OutputDir:               "",
		Concurrency:             2,
		ProcessMode:             "both",
		ASRMode:                 "local",
		ASRLanguage:             "ja",
		ASRSentenceLength:       0,
		ASRBackend:              "qwen3-1.7b",
		ASRArgs:                 DefaultASRArgs,
		ASRONlineModel:          "whisper-1",
		VAD:                     true,
		TranslatorMode:          "online",
		TargetLanguage:          "zh-CN",
		APIBaseURL:              "https://api.openai.com/v1",
		APIModel:                "gpt-4o-mini",
		LlamaArgs:               DefaultLlamaArgs,
		GPULayers:               0,
		BatchSize:               8,
		Temperature:             0.3,
		OutputContent:           "bilingual",
		SubtitleFormat:          "srt",
		DiscardOriginalSubtitle: true,
		SeparateArgs:            "$separate_executable -m $model_file $input_file",
		Theme:                   "system",
		LogFilter:               "ALL",
		SummarizePrompt:         DefaultSummarizePrompt,
		ModelDirs:               DefaultModelDirs(),
	}
}

// Normalize fills in what a loaded or edited config leaves out and clamps
// what is out of range.
func (c *Config) Normalize() {
	d := Default()
	if c.Version == 0 {
		c.Version = d.Version
	}
	if c.Concurrency < 1 {
		c.Concurrency = d.Concurrency
	}
	if c.Concurrency > 8 {
		c.Concurrency = 8
	}
	switch c.ProcessMode {
	case "both", "transcribe", "translate":
	default:
		c.ProcessMode = d.ProcessMode
	}
	switch c.ASRMode {
	case "local", "online":
	default:
		c.ASRMode = d.ASRMode
	}
	if strings.TrimSpace(c.ASRLanguage) == "" {
		c.ASRLanguage = d.ASRLanguage
	}
	if c.ASRSentenceLength < 0 {
		c.ASRSentenceLength = 0
	}
	if c.ASRSentenceLength > 0 && c.ASRSentenceLength <= 5 {
		// Legacy values from before the slider was wired up; they would
		// turn into a few characters of --max-len and fragment subtitles.
		c.ASRSentenceLength = 0
	}
	if strings.TrimSpace(c.ASRBackend) == "" {
		c.ASRBackend = d.ASRBackend
	}
	if strings.TrimSpace(c.ASRArgs) == "" {
		c.ASRArgs = d.ASRArgs
	}
	if strings.TrimSpace(c.ASRONlineModel) == "" {
		c.ASRONlineModel = d.ASRONlineModel
	}
	switch c.TranslatorMode {
	case "online", "local":
	default:
		c.TranslatorMode = d.TranslatorMode
	}
	if strings.TrimSpace(c.TargetLanguage) == "" {
		c.TargetLanguage = d.TargetLanguage
	}
	if strings.TrimSpace(c.APIBaseURL) == "" {
		c.APIBaseURL = d.APIBaseURL
	}
	if strings.TrimSpace(c.APIModel) == "" {
		c.APIModel = d.APIModel
	}
	if strings.TrimSpace(c.LlamaArgs) == "" {
		c.LlamaArgs = d.LlamaArgs
	}
	if c.GPULayers < 0 {
		c.GPULayers = 0
	}
	if c.BatchSize < 1 {
		c.BatchSize = d.BatchSize
	}
	if c.BatchSize > 64 {
		c.BatchSize = 64
	}
	if c.Temperature < 0 {
		c.Temperature = 0
	}
	if c.Temperature > 2 {
		c.Temperature = 2
	}
	switch c.OutputContent {
	case "original", "translated", "bilingual":
	default:
		c.OutputContent = d.OutputContent
	}
	switch c.SubtitleFormat {
	case "srt", "lrc":
	default:
		c.SubtitleFormat = d.SubtitleFormat
	}
	if strings.TrimSpace(c.SeparateArgs) == "" {
		c.SeparateArgs = d.SeparateArgs
	}
	switch c.Theme {
	case "system", "light", "dark":
	default:
		c.Theme = d.Theme
	}
	switch c.LogFilter {
	case "ALL", "INFO", "WARNING", "ERROR":
	default:
		c.LogFilter = d.LogFilter
	}
	if strings.TrimSpace(c.SummarizePrompt) == "" {
		c.SummarizePrompt = d.SummarizePrompt
	}
	// A settings file written before the model folders existed leaves
	// them empty; they start out at the installed VoiceTransl build.
	md := DefaultModelDirs()
	if strings.TrimSpace(c.ModelDirs.FFmpeg) == "" {
		c.ModelDirs.FFmpeg = md.FFmpeg
	}
	if strings.TrimSpace(c.ModelDirs.ASR) == "" {
		c.ModelDirs.ASR = md.ASR
	}
	if strings.TrimSpace(c.ModelDirs.Llama) == "" {
		c.ModelDirs.Llama = md.Llama
	}
	if strings.TrimSpace(c.ModelDirs.Separate) == "" {
		c.ModelDirs.Separate = md.Separate
	}
	c.OutputDir = strings.TrimSpace(c.OutputDir)
}

// NeedsTranscription reports whether a run transcribes its input.
func (c Config) NeedsTranscription() bool {
	return c.ProcessMode == "both" || c.ProcessMode == "transcribe"
}

// NeedsTranslation reports whether a run translates its input.
func (c Config) NeedsTranslation() bool {
	return c.ProcessMode == "both" || c.ProcessMode == "translate"
}

// Store reads and writes the config file of a data directory.
type Store struct {
	path string
}

// NewStore returns the store of the config file in dir.
func NewStore(dir string) *Store { return &Store{path: filepath.Join(dir, "config.json")} }

// Path is the config file's path.
func (s *Store) Path() string { return s.path }

// Load reads the config, or returns the defaults when there is none.
func (s *Store) Load() (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("config: read %s: %w", s.path, err)
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Default(), fmt.Errorf("config: parse %s: %w", s.path, err)
	}
	cfg.Normalize()
	return cfg, nil
}

// Save writes the config, replacing the file in one step.
func (s *Store) Save(cfg Config) error {
	cfg.Normalize()
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("config: create %s: %w", filepath.Dir(s.path), err)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("config: encode: %w", err)
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("config: write %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return fmt.Errorf("config: replace %s: %w", s.path, err)
	}
	return nil
}

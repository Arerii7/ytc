package provider

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Arerii7/ytc/internal/config"
)

type depCheck struct {
	name       string
	required   bool
	versionArg string
	purpose    string
}

// RunDoctor inspects runtime dependencies, terminal preview capabilities,
// and config/data paths, printing a concise diagnostic report to w.
// Returns an error if any required dependency is missing.
func RunDoctor(w io.Writer, cfg config.Config) error {
	ru := config.ResolveLanguage(cfg.Language) == "ru"
	checks := []depCheck{
		{name: "mpv", required: true, versionArg: "--version", purpose: "media playback"},
		{name: "yt-dlp", required: true, versionArg: "--version", purpose: "stream extraction & downloads"},
		{name: "deno", required: false, versionArg: "--version", purpose: "YouTube JS challenges (recommended)"},
		{name: "ffmpeg", required: false, versionArg: "-version", purpose: "muxing 1080p+ downloads"},
	}
	if ru {
		checks = []depCheck{
			{name: "mpv", required: true, versionArg: "--version", purpose: "воспроизведение видео/аудио"},
			{name: "yt-dlp", required: true, versionArg: "--version", purpose: "потоки и загрузки"},
			{name: "deno", required: false, versionArg: "--version", purpose: "JS-челленджи YouTube (рекомендуется)"},
			{name: "ffmpeg", required: false, versionArg: "-version", purpose: "склейка загрузок 1080p+"},
		}
		fmt.Fprintln(w, "ytc doctor — проверка системы")
	} else {
		fmt.Fprintln(w, "ytc doctor — system check")
	}
	fmt.Fprintln(w)

	var missingReq []string
	var missingOpt []string

	for _, c := range checks {
		path, err := exec.LookPath(c.name)
		if err != nil {
			missingWord := "missing"
			if ru {
				missingWord = "не найден"
			}
			if c.required {
				fmt.Fprintf(w, "  [FAIL] %-8s %s (%s)\n", c.name, missingWord, c.purpose)
				missingReq = append(missingReq, c.name)
			} else {
				fmt.Fprintf(w, "  [WARN] %-8s %s (%s)\n", c.name, missingWord, c.purpose)
				missingOpt = append(missingOpt, c.name)
			}
			continue
		}
		ver := probeVersion(c.name, c.versionArg)
		if ver != "" {
			fmt.Fprintf(w, "  [ OK ] %-8s %s (%s)\n", c.name, ver, path)
		} else {
			fmt.Fprintf(w, "  [ OK ] %-8s %s\n", c.name, path)
		}
	}

	configPath := cfg.Path
	if configPath == "" {
		configPath = config.ConfigPath()
	}
	termProto, termHint := DetectPreviewSupport(cfg.PreviewProtocol)
	fmt.Fprintln(w)
	if ru {
		fmt.Fprintf(w, "  Терминал:  TERM=%q TERM_PROGRAM=%q\n", os.Getenv("TERM"), os.Getenv("TERM_PROGRAM"))
		fmt.Fprintf(w, "  Превью:    %s (%s)\n", termProto, termHint)
		fmt.Fprintf(w, "  Язык:      %s (config=%s)\n", config.ResolveLanguage(cfg.Language), cfg.Language)
		fmt.Fprintf(w, "  Конфиг:    %s\n", configPath)
		fmt.Fprintf(w, "  База БД:   %s\n", filepath.Join(config.DataDir(), "ytc.db"))
		fmt.Fprintf(w, "  Кэш:       %s\n", filepath.Join(config.CacheDir(), "thumbs"))
	} else {
		fmt.Fprintf(w, "  Terminal:  TERM=%q TERM_PROGRAM=%q\n", os.Getenv("TERM"), os.Getenv("TERM_PROGRAM"))
		fmt.Fprintf(w, "  Previews:  %s (%s)\n", termProto, termHint)
		fmt.Fprintf(w, "  Language:  %s (config=%s)\n", config.ResolveLanguage(cfg.Language), cfg.Language)
		fmt.Fprintf(w, "  Config:    %s\n", configPath)
		fmt.Fprintf(w, "  Database:  %s\n", filepath.Join(config.DataDir(), "ytc.db"))
		fmt.Fprintf(w, "  Cache:     %s\n", filepath.Join(config.CacheDir(), "thumbs"))
	}

	missingAll := append(append([]string{}, missingReq...), missingOpt...)
	if len(missingAll) > 0 {
		fmt.Fprintln(w)
		if ru {
			fmt.Fprintf(w, "  Рекомендуемая команда установки:\n    %s\n", InstallHint(missingAll))
		} else {
			fmt.Fprintf(w, "  Suggested install command:\n    %s\n", InstallHint(missingAll))
		}
	}

	if len(missingReq) > 0 {
		return fmt.Errorf("missing required dependencies: %s", strings.Join(missingReq, ", "))
	}
	fmt.Fprintln(w)
	if ru {
		fmt.Fprintln(w, "Все обязательные зависимости установлены.")
	} else {
		fmt.Fprintln(w, "All required dependencies are ready.")
	}
	return nil
}

func probeVersion(bin, arg string) string {
	out, err := exec.Command(bin, arg).Output()
	if err != nil {
		return ""
	}
	line := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
	if i := strings.Index(line, " Copyright"); i > 0 {
		line = strings.TrimSpace(line[:i])
	}
	if i := strings.Index(line, " ("); i > 0 {
		line = strings.TrimSpace(line[:i])
	}
	return line
}

func DetectPreviewSupport(configured string) (string, string) {
	p := strings.ToLower(strings.TrimSpace(configured))
	if p != "" && p != "auto" {
		return p, "explicitly set in config"
	}
	termProg := strings.ToLower(os.Getenv("TERM_PROGRAM"))
	term := strings.ToLower(os.Getenv("TERM"))
	if term == "foot" || strings.HasPrefix(term, "foot-") || termProg == "foot" {
		return "sixel", "foot terminal auto-detected"
	}
	if os.Getenv("KITTY_WINDOW_ID") != "" || strings.Contains(termProg, "ghostty") || strings.Contains(term, "kitty") {
		return "kitty (HD)", "Kitty Graphics Unicode Placeholders auto-detected"
	}
	if strings.Contains(termProg, "iterm") {
		return "iterm2", "iTerm2 inline images auto-detected"
	}
	return "ansi", "truecolor half-blocks; use Ghostty or Kitty for HD thumbnails"
}

func InstallHint(pkgs []string) string {
	list := strings.Join(pkgs, " ")
	if runtime.GOOS == "darwin" {
		return "brew install " + list
	}
	osRelease, _ := os.ReadFile("/etc/os-release")
	lower := strings.ToLower(string(osRelease))
	switch {
	case strings.Contains(lower, "id=arch") || strings.Contains(lower, "id_like=arch"):
		return "sudo pacman -S --needed " + list
	case strings.Contains(lower, "id=fedora"):
		return "sudo dnf install " + list
	case strings.Contains(lower, "id=ubuntu") || strings.Contains(lower, "id=debian") || strings.Contains(lower, "id_like=debian"):
		return "sudo apt install " + list
	default:
		return "install via your package manager: " + list
	}
}

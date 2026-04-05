package internal

import (
	"os"
	"os/exec"
	"strings"
)

var (
	globalAnime   *Anime
	globalLogFile string
)

// SetGlobalAnime sets the global anime reference
func SetGlobalAnime(anime *Anime) {
	globalAnime = anime
}

// GetGlobalAnime gets the global anime reference
func GetGlobalAnime() *Anime {
	return globalAnime
}

// SetGlobalLogFile sets the global log file path
func SetGlobalLogFile(logFile string) {
	globalLogFile = logFile
}

// GetGlobalLogFile gets the global log file path
func GetGlobalLogFile() string {
	return globalLogFile
}

// IsTermux detects if running inside Termux environment
func IsTermux() bool {
	prefix := os.Getenv("PREFIX")
	return prefix != "" && strings.Contains(prefix, "com.termux")
}

// IsMPVAndroidInstalled checks if the MPV Android app is installed
func IsMPVAndroidInstalled() bool {
	cmd := exec.Command("pm", "list", "packages", "is.xyz.mpv")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(output), "is.xyz.mpv")
}

// IsChafaInstalled checks if chafa is available for image preview
func IsChafaInstalled() bool {
	_, err := exec.LookPath("chafa")
	return err == nil
}

// IsCatimgInstalled checks if catimg is available for image preview
func IsCatimgInstalled() bool {
	_, err := exec.LookPath("catimg")
	return err == nil
}

// OpenURL opens a URL using the best available method for the environment
func OpenURL(url string) error {
	if IsTermux() {
		if _, err := exec.LookPath("termux-open-url"); err == nil {
			cmd := exec.Command("termux-open-url", url)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Start(); err == nil {
				return nil
			}
		}
		if _, err := exec.LookPath("xdg-open"); err == nil {
			cmd := exec.Command("xdg-open", url)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			if err := cmd.Start(); err == nil {
				return nil
			}
		}
		return nil
	}
	return nil
}

// ShouldUseRofi returns true if rofi should be used for selection
func ShouldUseRofi(configRofiSetting bool) bool {
	if IsTermux() {
		return false
	}
	return configRofiSetting
}

// ShouldUseImagePreview returns true if image preview should be used
func ShouldUseImagePreview(configImagePreview bool) bool {
	if IsTermux() {
		return IsChafaInstalled() || IsCatimgInstalled()
	}
	return configImagePreview
}

// Package config holds user settings and the per-platform directories.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
)

const DefaultBaseURL = "https://xargonwan.github.io/reStella-View/api/v1"

var dataOverride string

// SetDataDir overrides the base directory (used on Android, where the Java side provides it).
func SetDataDir(d string) { dataOverride = d }

// DataDir is where the client keeps everything: config, cache, roms/, system/, cores/, saves/.
func DataDir() string {
	if dataOverride != "" {
		return dataOverride
	}
	if d := os.Getenv("RESTELLA_DATA_DIR"); d != "" {
		return d
	}
	switch runtime.GOOS {
	case "windows":
		if d := os.Getenv("APPDATA"); d != "" {
			return filepath.Join(d, "reStellaView")
		}
	case "darwin":
		if h, err := os.UserHomeDir(); err == nil {
			return filepath.Join(h, "Library", "Application Support", "reStellaView")
		}
	}
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, "restella-view")
	}
	if h, err := os.UserHomeDir(); err == nil {
		return filepath.Join(h, ".local", "share", "restella-view")
	}
	return filepath.Join(os.TempDir(), "restella-view")
}

func Sub(name string) string {
	p := filepath.Join(DataDir(), name)
	_ = os.MkdirAll(p, 0o755)
	return p
}

// Config is persisted as config.json in DataDir.
type Config struct {
	BaseURL       string   `json:"base_url"`
	RomDirs       []string `json:"rom_dirs"`
	SystemDir     string   `json:"system_dir"`
	CorePath      string   `json:"core_path"`
	Lang          string   `json:"lang"`
	NoUpdateCheck bool     `json:"no_update_check"`
	// ScheduleVariant: "auto" (Japan if the language or the BS-X BIOS is Japanese, else World), "world" or "jp".
	ScheduleVariant string `json:"schedule_variant"`
	// Climate picks the town seasons for the World schedule: "auto" (from the OS timezone, read locally), "northern",
	// "southern" or "tropical" (no snow). Never sent anywhere.
	Climate string `json:"climate"`
	// NoBIOSPatches turns off the in-memory BIOS text fixes (package biospatch); they are on by default.
	NoBIOSPatches bool `json:"no_bios_patches"`
	// BIOSTranslation: "auto" or "" (a Japanese BIOS with a known fan translation boots in English when the schedule
	// is World), "on" or "off". The patch is downloaded from its author's site, never bundled (biospatch.Translate).
	BIOSTranslation string `json:"bios_translation"`
	// RomM: the user's own server and the client API token obtained by pairing (a secret: config.json is 0600).
	RommURL   string `json:"romm_url"`
	RommToken string `json:"romm_token"`
}

func Load() Config {
	c := Config{BaseURL: DefaultBaseURL, Lang: "en"}
	if b, err := os.ReadFile(filepath.Join(DataDir(), "config.json")); err == nil {
		_ = json.Unmarshal(b, &c)
	}
	if v := os.Getenv("RESTELLA_BASE_URL"); v != "" {
		c.BaseURL = v
	}
	if v := os.Getenv("RESTELLA_SYSTEM_DIR"); v != "" {
		c.SystemDir = v
	}
	if v := os.Getenv("RESTELLA_CORE"); v != "" {
		c.CorePath = v
	}
	if v := os.Getenv("RESTELLA_ROM_DIRS"); v != "" {
		c.RomDirs = filepath.SplitList(v)
	}
	if c.BaseURL == "" {
		c.BaseURL = DefaultBaseURL
	}
	if c.Lang == "" {
		c.Lang = "en"
	}
	if v := os.Getenv("RESTELLA_VARIANT"); v != "" {
		c.ScheduleVariant = v
	}
	if c.ScheduleVariant != "world" && c.ScheduleVariant != "jp" {
		c.ScheduleVariant = "auto"
	}
	if v := os.Getenv("RESTELLA_CLIMATE"); v != "" {
		c.Climate = v
	}
	if c.Climate != "northern" && c.Climate != "southern" && c.Climate != "tropical" {
		c.Climate = "auto"
	}
	return c
}

func (c Config) Save() error {
	b, _ := json.MarshalIndent(c, "", "  ")
	_ = os.MkdirAll(DataDir(), 0o755)
	return os.WriteFile(filepath.Join(DataDir(), "config.json"), b, 0o600)
}

// AndroidShared is the user-visible folder on Android (roms/ and system/ live here, the executable
// core stays in the private data dir because shared storage is mounted noexec).
const AndroidShared = "/sdcard/reStellaView"

// EffectiveRomDirs: configured folders plus the default <data>/roms (and the shared folder on Android).
func (c Config) EffectiveRomDirs() []string {
	d := append([]string{Sub("roms")}, c.RomDirs...)
	if runtime.GOOS == "android" {
		d = append(d, AndroidShared+"/roms")
	}
	return d
}

// EffectiveSystemDir: configured BIOS folder or the default <data>/system.
func (c Config) EffectiveSystemDir() string {
	if c.SystemDir != "" {
		return c.SystemDir
	}
	if runtime.GOOS == "android" {
		if _, err := os.Stat(AndroidShared + "/system/BS-X.bin"); err == nil {
			return AndroidShared + "/system"
		}
	}
	return Sub("system")
}

// AddRomDir adds a folder (deduplicated) to the configured ROM folders.
func (c *Config) AddRomDir(p string) bool {
	for _, d := range c.RomDirs {
		if d == p {
			return false
		}
	}
	c.RomDirs = append(c.RomDirs, p)
	return true
}

// RemoveRomDir removes a configured folder.
func (c *Config) RemoveRomDir(p string) {
	out := c.RomDirs[:0]
	for _, d := range c.RomDirs {
		if d != p {
			out = append(out, d)
		}
	}
	c.RomDirs = out
}

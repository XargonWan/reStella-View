package station

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"

	"github.com/XargonWan/reStella-View/client/internal/biospatch"
)

// BiosInfo is one row of the station's BS-X BIOS table (hashes only; reStella never distributes the files).
type BiosInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Language string `json:"language"` // "ja" | "en"
	DRMFree  bool   `json:"drm_free"`
	SHA256   string `json:"sha256"`
	SHA1     string `json:"sha1"`
}

// Options say how to pick the schedule variant. Setting is "auto" (default), "world" or "jp".
type Options struct {
	Setting   string
	Lang      string // the user's language (config), "" = unknown
	SystemDir string // where to look for the BS-X BIOS
	Climate   string // town seasons: auto (OS timezone) | northern | southern | tropical (see season.go)
	Zone      string // IANA zone for the auto climate; "" = LocalZone()
	// BIOSTranslation is the "English BIOS (fan translation)" setting (auto|on|off, "" = auto). Unless it is "off", a
	// Japanese BIOS that has a known fan translation counts as English for the automatic variant choice, because the
	// client will boot it translated; with "off" (or schedule "jp") it stays Japanese.
	BIOSTranslation string
}

// BiosLanguage is the language the BIOS will speak when booted: a Japanese BIOS with a known fan translation counts
// as English unless the translation setting is "off". "" when b is nil (unknown hash: no language information).
func BiosLanguage(b *BiosInfo, translation string) string {
	if b == nil {
		return ""
	}
	if b.Language == "ja" && translation != "off" && biospatch.TranslationFor(b.SHA256) != nil {
		return "en"
	}
	return b.Language
}

// TranslationOn says whether the fan translation is applied for this setting and schedule variant.
func TranslationOn(setting, variant string) bool {
	switch setting {
	case "on":
		return true
	case "off":
		return false
	}
	return variant == "world"
}

// SystemLanguage is the two-letter language of the environment, "" when unknown.
func SystemLanguage() string {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANGUAGE", "LANG"} {
		v := strings.TrimSpace(os.Getenv(k))
		if v == "" || v == "C" || v == "POSIX" {
			continue
		}
		v = strings.NewReplacer("-", "_", ":", "_", ".", "_").Replace(v)
		return strings.ToLower(strings.SplitN(v, "_", 2)[0])
	}
	return ""
}

// ChooseVariant implements the rule shared by every reStella client: an explicit "world"/"jp" is final; in "auto"
// Japan is chosen when the language is Japanese OR the BIOS is a known non-English one, otherwise World.
// The second result says why: forced, language, bios or default.
func ChooseVariant(setting, lang, biosLang string) (string, string) {
	switch setting {
	case "world", "jp":
		return setting, "forced"
	}
	if lang == "ja" {
		return "jp", "language"
	}
	if biosLang == "ja" {
		return "jp", "bios"
	}
	return "world", "default"
}

const biosSize = 1 << 20

// DetectBios returns the known BIOS found in dir by hash (a 512-byte copier header is ignored), or nil. A file with
// an unknown hash says nothing about its language and yields nil.
func DetectBios(dir string, known []BiosInfo) *BiosInfo {
	if dir == "" || len(known) == 0 {
		return nil
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	by := map[string]*BiosInfo{}
	for i := range known {
		by[strings.ToLower(known[i].SHA256)] = &known[i]
	}
	found := map[string]*BiosInfo{}
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil || (info.Size() != biosSize && info.Size() != biosSize+512) {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		if len(b)%1024 == 512 {
			b = b[512:]
		}
		sum := sha256.Sum256(b)
		if k, ok := by[hex.EncodeToString(sum[:])]; ok {
			found[k.SHA256] = k
		}
	}
	for i := range known { // table order decides when several are present
		if k, ok := found[known[i].SHA256]; ok {
			return k
		}
	}
	return nil
}

// KnownBios returns the table row whose SHA-256 is the hash of data (copier header ignored), or nil.
func KnownBios(data []byte, known []BiosInfo) *BiosInfo {
	if len(data)%1024 == 512 {
		data = data[512:]
	}
	sum := sha256.Sum256(data)
	h := hex.EncodeToString(sum[:])
	for i := range known {
		if strings.EqualFold(known[i].SHA256, h) {
			return &known[i]
		}
	}
	return nil
}

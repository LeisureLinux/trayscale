// Package locale provides gettext-style translation for Go-constructed
// strings (tray menu labels, notifications, dialogs) using gotext.
//
// Catalogs are embedded from po/<lang>/default.po. Translation falls back to
// the source string when a message is missing. Static GtkBuilder labels in
// .ui files are not translated; only strings passed through locale.Get are.
package locale

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/leonelquinteros/gotext"
)

//go:embed po/*/default.po
var catalogs embed.FS

const domain = "default"

var (
	mu      sync.RWMutex
	current = gotext.NewLocale("", "C")
)

// Init picks the best language from LANGUAGE / LC_ALL / LC_MESSAGES / LANG
// and loads its catalog. Call once at startup. Unknown or C locales leave
// strings untranslated.
func Init() {
	// Reset to source strings first so repeated Init calls don't retain a
	// previously loaded language.
	mu.Lock()
	current = gotext.NewLocale("", "C")
	mu.Unlock()
	lang := matchLanguage(languageCandidates())
	if lang == "" {
		return
	}
	InitLanguage(lang)
}

// InitLanguage loads the catalog for lang (e.g. "zh_CN").
func InitLanguage(lang string) {
	if lang == "" {
		return
	}
	loc := gotext.NewLocaleFSWithPath(lang, catalogs, "po")
	loc.AddDomain(domain)
	mu.Lock()
	current = loc
	mu.Unlock()
}

// Language returns the loaded locale code, or "C" when none matched.
func Language() string {
	mu.RLock()
	defer mu.RUnlock()
	if current == nil {
		return "C"
	}
	return current.GetLanguage()
}

// Get returns the translation of str for the current locale, formatting
// optional vars with fmt.Sprintf when no translation exists.
func Get(str string, vars ...any) string {
	mu.RLock()
	loc := current
	mu.RUnlock()
	if loc == nil {
		return format(str, vars...)
	}
	return loc.Get(str, vars...)
}

// GetN returns the plural form of a translation.
func GetN(singular, plural string, n int, vars ...any) string {
	mu.RLock()
	loc := current
	mu.RUnlock()
	if loc == nil {
		if n == 1 {
			return format(singular, vars...)
		}
		return format(plural, vars...)
	}
	return loc.GetN(singular, plural, n, vars...)
}

func format(str string, vars ...any) string {
	if len(vars) == 0 {
		return str
	}
	return fmt.Sprintf(str, vars...)
}

func languageCandidates() []string {
	var out []string
	for _, key := range []string{"LANGUAGE", "LC_ALL", "LC_MESSAGES", "LANG"} {
		v := os.Getenv(key)
		if v == "" || v == "C" || v == "POSIX" {
			continue
		}
		for _, part := range strings.Split(v, ":") {
			part = strings.TrimSpace(part)
			if part == "" || part == "C" || part == "POSIX" {
				continue
			}
			// zh_CN.UTF-8 -> zh_CN ; zh-Hans -> zh_Hans
			part = strings.SplitN(part, ".", 2)[0]
			part = strings.ReplaceAll(part, "-", "_")
			// Common script aliases: BCP-47 Hans/Hant -> gettext CN/TW.
			switch part {
			case "zh_Hans", "zh_Hans_CN", "zh_SG":
				part = "zh_CN"
			case "zh_Hant", "zh_Hant_TW", "zh_HK", "zh_MO":
				part = "zh_TW"
			}
			out = append(out, part)
			// Also try the bare language (zh_CN -> zh).
			if i := strings.Index(part, "_"); i > 0 {
				out = append(out, part[:i])
			}
		}
	}
	return out
}

func matchLanguage(candidates []string) string {
	for _, c := range candidates {
		clean := filepath.Clean(c)
		if clean == "." || strings.Contains(clean, "..") {
			continue
		}
		if _, err := catalogs.Open("po/" + c + "/default.po"); err == nil {
			return c
		}
	}
	return ""
}

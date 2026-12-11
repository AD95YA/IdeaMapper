package locale

import (
	"os"
	"strings"
)

func init() {
	NormalizePOSIXLocale()
}

// NormalizePOSIXLocale converts non-BCP47 POSIX locales ("C", "C.UTF-8", "POSIX") into
// "en_US.UTF-8" before Fyne's lang package initializes, avoiding Fyne's "Error parsing user locale C".
func NormalizePOSIXLocale() {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		val := strings.TrimSpace(os.Getenv(key))
		if val == "" {
			continue
		}
		if isUnsupportedPOSIXLocale(val) {
			_ = os.Setenv(key, "en_US.UTF-8")
		}
	}
	if langList := strings.TrimSpace(os.Getenv("LANGUAGE")); langList != "" && isUnsupportedPOSIXLocale(langList) {
		_ = os.Setenv("LANGUAGE", "en_US:en")
	}
}

func isUnsupportedPOSIXLocale(val string) bool {
	upper := strings.ToUpper(strings.TrimSpace(val))
	return upper == "C" || upper == "POSIX" || strings.HasPrefix(upper, "C.") || strings.HasPrefix(upper, "POSIX.")
}

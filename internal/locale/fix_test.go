package locale

import (
	"os"
	"testing"
)

func TestNormalizePOSIXLocale(t *testing.T) {
	t.Setenv("LANG", "C.UTF-8")
	t.Setenv("LC_ALL", "C")
	t.Setenv("LC_MESSAGES", "POSIX")

	NormalizePOSIXLocale()

	if got := os.Getenv("LANG"); got != "en_US.UTF-8" {
		t.Fatalf("expected LANG normalized to en_US.UTF-8, got %q", got)
	}
	if got := os.Getenv("LC_ALL"); got != "en_US.UTF-8" {
		t.Fatalf("expected LC_ALL normalized to en_US.UTF-8, got %q", got)
	}
	if got := os.Getenv("LC_MESSAGES"); got != "en_US.UTF-8" {
		t.Fatalf("expected LC_MESSAGES normalized to en_US.UTF-8, got %q", got)
	}

	// Preserve legitimate regional locales untouched
	t.Setenv("LANG", "fr_FR.UTF-8")
	NormalizePOSIXLocale()
	if got := os.Getenv("LANG"); got != "fr_FR.UTF-8" {
		t.Fatalf("expected valid locale fr_FR.UTF-8 preserved, got %q", got)
	}
}

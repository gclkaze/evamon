package auth

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// useConfigDir points os.UserConfigDir at dir on the current OS.
func useConfigDir(t *testing.T, dir string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Setenv("AppData", dir)
	} else {
		t.Setenv("XDG_CONFIG_HOME", dir)
	}
}

func writeToken(t *testing.T, dir, content string) string {
	t.Helper()
	p := filepath.Join(dir, "evacron", "ws.token")
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadToken_ReadsAndTrims(t *testing.T) {
	dir := t.TempDir()
	useConfigDir(t, dir)
	path := writeToken(t, dir, "  abc123\r\n")
	if got, _ := TokenPath(); got != path {
		t.Fatalf("TokenPath = %q, want %q", got, path)
	}
	tok, err := LoadToken()
	if err != nil || tok != "abc123" {
		t.Fatalf("LoadToken = %q, %v", tok, err)
	}
}

func TestLoadToken_MissingFile(t *testing.T) {
	dir := t.TempDir()
	useConfigDir(t, dir)
	_, err := LoadToken()
	if !errors.Is(err, ErrTokenMissing) {
		t.Fatalf("want ErrTokenMissing, got %v", err)
	}
	want := "evacron's token file was not found at " + filepath.Join(dir, "evacron", "ws.token") + ". Start evacron once to create it."
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("message %q lacks %q", err.Error(), want)
	}
}

func TestLoadToken_EmptyFile(t *testing.T) {
	dir := t.TempDir()
	useConfigDir(t, dir)
	writeToken(t, dir, " \n\t")
	_, err := LoadToken()
	if !errors.Is(err, ErrTokenMissing) || !strings.Contains(err.Error(), "is empty") {
		t.Fatalf("want empty-file message, got %v", err)
	}
}

func TestLoadTokenFrom_Unreadable(t *testing.T) {
	// A directory in place of the file: it exists but cannot be read as a file.
	dir := t.TempDir()
	_, err := LoadTokenFrom(dir)
	if !errors.Is(err, ErrTokenUnreadable) || !strings.Contains(err.Error(), "could not be read") {
		t.Fatalf("want unreadable message, got %v", err)
	}
}

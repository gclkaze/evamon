package auth

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ErrTokenMissing is returned (wrapped) when evacron's token file does not exist or is empty.
var ErrTokenMissing = errors.New("evacron token missing")

// ErrTokenUnreadable is returned (wrapped) when the token file exists but cannot be read.
var ErrTokenUnreadable = errors.New("evacron token unreadable")

// TokenPath is where evacron keeps its local WebSocket token:
// <os.UserConfigDir()>/evacron/ws.token (%AppData% on Windows, ~/.config on Linux).
func TokenPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("%w: cannot find the user config dir: %v", ErrTokenUnreadable, err)
	}
	return filepath.Join(dir, "evacron", "ws.token"), nil
}

// LoadToken reads evacron's token from its default path.
func LoadToken() (string, error) {
	path, err := TokenPath()
	if err != nil {
		return "", err
	}
	return LoadTokenFrom(path)
}

// LoadTokenFrom reads the token file at path and trims whitespace. The errors name the
// path and never contain the token.
func LoadTokenFrom(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("%w: evacron's token file was not found at %s. Start evacron once to create it.", ErrTokenMissing, path)
		}
		return "", fmt.Errorf("%w: evacron's token file at %s could not be read (%v). Check that it belongs to your user and is readable.", ErrTokenUnreadable, path, errors.Unwrap(err))
	}
	token := strings.TrimSpace(string(b))
	if token == "" {
		return "", fmt.Errorf("%w: evacron's token file at %s is empty. Delete it and start evacron once to create it again.", ErrTokenMissing, path)
	}
	return token, nil
}

package schema

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const modeFileName = "mode"

func WriteMode(dir string, mode Mode) error {
	if dir == "" {
		return fmt.Errorf("%w: missing cache directory", ErrValidate)
	}
	if mode != ModePinned && mode != ModeTrack && mode != ModeOffline {
		return fmt.Errorf("%w: unknown mode %q", ErrValidate, mode)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return atomicWrite(filepath.Join(dir, modeFileName), []byte(string(mode)+"\n"), 0o644)
}

func ReadMode(dir string) (Mode, error) {
	data, err := os.ReadFile(filepath.Join(dir, modeFileName))
	if err != nil {
		if os.IsNotExist(err) {
			return ModePinned, nil
		}
		return "", err
	}
	mode, err := ParseMode(string(data))
	if err != nil {
		return "", err
	}
	return mode, nil
}

func ModeFromDirOr(dir, fallback string) Mode {
	if strings.TrimSpace(fallback) != "" {
		if mode, err := ParseMode(fallback); err == nil {
			return mode
		}
	}
	if mode, err := ReadMode(dir); err == nil {
		return mode
	}
	return ModePinned
}

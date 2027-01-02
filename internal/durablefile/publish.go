package durablefile

import (
	"fmt"
	"os"
	"path/filepath"
)

func Publish(temporary, destination string) error {
	return publish(temporary, destination, syncDirectory)
}

func publish(temporary, destination string, syncDir func(string) error) error {
	if err := os.Rename(temporary, destination); err != nil {
		return err
	}
	if err := syncDir(filepath.Dir(destination)); err != nil {
		return fmt.Errorf("file renamed but syncing its parent directory failed: %w", err)
	}
	return nil
}

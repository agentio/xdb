package xdb

import (
	"errors"
	"fmt"
	"os"
)

// MoveFileIfExists checks if the source file exists and moves it to dst
func MoveFileIfExists(src, dst string) error {
	_, err := os.Stat(src)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// File does not exist, skip copying without throwing an error
			return nil
		}
		// Return any other structural errors (like permission issues)
		return fmt.Errorf("failed to check source file: %w", err)
	}
	// This moves the file and overwrites newPath if it exists
	if err := os.Rename(src, dst); err != nil {
		return err
	}
	return nil
}

package findup

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func FindUp(target string, startDir string) (path string, found bool, err error) {
	currDir, err := filepath.Abs(startDir)
	if err != nil {
		return "", false, err
	}
	for {
		if currDir == filepath.Dir(currDir) {
			return "", false, nil
		}
		targetPath := filepath.Join(currDir, target)
		_, err := os.Stat(targetPath)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				currDir = filepath.Dir(currDir)
				continue
			} else {
				return "", false, err
			}
		}
		return targetPath, true, nil
	}
}

package utils

import (
	"fmt"
	"os"
	"path/filepath"
)

func GetStoragePath(setID uint, status, roll string) string {
	cwd, _ := os.Getwd()
	base := filepath.Join(cwd, "storage", fmt.Sprintf("set-%d", setID))

	if status == "late" {
		return filepath.Join(base, "late", roll)
	}
	return filepath.Join(base, roll)
}

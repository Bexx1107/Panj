package skills

import (
	"io"
	"os"
	"path/filepath"
)

// EnsureBuiltinSkillsSeeded ensures the user's ~/.panj/skills directory exists
// without seeding any hardcoded third-party skills.
func EnsureBuiltinSkillsSeeded() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	userSkillsDir := filepath.Join(home, ".panj", "skills")
	return os.MkdirAll(userSkillsDir, 0755)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err = io.Copy(out, in); err != nil {
		return err
	}
	if info, errS := os.Stat(src); errS == nil {
		_ = os.Chmod(dst, info.Mode())
	}
	return nil
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		return copyFile(path, target)
	})
}

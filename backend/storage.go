package backend

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Storage struct {
	filePath string
}

func NewStorage(appName string) (*Storage, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	appDir := filepath.Join(dir, appName)
	_ = os.MkdirAll(appDir, 0o755)
	return &Storage{filePath: filepath.Join(appDir, "tasks.json")}, nil
}

func (s *Storage) Save(tasks []Task) error {
	f, err := os.Create(s.filePath)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(tasks)
}

func (s *Storage) Load() ([]Task, error) {
	buf, err := os.ReadFile(s.filePath)
	if errors.Is(err, os.ErrNotExist) {
		return []Task{}, nil
	}
	if err != nil {
		return nil, err
	}
	var tasks []Task
	if err := json.Unmarshal(buf, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

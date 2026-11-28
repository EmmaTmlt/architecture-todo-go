package memory

import (
	"context"
	"sync"
)

type FileStorage struct {
	mu    sync.RWMutex
	files map[string][]byte
}

func NewFileStorage() *FileStorage {
	return &FileStorage{files: make(map[string][]byte)}
}

func (s *FileStorage) Save(ctx context.Context, key string, content []byte) error {
	err := ctx.Err()
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.files[key] = content
	return nil
}

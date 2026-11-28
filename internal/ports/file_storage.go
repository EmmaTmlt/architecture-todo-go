package ports

import "context"

type FileStorage interface {
	Save(ctx context.Context, key string, content []byte) error
}

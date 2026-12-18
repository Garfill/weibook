package dao

import "context"

type AuthorArtDAO interface {
  Insert(ctx context.Context, a Article) (int64, error)
  Update(ctx context.Context, article Article) (int64, error)
}

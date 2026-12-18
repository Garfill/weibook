package dao

import "context"

type ReaderArtDAO interface {
  Upsert(ctx context.Context, art Article) error
}

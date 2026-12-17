package article

import (
  "context"
  "weibook/internal/domain"
)

type ReaderArticleRepo interface {
  Save(ctx context.Context, art domain.Article) (int64, error)
}

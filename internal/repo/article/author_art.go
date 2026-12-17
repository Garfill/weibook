package article

import (
  "context"
  "weibook/internal/domain"
)

type AuthorArticleRepo interface {
  Insert(ctx context.Context, art domain.Article) (int64, error)
  Update(ctx context.Context, art domain.Article) (int64, error)
}

package service

import (
  "context"
  "weibook/internal/domain"
  "weibook/internal/repo"
)

type ArticleSvc interface {
  Save(ctx context.Context, art domain.Article) (int64, error)
}

type ArticleService struct {
  repo repo.ArticleRepo
}

func (a *ArticleService) Save(ctx context.Context, art domain.Article) (int64, error) {
  if art.Id > 0 {
    id, err := a.repo.Update(ctx, art)
    return id, err
  }
  return a.repo.Insert(ctx, art)
}

func NewArticleSvc(repo repo.ArticleRepo) ArticleSvc {
  return &ArticleService{
    repo: repo,
  }
}

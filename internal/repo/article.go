package repo

import (
  "context"
  "weibook/internal/domain"
  "weibook/internal/repo/dao"
)

type ArticleRepo interface {
  Insert(ctx context.Context, art domain.Article) (int64, error)
}

type CacheArticleRepo struct {
  dao dao.AritcleDAO
}

func (c *CacheArticleRepo) Insert(ctx context.Context, art domain.Article) (int64, error) {
  return c.dao.Insert(ctx, dao.Article{
    Id:       art.Id,
    Title:    art.Title,
    Content:  art.Content,
    AuthorId: art.Author.Id,
  })
}

func (c *CacheArticleRepo) toEntity(art domain.Article) dao.Article {
  return dao.Article{
    Id:       art.Id,
    Title:    art.Title,
    Content:  art.Content,
    AuthorId: art.Author.Id,
  }
}

func (c *CacheArticleRepo) toDomain(art dao.Article) domain.Article {
  return domain.Article{
    Id:      art.Id,
    Title:   art.Title,
    Content: art.Content,
    Author: domain.Author{
      Id: art.AuthorId,
    },
    Ctime: art.CreatedAt,
    Utime: art.UpdatedAt,
  }

}

func NewArticleRepo(dao dao.AritcleDAO) ArticleRepo {
  return &CacheArticleRepo{
    dao: dao,
  }
}

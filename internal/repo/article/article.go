package article

import (
  "context"
  "github.com/gin-gonic/gin"
  "time"
  "weibook/internal/domain"
  "weibook/internal/repo"
  "weibook/internal/repo/cache"
  "weibook/internal/repo/dao"
  "weibook/internal/util"
)

type ArticleRepo interface {
  Insert(ctx context.Context, art domain.Article) (int64, error)
  Update(ctx context.Context, art domain.Article) (int64, error)
  // 存储并且同步数据
  Sync(ctx context.Context, art domain.Article) (int64, error)
  GetByAuthor(ctx context.Context, uid int64, offset int, limit int) ([]domain.Article, error)
  GetPubById(ctx *gin.Context, id int64) (domain.Article, error)
}

type CacheArticleRepo struct {
  dao      dao.ArticleDAO
  cache    cache.ArticleCache
  userRepo repo.UserRepo

  // 操作两个dao的实现
  readerDao dao.ReaderArtDAO
  authorDao dao.AuthorArtDAO
}

func (c *CacheArticleRepo) Update(ctx context.Context, art domain.Article) (int64, error) {
  return c.dao.UpdateV1(ctx, c.toEntity(art))
}

func (c *CacheArticleRepo) Insert(ctx context.Context, art domain.Article) (int64, error) {
  return c.dao.Insert(ctx, c.toEntity(art))
}

func (c *CacheArticleRepo) Sync(ctx context.Context, art domain.Article) (int64, error) {
  //  1.保存到制作库
  //  2.保存到线上库
  var (
    id  int64 = art.Id
    err error
  )

  if id > 0 {
    id, err = c.authorDao.Update(ctx, c.toEntity(art))
  } else {
    id, err = c.authorDao.Insert(ctx, c.toEntity(art))
  }
  if err != nil {
    return id, err
  }
  // 考虑线上库可能有或者没有
  // upsert 写法（update or insert）
  err = c.readerDao.Upsert(ctx, c.toEntity(art))

  return id, err
}

func (c *CacheArticleRepo) GetByAuthor(ctx context.Context, uid int64, offset int, limit int) ([]domain.Article, error) {
  arts, err := c.dao.GetByAuthor(ctx, uid, offset, limit)
  if err != nil {
    return nil, err
  }
  res := util.SliceMap(arts, func(id int, s dao.Article) domain.Article {
    return c.toDomain(s)
  })

  go func() {
    // 后台任务预缓存
    cc, cancel := context.WithTimeout(context.Background(), time.Second)
    defer cancel()
    c.preCache(cc, res)
  }()
  return res, nil
}

func (c *CacheArticleRepo) preCache(ctx context.Context, arts []domain.Article) {
  const size = 1024 * 1024
  if len(arts) > 0 && len(arts[0].Content) < size {
    err := c.cache.Set(ctx, arts[0])
    if err != nil {
      // 日志记录缓存失败
    }
  }
}

func (c *CacheArticleRepo) GetPubById(ctx *gin.Context, id int64) (domain.Article, error) {
  art, err := c.dao.FindById(ctx, id)
  if err != nil {
    return domain.Article{}, err
  }
  res := c.toDomain(art)

  author, err := c.userRepo.FindById(ctx, art.AuthorId)
  if err != nil {
    return domain.Article{}, err
  }
  res.Author.Name = author.Name
  return res, nil
}

func (c *CacheArticleRepo) toEntity(art domain.Article) dao.Article {
  return dao.Article{
    Id:       art.Id,
    Title:    art.Title,
    Content:  art.Content,
    AuthorId: art.Author.Id,
    Status:   art.Status.ToUint8(),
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
    Ctime:  time.UnixMilli(art.CreatedAt),
    Utime:  time.UnixMilli(art.UpdatedAt),
    Status: domain.ArtStatus(art.Status),
  }

}

func NewArticleRepo(d dao.ArticleDAO, r dao.ReaderArtDAO, a dao.AuthorArtDAO, u repo.UserRepo) ArticleRepo {
  return &CacheArticleRepo{
    dao:       d,
    readerDao: r,
    authorDao: a,
    userRepo:  u,
  }
}

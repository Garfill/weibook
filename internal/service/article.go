package service

import (
  "context"
  "errors"
  "github.com/gin-gonic/gin"
  "time"
  "weibook/internal/domain"
  "weibook/internal/repo/article"
)

type ArticleSvc interface {
  Save(ctx context.Context, art domain.Article) (int64, error)
  Publish(ctx context.Context, art domain.Article) (int64, error)
  GetByAuthor(ctx context.Context, id int64, num int, size int) ([]domain.Article, error)
  GetPubById(ctx *gin.Context, id int64) (domain.Article, error)
}

type ArticleService struct {
  repo article.ArticleRepo

  // 分成制作库和线上库
  reader article.ReaderArticleRepo
  author article.AuthorArticleRepo
}

func (a *ArticleService) Save(ctx context.Context, art domain.Article) (int64, error) {
  art.Status = domain.ArtStatusUnpublish
  if art.Id > 0 {
    id, err := a.author.Update(ctx, art)
    return id, err
  }
  return a.author.Insert(ctx, art)
}

func (a *ArticleService) Publish(ctx context.Context, art domain.Article) (int64, error) {
  // 插入制作库
  art.Status = domain.ArtStatusPublished
  var (
    id  int64
    err error
  )
  if art.Id > 0 {
    // 发布后修改再发布
    id, err = a.author.Update(ctx, art)
  } else {
    // 新增发布
    id, err = a.author.Insert(ctx, art)
  }
  if err != nil {
    return 0, err
  }
  // 插入线上
  // 将线上id绑定制作id
  art.Id = id
  // TODO 改造成装饰器写法
  for i := 0; i < 3; i++ {
    // 重试，万一插入线上失败
    time.Sleep(time.Second * time.Duration(i))
    id, err = a.reader.Save(ctx, art)
    if err == nil {
      break
    }
  }
  // 不重试就通过异步
  // canal
  // mq
  if err != nil {
    // 重试失败
    // 日志
    return 0, errors.New("发布全失败")
  }
  return id, err
}

func (a *ArticleService) PublishV1(ctx context.Context, art domain.Article) (int64, error) {
  // 发表需要更改状态
  art.Status = domain.ArtStatusPublished
  return a.repo.Sync(ctx, art)
}

func (a *ArticleService) GetByAuthor(ctx context.Context, uid int64, num int, size int) ([]domain.Article, error) {
  offset := size * (num - 1)
  return a.repo.GetByAuthor(ctx, uid, offset, size)
}

func (a *ArticleService) GetPubById(ctx *gin.Context, id int64) (domain.Article, error) {
  return a.repo.GetPubById(ctx, id)
}

// 草稿和线上不分库
func NewArticleSvcV1(repo article.ArticleRepo) ArticleSvc {
  return &ArticleService{
    repo: repo,
  }
}

func NewArticleSvc(reader article.ReaderArticleRepo, author article.AuthorArticleRepo) ArticleSvc {
  return &ArticleService{
    reader: reader,
    author: author,
  }
}

package cache

import (
  "context"
  "fmt"
  "github.com/goccy/go-json"
  "github.com/redis/go-redis/v9"
  "time"
  "weibook/internal/domain"
)

type ArticleCache interface {
  Set(ctx context.Context, art domain.Article) error
  Get(ctx context.Context, id int64) (domain.Article, error)
}

type ArticleRedisCache struct {
  client redis.Cmdable
}

func (a *ArticleRedisCache) Set(ctx context.Context, art domain.Article) error {
  content, err := json.Marshal(art.Content)
  if err != nil {
    return err
  }
  // ttl 设置短时间，防止内存占用
  return a.client.Set(ctx, a.key(art.Id), content, time.Minute).Err()
}

func (a *ArticleRedisCache) Get(ctx context.Context, id int64) (domain.Article, error) {
  val, err := a.client.Get(ctx, a.key(id)).Bytes()
  if err != nil {
    return domain.Article{}, err
  }
  var d domain.Article
  err = json.Unmarshal(val, &d)
  return d, err
}

func (a *ArticleRedisCache) key(id int64) string {
  return fmt.Sprintf("art:detail:%d", id)
}

func NewArticleRedisCache(client redis.Cmdable) ArticleCache {
  return &ArticleRedisCache{
    client: client,
  }
}

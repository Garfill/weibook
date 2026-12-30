package article

import (
  "context"
  "github.com/gin-gonic/gin"
  "weibook/internal/repo/cache"
  "weibook/internal/repo/dao"
)

type InteractiveRepo interface {
  IncrReadCnt(ctx context.Context, biz string, id int64) error
  IncrLike(ctx *gin.Context, biz string, id int64, uid int64) error
  DecrLike(ctx *gin.Context, biz string, id int64, uid int64) error
}

type CachedInteractiveRepo struct {
  cache cache.InteractiveCache
  dao   dao.InteractiveDAO
}

func (c *CachedInteractiveRepo) IncrReadCnt(ctx context.Context, biz string, id int64) error {
  err := c.dao.IncrReadCnt(ctx, biz, id)
  if err != nil {
    return err
  }
  return c.cache.IncrReadCntIfPresent(ctx, biz, id)
}

func (c *CachedInteractiveRepo) IncrLike(ctx *gin.Context, biz string, id int64, uid int64) error {
  return c.dao.IncrLikeInfo(ctx, biz, id, uid)
}

func (c *CachedInteractiveRepo) DecrLike(ctx *gin.Context, biz string, id int64, uid int64) error {
  return c.dao.DecrLikeInfo(ctx, biz, id, uid)
}

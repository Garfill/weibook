package article

import (
  "context"
  "weibook/internal/repo/cache"
  "weibook/internal/repo/dao"
)

type InteractiveRepo interface {
  IncrReadCnt(ctx context.Context, biz string, id int64) error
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

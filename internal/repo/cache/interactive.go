package cache

import (
  "context"
  _ "embed"
  "fmt"
  "github.com/redis/go-redis/v9"
)

var (
  //go:embed lua/incr_cnt.lua
  luaIncr string
)

const fieldReadCnt = "read_cnt"
const fieldLikeCnt = "like_cnt"
const fieldCollectCnt = "collect_cnt"

type InteractiveCache interface {
  IncrReadCntIfPresent(ctx context.Context, biz string, bizId int64) error
}

type InteractiveRedisCache struct {
  client redis.Cmdable
}

func (i *InteractiveRedisCache) IncrReadCntIfPresent(ctx context.Context, biz string, bizId int64) error {
  key := i.key(biz, bizId)
  return i.client.Eval(ctx, luaIncr, []string{key}, fieldReadCnt, 1).Err()
}

func (i *InteractiveRedisCache) key(biz string, bizId int64) string {
  return fmt.Sprintf("interact:%s:%d", biz, bizId)
}

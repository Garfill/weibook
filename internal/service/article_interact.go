package service

import (
  "context"
  "github.com/gin-gonic/gin"
  "weibook/internal/repo/article"
)

type ArtInteract interface {
  IncrReadCnt(ctx *gin.Context, biz string, id int64) error
  Like(ctx *gin.Context, biz string, id int64, uid int64) error
  CancelLike(ctx *gin.Context, biz string, id int64, uid int64) error
}

type ArtInteractSvc struct {
  repo article.InteractiveRepo
}

func (a *ArtInteractSvc) IncrReadCnt(ctx context.Context, biz string, bizId int64) error {
  return a.repo.IncrReadCnt(ctx, biz, bizId)
}

func (a *ArtInteractSvc) Like(ctx *gin.Context, biz string, id int64, uid int64) error {
  return a.repo.IncrLike(ctx, biz, id, uid)
}

func (a *ArtInteractSvc) CancelLike(ctx *gin.Context, biz string, id int64, uid int64) error {
  return a.repo.DecrLike(ctx, biz, id, uid)
}

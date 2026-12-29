package service

import (
  "context"
  "github.com/gin-gonic/gin"
  "weibook/internal/repo/article"
)

type ArtInteract interface {
  IncrReadCnt(ctx *gin.Context, biz string, id int64) error
}

type ArtInteractSvc struct {
  repo article.InteractiveRepo
}

func (a *ArtInteractSvc) IncrReadCnt(ctx context.Context, biz string, bizId int64) error {
  return a.repo.IncrReadCnt(ctx, biz, bizId)
}

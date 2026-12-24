package util

import (
  "github.com/gin-gonic/gin"
  "go.uber.org/zap"
  "net/http"
)

type Result struct {
  Code int    `json:"code"`
  Msg  string `json:"msg"`
  Data any    `json:"data"`
}

// 解耦请求参数
func WrapBody[T any](fn func(ctx *gin.Context, req T) (Result, error)) gin.HandlerFunc {
  return func(ctx *gin.Context) {
    var req T
    err := ctx.ShouldBind(&req)
    if err != nil {
      ctx.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
      return
    }

    res, err := fn(ctx, req)
    if err != nil {
      // 监控日志
      zap.L().Warn("request error: ", zap.Any("path::", ctx.Request.URL.Path), zap.Any("body::", ctx.Request.Body))
      ctx.JSON(http.StatusOK, Result{
        Code: 5,
        Msg:  "系统错误",
      })
      return
    }
    ctx.JSON(http.StatusOK, res)
  }
}

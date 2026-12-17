package article

import (
  "github.com/gin-gonic/gin"
  "net/http"
  "weibook/internal/domain"
  "weibook/internal/result"
  "weibook/internal/service"
  "weibook/internal/web/jwt"
)

type ArticleHandler struct {
  svc service.ArticleSvc
}

func NewArticleHandler(svc service.ArticleSvc) *ArticleHandler {
  return &ArticleHandler{
    svc: svc,
  }
}

func (h *ArticleHandler) RegisterRoutes(server *gin.Engine) {
  g := server.Group("/articles")
  g.POST("/edit", h.Edit)
}

func (h *ArticleHandler) Edit(ctx *gin.Context) {
  type Req struct {
    Id      int64  // 文章id
    Title   string `json:"title"`
    Content string `json:"content"`
  }
  var req Req
  if err := ctx.Bind(&req); err != nil {
    return
  }
  // 获取当前用户id
  uc := ctx.MustGet("userInfo").(jwt.UserClaim)

  id, err := h.svc.Save(ctx, domain.Article{
    Id:      req.Id,
    Title:   req.Title,
    Content: req.Content,
    Author: domain.Author{
      Id: uc.Uid,
    },
  })

  if err != nil {
    ctx.JSON(http.StatusOK, result.Result[any]{
      Code: 5,
      Msg:  "系统错误",
    })
    // 日志
  }

  ctx.JSON(http.StatusOK, result.Result[int64]{
    Data: id,
  })
}

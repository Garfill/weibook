package article

import (
  "github.com/gin-gonic/gin"
  "net/http"
  "weibook/internal/domain"
  "weibook/internal/result"
  "weibook/internal/service"
  "weibook/internal/util"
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
  g.POST("/publish", h.Publish)
  g.POST("/list", util.WrapBody[util.ListReq](h.list))
}

func (h *ArticleHandler) Edit(ctx *gin.Context) {
  var req Req
  if err := ctx.Bind(&req); err != nil {
    return
  }
  // 获取当前用户id
  uc := ctx.MustGet("userInfo").(jwt.UserClaim)

  id, err := h.svc.Save(ctx, toDomain(req, uc.Uid))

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

func (h *ArticleHandler) Publish(ctx *gin.Context) {
  var req Req
  if err := ctx.Bind(&req); err != nil {
    return
  }
  // 获取当前用户id
  uc := ctx.MustGet("userInfo").(jwt.UserClaim)
  id, err := h.svc.Publish(ctx, toDomain(req, uc.Uid))
  if err != nil {
    ctx.JSON(http.StatusOK, result.Result[int64]{
      Code: 5,
      Msg:  "系统错误",
    })
    return
  }
  ctx.JSON(http.StatusOK, result.Result[int64]{
    Data: id,
  })
}

func (h *ArticleHandler) list(ctx *gin.Context, req util.ListReq) (util.Result, error) {
  uc := ctx.MustGet("userInfo").(jwt.UserClaim)
  res, err := h.svc.GetByAuthor(ctx, uc.Uid, req.PageNum, req.PageSize)
  if err != nil {
    return util.Result{
      Code: 5,
      Msg:  "系统错误",
    }, err
  }

  return util.Result{
    Code: 0,
    Data: res,
  }, nil
}

type Req struct {
  Id      int64  // 文章id
  Title   string `json:"title"`
  Content string `json:"content"`
}

func toDomain(req Req, uid int64) domain.Article {
  return domain.Article{
    Id:      req.Id,
    Title:   req.Title,
    Content: req.Content,
    Author: domain.Author{
      Id: uid,
    },
  }
}

package article

import (
  "github.com/gin-gonic/gin"
  "net/http"
  "strconv"
  "weibook/internal/domain"
  "weibook/internal/result"
  "weibook/internal/service"
  "weibook/internal/util"
  "weibook/internal/web/jwt"
)

type ArticleHandler struct {
  svc     service.ArticleSvc
  intrSvc service.ArtInteract
  biz     string
}

func NewArticleHandler(svc service.ArticleSvc, intr service.ArtInteract) *ArticleHandler {
  return &ArticleHandler{
    svc:     svc,
    intrSvc: intr,
    biz:     "article",
  }
}

func (h *ArticleHandler) RegisterRoutes(server *gin.Engine) {
  g := server.Group("/articles")
  g.POST("/edit", h.Edit)
  g.POST("/publish", h.Publish)
  g.POST("/list", util.WrapBody[util.ListReq](h.List))
  g.POST("/:id", h.PubDetail)
  g.POST("/like", util.WrapBody[LikeReq](h.Like))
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

func (h *ArticleHandler) List(ctx *gin.Context, req util.ListReq) (util.Result, error) {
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

func (h *ArticleHandler) PubDetail(ctx *gin.Context) {
  artIdStr := ctx.Param("id")
  id, err := strconv.ParseInt(artIdStr, 10, 64)
  if err != nil {
    ctx.JSON(http.StatusOK, util.Result{
      Code: 4,
      Msg:  "参数错误",
    })
    return
  }

  art, err := h.svc.GetPubById(ctx, id)

  go func() {
    h.intrSvc.IncrReadCnt(ctx, h.biz, art.Id)
  }()

  ctx.JSON(http.StatusOK, util.Result{
    Code: 0,
    Data: art,
  })
}

func (h *ArticleHandler) Like(ctx *gin.Context, req LikeReq) (util.Result, error) {
  uc := ctx.MustGet("userInfo").(jwt.UserClaim)
  artId, like := req.Id, req.Like
  var err error
  if like {
    // 点赞
    err = h.intrSvc.Like(ctx, h.biz, artId, uc.Uid)
  } else {
    // 取消
    err = h.intrSvc.CancelLike(ctx, h.biz, artId, uc.Uid)
  }
  if err != nil {
    return util.Result{
      Code: 5,
      Msg:  "系统错误",
    }, err
  }
  return util.Result{
    Code: 0,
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

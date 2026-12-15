package wechat

import (
  "net/http"
  "time"
  "uuid"
  "weibook/internal/result"
  "weibook/internal/service"
  "weibook/internal/service/oauth2/wechat"
  "weibook/internal/variable"
  ijwt "weibook/internal/web/jwt"

  "github.com/gin-gonic/gin"
  "github.com/golang-jwt/jwt/v5"
)

type OAuth2WechatHandler struct {
  wechatOAuthService serviceOauthWechat.Service
  userSvc            service.UserService
  ijwt.JwtHandler
}

func NewOAuth2WechatHandler(svc serviceOauthWechat.Service, userSvc service.UserService) *OAuth2WechatHandler {
  return &OAuth2WechatHandler{
    wechatOAuthService: svc,
    userSvc:            userSvc,
  }
}

func (h *OAuth2WechatHandler) RegisterRoutes(server *gin.Engine) {
  g := server.Group("/oauth2/wechat")
  g.GET("/authurl", h.AuthURL)
  g.Any("/callback", h.Callback)
}

func (h *OAuth2WechatHandler) AuthURL(c *gin.Context) {
  uid := uuid.New().String()
  url, err := h.wechatOAuthService.AuthURL(c, uid)
  if err != nil {
    c.JSON(http.StatusOK, result.Result{
      Code: 400,
      Msg:  "生成url错误",
    })
    return
  }
  _, token := h.generateWechatCookie(c, uid)
  c.SetCookie(
    "your-cookie-name",
    token, 600,
    "/oauth2/wechat/callback",
    "your.domain.com",
    false, // 仅 https 生产环境true
    true)
  c.JSON(http.StatusOK, result.Result{
    Code: 0,
    Data: url,
  })
}

// 微信回调
func (h *OAuth2WechatHandler) Callback(ctx *gin.Context) {
  code := ctx.Query("code")
  state := ctx.Query("state")
  cookie, _ := ctx.Cookie("your-cookie-name")
  var claim StateClaims
  token, err := jwt.ParseWithClaims(cookie, &claim, func(token *jwt.Token) (any, error) {
    return variable.JWTEncryptKey, nil
  })
  if err != nil || !token.Valid {
    ctx.JSON(http.StatusOK, result.Result{
      Code: 500,
      Msg:  "系统错误",
    })
    return
  }

  if claim.State != state {
    // 生成 authurl 的 state和回调用的state不一样，也就是csrf攻击
    ctx.JSON(http.StatusOK, result.Result{
      Code: 500,
      Msg:  "系统错误",
    })
    return
  }

  info, err := h.wechatOAuthService.VerifyCode(ctx, code)
  if err != nil {
    ctx.JSON(http.StatusOK, result.Result{
      Code: 500,
      Msg:  "系统错误",
    })
    return
  }

  user, err := h.userSvc.FindOrCreateByWechat(ctx, info)
  if err != nil {
    ctx.JSON(http.StatusOK, result.Result{
      Code: 500,
      Msg:  "系统错误",
    })
    return
  }

  err = h.JwtHandler.SetLoginToken(ctx, user.Id)
  if err != nil {
    ctx.JSON(http.StatusOK, result.Result{
      Code: 500,
      Msg:  "系统错误",
    })
    return
  }
  //err = h.JwtHandler.SetRefreshToken(ctx, user.Id)
  //if err != nil {
  //  ctx.JSON(http.StatusOK, result.Result{
  //    Code: 500,
  //    Msg:  "系统错误",
  //  })
  //  return
  //}

  ctx.JSON(http.StatusOK, result.Result{
    Code: 0,
  })

}

type StateClaims struct {
  State string
  jwt.RegisteredClaims
}

func (h *OAuth2WechatHandler) generateWechatCookie(ctx *gin.Context, state string) (error, string) {
  token := jwt.NewWithClaims(jwt.SigningMethodHS256, StateClaims{
    State: state,
    RegisteredClaims: jwt.RegisteredClaims{
      ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute * 5)),
    },
  })
  tStr, err := token.SignedString(variable.JWTEncryptKey)
  if err != nil {
    return err, ""
  }
  return nil, tStr
}

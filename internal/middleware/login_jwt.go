package middleware

import (
  "net/http"
  "time"
  "weibook/internal/variable"
  ijwt "weibook/internal/web/jwt"

  "github.com/gin-gonic/gin"
  "github.com/golang-jwt/jwt/v5"
)

type LoginJWTMiddleWareBuilder struct {
  whitePaths []string
  hdl        ijwt.Handler
}

func NewLoginJWTMiddleBuilder(hdl ijwt.Handler) *LoginJWTMiddleWareBuilder {
  return &LoginJWTMiddleWareBuilder{
    whitePaths: []string{
      "/user/login",
      "/user/register",
      "/user/sms/login/code",
      "/user/sms/login/verify",
      "/oauth2/wechat/authurl",
      "/oauth2/wechat/callback",
      "/user/refresh_token",
    },
    hdl: hdl,
  }
}

// 返回 l 是为链式调用
func (l *LoginJWTMiddleWareBuilder) IgnorePath(p string) *LoginJWTMiddleWareBuilder {
  l.whitePaths = append(l.whitePaths, p)
  return l
}

func (l *LoginJWTMiddleWareBuilder) Build() gin.HandlerFunc {
  return func(ctx *gin.Context) {
    reqPath := ctx.Request.URL.Path
    for _, p := range l.whitePaths {
      if reqPath == p {
        println("reqPath === ", reqPath)
        return
      }
    }
    // 使用jwt 校验
    // Bearer xxxxx
    tokenStr := l.hdl.ExtractToken(ctx)
    if tokenStr == "" {
      ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "登录失效", "msg": "token为空"})
      return
    }
    var userClaim ijwt.UserClaim
    token, err := jwt.ParseWithClaims(tokenStr, &userClaim, func(token *jwt.Token) (any, error) {
      return variable.JWTEncryptKey, nil
    })
    if err != nil {
      ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "登录失效", "msg": "内部系统错误"})
      return
    }
    if userClaim.UserAgent != ctx.Request.UserAgent() {
      // UA 变化，可能token泄漏
      // 日志记录
      ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "登录失效", "msg": "ua变化"})
      return
    }
    // valid 会校验过期时间token为空
    if token == nil || !token.Valid || userClaim.Uid == 0 {
      ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "登录失效", "msg": "token过期"})
      return
    }

    // V1 刷新 jwt 过期时间
    // 如果是使用长短 token 机制，这里就不用自动刷新，改成由前端使用 refresh_token 刷新
    now := time.Now()
    if userClaim.ExpiresAt.Sub(now) < time.Second*50 {
      // 每 10s 刷新
      userClaim.ExpiresAt = jwt.NewNumericDate(time.Now().Add(time.Minute * 1))

      // 生成新 token
      newToken := jwt.NewWithClaims(jwt.SigningMethodHS256, userClaim)
      newTokenStr, err := newToken.SignedString(variable.JWTEncryptKey)
      if err != nil {
        // 不return，日志记录失败
        ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "token续约失败"})
      }
      ctx.Header("x-jwt-token", newTokenStr)
    }

    // V2 校验登出 ssid 是否存在redis
    err = l.hdl.CheckSession(ctx, userClaim.Ssid)
    if err != nil {
      // redis问题，或者已经退出登录
      ctx.AbortWithStatus(http.StatusUnauthorized)
      return
    }

    // 拿到 token 内的信息 claim，通过 context 传递到接口上
    ctx.Set("userInfo", userClaim)
  }
}

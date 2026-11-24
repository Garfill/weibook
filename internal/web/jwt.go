package webjwt

import (
  "net/http"
  "strings"
  "time"
  "weibook/internal/variable"

  "github.com/gin-gonic/gin"
  "github.com/golang-jwt/jwt/v5"
)

type JwtHandler struct {
}

func NewJwtHandler() JwtHandler {
  return JwtHandler{}
}

func (h JwtHandler) SetJwtToken(ctx *gin.Context, uid int64) error {
  userClaim := UserClaim{
    Uid: uid,
    RegisteredClaims: jwt.RegisteredClaims{
      // jwt 过期时间
      // 60m 过期
      ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute * 60)),
    },
    UserAgent: ctx.Request.UserAgent(),
  }

  token := jwt.NewWithClaims(jwt.SigningMethodHS256, userClaim)
  // 2. 加签，返回token字符
  tokenStr, err := token.SignedString(variable.JWTEncryptKey)
  if err != nil {
    return err
  }
  ctx.Header("x-jwt-token", tokenStr) // 返回前端存储，下次请求通过请求头带上来
  return nil
}

// 长token实现
func (h JwtHandler) SetRefreshToken(ctx *gin.Context, uid int64) error {
  userClaim := RefreshClaims{
    Uid: uid,
    RegisteredClaims: jwt.RegisteredClaims{
      // refresh_token 过期时间
      //  过期
      ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 24 * 365)),
    },
  }

  token := jwt.NewWithClaims(jwt.SigningMethodHS256, userClaim)
  // 2. 加签，返回token字符
  tokenStr, err := token.SignedString(variable.JWTEncryptKey)
  if err != nil {
    return err
  }
  ctx.Header("x-refresh-token", tokenStr) // 返回前端存储，下次请求通过请求头带上来
  return nil
}

func ExtractToken(c *gin.Context) string {
  authCode := c.GetHeader("Authorization")
  if authCode == "" {
    // 没token 就是没登录
    c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "登录失效"})
    return ""
  }
  segs := strings.Split(authCode, " ")
  return segs[1]
}

// jwt 中 用户信息的 声明
type RefreshClaims struct {
  jwt.RegisteredClaims
  Uid int64
}

// jwt 中 用户信息的 声明
type UserClaim struct {
  jwt.RegisteredClaims
  Uid       int64
  UserAgent string
}

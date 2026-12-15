package jwt

import (
  "errors"
  "fmt"
  "github.com/redis/go-redis/v9"
  "net/http"
  "strings"
  "time"
  "uuid"
  "weibook/internal/variable"

  "github.com/gin-gonic/gin"
  "github.com/golang-jwt/jwt/v5"
)

type JwtHandler struct {
  client redis.Cmdable
}

func NewJwtHandler(client redis.Cmdable) Handler {
  return &JwtHandler{
    client: client,
  }
}

func (h *JwtHandler) SetJwtToken(ctx *gin.Context, uid int64, ssid string) error {
  userClaim := UserClaim{
    Uid: uid,
    RegisteredClaims: jwt.RegisteredClaims{
      // jwt 过期时间
      // 60m 过期
      ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute * 60)),
    },
    UserAgent: ctx.Request.UserAgent(),
    Ssid:      ssid,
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
func (h *JwtHandler) SetRefreshToken(ctx *gin.Context, uid int64, ssid string) error {
  userClaim := RefreshClaims{
    Uid: uid,
    RegisteredClaims: jwt.RegisteredClaims{
      // refresh_token 过期时间
      //  过期
      ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 24 * 7)),
    },
    Ssid: ssid,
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

// 设置登录id，用来logout标识
func (h *JwtHandler) SetLoginToken(ctx *gin.Context, uid int64) error {
  ssid := uuid.New().String()
  err := h.SetJwtToken(ctx, uid, ssid)
  if err != nil {
    return err
  }
  err = h.SetRefreshToken(ctx, uid, ssid)
  return err
}

func (h *JwtHandler) CheckSession(ctx *gin.Context, ssid string) error {
  val, err := h.client.Exists(ctx, fmt.Sprintf("user:ssid:%v", ssid)).Result()
  switch err {
  case redis.Nil:
    return nil
  case nil:
    if val == 1 {
      return nil
    }
    return errors.New("session无效")
  default:
    return err
  }
}

func (h *JwtHandler) ClearToken(ctx *gin.Context) error {
  ctx.Header("x-jwt-token", "")
  ctx.Header("x-refresh-token", "")
  uc := ctx.MustGet("user").(UserClaim)
  // 当前用户设置session为登出状态
  return h.client.Set(ctx, fmt.Sprintf("user:ssid:%v", uc.Ssid), 1, time.Hour*24*7).Err()
}

func (h *JwtHandler) ExtractToken(c *gin.Context) string {
  authCode := c.GetHeader("Authorization")
  if authCode == "" {
    // 没token 就是没登录
    c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "登录失效", "msg": "token为空"})
    return ""
  }
  segs := strings.Split(authCode, " ")
  return segs[1]
}

// jwt 中 用户信息的 声明
type RefreshClaims struct {
  jwt.RegisteredClaims
  Uid  int64
  Ssid string
}

// jwt 中 用户信息的 声明
type UserClaim struct {
  jwt.RegisteredClaims
  Uid       int64
  UserAgent string
  Ssid      string
}

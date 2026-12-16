package ioc

import (
  "time"
  "weibook/internal/middleware"
  "weibook/internal/web/article"
  "weibook/internal/web/jwt"
  "weibook/internal/web/user"
  "weibook/internal/web/wechat"

  "github.com/gin-contrib/cors"
  "github.com/gin-gonic/gin"
  "github.com/redis/go-redis/v9"
)

func InitGin(
  middles []gin.HandlerFunc,
  userHdl *user.UserHandler,
  wechatHdl *wechat.OAuth2WechatHandler,
  artHdl *article.ArticleHandler,
) *gin.Engine {
  server := gin.Default()
  server.Use(middles...)
  userHdl.RegisterRoutes(server)
  wechatHdl.RegisterRoutes(server)
  artHdl.RegisterRoutes(server)
  return server
}

func InitMiddlewares(rdb redis.Cmdable, hdl jwt.Handler) []gin.HandlerFunc {
  return []gin.HandlerFunc{
    CORSHandler(),
    middleware.NewRateLimiter(rdb).Build(),
    middleware.NewLoginJWTMiddleBuilder(hdl).Build(),
  }
}

func CORSHandler() gin.HandlerFunc {
  return cors.New(cors.Config{
    AllowOrigins: []string{"http://localhost:3000"},
    //AllowMethods:     []string{"POST", "GET"},
    // x-jwt-token 是前端请求携带的token字段
    AllowHeaders:     []string{"Content-Type", "x-jwt-token"},
    ExposeHeaders:    []string{"x-jwt-token", "x-refresh-token", "x-access-token"},
    AllowCredentials: true,
    //AllowOriginFunc: func(origin string) bool {
    //  return origin == "http://localhost:3000"
    //},
    MaxAge: 12 * time.Hour,
  })
}

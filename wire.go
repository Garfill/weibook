//go:build wireinject

package main

import (
  "weibook/internal/repo"
  "weibook/internal/repo/cache"
  "weibook/internal/repo/dao"
  "weibook/internal/service"
  "weibook/internal/web/article"
  "weibook/internal/web/jwt"
  "weibook/internal/web/user"
  "weibook/internal/web/wechat"
  "weibook/ioc"

  "github.com/gin-gonic/gin"
  "github.com/goforj/wire"
)

var AppSet = wire.NewSet(
  // db
  ioc.InitDB,
  ioc.InitRedis,
  // dao
  dao.NewUserDAO,
  cache.NewUserCache,
  cache.NewCodeCache,
  dao.NewArticleDAO,
  // repo
  repo.NewUserRepo,
  repo.NewCodeRepo,
  repo.NewArticleRepo,
  // service
  service.NewUserService,
  service.NewCodeService,
  ioc.InitSmsService,
  ioc.InitWechatOAuth2,
  service.NewArticleSvc,
  // handler
  user.NewUserHandler,
  wechat.NewOAuth2WechatHandler,
  article.NewArticleHandler,
  // middleware
  ioc.InitMiddlewares,
  // gin
  ioc.InitGin,

  jwt.NewJwtHandler,
)

func InitializeApp() *gin.Engine {
  wire.Build(AppSet)
  return nil
}

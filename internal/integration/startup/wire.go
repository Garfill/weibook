//go:build wireinject

package startup

import (
  "github.com/goforj/wire"
  article2 "weibook/internal/repo/article"
  "weibook/internal/repo/dao"
  "weibook/internal/service"
  "weibook/internal/web/article"
)

func InitArticleHandler(dao dao.ArticleDAO) *article.ArticleHandler {
  wire.Build(
    article2.NewArticleRepo,
    service.NewArticleSvc,
    article.NewArticleHandler,
  )
  return &article.ArticleHandler{}
}

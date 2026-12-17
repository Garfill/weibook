//go:build wireinject

package startup

import (
  "github.com/goforj/wire"
  "weibook/internal/repo"
  "weibook/internal/repo/dao"
  "weibook/internal/service"
  "weibook/internal/web/article"
)

func InitArticleHandler(dao dao.ArticleDAO) *article.ArticleHandler {
  wire.Build(
    repo.NewArticleRepo,
    service.NewArticleSvc,
    article.NewArticleHandler,
  )
  return &article.ArticleHandler{}
}

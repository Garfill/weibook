package article

import (
  "github.com/stretchr/testify/suite"
  "testing"
)

type ArticleHandlerSuite struct {
  suite.Suite
}

func (s *ArticleHandlerSuite) TestArticleHandler_Edit() {
  t := s.T()
  tests := []struct {
    name string
    art  Article
  }{
    {
      name: "保存成功",
    },
  }
  for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
      // 集成测试
    })
  }
}

type Article struct {
  Title   string `json:"title"`
  Content string `json:"content"`
}

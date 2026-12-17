package integration

import (
  "bytes"
  "github.com/gin-gonic/gin"
  "github.com/goccy/go-json"
  "github.com/stretchr/testify/assert"
  "github.com/stretchr/testify/suite"
  "gorm.io/gorm"
  "net/http"
  "net/http/httptest"
  "testing"
  "weibook/internal/integration/startup"
  "weibook/internal/repo/dao"
  "weibook/internal/result"
  "weibook/internal/web/jwt"
)

type ArticleHandlerSuite struct {
  suite.Suite
  db *gorm.DB
  s  *gin.Engine
}

func (s *ArticleHandlerSuite) SetupSuite() {
  s.db = startup.InitDB()
  hdl := startup.InitArticleHandler(dao.NewArticleDAO(s.db))
  server := gin.Default()
  server.Use(func(ctx *gin.Context) {
    ctx.Set("userInfo", jwt.UserClaim{
      Uid: 123,
    })
  })
  hdl.RegisterRoutes(server)
  s.s = server
}

func (s *ArticleHandlerSuite) TearDownTest() {
  err := s.db.Exec("truncate table `articles`").Error
  assert.NoError(s.T(), err)
  //err = s.db.Exec("truncate table `published_articles`").Error
  //assert.NoError(s.T(), err)
}

func (s *ArticleHandlerSuite) TestEdit() {
  t := s.T()
  tests := []struct {
    name    string
    reqBody Article
    before  func(t *testing.T)
    after   func(t *testing.T)

    wantCode   int
    wantResult result.Result[int64]
  }{
    {
      name: "新建帖子",
      reqBody: Article{
        Title:   "标题",
        Content: "内容",
      },
      before: func(t *testing.T) {
      },
      after: func(t *testing.T) {
        var res dao.Article
        err := s.db.Where("title = ?", "标题").First(&res).Error
        assert.NoError(t, err)
        assert.Equal(t, "标题", res.Title)
      },

      wantCode: http.StatusOK,
      wantResult: result.Result[int64]{
        Data: 1,
      },
    },
    {
      name: "找自己帖子失败",
      reqBody: Article{
        Id:      1,
        Title:   "标题",
        Content: "内容",
      },
      before: func(t *testing.T) {
        err := s.db.Create(&dao.Article{
          Id:       1,
          Title:    "newTitle",
          Content:  "newContent",
          AuthorId: 999,
        }).Error
        assert.NoError(t, err)
      },
      after: func(t *testing.T) {
        var res dao.Article
        err := s.db.Where("id = ?", 1).First(&res).Error
        assert.NoError(t, err)
        assert.Equal(t, "newTitle", res.Title)
      },

      wantCode: http.StatusOK,
      wantResult: result.Result[int64]{
        Code: 5,
        Msg:  "系统错误",
      },
    },
    {
      name: "更新帖子",
      reqBody: Article{
        Id:      1,
        Title:   "标题",
        Content: "内容",
      },
      before: func(t *testing.T) {
        err := s.db.Create(&dao.Article{
          Title:    "newTitle",
          Content:  "newContent",
          AuthorId: 123,
        }).Error
        assert.NoError(t, err)
      },
      after: func(t *testing.T) {
        var res dao.Article
        err := s.db.Where("id = ?", 1).First(&res).Error
        assert.NoError(t, err)
      },

      wantCode: http.StatusOK,
      wantResult: result.Result[int64]{
        Data: 1,
      },
    },
  }
  for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
      // 集成测试
      // 就是通过数据库，不同于单元测试，需要模拟下一层的逻辑和返回
      // 最后检查数据库一致性判断测试结果
      tt.before(t)
      defer tt.after(t)

      body, err := json.Marshal(tt.reqBody)
      assert.NoError(t, err)
      req, err := http.NewRequest(http.MethodPost, "/articles/edit", bytes.NewReader(body))
      req.Header.Set("Content-Type", "application/json")
      assert.NoError(t, err)
      recorder := httptest.NewRecorder()

      s.s.ServeHTTP(recorder, req)

      // 状态码
      assert.Equal(t, tt.wantCode, recorder.Code)
      // body
      var res result.Result[int64]
      json.NewDecoder(recorder.Body).Decode(&res)
      assert.Equal(t, tt.wantResult, res)
    })
  }
}

type Article struct {
  Id      int64  `json:"id"`
  Title   string `json:"title"`
  Content string `json:"content"`
}

// 在 handler_test.go 中添加这个函数
func TestArticleHandlerSuite(t *testing.T) {
  suite.Run(t, new(ArticleHandlerSuite))
}

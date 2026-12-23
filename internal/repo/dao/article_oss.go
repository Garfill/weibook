package dao

import (
  "context"
  "fmt"
  "github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
  "gorm.io/gorm"
  "gorm.io/gorm/clause"
  "strconv"
  "strings"
)

type OSSArticleDAO struct {
  oss *oss.Client
  ArticleGORMDAO
}

func (d *OSSArticleDAO) Upload(art Article) (err error) {
  bucket := "example-bucket"
  key := strconv.FormatInt(art.Id, 10) // cdn访问的文件名key，这里是文章id
  content := art.Content
  ctx := context.Background()

  uploaded := false
  defer func() {
    if !uploaded {
      return
    }
    _, deleteErr := d.oss.DeleteObject(ctx, &oss.DeleteObjectRequest{
      Bucket: oss.Ptr(bucket),
      Key:    oss.Ptr(key),
    })
    if deleteErr != nil {
      if err == nil {
        err = fmt.Errorf("delete object: %w", deleteErr)
      }
      return
    }
    fmt.Println("Object deleted")
  }()

  // TODO 可添加重试或者日志警告
  _, err = d.oss.PutObject(ctx, &oss.PutObjectRequest{
    Bucket: oss.Ptr(bucket),
    Key:    oss.Ptr(key),
    Body:   strings.NewReader(content),
  })
  if err != nil {
    return fmt.Errorf("upload object: %w", err)
  }
  uploaded = true
  fmt.Println("Object uploaded")

  return nil
}

// 线上库并发多，使用oss存储内容
func (d OSSArticleDAO) Sync(ctx context.Context, art Article) (int64, error) {
  var id = art.Id
  var err error
  err = d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
    // 这里面要使用tx操作数据库
    // 如果直接用 a.db 方法，则是没用到tx
    txDao := NewArticleDAO(tx)
    if id > 0 {
      id, err = txDao.UpdateV1(ctx, art)
    } else {
      id, err = txDao.Insert(ctx, art)
    }
    if err != nil {
      id = 0
      return err
    }

    art.Id = id
    // upsert
    // insert xxx into t on duplicate key update title=?
    pub := PublishedArticle(art)
    pub.Content = ""
    err = tx.Clauses(clause.OnConflict{
      // 冲突列，该写法不适用mysql
      Columns: []clause.Column{{Name: "id"}},
      // 更新数据
      DoUpdates: clause.Assignments(
        map[string]interface{}{
          "title": pub.Title,
          //"content": pub.Content,
          "status": pub.Status,
        }),
    }).Create(&pub).Error
    return err
  })

  if err != nil {
    // 插入线上库失败
    return 0, err
  }

  return id, err
}

func NewOSSArticleDAO(dao ArticleGORMDAO, oss *oss.Client) *OSSArticleDAO {
  return &OSSArticleDAO{
    oss:            oss,
    ArticleGORMDAO: dao,
  }
}

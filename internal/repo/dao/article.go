package dao

import (
  "context"
  "gorm.io/gorm"
  "gorm.io/plugin/soft_delete"
)

type AritcleDAO interface {
  Insert(ctx context.Context, u Article) (int64, error)
}

type ArticleGORMDAO struct {
  db *gorm.DB
}

func (a *ArticleGORMDAO) Insert(ctx context.Context, art Article) (int64, error) {
  err := a.db.WithContext(ctx).Create(&art).Error
  return art.Id, err
}

func NewArticleDAO(db *gorm.DB) AritcleDAO {
  return &ArticleGORMDAO{
    db: db,
  }
}

// 制作库中的文章
type Article struct {
  Id       int64  `gorm:"primaryKey,autoIncrement"`
  Title    string `gorm:"type:varchar(1024)"`
  Content  string `gorm:"type:blob"`
  AuthorId int64  `gorm:"index:idx_author;not null"`

  // 时间存 时间戳不受时区影响
  CreatedAt int64                 `gorm:"autoCreateTime:milli"`
  UpdatedAt int64                 `gorm:"autoUpdateTime:milli"`
  DeletedAt soft_delete.DeletedAt `gorm:"softDelete:milli"`
}

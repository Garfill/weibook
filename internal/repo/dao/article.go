package dao

import (
  "context"
  "errors"
  "gorm.io/gorm"
  "gorm.io/gorm/clause"
  "gorm.io/plugin/soft_delete"
  "weibook/internal/domain"
)

type ArticleDAO interface {
  Insert(ctx context.Context, a Article) (int64, error)
  Update(ctx context.Context, article Article) (int64, error)
  UpdateV1(ctx context.Context, article Article) (int64, error)
  FindById(ctx context.Context, id int64) (Article, error)
  Sync(ctx context.Context, art Article) (int64, error)
  GetByAuthor(ctx context.Context, author int64, pageSize, pageNum int) ([]Article, error)
}

type ArticleGORMDAO struct {
  db *gorm.DB
}

func (a *ArticleGORMDAO) Insert(ctx context.Context, art Article) (int64, error) {
  err := a.db.WithContext(ctx).Create(&art).Error
  return art.Id, err
}

func (a *ArticleGORMDAO) FindById(ctx context.Context, id int64) (Article, error) {
  var art Article
  err := a.db.WithContext(ctx).Where("id=? AND status = ? ", id, domain.ArtStatusPublished).First(&art).Error
  return art, err
}

func (a *ArticleGORMDAO) FindByIdAndAuId(ctx context.Context, id int64, auId int64) (Article, error) {
  var art Article
  err := a.db.WithContext(ctx).Where("id=? AND author_id=?", id, auId).First(&art).Error
  return art, err
}

func (a *ArticleGORMDAO) Update(ctx context.Context, art Article) (int64, error) {
  article, err := a.FindByIdAndAuId(ctx, art.Id, art.AuthorId)
  // 找不到行会报错
  if err != nil {
    return 0, err
  }
  article.Title = art.Title
  article.Content = art.Content
  a.db.WithContext(ctx).Save(article)

  // 直接使用update方法会依赖gorm的忽略零值特性，也就是传入的struct内零值不更新，同时根据主键更新
  // a.db.Update(art)

  return article.Id, nil
}

// 直接update
func (a *ArticleGORMDAO) UpdateV1(ctx context.Context, art Article) (int64, error) {
  res := a.db.WithContext(ctx).
    Model(&art).
    Where("id=? AND author_id=?", art.Id, art.AuthorId).
    Updates(map[string]interface{}{
      "content": art.Content,
      "title":   art.Title,
      "status":  art.Status,
    })

  if res.Error != nil {
    return 0, res.Error
  }
  // 执行结束，没更新到任何行数据，不报错
  if res.RowsAffected == 0 {
    return 0, errors.New("ID 不对或者创作者不对")
  }
  return art.Id, nil
}

func (a *ArticleGORMDAO) Sync(ctx context.Context, art Article) (int64, error) {
  var id = art.Id
  var err error
  a.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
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
    err = tx.Clauses(clause.OnConflict{
      // 冲突列，该写法不适用mysql
      Columns: []clause.Column{{Name: "id"}},
      // 更新数据
      DoUpdates: clause.Assignments(
        map[string]interface{}{
          "title":   pub.Title,
          "content": pub.Content,
          "status":  pub.Status,
        }),
    }).Create(&pub).Error
    return err
  })

  return id, err
}

func (a *ArticleGORMDAO) GetByAuthor(ctx context.Context, author int64, offset, limit int) ([]Article, error) {
  var arts []Article
  // 注意让 order 字段命中索引
  err := a.db.WithContext(ctx).Model(&Article{}).
    Where("author_id = ?", author).
    Offset(offset).
    Limit(limit).
    Order("create_at DESC").
    Find(&arts).Error
  return arts, err
}

func NewArticleDAO(db *gorm.DB) ArticleDAO {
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
  Status   uint8

  // 时间存 时间戳不受时区影响
  CreatedAt int64                 `gorm:"autoCreateTime:milli"`
  UpdatedAt int64                 `gorm:"autoUpdateTime:milli"`
  DeletedAt soft_delete.DeletedAt `gorm:"softDelete:milli"`
}

type PublishedArticle Article

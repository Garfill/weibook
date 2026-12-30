package dao

import (
  "context"
  "github.com/gin-gonic/gin"
  "gorm.io/gorm"
  "gorm.io/gorm/clause"
  "weibook/internal/util"
)

type InteractiveDAO interface {
  IncrReadCnt(ctx context.Context, biz string, id int64) error
  IncrLikeInfo(ctx *gin.Context, biz string, id int64, uid int64) error
  DecrLikeInfo(ctx *gin.Context, biz string, id int64, uid int64) error
}

type GORMInteractiveDAO struct {
  db *gorm.DB
}

// 注意有可能是没有数据，或者更新数据，所以采用 upsert
func (dao *GORMInteractiveDAO) IncrReadCnt(ctx context.Context, biz string, id int64) error {
  return dao.db.WithContext(ctx).Clauses(
    clause.OnConflict{
      DoUpdates: clause.Assignments(map[string]interface{}{
        "read_cnt": gorm.Expr("`read_cnt` + 1"),
      }),
    }).Create(&Interact{
    Biz:     biz,
    BizId:   id,
    ReadCnt: 1,
  }).Error
}

func (dao *GORMInteractiveDAO) IncrLikeInfo(ctx *gin.Context, biz string, id int64, uid int64) error {
  return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
    // 更新点赞表
    err := tx.Clauses(clause.OnConflict{
      DoUpdates: clause.Assignments(map[string]any{
        "status": 1,
      }),
    }).Create(&UserLikeBiz{
      Uid:    uid,
      Biz:    biz,
      BizId:  id,
      Status: 1,
    }).Error

    if err != nil {
      return err
    }
    // 更新交互表
    return tx.WithContext(ctx).Clauses(clause.OnConflict{
      DoUpdates: clause.Assignments(
        map[string]any{
          "like_cnt": gorm.Expr("like_cnt + 1"),
        },
      ),
    }).Create(&Interact{
      Biz:     biz,
      BizId:   id,
      LikeCnt: 1,
    }).Error
  })
}

func (dao *GORMInteractiveDAO) DecrLikeInfo(ctx *gin.Context, biz string, id int64, uid int64) error {
  return dao.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
    // 软删除点赞表
    err := tx.Model(&UserLikeBiz{}).
      Where("uid=? AND biz_id=? AND biz=?", uid, id, biz).
      Updates(map[string]any{
        "status": 0,
      }).Error
    if err != nil {
      return err
    }
    // 交互表 - 1
    return tx.Model(&Interact{}).
      Where("biz=? AND biz_id=?", biz, id).
      Updates(map[string]any{
        "like_cnt": gorm.Expr("like_cnt - 1"),
      }).Error
  })
}

// 表中每行对应文章三个维度数据
type Interact struct {
  util.Modal
  BizId int64  `gorm:"uniqueIndex:idx_biz_id"`
  Biz   string `gorm:"uniqueIndex:idx_biz_id;type:varchar(128)"`

  ReadCnt    int64
  LikeCnt    int64
  CollectCnt int64
}

// 点赞表
type UserLikeBiz struct {
  util.Modal
  Uid    int64  `gorm:"uniqueIndex:uid_biz_type_id"`
  BizId  int64  `gorm:"uniqueIndex:uid_biz_type_id"`
  Biz    string `gorm:"type:varchar(128);uniqueIndex:uid_biz_type_id"`
  Status int
}

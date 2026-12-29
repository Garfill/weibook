package dao

import (
  "context"
  "gorm.io/gorm"
  "gorm.io/gorm/clause"
  "weibook/internal/util"
)

type InteractiveDAO interface {
  IncrReadCnt(ctx context.Context, biz string, id int64) error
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

// 表中每行对应文章三个维度数据
type Interact struct {
  util.Modal
  BizId int64  `gorm:"uniqueIndex:idx_biz_id"`
  Biz   string `gorm:"uniqueIndex:idx_biz_id"`

  ReadCnt    int64
  LikeCnt    int64
  CollectCnt int64
}

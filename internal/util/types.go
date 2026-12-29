package util

import "gorm.io/plugin/soft_delete"

type ListReq struct {
  PageSize int `json:"size"`
  PageNum  int `json:"num"`
}

type Modal struct {
  Id int64 `gorm:"primaryKey,autoIncrement"`
  // 时间存 时间戳不受时区影响
  CreatedAt int64                 `gorm:"autoCreateTime:milli"`
  UpdatedAt int64                 `gorm:"autoUpdateTime:milli"`
  DeletedAt soft_delete.DeletedAt `gorm:"softDelete:milli"`
}

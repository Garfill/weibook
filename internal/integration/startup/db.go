package startup

import (
  "gorm.io/driver/mysql"
  "gorm.io/gorm"
  "weibook/internal/repo/dao"
)

func InitDB() *gorm.DB {
  // 初始化mysql连接
  dsn := "root:12345678@tcp(localhost:3306)/weibook?charset=utf8mb4&parseTime=True&loc=Local"
  db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
  if err != nil {
    // panic 会令整个 goroutine 结束
    panic("failed to connect database")
  }
  err = dao.InitTable(db)
  if err != nil {
    panic("failed to init table")
  }

  return db
}

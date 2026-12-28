package domain

import "time"

type Article struct {
  Id      int64
  Title   string
  Content string
  Ctime   time.Time
  Utime   time.Time
  Author
  Status ArtStatus
}

// 摘要内容
func (a Article) Abstract() string {
  content := []rune(a.Content)
  if len(content) <= 100 {
    return a.Content
  }
  return string(content[:100])
}

const (
  ArtStatusUnknown ArtStatus = iota
  ArtStatusUnpublish
  ArtStatusPublished
  ArtStatusPrivate
)

type ArtStatus uint8

func (s ArtStatus) ToUint8() uint8 {
  return uint8(s)
}

func (s ArtStatus) Valid() bool {
  return s.ToUint8() > 0
}

func (s ArtStatus) String() string {
  switch s {
  case ArtStatusUnknown:
    return "unknown"
  case ArtStatusUnpublish:
    return "unpublish"
  case ArtStatusPublished:
    return "published"
  case ArtStatusPrivate:
    return "private"
  default:
    return "undefined"
  }
}

type Author struct {
  Id   int64
  Name string
}

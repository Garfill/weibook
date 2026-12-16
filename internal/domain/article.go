package domain

type Article struct {
  Id      int64
  Title   string
  Content string
  Ctime   int64
  Utime   int64
  Author
}

type Author struct {
  Id   int64
  Name string
}

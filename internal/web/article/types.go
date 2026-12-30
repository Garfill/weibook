package article

type LikeReq struct {
  Id   int64 `json:"id"`
  Like bool  `json:"like"`
}

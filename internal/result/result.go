package result

// 通用返回结果包装
// Code 业务码

type Result[T any] struct {
  Code int    `json:"code"`
  Msg  string `json:"msg"`
  Data T      `json:"data"`
}

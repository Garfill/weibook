package util

func SliceMap[T any, U any](src []T, f func(id int, s T) U) []U {
  dst := make([]U, len(src))
  for i, s := range src {
    dst = append(dst, f(i, s))
  }
  return dst
}

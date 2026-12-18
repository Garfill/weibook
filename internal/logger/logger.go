package logger

import "go.uber.org/zap"

type Field struct {
  Key   string
  Value any
}

// 封装第三方logger库，后续如果更换第三方库，只需要改动这个文件
type Logger interface {
  Info(msg string, args ...Field)
}

type MyLogger struct {
  l *zap.Logger
}

func (m *MyLogger) Info(msg string, args ...Field) {
  m.l.Info(msg, m.toZapFields(args...)...)
}

func (m *MyLogger) toZapFields(args ...Field) []zap.Field {
  res := make([]zap.Field, 0, len(args))
  for _, arg := range args {
    res = append(res, zap.Any(arg.Key, arg.Value))
  }
  return res
}

func (l *MyLogger) String(key string, value any) Field {
  return Field{
    key, value,
  }
}

func (l *MyLogger) Error(value any) Field {
  return Field{
    "error", value,
  }
}

func NewLogger(l *zap.Logger) Logger {
  return &MyLogger{
    l: l,
  }
}

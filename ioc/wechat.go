package ioc

import (
  "go.uber.org/zap"
  "os"
  serviceOauthWechat "weibook/internal/service/oauth2/wechat"
)

func InitWechatOAuth2() serviceOauthWechat.Service {
  defer func() {
    if p := recover(); p != nil {
      zap.L().Info("初始化微信 oauth2 失败")
    }
  }()
  appId, ok := os.LookupEnv("WECHAT_APP_ID")
  if !ok {
    panic("读取失败")
  }
  return serviceOauthWechat.NewWechatOauthService(appId)
}

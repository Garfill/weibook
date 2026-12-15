package main

import (
  "bytes"
  "github.com/gin-contrib/sessions"
  sessionRedis "github.com/gin-contrib/sessions/redis"
  "github.com/gin-gonic/gin"
  "github.com/spf13/pflag"
  "github.com/spf13/viper"
  "go.uber.org/zap"
  "weibook/config"
)

func main() {
  initViper()
  initLogger()

  //初始化gin
  server := InitializeApp()
  // session
  initSession(server)

  //server.GET("/hello", func(context *gin.Context) {
  //  context.JSON(200, gin.H{
  //    "message": "world",
  //  })
  //})
  server.Run(":8080")
  println("main ==========")
}

func initSession(server *gin.Engine) {
  // V1 版本，数据设置在cookie 不安全
  //store := cookie.NewStore([]byte("secret"))

  // 信息安全：
  // 1. 身份认证key和数据加密key
  // 2. 数据操作权限
  // 注意这里的key要使用随机生成的，除了保存到redis还会保存到cookie，不过cookie里没有数据只有sid

  // redis实现 V1 多实例部署
  store, _ := sessionRedis.NewStore(
    10,
    "tcp", config.Config.Redis.Addr, "", "",
    []byte("OEnEc62tqMFBOYRQEWQKmFWBvcpViJHV"), []byte("5H5v7Qqhct6EQBZ0DfsibYwi1J2l52xh"))
  sessionRedis.SetKeyPrefix(store, "wei_session_") // redis 内 key 前缀

  // memStore实现 V2 单机部署，基于内存的实现
  //store := memstore.NewStore([]byte("OEnEc62tqMFBOYRQEWQKmFWBvcpViJHV"))

  // 注册session中间件
  server.Use(sessions.Sessions("weibook_session", store))

  // 自定义中间件
  //server.Use(middleware.NewLoginMiddleBuilder().Build())
  //server.Use(middleware.NewLoginJWTMiddleBuilder().Build())
}

func initViper() {
  viper.SetConfigName("dev")      // 文件名
  viper.SetConfigType("yaml")     // 后缀
  viper.AddConfigPath("./config") // 路径
  // 读取配置到 viper 里面
  err := viper.ReadInConfig()
  if err != nil {
    panic(err)
  }
}

// 开发过程读取自定义内存配置
func initViperReader() {
  viper.SetConfigType("yaml")
  cfg := `你的配置内容字符`
  err := viper.ReadConfig(bytes.NewReader([]byte(cfg)))
  if err != nil {
    panic(err)
  }
}

// 通过命令行 --config=config/dev.yaml 指定配置文件
func initViperFile() {
  cfile := pflag.String("config", "config/config.yaml", "ConfigFilePath")
  pflag.Parse()
  viper.SetConfigFile(*cfile)
  err := viper.ReadInConfig()
  if err != nil {
    panic(err)
  }
}

func initLogger() {
  logger, err := zap.NewDevelopment()
  if err != nil {
    panic(err)
  }
  // 方便在全局代码使用 zap.xxx
  zap.ReplaceGlobals(logger)
  zap.L().Warn("============ logger init =============")
}

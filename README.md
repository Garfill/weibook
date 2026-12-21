# weibook 项目

后端开发学习搭建的系统

> DDD(领域驱动设计) 
> TDD(测试驱动开发)

```
weibook/
|-- script/ # 脚本（mysql初始化）
|-- internal/
| |-- web/ # handler
| |-- service/ # 领域服务
| |-- repo/ # 数据存储
| |-- domain/ # 领域层
| |-- middleware/ # 中间件
| |-- ratelimit/ # 限流
| |-- variable/ # 一些const变量
|-- ioc/ # 依赖注入(wire)
```



## 启动项目

> 项目分为k8s环境（生产使用）和docker环境（本地开发）

### k8s环境

1. 运行命令

```shell
GOOS=linux GOARCH=arm go build -tags=k8s  -o weibook .
```

2. 通过 `docker build -t garfill/weibook:v0.0.1 .` 打包镜像
3. **k8s** 开头的 .yaml 文件是用来启动 k8s deployment/service的
   - 依次使用 `kubectl apply -f <file>.yaml` 启动k8s服务

```shell
# 1. 先建存储和底层配置
kubectl apply -f k8s-mysql-pv.yaml
kubectl apply -f k8s-mysql-pvc.yaml

# 2. 建中间件服务 (MySQL & Redis)
kubectl apply -f k8s-mysql-service.yaml
kubectl apply -f k8s-mysql-deployment.yaml
kubectl apply -f k8s-redis-service.yaml 
kubectl apply -f k8s-redis-deployment.yaml

# 3. 建业务应用
kubectl apply -f k8s-weibook-service.yaml
kubectl apply -f k8s-weibook-deployment.yaml

# 4. 最后配入口（需要通过helm安装ingress-nginx-controller)
kubectl apply -f k8s-ingress-nginx.yaml
```

### docker（本地开发）

1. docker-compose.yaml 启动`mysql`和`redis`
2. 运行命令 `go run main.go`



## 技术栈

- 后端框架 go/gin
- 中间件 jwt / ratelimit
- 数据库 mysql / redis
- 单元测试 gomock / mockgen
- 生产环境使用 k8s 编排
- 配置读取 viper
- 日志 zap
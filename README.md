# 物流调度中心 (Logistics Dispatch Center)

## 项目简介

物流调度中心是一个基于 Go/Gin 框架开发的物流管理 Web 系统，提供运单管理、车辆调度、路线规划、签收确认和运费结算等核心功能。系统采用 SQLite 作为数据库，使用 html/template 进行服务端渲染，适合中小型物流企业日常运营使用。

## 适用场景

- 中小型物流公司日常运单管理
- 车队调度与运力分配
- 物流运输路线规划与优化
- 货物签收与运费结算管理
- 物流数据统计与可视化展示

## 核心功能

1. **运单管理** - 创建运单、状态跟踪（待处理/运输中/已送达/已取消）、运单详情查看
2. **车辆调度** - 车队管理、车辆状态监控（空闲/已调度/维修中）、车辆与运单的调度匹配
3. **路线规划** - 路线管理、距离与预计时间、途经站点设置、运费自动计算
4. **签收确认** - 运单签收、签收人信息记录、签收状态管理
5. **运费结算** - 结算单管理、多种支付方式（银行转账/在线支付/现金/月结）、结算状态跟踪
6. **仪表盘** - 运单/车辆/签收/结算数据统计、快捷操作入口

## 技术栈

- **后端**: Go 1.22 + Gin 1.9
- **数据库**: SQLite (go-sqlite3)
- **前端**: Bootstrap 5.3 + html/template 服务端渲染
- **认证**: Cookie 会话 + bcrypt 密码加密
- **构建**: CGO_ENABLED=1 (go-sqlite3 依赖)

## 目录结构

```
pub-logistics-hub/
├── repo/                        # 项目源码
│   ├── main.go                  # 入口文件
│   ├── go.mod                   # Go 模块定义
│   ├── config/
│   │   ├── database.go          # 数据库初始化与种子数据
│   │   └── app.go               # 应用配置
│   ├── middleware/
│   │   └── auth.go              # Cookie 会话认证中间件
│   ├── models/
│   │   ├── waybill.go           # 运单模型
│   │   ├── vehicle.go           # 车辆模型
│   │   ├── route.go             # 路线模型
│   │   ├── delivery.go          # 签收记录模型
│   │   ├── settlement.go        # 结算模型
│   │   └── user.go              # 用户模型
│   ├── services/
│   │   ├── waybill_service.go   # 运单业务逻辑
│   │   ├── vehicle_service.go   # 车辆业务逻辑
│   │   ├── route_service.go     # 路线业务逻辑
│   │   ├── delivery_service.go  # 签收业务逻辑
│   │   ├── settlement_service.go# 结算业务逻辑
│   │   └── user_service.go      # 用户认证逻辑
│   ├── handlers/
│   │   ├── home.go              # 仪表盘处理器
│   │   ├── waybill.go           # 运单处理器
│   │   ├── vehicle.go           # 车辆处理器
│   │   ├── route.go             # 路线处理器
│   │   ├── delivery.go          # 签收处理器
│   │   ├── settlement.go        # 结算处理器
│   │   └── auth.go              # 认证处理器
│   ├── templates/               # HTML 模板
│   │   ├── layout.html
│   │   ├── index.html
│   │   ├── login.html
│   │   ├── register.html
│   │   ├── partials/
│   │   ├── waybills/
│   │   ├── vehicles/
│   │   ├── routes/
│   │   ├── deliveries/
│   │   └── settlements/
│   └── static/
│       ├── css/style.css
│       └── js/main.js
├── ssh_plugin/                  # SSH 远程访问插件
├── Dockerfile                   # Docker 构建文件
├── rule.md                      # 项目规则文档
└── publish_private_github.sh    # GitHub 发布脚本
```

## Docker 启动方式

```bash
# 构建镜像
docker build -t logistics-hub .

# 运行容器
docker run -d -p 8080:8080 -p 2222:22 --name logistics-hub logistics-hub

# 访问应用
# 浏览器打开 http://localhost:8080
```

## 本地启动方式

```bash
cd repo

# 安装依赖
go mod tidy

# 启动应用 (需要 CGO 支持)
CGO_ENABLED=1 go run main.go

# 或编译后运行
CGO_ENABLED=1 go build -o logistics-hub .
./logistics-hub
```

应用启动后访问 http://localhost:8080

## 默认账号

- 用户名: `admin`
- 密码: `admin123`

## 可扩展方向

- 接入地图 API 实现可视化路线展示
- 添加 WebSocket 实时推送运单状态变更
- 引入 Redis 缓存提升查询性能
- 增加 RESTful API 支持移动端对接
- 添加导出报表功能（Excel/PDF）
- 实现多级权限管理（管理员/调度员/司机）
- 接入短信/邮件通知服务
- 添加运单批量导入功能

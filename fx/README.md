# mysql-starter/fx

基于 GORM 的 MySQL 启动器，支持**多数据库实例**、配置驱动初始化、Fx 依赖注入。

## 安装

```bash
go get github.com/kordar/mysql-starter/fx/v2
```

## 配置

```ini
[mysql]
log_level = info

[mysql.sys]
dsn = root:root@tcp(127.0.0.1:3306)/sys?charset=utf8mb4&parseTime=True

[mysql.biz]
dsn = root:root@tcp(127.0.0.1:3306)/biz?charset=utf8mb4&parseTime=True
```

也可以用子 key 方式（非 DSN，按字段拼接）：

```ini
[mysql]
log_level = info

[mysql.sys]
driver = mysql
host = 127.0.0.1
port = 3306
database = sys

[mysql.biz]
driver = mysql
host = 127.0.0.1
port = 3306
database = biz
```

## 注册到 Fx

```go
import (
    mysqlstarterfx "github.com/kordar/mysql-starter/fx/v2"
    gocfgmodulefx "github.com/kordar/gocfg-load-module/fx/v2"
    "go.uber.org/fx"
    "gorm.io/gorm"
)

func AdminServerStarter() *fx.App {
    return ServerWithStarter(
        []gocfgmodulefx.GoCfgModule{
            mysqlstarterfx.StarterModule("mysql", mysqlstarterfx.WithIndex(-1)),
        },
        nil, nil,
        fx.Invoke(func(sysDB *gorm.DB, bizDB *gorm.DB) {
            // 自动注入，标签匹配
        }),
    )
}
```

### 命名注入

每个 DB 实例注册时携带标签 `name:"mysql.<id>"`，注入方需加标签匹配：

```go
fx.Invoke(fx.Annotate(
    func(db *gorm.DB) { /* sys 库 */ },
    fx.ParamTags(`name:"mysql.sys"`),
))

fx.Invoke(fx.Annotate(
    func(db *gorm.DB) { /* biz 库 */ },
    fx.ParamTags(`name:"mysql.biz"`),
))
```

## 配置项

| Key | 类型 | 默认 | 说明 |
|-----|------|------|------|
| `log_level` | string | `info` | GORM 日志级别 (silent/error/warn/info) |
| `[mysql.<id>].dsn` | string | — | DSN 连接串（优先使用） |
| `[mysql.<id>].driver` | string | `mysql` | 驱动类型 |
| `[mysql.<id>].host` | string | — | 主机 |
| `[mysql.<id>].port` | int | — | 端口 |
| `[mysql.<id>].database` | string | — | 数据库名 |

## Option

```go
mysqlstarterfx.StarterModule("mysql",
    mysqlstarterfx.WithIndex(-1),  // 优先级（越小越先加载）
)
```

## 模块接口

```go
// GoCfgModule
func Name() string
func Load(data any) []fx.Option

// GoCfgIndex（可选）
func Index() int
```

## 底层依赖

- [goframework-gorm-mysql](https://github.com/kordar/goframework-gorm-mysql) — 实例管理与连接池
- GORM — ORM 框架

## License

MIT

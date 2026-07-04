# mysql-starter

基于 GORM 的 MySQL 启动器，提供**配置驱动初始化**、多实例管理、自定义回调。

本仓库包含两个包：

| 包 | 路径 | 适用场景 |
|---|------|---------|
| 基础包 | `github.com/kordar/mysql-starter` | 通用模块，对接 gocfg-load-module |
| Fx 包 | `github.com/kordar/mysql-starter/fx/v2` | 对接 uber-go/fx，Load 返回 `[]fx.Option` |

## 安装

```bash
go get github.com/kordar/mysql-starter
```

## 基础包用法

### 定义模块

```go
import (
    mysqlstarter "github.com/kordar/mysql-starter"
    gocfgmodule "github.com/kordar/gocfg-load-module"
)

mod := mysqlstarter.NewMysqlModule(
    "mysql",
    func(moduleName, itemID string, item map[string]string) {
        // 每个实例加载完成的回调
        fmt.Printf("db %s loaded\n", itemID)
    },
    "info", // GORM 日志级别
)
```

### 注册并加载

```go
gocfgmodule.Register(mod)
gocfgmodule.Resolve("mysql", map[string]any{
    "sys": map[string]any{
        "dsn": "root:root@tcp(127.0.0.1:3306)/sys?charset=utf8mb4",
    },
    "biz": map[string]any{
        "dsn": "root:root@tcp(127.0.0.1:3306)/biz?charset=utf8mb4",
    },
})
```

### 连接方式

支持两种配置格式：

**DSN 方式**（优先）：
```go
map[string]string{"dsn": "root:root@tcp(127.0.0.1:3306)/test?charset=utf8mb4"}
```

**字段拼接方式**：
```go
map[string]string{
    "driver":   "mysql",
    "host":     "127.0.0.1",
    "port":     "3306",
    "database": "test",
}
```

### 工具函数

```go
mysqlstarter.HasMysqlInstance("sys")  // 检查实例是否存在
mysqlstarter.CloseMysqlInstance("sys") // 关闭并移除实例
```

## 模块接口

```go
// GoCfgModule
func Name() string
func Load(value interface{})
func Close()
```

## 底层依赖

- [goframework-gorm-mysql](https://github.com/kordar/goframework-gorm-mysql) — 实例管理、连接池、日志
- GORM — ORM 框架

## License

MIT

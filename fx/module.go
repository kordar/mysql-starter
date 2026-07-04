package mysqlstarterfx

import (
	"fmt"
	"log/slog"

	gocfgmodulefx "github.com/kordar/gocfg-load-module/fx/v2"
	goframeworkgormmysql "github.com/kordar/goframework-gorm-mysql"
	"github.com/spf13/cast"
	"go.uber.org/fx"
	"gorm.io/gorm"
)

// DbConfig 单个数据库实例配置
type DbConfig struct {
	ID     string
	DSN    string
	source map[string]string
}

// ModuleConfig mysql 模块配置
type ModuleConfig struct {
	DBs      []DbConfig
	LogLevel string
}

var _ gocfgmodulefx.GoCfgModule = cfgModule{}
var _ gocfgmodulefx.GoCfgIndex = cfgModule{}

type cfgModule struct {
	name  string
	index int
}

type Option func(*cfgModule)

// WithIndex 设置优先级
func WithIndex(index int) Option {
	return func(s *cfgModule) {
		s.index = index
	}
}

// StarterModule 返回可注册到 gocfg-load-module/fx 的 mysql 模块适配器。
func StarterModule(name string, opts ...Option) gocfgmodulefx.GoCfgModule {
	c := &cfgModule{name: name}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (m cfgModule) Name() string {
	return m.name
}

func (m cfgModule) Index() int {
	return m.index
}

func (m cfgModule) Load(data any) []fx.Option {
	slog.Info("Module Load Complete", "module", "mysql-starter(fx)")
	return []fx.Option{
		Module(buildModuleConfig(data)),
	}
}

// Module 返回一个 fx.Option，按配置初始化并注册所有 mysql 数据库实例。
// 每个实例以 `name:"mysql.<id>"` 的命名标签注册到 fx 容器。
func Module(config ModuleConfig) fx.Option {
	if config.LogLevel != "" {
		goframeworkgormmysql.SetDbLogLevel(config.LogLevel)
	}

	providers := make([]any, 0, len(config.DBs))
	for _, dbCfg := range config.DBs {
		cfg := dbCfg
		providers = append(providers,
			fx.Annotate(
				func() (*gorm.DB, error) { return provideDB(cfg) },
				fx.ResultTags(fmt.Sprintf(`name:"mysql.%s"`, cfg.ID)),
			),
		)
	}

	return fx.Module("mysql-starter",
		fx.Supply(config),
		fx.Provide(providers...),
	)
}

func buildModuleConfig(data any) ModuleConfig {
	cfg := ModuleConfig{
		DBs: make([]DbConfig, 0),
	}

	section := cast.ToStringMap(data)
	if len(section) == 0 {
		return cfg
	}

	for key, value := range section {
		v := cast.ToStringMapString(value)
		cfg.DBs = append(cfg.DBs, DbConfig{
			ID:     key,
			source: v,
			DSN:    stringify(v["dsn"]),
		})
		if key == "log_level" || key == "log-level" || key == "logLevel" {
			cfg.LogLevel = stringify(value)
		}
	}

	return cfg
}

func stringify(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func provideDB(cfg DbConfig) (db *gorm.DB, err error) {
	// recover 防止 goframework-gorm-mysql 在连接失败时的 nil pointer panic
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("mysql[%s] panic during init: %v", cfg.ID, r)
			db = nil
		}
	}()

	if goframeworkgormmysql.HasMysqlInstance(cfg.ID) {
		db = goframeworkgormmysql.GetMysqlDB(cfg.ID)
		slog.Info("mysql db already initialized, reuse", "id", cfg.ID)
		return db, nil
	}

	if cfg.DSN != "" {
		if err = goframeworkgormmysql.AddMysqlInstanceWithDsn(cfg.ID, cfg.DSN); err != nil {
			return nil, fmt.Errorf("mysql[%s] add instance with dsn: %w", cfg.ID, err)
		}
	} else {
		if err = goframeworkgormmysql.AddMysqlInstance(cfg.ID, cfg.source); err != nil {
			return nil, fmt.Errorf("mysql[%s] add instance: %w", cfg.ID, err)
		}
	}

	db = goframeworkgormmysql.GetMysqlDB(cfg.ID)
	if db == nil {
		return nil, fmt.Errorf("mysql[%s] db is nil after init", cfg.ID)
	}
	slog.Info("mysql db initialized", "id", cfg.ID)
	return db, nil
}

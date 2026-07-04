package mysqlstarterfx

import (
	"testing"

	gocfgmodulefx "github.com/kordar/gocfg-load-module/fx/v2"
	"go.uber.org/fx"
	"gorm.io/gorm"
)

func TestModule_ProvideDB(t *testing.T) {
	t.Parallel()

	t.Run("init db with DSN", func(t *testing.T) {
		t.Skip("requires real mysql")
		db, err := provideDB(DbConfig{ID: "test_dsn", DSN: "root:root@tcp(127.0.0.1:3306)/test?charset=utf8mb4"})
		if err != nil {
			t.Fatalf("provideDB failed: %v", err)
		}
		if db == nil {
			t.Fatal("db should not be nil")
		}
	})
}

func TestModuleConfig(t *testing.T) {
	t.Parallel()

	cfg := ModuleConfig{
		DBs:      []DbConfig{},
		LogLevel: "info",
	}
	if len(cfg.DBs) != 0 {
		t.Fatal("expected empty DBs")
	}
}

func TestBuildModuleConfig(t *testing.T) {
	t.Parallel()

	cfg := buildModuleConfig(map[string]any{
		"log_level": "info",
		"sys": map[string]any{
			"dsn": "root:root@tcp(127.0.0.1:3306)/sys",
		},
		"biz": map[string]string{
			"dsn": "root:root@tcp(127.0.0.1:3306)/biz",
		},
	})

	if cfg.LogLevel != "info" {
		t.Fatalf("unexpected log level: %s", cfg.LogLevel)
	}
	if len(cfg.DBs) != 2 {
		t.Fatalf("unexpected db count: %d", len(cfg.DBs))
	}
}

func TestStarterModule_Load(t *testing.T) {
	t.Parallel()

	var starter gocfgmodulefx.GoCfgModule = StarterModule("mysql")
	options := starter.Load(map[string]any{
		"sys": map[string]any{
			"dsn": "dsn",
		},
	})
	if starter.Name() != "mysql" {
		t.Fatalf("unexpected name: %s", starter.Name())
	}
	if len(options) != 1 {
		t.Fatalf("unexpected options count: %d", len(options))
	}
	if options[0] == nil {
		t.Fatal("option should not be nil")
	}
}

func TestStarterModule_ImplementsGoCfgModule(t *testing.T) {
	t.Parallel()

	var _ gocfgmodulefx.GoCfgModule = StarterModule("mysql")
	var _ fx.Option = Module(ModuleConfig{})
}

var _ *gorm.DB = nil // ensure gorm import is used

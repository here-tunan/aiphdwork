package config

import (
	"fmt"
	"os"
	"path/filepath"

	"xorm.io/xorm"
	"xorm.io/xorm/log"

	_ "github.com/go-sql-driver/mysql" // MySQL驱动
	_ "github.com/mattn/go-sqlite3"    // SQLite驱动
)

// DatabaseManager 数据库管理器
type DatabaseManager struct {
	engine *xorm.Engine
	config *DatabaseConfig
}

// NewDatabaseManager 创建数据库管理器
func NewDatabaseManager(cfg *DatabaseConfig) (*DatabaseManager, error) {
	manager := &DatabaseManager{
		config: cfg,
	}

	if err := manager.connect(); err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	return manager, nil
}

// connect 连接数据库
func (dm *DatabaseManager) connect() error {
	var dsn string
	var driverName string

	switch dm.config.Type {
	case "sqlite":
		driverName = "sqlite3"
		dsn = dm.config.Path
		
		// 确保数据库目录存在
		if err := dm.ensureDBDirectory(); err != nil {
			return fmt.Errorf("failed to create database directory: %w", err)
		}

	case "mysql":
		driverName = "mysql"
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			dm.config.User,
			dm.config.Password,
			dm.config.Host,
			dm.config.Port,
			dm.config.Name,
		)

	default:
		return fmt.Errorf("unsupported database type: %s", dm.config.Type)
	}

	engine, err := xorm.NewEngine(driverName, dsn)
	if err != nil {
		return fmt.Errorf("failed to create database engine: %w", err)
	}

	// 设置日志级别
	engine.SetLogLevel(log.LOG_INFO)
	engine.ShowSQL(true) // 开发环境显示SQL

	// 测试连接
	if err := engine.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	dm.engine = engine
	return nil
}

// ensureDBDirectory 确保SQLite数据库目录存在
func (dm *DatabaseManager) ensureDBDirectory() error {
	dbDir := filepath.Dir(dm.config.Path)
	if dbDir == "." {
		return nil // 当前目录，无需创建
	}

	return os.MkdirAll(dbDir, 0755)
}

// Engine 返回XORM引擎
func (dm *DatabaseManager) Engine() *xorm.Engine {
	return dm.engine
}

// Close 关闭数据库连接
func (dm *DatabaseManager) Close() error {
	if dm.engine != nil {
		return dm.engine.Close()
	}
	return nil
}

// Migrate 执行数据库迁移
func (dm *DatabaseManager) Migrate(beans ...interface{}) error {
	if dm.engine == nil {
		return fmt.Errorf("database engine is not initialized")
	}

	// 同步表结构
	if err := dm.engine.Sync2(beans...); err != nil {
		return fmt.Errorf("failed to sync database schema: %w", err)
	}

	return nil
}

// IsHealthy 检查数据库健康状态
func (dm *DatabaseManager) IsHealthy() bool {
	if dm.engine == nil {
		return false
	}
	return dm.engine.Ping() == nil
}
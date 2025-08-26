package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewDatabaseManager_SQLite(t *testing.T) {
	// 创建临时数据库文件路径
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test.db")
	
	cfg := &DatabaseConfig{
		Type: "sqlite",
		Path: dbPath,
	}
	
	// 创建数据库管理器
	dbManager, err := NewDatabaseManager(cfg)
	if err != nil {
		t.Fatalf("Failed to create database manager: %v", err)
	}
	defer dbManager.Close()
	
	// 测试引擎是否可用
	if dbManager.Engine() == nil {
		t.Error("Database engine is nil")
	}
	
	// 测试健康检查
	if !dbManager.IsHealthy() {
		t.Error("Database should be healthy")
	}
	
	// 测试数据库文件是否创建
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Error("Database file should be created")
	}
}

func TestDatabaseManager_Migrate(t *testing.T) {
	// 创建临时数据库
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "migrate_test.db")
	
	cfg := &DatabaseConfig{
		Type: "sqlite",
		Path: dbPath,
	}
	
	dbManager, err := NewDatabaseManager(cfg)
	if err != nil {
		t.Fatalf("Failed to create database manager: %v", err)
	}
	defer dbManager.Close()
	
	// 定义测试表结构
	type TestTable struct {
		ID   int64  `xorm:"pk autoincr"`
		Name string `xorm:"varchar(100)"`
	}
	
	// 执行迁移
	err = dbManager.Migrate(&TestTable{})
	if err != nil {
		t.Fatalf("Failed to migrate: %v", err)
	}
	
	// 验证表是否创建
	exists, err := dbManager.Engine().IsTableExist(&TestTable{})
	if err != nil {
		t.Fatalf("Failed to check table existence: %v", err)
	}
	
	if !exists {
		t.Error("Test table should exist after migration")
	}
}

func TestDatabaseManager_InvalidConfig(t *testing.T) {
	tests := []struct {
		name   string
		config *DatabaseConfig
	}{
		{
			name: "unsupported database type",
			config: &DatabaseConfig{
				Type: "postgres",
				Path: "/tmp/test.db",
			},
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewDatabaseManager(tt.config)
			if err == nil {
				t.Error("Expected error for invalid config")
			}
		})
	}
}

func TestDatabaseManager_Close(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "close_test.db")
	
	cfg := &DatabaseConfig{
		Type: "sqlite",
		Path: dbPath,
	}
	
	dbManager, err := NewDatabaseManager(cfg)
	if err != nil {
		t.Fatalf("Failed to create database manager: %v", err)
	}
	
	// 关闭数据库
	err = dbManager.Close()
	if err != nil {
		t.Errorf("Failed to close database: %v", err)
	}
	
	// 关闭后健康检查应该失败
	if dbManager.IsHealthy() {
		t.Error("Database should not be healthy after close")
	}
}
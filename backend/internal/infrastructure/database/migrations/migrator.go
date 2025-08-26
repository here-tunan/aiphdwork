package migrations

import (
	"fmt"
	
	"phd-job-platform/internal/infrastructure/config"
	"phd-job-platform/internal/infrastructure/database/model"
	"phd-job-platform/internal/infrastructure/logger"

	"xorm.io/xorm"
)

// Migrator 数据库迁移器
type Migrator struct {
	db     *xorm.Engine
	logger *logger.Logger
}

// NewMigrator 创建迁移器
func NewMigrator(dbManager *config.DatabaseManager, log *logger.Logger) *Migrator {
	return &Migrator{
		db:     dbManager.Engine(),
		logger: log,
	}
}

// Migrate 执行所有迁移
func (m *Migrator) Migrate() error {
	m.logger.Info("Starting database migration...")

	// 定义所有需要同步的模型
	models := []interface{}{
		new(model.User),
		new(model.Company),
		new(model.Jobseeker),
		new(model.Job),
		new(model.Application),
		new(model.VerificationTokenModel),
	}

	// 同步表结构
	if err := m.db.Sync2(models...); err != nil {
		m.logger.Error("Failed to sync database schema", "error", err)
		return err
	}

	m.logger.Info("Database migration completed successfully")
	return nil
}

// CreateIndexes 创建索引
func (m *Migrator) CreateIndexes() error {
	m.logger.Info("Creating database indexes...")

	// 根据数据库类型选择索引创建语法
	isMySQL := m.isMySQL()
	
	// 创建用户邮箱唯一索引
	var indexSQL string
	if isMySQL {
		indexSQL = "CREATE UNIQUE INDEX idx_users_email ON users(email)"
	} else {
		indexSQL = "CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users(email)"
	}
	
	if _, err := m.db.Exec(indexSQL); err != nil {
		// MySQL如果索引已存在会报错，这里忽略重复错误
		if !isMySQL || !m.isDuplicateIndexError(err) {
			m.logger.Error("Failed to create users email index", "error", err)
			return err
		}
	}

	// 创建其他索引
	indexes := []struct {
		name  string
		table string
		cols  string
		unique bool
	}{
		{"idx_companies_user_id", "companies", "user_id", false},
		{"idx_jobseekers_user_id", "jobseekers", "user_id", false},
		{"idx_jobs_company_id", "jobs", "company_id", false},
		{"idx_jobs_status", "jobs", "status", false},
		{"idx_applications_job_id", "applications", "job_id", false},
		{"idx_applications_jobseeker_id", "applications", "jobseeker_id", false},
		{"idx_applications_job_jobseeker", "applications", "job_id, jobseeker_id", true},
		{"idx_verification_tokens_token", "verification_tokens", "token", true},
		{"idx_verification_tokens_user_id", "verification_tokens", "user_id", false},
		{"idx_verification_tokens_type", "verification_tokens", "type", false},
		{"idx_verification_tokens_target", "verification_tokens", "target", false},
		{"idx_verification_tokens_expires_at", "verification_tokens", "expires_at", false},
	}

	for _, idx := range indexes {
		var sql string
		if isMySQL {
			if idx.unique {
				sql = fmt.Sprintf("CREATE UNIQUE INDEX %s ON %s(%s)", idx.name, idx.table, idx.cols)
			} else {
				sql = fmt.Sprintf("CREATE INDEX %s ON %s(%s)", idx.name, idx.table, idx.cols)
			}
		} else {
			if idx.unique {
				sql = fmt.Sprintf("CREATE UNIQUE INDEX IF NOT EXISTS %s ON %s(%s)", idx.name, idx.table, idx.cols)
			} else {
				sql = fmt.Sprintf("CREATE INDEX IF NOT EXISTS %s ON %s(%s)", idx.name, idx.table, idx.cols)
			}
		}

		if _, err := m.db.Exec(sql); err != nil {
			if !isMySQL || !m.isDuplicateIndexError(err) {
				m.logger.Error("Failed to create index", "index", idx.name, "error", err)
				return err
			}
		}
	}

	m.logger.Info("Database indexes created successfully")
	return nil
}

// SeedData 初始化种子数据
func (m *Migrator) SeedData() error {
	m.logger.Info("Seeding initial data...")

	// 检查是否已有数据
	userCount, err := m.db.Count(&model.User{})
	if err != nil {
		return err
	}

	if userCount > 0 {
		m.logger.Info("Database already has data, skipping seed")
		return nil
	}

	// 可以在这里添加初始数据
	// 比如默认管理员用户等
	m.logger.Info("No seed data to insert for MVP")

	return nil
}

// isMySQL 检查是否为MySQL数据库
func (m *Migrator) isMySQL() bool {
	driverName := m.db.DriverName()
	return driverName == "mysql"
}

// isDuplicateIndexError 检查是否为重复索引错误
func (m *Migrator) isDuplicateIndexError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	// MySQL重复索引错误关键词
	return m.containsAny(errStr, []string{"Duplicate key name", "already exists", "Error 1061"})
}

// containsAny 检查字符串是否包含任一子串
func (m *Migrator) containsAny(str string, substrs []string) bool {
	for _, substr := range substrs {
		if m.contains(str, substr) {
			return true
		}
	}
	return false
}

// contains 检查字符串是否包含子串
func (m *Migrator) contains(str, substr string) bool {
	if len(substr) == 0 {
		return true
	}
	if len(substr) > len(str) {
		return false
	}
	for i := 0; i <= len(str)-len(substr); i++ {
		match := true
		for j := 0; j < len(substr); j++ {
			if str[i+j] != substr[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

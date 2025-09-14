package repo

import (
	"context"
	"errors"
	"fmt"
	"reflect"

	"github.com/ljcnh/cronjob/internal/pkg/consts"

	cUtils "github.com/ljcnh/common/utils"
	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
)

// DBOption 数据库操作选项函数类型
type DBOption func(*gorm.DB) *gorm.DB

// BaseRepo 基础仓库，提供通用的数据库操作方法
type BaseRepo struct {
	DB *gorm.DB
}

// NewBaseRepo 创建新的基础仓库实例
func NewBaseRepo(db *gorm.DB) *BaseRepo {
	if db == nil {
		panic("数据库连接不能为空")
	}
	return &BaseRepo{
		DB: db,
	}
}

// WithOptions 应用多个数据库操作选项
func (r *BaseRepo) WithOptions(ctx context.Context, opts ...DBOption) *gorm.DB {
	if ctx == nil {
		ctx = context.Background()
	}
	db := r.DB.WithContext(ctx)
	for _, opt := range opts {
		if opt != nil {
			db = opt(db)
		}
	}
	return db
}

// WithOptionsTenant 应用多个数据库操作选项并自动添加租户过滤
func (r *BaseRepo) WithOptionsTenant(ctx context.Context, opts ...DBOption) *gorm.DB {
	if ctx == nil {
		return r.WithOptions(context.Background(), opts...)
	}

	db := r.WithOptions(ctx, opts...)

	uuid := cUtils.GetStringValueFromCtx(ctx, consts.CtxTenantUUID)
	if uuid != "" {
		db = r.WithByKV(consts.CtxTenantUUID, uuid)(db)
	}

	return db
}

func (r *BaseRepo) Last(ctx context.Context, obj any, opts ...DBOption) error {
	return r.WithOptionsTenant(ctx, opts...).Last(obj).Error
}

func (r *BaseRepo) Find(ctx context.Context, data any, opts ...DBOption) error {
	return r.WithOptionsTenant(ctx, opts...).Find(data).Error
}

func (r *BaseRepo) First(ctx context.Context, obj any, opts ...DBOption) error {
	return r.WithOptionsTenant(ctx, opts...).First(obj).Error
}

// CountByTable 按表名统计记录数
func (r *BaseRepo) CountByTable(ctx context.Context, table string, opts ...DBOption) (int64, error) {
	var count int64
	err := r.WithOptionsTenant(ctx, opts...).Table(table).Count(&count).Error
	return count, err
}

// Count 统计记录数
func (r *BaseRepo) Count(ctx context.Context, opts ...DBOption) (int64, error) {
	var count int64
	err := r.WithOptionsTenant(ctx, opts...).Count(&count).Error
	return count, err
}

// Exists 检查记录是否存在
func (r *BaseRepo) Exists(ctx context.Context, opts ...DBOption) (bool, error) {
	var count int64
	err := r.WithOptionsTenant(ctx, opts...).Limit(1).Count(&count).Error
	return count > 0, err
}

// Update 更新记录
func (r *BaseRepo) Update(ctx context.Context, obj any, opts ...DBOption) error {
	return r.WithOptionsTenant(ctx, opts...).Save(obj).Error
}

// UpdateFields 更新指定字段
func (r *BaseRepo) UpdateFields(ctx context.Context, updates map[string]interface{}, opts ...DBOption) error {
	return r.WithOptionsTenant(ctx, opts...).Updates(updates).Error
}

// Delete 软删除记录
func (r *BaseRepo) Delete(ctx context.Context, obj any, opts ...DBOption) error {
	return r.WithOptionsTenant(ctx, opts...).Delete(obj).Error
}

// HardDelete 物理删除记录
func (r *BaseRepo) HardDelete(ctx context.Context, obj any, opts ...DBOption) error {
	return r.WithOptionsTenant(ctx, append(opts, r.WithUnscoped())...).Delete(obj).Error
}

// Create 创建单条记录，自动设置租户UUID
func (r *BaseRepo) Create(ctx context.Context, obj any, opts ...DBOption) error {
	if obj == nil {
		return errors.New("创建对象不能为空")
	}

	v := reflect.ValueOf(obj)
	if v.Kind() != reflect.Ptr || v.Elem().Kind() != reflect.Struct {
		return errors.New("创建对象必须是结构体指针")
	}

	// 设置租户UUID
	v = v.Elem()
	t := v.FieldByName(consts.CtxTenantUUID)
	if tenantUuid := cUtils.GetStringValueFromCtx(ctx, consts.CtxTenantUUID); tenantUuid != "" && t.IsValid() && t.CanSet() {
		t.SetString(tenantUuid)
	}

	return r.WithOptions(ctx, opts...).Create(obj).Error
}

// CreateInBatches 批量创建记录，自动设置租户UUID
func (r *BaseRepo) CreateInBatches(ctx context.Context, list any, opts ...DBOption) error {
	if list == nil {
		return errors.New("批量创建列表不能为空")
	}

	v := reflect.Indirect(reflect.ValueOf(list))
	tenantUUID := cUtils.GetStringValueFromCtx(ctx, consts.CtxTenantUUID)

	switch v.Kind() {
	case reflect.Slice, reflect.Array:
		length := v.Len()
		if length == 0 {
			return nil // 空列表直接返回
		}

		for n := 0; n < length; n++ {
			elem := v.Index(n)
			if elem.Kind() == reflect.Ptr {
				elem = elem.Elem()
			}

			if elem.Kind() == reflect.Struct {
				t := elem.FieldByName(consts.CtxTenantUUID)
				if t.IsValid() && t.CanSet() && tenantUUID != "" {
					t.SetString(tenantUUID)
				}
			}
		}
	default:
		return fmt.Errorf("[repo.base.CreateInBatches] 批量创建只支持 slice 或 array 类型，得到: %T", list)
	}

	return r.WithOptions(ctx, opts...).CreateInBatches(list, 500).Error
}

func (r *BaseRepo) WithModel(model any) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Model(model)
	}
}

func (r *BaseRepo) WithTable(table string) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Table(table)
	}
}

func (r *BaseRepo) WithUnscoped() DBOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Unscoped()
	}
}

func (r *BaseRepo) WithLimit(limit int) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Limit(limit)
	}
}

func (r *BaseRepo) WithOffset(offset int) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Offset(offset)
	}
}

func (r *BaseRepo) WithPaginate(page, pageSize int) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Offset((page - 1) * pageSize).Limit(pageSize)
	}
}

func (r *BaseRepo) WithOmit(fileds ...string) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Omit(fileds...)
	}
}

func (r *BaseRepo) WithSelect(fileds ...string) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Select(fileds)
	}
}

func (r *BaseRepo) WithWriteBD() DBOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Clauses(dbresolver.Write)
	}
}

func (r *BaseRepo) WithByUUID(uuid string) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("uuid = ?", uuid)
	}
}

func (r *BaseRepo) WithByKV(key string, value any) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where(fmt.Sprintf("%s = ?", key), value)
	}
}

func (r *BaseRepo) WithInKV(key string, value any) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		if reflect.ValueOf(value).Kind() == reflect.Slice && reflect.ValueOf(value).Len() == 0 {
			// 空切片时返回永不匹配的条件
			return db.Where("1 = 0")
		}
		return db.Where(fmt.Sprintf("%s IN (?)", key), value)
	}
}

func (r *BaseRepo) WithNotInKV(key string, value any) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		if reflect.ValueOf(value).Kind() == reflect.Slice && reflect.ValueOf(value).Len() == 0 {
			// 空切片时返回永远匹配的条件
			return db.Where("1 = 1")
		}
		return db.Where(fmt.Sprintf("%s NOT IN (?)", key), value)
	}
}

func (r *BaseRepo) WithLikeKV(key string, value any) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where(fmt.Sprintf("%s like ?", key), value)
	}
}

func (r *BaseRepo) WithNotLikeInKV(key string, value any) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where(fmt.Sprintf("%s not like ?", key), value)
	}
}

func (r *BaseRepo) WithByMap(query map[string]any) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		if len(query) == 0 {
			return db
		}
		for k, v := range query {
			db = db.Where(fmt.Sprintf("%s = ?", k), v)
		}
		return db
	}
}

func (r *BaseRepo) WithDistinct(fileds ...string) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Distinct(fileds)
	}
}

func (r *BaseRepo) WithPreload(models ...string) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		for _, model := range models {
			db = db.Preload(model)
		}
		return db
	}
}

func (r *BaseRepo) WithOrder(filed string, isDesc bool) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		if isDesc {
			return db.Order(filed + " desc")
		}
		return db.Order(filed)
	}
}

// WithOrderBy 支持多字段排序
func (r *BaseRepo) WithOrderBy(orders ...string) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		for _, order := range orders {
			db = db.Order(order)
		}
		return db
	}
}

// WithGroupBy 分组查询
func (r *BaseRepo) WithGroupBy(fields ...string) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		for _, field := range fields {
			db = db.Group(field)
		}
		return db
	}
}

// WithHaving HAVING条件
func (r *BaseRepo) WithHaving(query string, args ...interface{}) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Having(query, args...)
	}
}

// WithJoin JOIN查询
func (r *BaseRepo) WithJoin(joinType, table, condition string) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		joinQuery := fmt.Sprintf("%s %s ON %s", joinType, table, condition)
		return db.Joins(joinQuery)
	}
}

// WithLock 添加行锁
func (r *BaseRepo) WithLock() DBOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Set("gorm:query_option", "FOR UPDATE")
	}
}

// WithReadDB 强制使用读库
func (r *BaseRepo) WithReadDB() DBOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Clauses(dbresolver.Read)
	}
}

// WithBetween BETWEEN条件
func (r *BaseRepo) WithBetween(field string, start, end interface{}) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where(fmt.Sprintf("%s BETWEEN ? AND ?", field), start, end)
	}
}

// WithDateRange 日期范围查询（毫秒时间戳）
func (r *BaseRepo) WithDateRange(field string, startTime, endTime uint64) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		if startTime > 0 && endTime > 0 {
			return db.Where(fmt.Sprintf("%s BETWEEN ? AND ?", field), startTime, endTime)
		} else if startTime > 0 {
			return db.Where(fmt.Sprintf("%s >= ?", field), startTime)
		} else if endTime > 0 {
			return db.Where(fmt.Sprintf("%s <= ?", field), endTime)
		}
		return db
	}
}

// ========================= 原始SQL执行方法 =========================

// ExecRaw 执行原始SQL（INSERT/UPDATE/DELETE）
func (r *BaseRepo) ExecRaw(ctx context.Context, sql string, args ...interface{}) error {
	if sql == "" {
		return errors.New("SQL语句不能为空")
	}
	return r.DB.WithContext(ctx).Exec(sql, args...).Error
}

// QueryRaw 执行原始查询SQL并扫描到结构体
func (r *BaseRepo) QueryRaw(ctx context.Context, dest interface{}, sql string, args ...interface{}) error {
	if sql == "" {
		return errors.New("SQL语句不能为空")
	}
	if dest == nil {
		return errors.New("目标对象不能为空")
	}
	return r.DB.WithContext(ctx).Raw(sql, args...).Scan(dest).Error
}

// QueryRowRaw 执行原始查询SQL并返回单行结果
func (r *BaseRepo) QueryRowRaw(ctx context.Context, dest interface{}, sql string, args ...interface{}) error {
	if sql == "" {
		return errors.New("SQL语句不能为空")
	}
	if dest == nil {
		return errors.New("目标对象不能为空")
	}
	return r.DB.WithContext(ctx).Raw(sql, args...).First(dest).Error
}

// WithRawWhere 添加原始WHERE条件
func (r *BaseRepo) WithRawWhere(condition string, args ...interface{}) DBOption {
	return func(db *gorm.DB) *gorm.DB {
		if condition == "" {
			return db
		}
		return db.Where(condition, args...)
	}
}

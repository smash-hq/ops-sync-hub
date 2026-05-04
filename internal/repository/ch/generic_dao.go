package ch

import (
	"context"
	"ops-sync-hub/config"
	"ops-sync-hub/internal/repository/model"
	"ops-sync-hub/internal/utils"
	"time"

	"go.uber.org/zap"
)

func InitGenericRepository() {
	AttributionDao = *NewGenericRepository[model.AttributionRecord](
		Orm,
		config.DC.CH.TableAttributionRecord,
	)
	FingerprintDao = *NewGenericRepository[model.DeviceFingerprint](
		Orm,
		config.DC.CH.TableDeviceFingerprint,
	)
	DebugLogDao = *NewGenericRepository[model.DebugRecord](
		Orm,
		config.DC.CH.TableDebugRecord,
	)
}

var AttributionDao GenericRepository[model.AttributionRecord]
var FingerprintDao GenericRepository[model.DeviceFingerprint]
var DebugLogDao GenericRepository[model.DebugRecord]

// GenericRepository 通用 ClickHouse 数据访问层（支持任意结构体）
type GenericRepository[T any] struct {
	orm       *ClickHouseORM
	tableName string
}

// NewGenericRepository 创建一个新的通用 Repository
func NewGenericRepository[T any](
	orm *ClickHouseORM,
	tableName string,
) *GenericRepository[T] {
	return &GenericRepository[T]{
		orm:       orm,
		tableName: tableName,
	}
}

// Insert 插入单条记录
func (r *GenericRepository[T]) Insert(data []T) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := r.orm.Insert(ctx, r.tableName, data)
	if err != nil {
		utils.Logger.Error("Failed to insert data into ClickHouse",
			zap.String("table", r.tableName),
			zap.Any("data", data),
			zap.Error(err))
		return err
	}
	utils.Logger.Info("insert success",
		zap.Int("count", 1),
		zap.String("table", r.tableName))
	return nil
}

// Query 执行查询 SQL，返回 T 类型切片
func (r *GenericRepository[T]) Query(where string, sort string, args ...interface{}) ([]T, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var results []T
	query := "SELECT * FROM " + r.tableName
	if where != "" {
		query += " WHERE " + where
	}
	if sort != "" {
		query += " ORDER BY " + sort
	}

	utils.Logger.Info("clickhouse query sql", zap.String("sql", utils.DisplaySQL(query, args)))
	err := r.orm.Select(ctx, &results, query, args...)
	if err != nil {
		utils.Logger.Error("Failed to query data from ClickHouse",
			zap.String("table", r.tableName),
			zap.String("sql", query),
			zap.Any("args", args),
			zap.Error(err))
		return nil, err
	}
	return results, nil
}

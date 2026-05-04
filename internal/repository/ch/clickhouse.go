package ch

import (
	"context"
	"crypto/tls"
	"fmt"
	"ops-sync-hub/config"
	"ops-sync-hub/internal/utils"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
)

type ClickHouseORM struct {
	conn clickhouse.Conn
}

var Orm *ClickHouseORM

func InitClickHouseORM() {
	// 解析 options 到 settings map
	ck := config.DC.CH
	settings, err := parseOptions(ck.Options)
	if err != nil {
		panic(fmt.Errorf("failed to parse clickhouse options: %w", err))
	}

	tlsConfig := &tls.Config{InsecureSkipVerify: ck.UseTLS} // 注意：useTLS=true 时才启用 TLS
	if !ck.UseTLS {
		tlsConfig = nil
	}

	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{ck.Addr},
		Auth: clickhouse.Auth{
			Database: ck.Database,
			Username: ck.Username,
			Password: ck.Password,
		},
		Settings: settings,
		TLS:      tlsConfig, // 根据 useTLS 决定是否启用 TLS
	})
	if err != nil {
		panic(fmt.Errorf("failed to open clickhouse connection: %w", err))
	}

	// Ping 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := conn.Ping(ctx); err != nil {
		panic(fmt.Errorf("failed to ping clickhouse: %w", err))
	}

	Orm = &ClickHouseORM{conn: conn}
	utils.Logger.Info("init clickhouse success")
	InitAsyncBatchWriter()
	InitGenericRepository()
	utils.Logger.Info("init async writer success")

}

func parseOptions(options []string) (map[string]interface{}, error) {
	settings := make(map[string]interface{})
	for _, opt := range options {
		if parts := strings.Split(opt, "="); len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])

			// 尝试将 value 转为 int 或 float，否则保留为 string
			if intValue, err := strconv.Atoi(value); err == nil {
				settings[key] = intValue
			} else if floatValue, err := strconv.ParseFloat(value, 64); err == nil {
				settings[key] = floatValue
			} else {
				settings[key] = value
			}
		} else {
			return nil, fmt.Errorf("invalid option format: %s", opt)
		}
	}
	return settings, nil
}

func (orm *ClickHouseORM) Insert(ctx context.Context, tableName string, data interface{}) error {
	batch, err := orm.conn.PrepareBatch(ctx, "INSERT INTO "+tableName)
	if err != nil {
		return fmt.Errorf("prepare batch failed: %w", err)
	}

	v := reflect.ValueOf(data)
	if v.Kind() != reflect.Slice {
		return fmt.Errorf("data must be a slice")
	}

	for i := 0; i < v.Len(); i++ {
		elem := v.Index(i)

		var structPtr interface{}
		switch elem.Kind() {
		case reflect.Ptr:
			// 如果已经是指针，直接使用
			structPtr = elem.Interface()
		case reflect.Struct:
			// 如果是值，取地址
			addr := elem.Addr().Interface()
			structPtr = addr
		default:
			return fmt.Errorf("slice element must be struct or struct pointer")
		}

		if err := batch.AppendStruct(structPtr); err != nil {
			return fmt.Errorf("append struct failed: %w", err)
		}
	}

	if err := batch.Send(); err != nil {
		return fmt.Errorf("send batch failed: %w", err)
	}
	return nil
}
func (orm *ClickHouseORM) Select(ctx context.Context, dest interface{}, query string, args ...interface{}) error {
	rows, err := orm.conn.Query(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("query failed: %w", err)
	}

	// 解析 dest 类型：必须是 *[]Struct 或 *[]*Struct
	destValue := reflect.ValueOf(dest)
	if destValue.Kind() != reflect.Ptr || destValue.Elem().Kind() != reflect.Slice {
		return fmt.Errorf("dest must be a pointer to a slice")
	}

	sliceValue := destValue.Elem()       // []Struct 或 []*Struct
	elemType := sliceValue.Type().Elem() // Struct 或 *Struct
	isPtrElem := elemType.Kind() == reflect.Ptr
	structType := elemType
	if isPtrElem {
		structType = structType.Elem() // 如果是 *Struct，取 Struct
	}

	if structType.Kind() != reflect.Struct {
		return fmt.Errorf("slice element must be struct or struct pointer")
	}

	// 获取字段映射：ch tag -> 字段索引
	fieldMap, err := buildFieldMap(structType)
	if err != nil {
		return err
	}

	columns := rows.Columns()

	// 遍历每一行
	for rows.Next() {
		// 创建结构体实例
		structValue := reflect.New(structType).Elem() // Struct（非指针）

		// 构建扫描目标
		scanArgs := make([]interface{}, len(columns))
		for i, col := range columns {
			fieldIndex, ok := fieldMap[col]
			if !ok {
				var dummy interface{}
				scanArgs[i] = &dummy
				continue
			}

			field := structValue.Field(fieldIndex)
			if !field.CanSet() {
				var dummy interface{}
				scanArgs[i] = &dummy
				continue
			}

			// 取字段地址用于扫描
			scanArgs[i] = field.Addr().Interface()
		}

		if err := rows.Scan(scanArgs...); err != nil {
			return fmt.Errorf("scan row failed: %w", err)
		}

		// 根据 slice 类型决定是否取指针
		var finalElem interface{}
		if isPtrElem {
			finalElem = structValue.Addr().Interface() // &Struct
		} else {
			finalElem = structValue.Interface() // Struct
		}

		// 追加到 slice
		sliceValue.Set(reflect.Append(sliceValue, reflect.ValueOf(finalElem)))
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("rows error: %w", err)
	}

	return nil
}

// buildFieldMap 构建 ch tag 到字段索引的映射
func buildFieldMap(t reflect.Type) (map[string]int, error) {
	fieldMap := make(map[string]int)

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// 优先使用 ch tag
		if chTag := field.Tag.Get("ch"); chTag != "" {
			fieldMap[chTag] = i
			continue
		}

		// 其次尝试字段名（小写化）
		fieldName := strings.ToLower(field.Name)
		fieldMap[fieldName] = i
	}

	return fieldMap, nil
}

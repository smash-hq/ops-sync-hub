package utils

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// ParseUnixTimestamp 兼容解析字符串格式的 Unix 时间戳（支持整数和浮点数，单位：秒）
func ParseUnixTimestamp(ts string) time.Time {
	// 解析为浮点数（支持带小数点）
	sec, err := strconv.ParseFloat(ts, 64)
	if err != nil {
		return time.Now()
	}

	// 分离整数部分（秒）和小数部分（转为纳秒）
	secInt64 := int64(sec)                    // 秒部分
	nanoSecF := (sec - math.Floor(sec)) * 1e9 // 小数部分转为纳秒（浮点）
	nanoSec := int64(nanoSecF)                // 转为整数

	// 防止浮点误差导致 nanoSec >= 1e9
	if nanoSec >= 1e9 {
		nanoSec -= 1e9
		secInt64++
	}

	return time.Unix(secInt64, nanoSec)
}

func IsTimestampValid(timestamp string) bool {
	unix := ParseUnixTimestamp(timestamp).Unix
	// 与当前时间进行比对，是否超过五分钟，可能超过也可能小于
	i := time.Now().Unix() - unix()
	if i < 0 {
		return i > -5*60
	}
	return i < 5*60
}

// DisplaySQL 将 ? 占位符替换为 args 的字符串表示（仅用于日志！）
func DisplaySQL(sql string, args []interface{}) string {
	result := strings.Join(strings.Fields(sql), " ")
	for _, arg := range args {
		var val string
		switch v := arg.(type) {
		case string:
			val = fmt.Sprintf("'%s'", strings.ReplaceAll(v, "'", "''")) // 转义单引号
		case nil:
			val = "NULL"
		case []string:
			var quoted []string
			for _, item := range v {
				quoted = append(quoted, fmt.Sprintf("'%s'", strings.ReplaceAll(item, "'", "''")))
			}
			val = "(" + strings.Join(quoted, ", ") + ")"
		case []interface{}:
			var quoted []string
			for _, item := range v {
				quoted = append(quoted, fmt.Sprintf("'%v'", item))
			}
			val = "(" + strings.Join(quoted, ", ") + ")"
		default:
			val = fmt.Sprintf("%v", v)
		}

		// 只替换第一个 ?（按顺序）
		result = strings.Replace(result, "?", val, 1)
	}
	return result
}

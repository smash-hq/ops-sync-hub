package service

import (
	"ops-sync-hub/internal/repository/model"
	"strings"
)

type FieldGetter func(*model.DeviceFingerprint) interface{}
type FieldMatcher func(a, b interface{}) bool

var fieldGetters = map[string]FieldGetter{
	"DeviceModel":   func(fp *model.DeviceFingerprint) interface{} { return fp.DeviceModel },
	"DeviceBrand":   func(fp *model.DeviceFingerprint) interface{} { return fp.DeviceBrand },
	"CPUArch":       func(fp *model.DeviceFingerprint) interface{} { return fp.CPUArch },
	"CPUCores":      func(fp *model.DeviceFingerprint) interface{} { return fp.CPUCores },
	"RAM":           func(fp *model.DeviceFingerprint) interface{} { return fp.RAM },
	"Storage":       func(fp *model.DeviceFingerprint) interface{} { return fp.Storage },
	"OSVersion":     func(fp *model.DeviceFingerprint) interface{} { return fp.OSVersion },
	"AppVersion":    func(fp *model.DeviceFingerprint) interface{} { return fp.AppVersion },
	"IP":            func(fp *model.DeviceFingerprint) interface{} { return fp.IP },
	"UserAgentHash": func(fp *model.DeviceFingerprint) interface{} { return fp.UserAgentHash },
	"Language":      func(fp *model.DeviceFingerprint) interface{} { return fp.Language },
	"Timezone":      func(fp *model.DeviceFingerprint) interface{} { return fp.Timezone },
}

var matchFunctions = map[string]FieldMatcher{
	"exact": func(a, b interface{}) bool {
		return a == b
	},
	"exact_case_insensitive": func(a, b interface{}) bool {
		sa, sb := a.(string), b.(string)
		return strings.EqualFold(sa, sb)
	},
	"numeric_tolerance": func(tolerance int32) FieldMatcher {
		return func(a, b interface{}) bool {
			diff := a.(int32) - b.(int32)
			return diff >= -tolerance && diff <= tolerance
		}
	}(0), // 我们稍后动态设置
	"subnet_24": func(a, b interface{}) bool {
		ipa, ipb := a.(string), b.(string)
		pa := strings.Split(ipa, ".")
		pb := strings.Split(ipb, ".")
		if len(pa) < 3 || len(pb) < 3 {
			return false
		}
		return pa[0] == pb[0] && pa[1] == pb[1] && pa[2] == pb[2]
	},
	"os_version_major": func(a, b interface{}) bool {
		va, vb := a.(string), b.(string)
		ma := strings.Split(va, ".")[0]
		mb := strings.Split(vb, ".")[0]
		return ma == mb
	},
	"app_version_prefix": func(a, b interface{}) bool {
		va, vb := a.(string), b.(string)
		if va == "" || vb == "" {
			return false
		}
		av := strings.Split(va, ".")[0]
		bv := strings.Split(vb, ".")[0]
		return av == bv
	},
}

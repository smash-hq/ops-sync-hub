package model

import "time"

type UniversalRecord struct {
	AppKey string `json:"app_key" ch:"app_key"`
	// -------------------- 设备关联 --------------------
	DeviceKey   string `json:"device_key" ch:"device_key"` // 来自 DeviceFingerprint 的唯一 key
	Device      string `json:"device" ch:"device"`         // 平台类型：ios / android / harmony / web
	OsVersion   string `json:"os_version" ch:"os_version"`
	DeviceBrand string `json:"device_brand" ch:"device_brand"`

	// -------------------- 事件时间 --------------------
	EventDateTime time.Time `json:"event_date_time" ch:"event_date_time"` // 精确事件时间
	EventDate     time.Time `json:"event_date" ch:"event_date"`           // 日期（方便日维度聚合）

	// -------------------- 事件类型 --------------------
	EventType   string `json:"event_type" ch:"event_type"` // 枚举类型：visit, click, install, register, open, online 等
	EventData   string `json:"event_data" ch:"event_data"`
	EffectPoint string `json:"effect_point" ch:"effect_point"`

	OnlineDuration int `json:"online_duration" ch:"online_duration"` // 在线时长

	// -------------------- App 信息 --------------------
	VersionCode      string `json:"version_code,omitempty"  ch:"version_code"`
	VersionName      string `json:"version_name,omitempty"  ch:"version_name"`
	PackageID        string `json:"package_id,omitempty"  ch:"package_id"`
	BuildNumber      string `json:"build_number,omitempty" ch:"build_number"`
	IsFirstLaunch    bool   `json:"is_first_launch,omitempty" ch:"is_first_launch"`
	FirstInstallTime string `json:"first_install_time,omitempty" ch:"first_install_time"` // Unix 时间戳（秒）
	InstallSource    string `json:"install_source,omitempty" ch:"install_source"`         // 安装来源

	// -------------------- 渠道/来源信息 --------------------
	SdkSource    string `json:"sdk_source" ch:"sdk_source"`   // SDK来源
	SdkVersion   string `json:"sdk_version" ch:"sdk_version"` // SDK版本
	LaunchSource string `json:"launch_source" ch:"launch_source"`
	ChannelCode  string `json:"channel_code,omitempty" ch:"channel_code"` // 渠道编号
	Referrer     string `json:"referrer,omitempty" ch:"referrer"`         // 广告跳转来源参数

	// -------------------- 区域信息 --------------------
	IP       string `json:"ip" ch:"ip"`
	Country  string `json:"country,omitempty" ch:"country"`   // 国家，例如 中国
	Province string `json:"province,omitempty" ch:"province"` // 省/州，例如 四川

	// 数据库记录时间
	CreatedAt time.Time `json:"created_at" ch:"created_at"`
}

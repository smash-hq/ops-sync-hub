package dto

import (
	"fmt"
	"ops-sync-hub/internal/repository/model"
	"ops-sync-hub/internal/utils"
)

// Data 是上报事件的基础结构
type Data struct {
	AppKey       string       `json:"app_key"`
	Device       string       `json:"device"`               // 设备类型: android / ios / harmony / web
	Fingerprint  string       `json:"fingerprint"`          // 设备指纹 JSON 字符串
	SceneData    *SceneData   `json:"scene_data,omitempty"` // 场景数据（渠道、事件等）
	AppInfo      *AppInfo     `json:"app_info,omitempty"`   // App 版本信息
	SdkSource    string       `json:"sdk_source"`           // SDK 类型来源
	SdkVersion   string       `json:"sdk_version"`          // SDK 版本号
	Timestamp    string       `json:"timestamp"`            // Unix 时间戳（秒级）
	Network      *NetworkInfo `json:"network,omitempty"`    // 服务端补充的网络信息
	LaunchSource string       `json:"launch_source"`
}

// AttributionData 归因具体数据
type AttributionData struct {
	ChannelCode  string                  `json:"channel_code,omitempty"`
	CampaignID   *string                 `json:"campaign_id,omitempty"`
	CampaignName *string                 `json:"campaign_name,omitempty"`
	HikeSource   string                  `json:"hike_source"` // 注意：字段名为 hike_source
	ClickTime    string                  `json:"click_time"`  // 格式: "2025-10-22T14:00:00Z" (RFC3339)
	Expired      bool                    `json:"expired"`
	Timeout      *int32                  `json:"timeout,omitempty"` // 单位：秒
	CustomParams *map[string]interface{} `json:"custom_params"`     // 自定义参数，结构不固定
}

// AppInfo 应用版本信息
type AppInfo struct {
	VersionCode      string `json:"version_code,omitempty"`
	VersionName      string `json:"version_name,omitempty"`
	PackageID        string `json:"package_id,omitempty"`
	InstallSource    string `json:"install_source,omitempty"` // Android Installer Package Name
	BuildNumber      string `json:"build_number,omitempty"`
	IsFirstLaunch    bool   `json:"is_first_launch,omitempty"`
	FirstInstallTime string `json:"first_install_time,omitempty"` // Unix 时间戳（秒）
}

// SceneData 场景数据结构
type SceneData struct {
	ChannelCode string                 `json:"channel_code,omitempty"` // 渠道编号
	EventType   string                 `json:"event_type,omitempty"`   // 事件类型
	Data        map[string]interface{} `json:"data,omitempty"`         // 动态参数
}

// NetworkInfo 网络信息（由服务端填充）
type NetworkInfo struct {
	IP            string `json:"ip,omitempty"`
	UserAgent     string `json:"user_agent,omitempty"`
	IPv6Prefix    string `json:"ipv6_prefix,omitempty"`
	IPSegment     string `json:"ip_segment,omitempty"`
	UserAgentHash string `json:"user_agent_hash,omitempty"`
	Connection    string `json:"connection,omitempty"`
	Carrier       string `json:"carrier,omitempty"`
	VPNEnabled    bool   `json:"vpn_enabled,omitempty"`
	Proxy         bool   `json:"proxy,omitempty"`
}

// AndroidFingerprint Android 设备指纹
type AndroidFingerprint struct {
	IsAdEnable          bool   `json:"is_ad_enable,omitempty"`
	Oaid                string `json:"oaid,omitempty"`
	Gaid                string `json:"gaid,omitempty"`
	Imei                string `json:"imei,omitempty"`
	AndroidId           string `json:"android_id,omitempty"`
	SerialNumber        string `json:"serial_number,omitempty"`
	IsSimulatorDisabled bool   `json:"is_simulator_disabled,omitempty"`
	IsStorageDisabled   bool   `json:"is_storage_disabled,omitempty"`
	IsImeiDisabled      bool   `json:"is_imei_disabled,omitempty"`

	DeviceModel   string `json:"device_model,omitempty"`
	DeviceBrand   string `json:"device_brand,omitempty"`
	DeviceVendor  string `json:"device_vendor,omitempty"`
	CPUArch       string `json:"cpu_arch,omitempty"`
	CPUCores      int32  `json:"cpu_cores,omitempty"`
	GPUModel      string `json:"gpu_model,omitempty"`
	RAM           int32  `json:"ram,omitempty"`     // MB
	Storage       int32  `json:"storage,omitempty"` // GB
	ScreenWidth   int32  `json:"screen_width,omitempty"`
	ScreenHeight  int32  `json:"screen_height,omitempty"`
	ScreenDensity string `json:"screen_density,omitempty"`

	OSVersion  string `json:"os_version,omitempty"`
	AppVersion string `json:"app_version,omitempty"`
	BuildID    string `json:"build_id,omitempty"`
	Language   string `json:"language,omitempty"`
	Timezone   string `json:"timezone,omitempty"`
	AppPackage string `json:"app_package,omitempty"`
}

// IOSFingerprint iOS 设备指纹
type IOSFingerprint struct {
	Idfa       string `json:"idfa,omitempty"`
	AsaToken   string `json:"asa_token,omitempty"`
	Caid       string `json:"caid,omitempty"`
	MacAddress string `json:"mac_address,omitempty"`

	DeviceModel   string `json:"device_model,omitempty"`
	DeviceBrand   string `json:"device_brand,omitempty"` // 固定为 "Apple"
	CPUArch       string `json:"cpu_arch,omitempty"`
	CPUCores      int32  `json:"cpu_cores,omitempty"`
	RAM           int32  `json:"ram,omitempty"`     // MB
	Storage       int32  `json:"storage,omitempty"` // GB
	ScreenWidth   int32  `json:"screen_width,omitempty"`
	ScreenHeight  int32  `json:"screen_height,omitempty"`
	ScreenDensity string `json:"screen_density,omitempty"`

	OSVersion  string `json:"os_version,omitempty"`
	AppVersion string `json:"app_version,omitempty"`
	BuildID    string `json:"build_id,omitempty"`
	Language   string `json:"language,omitempty"`
	Timezone   string `json:"timezone,omitempty"`
	AppPackage string `json:"app_package,omitempty"`
}

// HarmonyOSFingerprint HarmonyOS 设备指纹
type HarmonyOSFingerprint struct {
	IsAdEnable              bool   `json:"is_ad_enable,omitempty"`
	Oaid                    string `json:"oaid,omitempty"`
	IsSimulatorDisabled     bool   `json:"is_simulator_disabled,omitempty"`
	IsStorageDisabled       bool   `json:"is_storage_disabled,omitempty"`
	IsFetchPasteDataDisable bool   `json:"is_fetch_paste_data_disable,omitempty"`
	MacAddress              string `json:"mac_address,omitempty"`

	DeviceModel   string `json:"device_model,omitempty"`
	DeviceBrand   string `json:"device_brand,omitempty"`
	DeviceVendor  string `json:"device_vendor,omitempty"`
	CPUArch       string `json:"cpu_arch,omitempty"`
	CPUCores      int32  `json:"cpu_cores,omitempty"`
	GPUModel      string `json:"gpu_model,omitempty"`
	RAM           int32  `json:"ram,omitempty"`     // MB
	Storage       int32  `json:"storage,omitempty"` // GB
	ScreenWidth   int32  `json:"screen_width,omitempty"`
	ScreenHeight  int32  `json:"screen_height,omitempty"`
	ScreenDensity string `json:"screen_density,omitempty"`

	OSVersion  string `json:"os_version,omitempty"`
	AppVersion string `json:"app_version,omitempty"`
	BuildID    string `json:"build_id,omitempty"`
	Language   string `json:"language,omitempty"`
	Timezone   string `json:"timezone,omitempty"`
	AppPackage string `json:"app_package,omitempty"`
}

// WebFingerprint Web/H5 设备指纹
type WebFingerprint struct {
	Platform      utils.Device `json:"platform,omitempty"` // 推测原始平台: iOS/Android/HarmonyOS
	DeviceModel   string       `json:"device_model,omitempty"`
	DeviceBrand   string       `json:"device_brand,omitempty"`
	CPUArch       string       `json:"cpu_arch,omitempty"`
	CPUCores      int32        `json:"cpu_cores,omitempty"`
	GPUModel      string       `json:"gpu_model,omitempty"`
	RAM           int32        `json:"ram,omitempty"` // GB（navigator.deviceMemory）
	ScreenWidth   int32        `json:"screen_width,omitempty"`
	ScreenHeight  int32        `json:"screen_height,omitempty"`
	ScreenDensity string       `json:"screen_density,omitempty"`

	OSVersion  string `json:"os_version,omitempty"`
	Language   string `json:"language,omitempty"`
	Timezone   string `json:"timezone,omitempty"`
	AppVersion string `json:"app_version,omitempty"`
	BuildID    string `json:"build_id,omitempty"`
	AppPackage string `json:"app_package,omitempty"`

	ScreenRatio float64 `json:"screen_ratio,omitempty"` // 宽高比
}

// -------------------- Android Normalize --------------------
func (a *AndroidFingerprint) Normalize() model.DeviceFingerprint {
	screenRatio := 0.0
	if a.ScreenHeight > 0 {
		screenRatio = float64(a.ScreenWidth) / float64(a.ScreenHeight)
	}
	hardwareHash := fmt.Sprintf("%s|%d|%s|%dx%d", a.CPUArch, a.CPUCores, a.DeviceModel, a.ScreenWidth, a.ScreenHeight)

	return model.DeviceFingerprint{
		Platform:      string(utils.Android), // ✅ 修正拼写
		DeviceModel:   a.DeviceModel,
		DeviceBrand:   a.DeviceBrand,
		DeviceVendor:  a.DeviceVendor,
		CPUArch:       a.CPUArch,
		CPUCores:      a.CPUCores,
		GPUModel:      a.GPUModel,
		RAM:           a.RAM,
		Storage:       a.Storage,
		ScreenWidth:   a.ScreenWidth,
		ScreenHeight:  a.ScreenHeight,
		ScreenDensity: a.ScreenDensity,
		OSVersion:     a.OSVersion,
		AppVersion:    a.AppVersion,
		BuildID:       a.BuildID,
		Language:      a.Language,
		Timezone:      a.Timezone,
		AppPackage:    a.AppPackage,
		ScreenRatio:   screenRatio,
		HardwareHash:  hardwareHash,
		NetworkHash:   "", // 由服务端生成
	}
}

// -------------------- iOS Normalize --------------------
func (i *IOSFingerprint) Normalize() model.DeviceFingerprint {
	screenRatio := 0.0
	if i.ScreenHeight > 0 {
		screenRatio = float64(i.ScreenWidth) / float64(i.ScreenHeight)
	}
	hardwareHash := fmt.Sprintf("%s|%d|%s|%dx%d", i.CPUArch, i.CPUCores, i.DeviceModel, i.ScreenWidth, i.ScreenHeight)

	return model.DeviceFingerprint{
		Platform:      string(utils.IOS),
		DeviceModel:   i.DeviceModel,
		DeviceBrand:   i.DeviceBrand,
		CPUArch:       i.CPUArch,
		CPUCores:      i.CPUCores,
		GPUModel:      "", // iOS 通常不提供 GPU 型号
		RAM:           i.RAM,
		Storage:       i.Storage,
		ScreenWidth:   i.ScreenWidth,
		ScreenHeight:  i.ScreenHeight,
		ScreenDensity: i.ScreenDensity,
		OSVersion:     i.OSVersion,
		AppVersion:    i.AppVersion,
		BuildID:       i.BuildID,
		Language:      i.Language,
		Timezone:      i.Timezone,
		AppPackage:    i.AppPackage,
		ScreenRatio:   screenRatio,
		HardwareHash:  hardwareHash,
		NetworkHash:   "",
	}
}

// -------------------- HarmonyOS Normalize --------------------
func (h *HarmonyOSFingerprint) Normalize() model.DeviceFingerprint {
	screenRatio := 0.0
	if h.ScreenHeight > 0 {
		screenRatio = float64(h.ScreenWidth) / float64(h.ScreenHeight)
	}
	hardwareHash := fmt.Sprintf("%s|%d|%s|%dx%d", h.CPUArch, h.CPUCores, h.DeviceModel, h.ScreenWidth, h.ScreenHeight)

	return model.DeviceFingerprint{
		Platform:      string(utils.Harmony),
		DeviceModel:   h.DeviceModel,
		DeviceBrand:   h.DeviceBrand,
		DeviceVendor:  h.DeviceVendor,
		CPUArch:       h.CPUArch,
		CPUCores:      h.CPUCores,
		GPUModel:      h.GPUModel,
		RAM:           h.RAM,
		Storage:       h.Storage,
		ScreenWidth:   h.ScreenWidth,
		ScreenHeight:  h.ScreenHeight,
		ScreenDensity: h.ScreenDensity,
		OSVersion:     h.OSVersion,
		AppVersion:    h.AppVersion,
		BuildID:       h.BuildID,
		Language:      h.Language,
		Timezone:      h.Timezone,
		AppPackage:    h.AppPackage,
		ScreenRatio:   screenRatio,
		HardwareHash:  hardwareHash,
		NetworkHash:   "",
	}
}

// -------------------- Web Normalize --------------------
func (w *WebFingerprint) Normalize() model.DeviceFingerprint {
	screenRatio := w.ScreenRatio
	if screenRatio == 0 && w.ScreenHeight > 0 {
		screenRatio = float64(w.ScreenWidth) / float64(w.ScreenHeight)
	}
	hardwareHash := fmt.Sprintf("%s|%d|%s|%dx%d", w.CPUArch, w.CPUCores, w.DeviceModel, w.ScreenWidth, w.ScreenHeight)

	return model.DeviceFingerprint{
		Platform:      string(utils.WEB),
		DeviceModel:   w.DeviceModel,
		DeviceBrand:   w.DeviceBrand,
		CPUArch:       w.CPUArch,
		CPUCores:      w.CPUCores,
		GPUModel:      w.GPUModel,
		RAM:           w.RAM,
		Storage:       0, // Web 无存储信息
		ScreenWidth:   w.ScreenWidth,
		ScreenHeight:  w.ScreenHeight,
		ScreenDensity: w.ScreenDensity,
		OSVersion:     w.OSVersion,
		AppVersion:    w.AppVersion,
		BuildID:       w.BuildID,
		Language:      w.Language,
		Timezone:      w.Timezone,
		AppPackage:    w.AppPackage,
		ScreenRatio:   screenRatio,
		HardwareHash:  hardwareHash,
		NetworkHash:   "",
	}
}

package model

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// DeviceFingerprint 设备指纹表（对应 ClickHouse 表：device_fingerprint）
type DeviceFingerprint struct {
	AppKey    string `json:"app_key" ch:"app_key"`
	DeviceKey string `json:"device_key" ch:"device_key"`

	// 4位短哈希，用于数据库索引和快速召回
	HardwareHash string `json:"hardware_hash" ch:"hardware_hash"` // 如 "7a3b"
	NetworkHash  string `json:"network_hash" ch:"network_hash"`   // 如 "c1d2"

	CreatedAt time.Time `json:"created_at" ch:"created_at"`

	// -------------------- 平台层 --------------------
	Platform string `json:"platform" ch:"platform"`

	// -------------------- 硬件层 --------------------
	DeviceModel   string `json:"device_model" ch:"device_model"`
	DeviceBrand   string `json:"device_brand" ch:"device_brand"`
	DeviceVendor  string `json:"device_vendor" ch:"device_vendor"`
	CPUArch       string `json:"cpu_arch" ch:"cpu_arch"`
	CPUCores      int32  `json:"cpu_cores" ch:"cpu_cores"`
	GPUModel      string `json:"gpu_model" ch:"gpu_model"`
	RAM           int32  `json:"ram" ch:"ram"`
	Storage       int32  `json:"storage" ch:"storage"`
	ScreenWidth   int32  `json:"screen_width" ch:"screen_width"`
	ScreenHeight  int32  `json:"screen_height" ch:"screen_height"`
	ScreenDensity string `json:"screen_density" ch:"screen_density"`

	// -------------------- 软件层 --------------------
	OSVersion  string `json:"os_version" ch:"os_version"`
	AppVersion string `json:"app_version" ch:"app_version"`
	BuildID    string `json:"build_id" ch:"build_id"`
	Language   string `json:"language" ch:"language"`
	Timezone   string `json:"timezone" ch:"timezone"`
	AppPackage string `json:"app_package" ch:"app_package"`

	// -------------------- 网络层 --------------------
	IP         string `json:"ip" ch:"ip"`
	UserAgent  string `json:"user_agent" ch:"user_agent"`
	Connection string `json:"connection" ch:"connection"`
	Carrier    string `json:"carrier" ch:"carrier"`
	MACAddress string `json:"mac_address" ch:"mac_address"`
	SSID       string `json:"ssid" ch:"ssid"`
	IPv6Prefix string `json:"ipv6_prefix" ch:"ipv6_prefix"`
	VPNEnabled uint8  `json:"vpn_enabled" ch:"vpn_enabled"`

	// -------------------- 环境层 --------------------
	InstallSource string `json:"install_source" ch:"install_source"`
	Referrer      string `json:"referrer" ch:"referrer"`
	UserAgentHash string `json:"user_agent_hash" ch:"user_agent_hash"`
	JavascriptEnv string `json:"js_env" ch:"js_env"`

	// -------------------- 衍生字段 --------------------
	ScreenRatio float64 `json:"screen_ratio" ch:"screen_ratio"`
}

// GenerateShortHash 生成指定 hex 字符长度的短哈希
// hexLength: 期望的输出字符串长度（如 4 → "a1b2"）
func GenerateShortHash(data []byte, hexLength int) string {
	if hexLength <= 0 {
		return ""
	}

	hash := sha256.Sum256(data)

	// hexLength 个字符 → 至少需要 (hexLength+1)/2 字节
	byteLength := (hexLength + 1) / 2
	if byteLength > 32 {
		byteLength = 32
	}

	truncated := hash[:byteLength]
	hexStr := hex.EncodeToString(truncated)

	// 截断到目标长度
	if len(hexStr) > hexLength {
		hexStr = hexStr[:hexLength]
	}

	return hexStr
}

// 生成硬件短哈希（4字符）
func (fp *DeviceFingerprint) ComputeHardwareHash() string {
	parts := []string{
		strings.ToLower(fp.DeviceModel),
		strings.ToLower(fp.DeviceBrand),
		fp.CPUArch,
		fp.DeviceVendor,
		fmt.Sprintf("%d", fp.CPUCores),
		fmt.Sprintf("%d", fp.RAM),
		fmt.Sprintf("%d", fp.Storage),
	}
	data := strings.Join(parts, "|")
	return GenerateShortHash([]byte(data), 2) // 2字节 → 4字符
}

// 生成网络短哈希（4字符）
func (fp *DeviceFingerprint) ComputeNetworkHash() string {
	parts := []string{
		fp.IP,
		fp.Carrier,
		fp.Connection,
		fp.MACAddress,
		fp.SSID,
		fp.IPv6Prefix,
	}
	data := strings.Join(parts, "|")
	return GenerateShortHash([]byte(data), 2)
}

func (fp *DeviceFingerprint) ComputeEnvHash() string {
	var parts []string

	switch strings.ToLower(fp.Platform) {
	case "web":
		parts = []string{
			fp.UserAgentHash,
			fp.JavascriptEnv,
			fp.Referrer,
			fp.Language,
			fp.Timezone,
		}
	default: // iOS / Android / Harmony
		parts = []string{
			fp.UserAgentHash,
			fp.InstallSource,
			fp.Referrer,
			fp.Language,
			fp.Timezone,
			fp.AppVersion,
		}
	}

	// 过滤空值
	var filtered []string
	for _, p := range parts {
		if p != "" {
			filtered = append(filtered, p)
		}
	}

	if len(filtered) == 0 {
		return "0000"
	}

	data := strings.Join(filtered, "|")
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:2])
}

// 生成完整 device_key
func (fp *DeviceFingerprint) ComputeDeviceKey() string {
	fp.HardwareHash = fp.ComputeHardwareHash()
	fp.NetworkHash = fp.ComputeNetworkHash()
	envHash := fp.ComputeEnvHash() // 你可以类似实现环境层哈希
	return fp.HardwareHash + "_" + fp.NetworkHash + "_" + envHash
}

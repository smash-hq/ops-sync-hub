package utils

import (
	"crypto/md5"
	"encoding/hex"
	"net"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/ipipdotnet/ipdb-go"
	"go.uber.org/zap"
)

// GeoInfo 存储解析结果
type GeoInfo struct {
	Country string
	Region  string
	City    string
}

// ParseIPGeo 解析 IP 对应国家和省份
func ParseIPGeo(ipStr, ipdbPath string) (*GeoInfo, error) {
	db, err := ipdb.NewCity(ipdbPath)
	if err != nil {
		Logger.Error("Error opening IP database", zap.Error(err))
		return nil, err
	}

	// 查询一个典型的中国电信 IP
	info, err := db.FindInfo(ipStr, "CN")
	if err != nil {
		panic(err)
	}
	if info.RegionName == "局域网" || info.CountryName == "局域网" {
		info.RegionName = "四川"
		info.CountryName = "中国"
		info.CityName = "成都"
	}
	return &GeoInfo{
		Country: info.CountryName,
		Region:  info.RegionName,
		City:    info.CityName,
	}, nil
}

// ComputeIPv6Prefix 返回 IPv6 /64 前缀
func ComputeIPv6Prefix(ipStr string) string {
	ip := net.ParseIP(ipStr)
	if ip == nil || ip.To4() != nil {
		return "" // 非 IPv6 或解析失败
	}
	ip16 := ip.To16()
	if ip16 == nil {
		return ""
	}
	return strings.Join([]string{
		hex.EncodeToString(ip16[0:2]),
		hex.EncodeToString(ip16[2:4]),
		hex.EncodeToString(ip16[4:6]),
		hex.EncodeToString(ip16[6:8]),
	}, ":") + "::/64"
}

// computeIPSegment IPv4取C段，IPv6取/64前缀
func ComputeIPSegment(ipStr string) string {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return ""
	}
	if ip4 := ip.To4(); ip4 != nil {
		// IPv4 C段
		return strings.Join([]string{string(ip4[0]), string(ip4[1]), string(ip4[2])}, ".")
	} else {
		// IPv6 /64 前缀
		return ComputeIPv6Prefix(ipStr)
	}
}

// hashUserAgent 生成 UA 的 MD5
func HashUserAgent(ua string) string {
	h := md5.Sum([]byte(ua))
	return hex.EncodeToString(h[:])
}

// getConnectionType 可以通过请求头或其他逻辑判断
func GetConnectionType(c *gin.Context) string {
	conn := c.GetHeader("Connection-Type") // 自定义请求头，如果 SDK 可上报
	if conn != "" {
		return conn
	}
	return "unknown"
}

// getCarrierFromIP 通过 IP 或第三方库获取运营商
func GetCarrierFromIP(ip string) string {
	// 这里可以集成 IP2Location / GeoIP 等库
	return ""
}

// isVPN 可以通过 IP 库判断
func IsVPN(ip string) bool {
	// 示例：简单判断是否在已知VPN IP段
	return false
}

// isProxy 判断请求是否通过代理
func IsProxy(c *gin.Context) bool {
	xForwarded := c.GetHeader("X-Forwarded-For")
	return xForwarded != ""
}

package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"ops-sync-hub/internal/dto"
	"ops-sync-hub/internal/repository/ch"
	"ops-sync-hub/internal/repository/model"
	"ops-sync-hub/internal/service"
	"ops-sync-hub/internal/utils"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type ApiGroup struct {
	CallbackApi
}

var ApiGroups = new(ApiGroup)

type CallbackApi struct{}

// Callback 处理上报
func (call *CallbackApi) Callback(c *gin.Context) {
	// 服务端补充网络信息
	info := FillNetworkInfo(c)
	// 解析 JSON
	var data dto.Data
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusOK, dto.Response{
			Code: dto.CodeJsonErr,
			Msg:  dto.CodeMsgMap[dto.CodeJsonErr],
		})
		utils.Logger.Error("Failed to parse JSON data", zap.Error(err))
		debugLogToDb(data, info.IP, "ERROR", "Failed to parse JSON data")
		return
	}

	utils.Logger.Info("Parsed callback data", zap.Any("parsed_data", data))

	if data.Device == "" {
		c.JSON(http.StatusOK, dto.Response{
			Code: dto.CodeMissingDevice,
			Msg:  dto.CodeMsgMap[dto.CodeMissingDevice],
		})
		utils.Logger.Error(dto.CodeMsgMap[dto.CodeMissingDevice])
		debugLogToDb(data, info.IP, "ERROR", dto.CodeMsgMap[dto.CodeMissingDevice])
		return
	}
	if data.AppKey == "" {
		c.JSON(http.StatusOK, dto.Response{
			Code: dto.CodeMissingAppKey,
			Msg:  dto.CodeMsgMap[dto.CodeMissingAppKey],
		})
		utils.Logger.Error(dto.CodeMsgMap[dto.CodeMissingAppKey])
		debugLogToDb(data, info.IP, "ERROR", dto.CodeMsgMap[dto.CodeMissingAppKey])
		return
	}
	if data.SdkSource == "" {
		c.JSON(http.StatusOK, dto.Response{
			Code: dto.CodeMissingSDK,
			Msg:  dto.CodeMsgMap[dto.CodeMissingSDK],
		})
		utils.Logger.Error(dto.CodeMsgMap[dto.CodeMissingSDK])
		debugLogToDb(data, info.IP, "ERROR", dto.CodeMsgMap[dto.CodeMissingSDK])
		return
	}
	if !utils.IsTimestampValid(data.Timestamp) {
		c.JSON(http.StatusOK, dto.Response{
			Code: dto.CodeTimestampInvalid,
			Msg:  dto.MsgTimestampInvalid,
		})
		utils.Logger.Error(dto.MsgTimestampInvalid)
		debugLogToDb(data, info.IP, "ERROR", dto.MsgTimestampInvalid)
		return
	}
	// 填充时间戳
	if data.Timestamp == "" {
		data.Timestamp = fmt.Sprintf("%d", time.Now().Unix())
	}
	userAgent := c.GetHeader("User-Agent")
	hikeSource := utils.ParseUAPlatform(userAgent)
	data.LaunchSource = hikeSource

	data.Network = &info

	// 提交任务
	if ok := service.Task.SubmitTask(data); !ok {
		c.JSON(http.StatusTooManyRequests, dto.Response{
			Code: dto.CodeRateLimitExceeded,
			Msg:  dto.CodeMsgMap[dto.CodeRateLimitExceeded],
		})
		utils.Logger.Error(dto.CodeMsgMap[dto.CodeRateLimitExceeded])
		debugLogToDb(data, info.IP, "ERROR", dto.CodeMsgMap[dto.CodeRateLimitExceeded])
		return
	}

	c.JSON(http.StatusOK, dto.Response{
		Code: dto.CodeSuccess,
		Msg:  dto.CodeMsgMap[dto.CodeSuccess],
		Data: nil,
	})
	utils.Logger.Info("Success to callback", zap.Any("callback_data", data))
	debugLogToDb(data, info.IP, "INFO", "Success to callback")
}

func (call *CallbackApi) Attribution(c *gin.Context) {
	info := FillNetworkInfo(c)
	// 解析 JSON
	var data dto.Data
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusOK, dto.Response{
			Code: dto.CodeJsonErr,
			Msg:  dto.MsgJsonErr,
		})
		utils.Logger.Error("Failed to parse JSON data", zap.Error(err))
		debugLogToDb(data, info.IP, "ERROR", "Failed to parse JSON data")
		return
	}
	utils.Logger.Info("Parsed attribution data", zap.Any("parsed_data", data))

	if data.Device == "" {
		c.JSON(http.StatusOK, dto.Response{
			Code: dto.CodeMissingDevice,
			Msg:  dto.CodeMsgMap[dto.CodeMissingDevice],
		})
		utils.Logger.Error("Failed to attribution", zap.Any(strconv.Itoa(dto.CodeMissingDevice), dto.CodeMsgMap[dto.CodeMissingDevice]))
		debugLogToDb(data, info.IP, "ERROR", dto.CodeMsgMap[dto.CodeMissingDevice])
		return
	}
	if data.AppKey == "" {
		c.JSON(http.StatusOK, dto.Response{
			Code: dto.CodeMissingAppKey,
			Msg:  dto.CodeMsgMap[dto.CodeMissingAppKey],
		})
		utils.Logger.Error("Failed to attribution", zap.Any(strconv.Itoa(dto.CodeMissingAppKey), dto.CodeMsgMap[dto.CodeMissingAppKey]))
		debugLogToDb(data, info.IP, "ERROR", dto.CodeMsgMap[dto.CodeMissingAppKey])
		return
	}
	timestamp := data.Timestamp
	// 校验时间戳是否与当前时间差超过五分钟，如果超过则返回报错
	if !utils.IsTimestampValid(timestamp) {
		c.JSON(http.StatusOK, dto.Response{
			Code: dto.CodeTimestampInvalid,
			Msg:  dto.MsgTimestampInvalid,
		})
		utils.Logger.Error("Failed to attribution", zap.Any(strconv.Itoa(dto.CodeTimestampInvalid), dto.MsgTimestampInvalid))
		debugLogToDb(data, info.IP, "ERROR", dto.MsgTimestampInvalid)
		return
	}

	data.Network = &info
	attribution, err := service.Attribution(data)
	if err != nil {
		c.JSON(http.StatusOK, dto.Response{
			Code: dto.MsgCodeMap[err.Error()],
			Msg:  err.Error(),
		})
		utils.Logger.Error("Failed to attribution", zap.Any(strconv.Itoa(dto.MsgCodeMap[err.Error()]), err.Error()))
		debugLogToDb(data, info.IP, "ERROR", err.Error())
		return
	}
	c.JSON(http.StatusOK, dto.Response{
		Code: dto.CodeSuccess,
		Msg:  dto.MsgSuccess,
		Data: &attribution,
	})
	utils.Logger.Info("Success to attribution", zap.Any("attribution", attribution))
	debugLogToDb(data, info.IP, "INFO", "Success to attribution")
}

func debugLogToDb(data dto.Data, ip, level, msg string) {
	body, err := json.Marshal(data)
	if err != nil {
		utils.Logger.Error("Failed to marshal data", zap.Error(err))
	}
	records := []model.DebugRecord{{
		AppKey:    data.AppKey,
		DeviceKey: data.Device,
		Platform:  data.SdkSource,
		Level:     level,
		IP:        ip,
		Body:      string(body),
		Message:   msg,
	}}
	err = ch.DebugLogDao.Insert(records)
	if err != nil {
		utils.Logger.Error("Failed to insert debug log", zap.Error(err))
	}
}

// FillNetworkInfo 从 gin.Context 提取网络信息并返回
func FillNetworkInfo(c *gin.Context) dto.NetworkInfo {
	ip := c.ClientIP()              // 公网 IP
	ua := c.GetHeader("User-Agent") // User-Agent
	ipv6Prefix := utils.ComputeIPv6Prefix(ip)
	ipSegment := utils.ComputeIPSegment(ip)
	uaHash := utils.HashUserAgent(ua)
	connection := utils.GetConnectionType(c)
	carrier := utils.GetCarrierFromIP(ip)
	vpnEnabled := utils.IsVPN(ip)
	proxy := utils.IsProxy(c)

	return dto.NetworkInfo{
		IP:            ip,
		IPv6Prefix:    ipv6Prefix,
		IPSegment:     ipSegment,
		UserAgent:     ua,
		UserAgentHash: uaHash,
		Connection:    connection,
		Carrier:       carrier,
		VPNEnabled:    vpnEnabled,
		Proxy:         proxy,
	}
}

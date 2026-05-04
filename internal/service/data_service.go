package service

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"ops-sync-hub/config"
	"ops-sync-hub/internal/dto"
	"ops-sync-hub/internal/repository/ch"
	"ops-sync-hub/internal/repository/model"
	"ops-sync-hub/internal/utils"
	"time"

	"go.uber.org/zap"
)

func DoWork(data dto.Data) {
	var sceneData = data.SceneData
	device, err := insertFingerprint(data)
	if err != nil {
		utils.Logger.Warn("error inserting device fingerprint", zap.Error(err))
	}
	ipGeo, err := utils.ParseIPGeo(data.Network.IP, config.DC.IpDBPath)
	if err != nil {
		utils.Logger.Error("error parsing IP geo", zap.Error(err))
		ipGeo = &utils.GeoInfo{Country: "中国", Region: "四川"}
	}
	eventData := sceneData.Data
	eventDataStr, err := json.Marshal(eventData)
	onlineDuration := getOnlineDuration(*sceneData, eventData)
	effectPoint := getEffectPoint(eventData)

	insertAttribution(device.DeviceKey, data)

	if err != nil {
		utils.Logger.Error("error marshalling event data", zap.Error(err))
	}
	timestamp := utils.ParseUnixTimestamp(data.Timestamp)
	var record = model.UniversalRecord{
		AppKey:         data.AppKey,
		DeviceKey:      device.DeviceKey,
		Device:         data.Device,
		DeviceBrand:    device.DeviceBrand,
		OsVersion:      device.OSVersion,
		EventDateTime:  timestamp,
		EventDate:      timestamp.Truncate(24 * time.Hour),
		EventType:      sceneData.EventType,
		EventData:      string(eventDataStr),
		SdkSource:      data.SdkSource,
		SdkVersion:     data.SdkVersion,
		LaunchSource:   data.LaunchSource,
		ChannelCode:    sceneData.ChannelCode,
		Referrer:       string(eventDataStr),
		OnlineDuration: onlineDuration,
		EffectPoint:    effectPoint,
		IP:             data.Network.IP,
		Country:        ipGeo.Country,
		Province:       ipGeo.Region,
	}
	if data.AppInfo != nil {
		record.InstallSource = data.AppInfo.InstallSource
		record.PackageID = data.AppInfo.PackageID
		record.BuildNumber = data.AppInfo.BuildNumber
		record.VersionName = data.AppInfo.VersionName
		record.VersionCode = data.AppInfo.VersionCode
		record.IsFirstLaunch = data.AppInfo.IsFirstLaunch
		record.FirstInstallTime = data.AppInfo.FirstInstallTime
	}
	err = ch.AsyncRecordWriter.Write(record)
	if err != nil {
		utils.Logger.Error("Error writing record to ClickHouse", zap.Error(err))
	}
}

func insertFingerprint(data dto.Data) (model.DeviceFingerprint, error) {
	device, err := normalizeDevice(data)
	if err != nil {
		return model.DeviceFingerprint{}, err
	}
	// 判断设备是否有相似的设备，如果有则跳过
	devices, err := FindSimilarDevices(&device)
	if devices != nil && len(devices) > 0 {
		return devices[0], nil
	}
	err = ch.AsyncDeviceWriter.Write(device)
	if err != nil {
		utils.Logger.Error("Error writing device to ClickHouse", zap.Error(err))
	}
	return device, err
}

func insertAttribution(deviceKey string, data dto.Data) {
	if data.SdkSource != string(utils.WEB) {
		utils.Logger.Info("skipping attribution for non-web SDK source")
		return
	}
	sceneData := data.SceneData
	d := sceneData.Data
	var campaignID, campaignName, customParams *string
	if d != nil {
		if id, ok := d["campaign_id"].(string); ok {
			campaignID = &id
		}
		if name, ok := d["campaign_name"].(string); ok {
			campaignName = &name
		}
		marshal, err := json.Marshal(d)
		if err != nil {
			utils.Logger.Error("Error marshalling event data", zap.Error(err))
		} else {
			// 创建一个变量来存储字符串值，然后获取其地址
			customParamsStr := string(marshal)
			customParams = &customParamsStr
		}
	}
	// 将字符串时间戳转换为 time.Time 类型
	clickTime, err := time.Parse("2006-01-02 15:04:05", data.Timestamp)
	if err != nil {
		// 如果解析失败，使用当前时间
		clickTime = time.Now()
	}
	timeout := config.DC.H5WindowTime
	var record []model.AttributionRecord
	info := data.AppInfo
	attributionRecord := model.AttributionRecord{
		AppKey:       data.AppKey,
		DeviceKey:    &deviceKey,
		EventType:    sceneData.EventType,
		ChannelCode:  sceneData.ChannelCode,
		HikeSource:   data.LaunchSource,
		ClickTime:    clickTime,
		CampaignID:   campaignID,
		CampaignName: campaignName,
		Timeout:      &timeout, // 采用配置文件

		CustomParams: customParams,
	}
	if info != nil {
		attributionRecord.VersionCode = info.VersionCode
		attributionRecord.VersionName = info.VersionName
		attributionRecord.PackageID = info.PackageID
		attributionRecord.BuildNumber = info.BuildNumber
	}
	record = append(record, attributionRecord)
	err = ch.AttributionDao.Insert(record)
	if err != nil {
		utils.Logger.Error("Error writing attribution record to ClickHouse", zap.Error(err))
	}
}

func Attribution(data dto.Data) (dto.AttributionData, error) {
	device, err := normalizeDevice(data)
	if err != nil {
		utils.Logger.Error("Error normalizing device", zap.Error(err))
		return dto.AttributionData{}, fmt.Errorf(dto.MsgParamsErr)
	}
	// 召回设备指纹信息
	devices, err := FindSimilarDevices(&device)
	if err != nil {
		utils.Logger.Error("Error querying device record from ClickHouse", zap.Error(err))
	}
	if len(devices) == 0 {
		return dto.AttributionData{}, fmt.Errorf(dto.MsgNoAttributionFound)
	}
	// 找到设备池，进行权重匹配
	deviceKey := FindBestMatch(device, devices, *config.DC)
	if deviceKey == nil {
		return dto.AttributionData{}, fmt.Errorf(dto.MsgNoAttributionFound)
	}
	// 批量查询归因库，且只查询最近的归因事件
	dao := ch.AttributionDao
	query, err := dao.Query("device_key = ?", "click_time DESC", *deviceKey)
	// 默认查询最新一条
	if err != nil {
		utils.Logger.Error("Error querying attribution record from ClickHouse", zap.Error(err))
		return dto.AttributionData{}, fmt.Errorf(dto.MsgNoAttributionFound)
	}
	if query == nil || len(query) == 0 {
		return dto.AttributionData{}, fmt.Errorf(dto.MsgNoAttributionFound)
	}
	// 取第一条
	record := query[0]
	params := record.CustomParams
	var customParams map[string]interface{}
	err = json.Unmarshal([]byte(*record.CustomParams), &params)
	// 根据当前事件判断是否过期
	var expired = true
	timeout := record.Timeout
	if timeout != nil {
		expired = time.Now().Unix()-record.ClickTime.Unix() > int64(*timeout)
	}
	if expired {
		return dto.AttributionData{}, fmt.Errorf(dto.MsgAttributionExpired)
	}
	return dto.AttributionData{
		CampaignID:   record.CampaignID,
		CampaignName: record.CampaignName,
		ChannelCode:  record.ChannelCode,
		ClickTime:    record.ClickTime.Format("2006-01-02 15:04:05"),
		CustomParams: &customParams,
		Expired:      expired,
		HikeSource:   record.HikeSource,
		Timeout:      timeout,
	}, nil
}

func FindBestMatch(device model.DeviceFingerprint, devices []model.DeviceFingerprint, c config.Config) *string {
	for _, v := range devices {
		similarity := compiler.ComputeSimilarity(&device, &device)
		if similarity >= c.Threshold {
			return &v.DeviceKey
		}
	}
	return nil
}

func getOnlineDuration(sceneData dto.SceneData, eventData map[string]interface{}) int {
	var onlineDuration int
	if sceneData.EventType == "close" {
		if val, ok := eventData["online_duration"]; ok {
			if duration, ok := val.(int); ok {
				onlineDuration = duration
			} else if duration, ok := val.(float64); ok {
				onlineDuration = int(duration)
			}
		}
	}
	return onlineDuration
}

// 不同设备进行归一化
func normalizeDevice(data dto.Data) (model.DeviceFingerprint, error) {
	var feature model.DeviceFingerprint
	var err error
	switch data.Device {
	case "android":
		var fp dto.AndroidFingerprint
		if err = json.Unmarshal([]byte(data.Fingerprint), &fp); err == nil {
			feature = fp.Normalize()
		}
	case "ios":
		var fp dto.IOSFingerprint
		if err = json.Unmarshal([]byte(data.Fingerprint), &fp); err == nil {
			feature = fp.Normalize()
		}
	case "harmony":
		var fp dto.HarmonyOSFingerprint
		if err = json.Unmarshal([]byte(data.Fingerprint), &fp); err == nil {
			feature = fp.Normalize()
		}
	case "web":
		var fp dto.WebFingerprint
		if err = json.Unmarshal([]byte(data.Fingerprint), &fp); err == nil {
			feature = fp.Normalize()
		}
	}
	if err != nil {
		utils.Logger.Error("Error unmarshalling fingerprint", zap.Error(err))
		return feature, fmt.Errorf(dto.MsgFingerprintFormatErr)
	}
	// 衍生字段计算（通用）
	if feature.ScreenHeight > 0 {
		feature.ScreenRatio = float64(feature.ScreenWidth) / float64(feature.ScreenHeight)
	}
	network := data.Network
	if feature.NetworkHash == "" {
		feature.NetworkHash = generateNetworkHash(network)
	}
	feature.AppKey = data.AppKey
	feature.DeviceKey = feature.ComputeDeviceKey()
	feature.IP = network.IP
	feature.UserAgent = network.UserAgentHash
	feature.IPv6Prefix = network.IPv6Prefix
	feature.UserAgentHash = network.UserAgentHash
	feature.Connection = network.Connection
	feature.Carrier = network.Carrier
	if network.VPNEnabled {
		feature.VPNEnabled = 1
	} else {
		feature.VPNEnabled = 0
	}
	return feature, nil
}

// generateNetworkHash 根据 DeviceFeature 的网络信息生成网络哈希
func generateNetworkHash(nwf *dto.NetworkInfo) string {
	if nwf.IPSegment == "" && nwf.UserAgentHash == "" {
		return ""
	}

	// 网络信息组合
	networkStr := fmt.Sprintf(
		"%s|%s|%s|%s|%t|%t",
		nwf.IPSegment,
		nwf.UserAgentHash,
		nwf.Connection,
		nwf.Carrier,
		nwf.VPNEnabled,
		nwf.Proxy,
	)

	// MD5 哈希
	hash := md5.Sum([]byte(networkStr))
	return hex.EncodeToString(hash[:])
}

func FindSimilarDevices(fp *model.DeviceFingerprint) ([]model.DeviceFingerprint, error) {
	rows, err := ch.FingerprintDao.Query("hardware_hash = ? AND created_at >= now() - INTERVAL 7 DAY AND app_key = ? AND platform = ?",
		"created_at DESC",
		fp.HardwareHash, fp.AppKey, fp.Platform)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func getEffectPoint(data map[string]interface{}) string {
	var effectPoint string
	if data != nil {
		if val, ok := data["online_duration"]; ok {
			if point, ok := val.(string); ok {
				effectPoint = point
			}
		}
	}
	return effectPoint
}

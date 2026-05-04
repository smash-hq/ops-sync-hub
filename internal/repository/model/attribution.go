package model

import (
	"time"
)

// AttributionRecord 归因点击事件记录
type AttributionRecord struct {
	AppKey       string    `json:"app_key" ch:"app_key"`
	DeviceKey    *string   `json:"device_key" ch:"device_key"`
	ChannelCode  string    `json:"channel_code" ch:"channel_code"`
	HikeSource   string    `json:"hike_source" ch:"hike_source"`
	EventType    string    `json:"event_type" ch:"event_type"`
	ClickTime    time.Time `json:"click_time" ch:"click_time"`
	CampaignID   *string   `json:"campaign_id" ch:"campaign_id"`
	CampaignName *string   `json:"campaign_name" ch:"campaign_name"`
	Timeout      *int32    `json:"timeout" ch:"timeout"`
	CustomParams *string   `json:"custom_params" ch:"custom_params"` // 存储为 JSON 字符串
	// -------------------- App 信息 --------------------
	VersionCode string `json:"version_code,omitempty"  ch:"version_code"`
	VersionName string `json:"version_name,omitempty"  ch:"version_name"`
	PackageID   string `json:"package_id,omitempty"  ch:"package_id"`
	BuildNumber string `json:"build_number,omitempty" ch:"build_number"`

	CreatedAt time.Time `json:"created_at" ch:"created_at"`
}

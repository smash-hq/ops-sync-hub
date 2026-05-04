package model

import "time"

type DebugRecord struct {
	AppKey    string    `json:"app_key" ch:"app_key"`
	IP        string    `json:"ip" ch:"ip"`
	DeviceKey string    `json:"device_key" ch:"device_key"`
	Platform  string    `json:"platform" ch:"platform"`
	Level     string    `json:"level" ch:"level"`
	Message   string    `json:"message" ch:"message"`
	Body      string    `json:"body" ch:"body"`
	CreatedAt time.Time `json:"created_at" ch:"created_at"`
}

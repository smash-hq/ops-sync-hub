package utils

type Device string

const (
	Android Device = "android"
	IOS     Device = "ios"
	WEB     Device = "web"
	Harmony Device = "harmony"
)

// EventType 定义了所有通用事件类型
type EventType string

const (
	// -------------------- 页面/访问相关 --------------------
	EventVisit EventType = "visit" // 页面访问（PV）
	EventClick EventType = "click" // 点击事件

	// -------------------- 安装/注册相关 --------------------
	EventInstall  EventType = "install"  // 安装事件
	EventRegister EventType = "register" // 用户注册

	// -------------------- 应用打开/活跃 --------------------
	EventAppOpen      EventType = "open"           // 打开应用
	EventDailyActive  EventType = "daily_active"   // 日活（DAU，可由 open 聚合）
	EventAvgOpenTimes EventType = "avg_open_times" // 平均打开次数（统计）

	// -------------------- 在线时长 --------------------
	EventOnline EventType = "online" // 在线时长事件（可附加 duration 字段）
)

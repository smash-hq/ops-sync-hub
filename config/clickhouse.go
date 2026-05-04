package config

// ClickHouse 配置信息
type ClickHouse struct {
	Addr     string   `mapstructure:"addr" json:"addr" yaml:"addr"`             // 服务器地址:端口
	Database string   `mapstructure:"database" json:"database" yaml:"database"` // 数据库名
	Username string   `mapstructure:"username" json:"username" yaml:"username"` // 用户名
	Password string   `mapstructure:"password" json:"password" yaml:"password"` // 密码
	UseTLS   bool     `mapstructure:"useTLS" json:"useTLS" yaml:"useTLS"`       // 是否使用 TLS 连接
	Options  []string `mapstructure:"options" json:"options" yaml:"options"`    // 额外参数，例如 "max_execution_time=60"

	TableUniversalRecord   string `mapstructure:"table-universal-record" json:"tableUniversalRecord" yaml:"table-universal-record"`
	TableDeviceFingerprint string `mapstructure:"table-device-fingerprint" json:"tableDeviceFingerprint" yaml:"table-device-fingerprint"`
	TableAttributionRecord string `mapstructure:"table-attribution-record" json:"tableAttributionRecord" yaml:"table-attribution-record"`
	TableDebugRecord       string `mapstructure:"Table-debug-record" json:"TableDebugRecord" yaml:"table-debug-record"`

	BatchSize     int `mapstructure:"batch-size" json:"batchSize" yaml:"batch-size"`
	FlushInterval int `mapstructure:"flush-interval" json:"flushInterval" yaml:"flush-interval"`
}

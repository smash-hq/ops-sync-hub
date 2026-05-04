package config

type Config struct {
	Redis        Redis             `mapstructure:"redis" json:"redis" yaml:"redis"`
	System       System            `mapstructure:"system" json:"system" yaml:"system"`
	CH           ClickHouse        `mapstructure:"clickhouse" json:"clickhouse" yaml:"clickhouse"`
	Rules        []MatchRuleConfig `mapstructure:"rules" json:"rules" yaml:"rules"`
	Threshold    float64           `mapstructure:"threshold" json:"threshold" yaml:"threshold"`
	IpDBPath     string            `mapstructure:"ip-db-path" json:"ip-db-path" yaml:"ip-db-path"`
	H5WindowTime int32             `mapstructure:"h5-window-time" json:"h5-window-time" yaml:"h5-window-time"`
}

var DC *Config

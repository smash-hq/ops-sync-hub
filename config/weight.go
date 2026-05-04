package config

type MatchRuleConfig struct {
	Field     string  `mapstructure:"field" yaml:"field"`
	Weight    float64 `mapstructure:"weight" yaml:"weight"`
	MatchType string  `mapstructure:"matchType" yaml:"match_type"`
	Tolerance int32   `mapstructure:"tolerance" yaml:"tolerance,omitempty"` // 用于 numeric_tolerance
}

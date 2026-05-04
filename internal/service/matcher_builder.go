package service

import (
	"fmt"
	"ops-sync-hub/config"
)

type CompiledMatcher struct {
	Getters  []FieldGetter
	Matchers []FieldMatcher
	Weights  []float64
}

var compiler *CompiledMatcher

func BuildMatcherFromConfig(config *config.Config) error {
	var getters []FieldGetter
	var matchers []FieldMatcher
	var weights []float64

	for _, rule := range config.Rules {
		getter, exists := fieldGetters[rule.Field]
		if !exists {
			return fmt.Errorf("unknown field: %s", rule.Field)
		}

		var matcher FieldMatcher
		switch rule.MatchType {
		case "exact":
			matcher = matchFunctions["exact"]
		case "exact_case_insensitive":
			matcher = matchFunctions["exact_case_insensitive"]
		case "numeric_tolerance":
			tolerance := rule.Tolerance
			matcher = func(tol int32) FieldMatcher {
				return func(a, b interface{}) bool {
					diff := a.(int32) - b.(int32)
					return diff >= -tol && diff <= tol
				}
			}(tolerance)
		case "subnet_24":
			matcher = matchFunctions["subnet_24"]
		case "os_version_major":
			matcher = matchFunctions["os_version_major"]
		case "app_version_prefix":
			matcher = matchFunctions["app_version_prefix"]
		default:
			return fmt.Errorf("unsupported match_type: %s", rule.MatchType)
		}

		getters = append(getters, getter)
		matchers = append(matchers, matcher)
		weights = append(weights, rule.Weight)
	}
	compiler = &CompiledMatcher{
		Getters:  getters,
		Matchers: matchers,
		Weights:  weights,
	}
	return nil
}

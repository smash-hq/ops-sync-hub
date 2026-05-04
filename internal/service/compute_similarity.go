package service

import "ops-sync-hub/internal/repository/model"

func (m *CompiledMatcher) ComputeSimilarity(target, candidate *model.DeviceFingerprint) float64 {
	var score, totalWeight float64

	for i := 0; i < len(m.Getters); i++ {
		getter := m.Getters[i]
		matcher := m.Matchers[i]
		weight := m.Weights[i]

		totalWeight += weight

		valA := getter(target)
		valB := getter(candidate)

		if matcher(valA, valB) {
			score += weight
		}
	}

	if totalWeight == 0 {
		return 0
	}
	return score / totalWeight
}

// reputation/reputation.go
package reputation

import (
	"sync"
	"time"
)

type Score struct {
	Success int
	Failure int
	LastSeen time.Time
}

type ReputationSystem struct {
	Scores map[string]*Score
	mu     sync.RWMutex
}

func (rs *ReputationSystem) Update(nodeID string, success bool) {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if _, ok := rs.Scores[nodeID]; !ok {
		rs.Scores[nodeID] = &Score{}
	}
	if success {
		rs.Scores[nodeID].Success++
	} else {
		rs.Scores[nodeID].Failure++
	}
	rs.Scores[nodeID].LastSeen = time.Now()
}

func (rs *ReputationSystem) GetScore(nodeID string) float64 {
	rs.mu.RLock()
	defer rs.mu.RUnlock()
	score, ok := rs.Scores[nodeID]
	if !ok {
		return 0.5 // нейтрально
	}
	total := score.Success + score.Failure
	if total == 0 {
		return 0.5
	}
	return float64(score.Success) / float64(total)
}
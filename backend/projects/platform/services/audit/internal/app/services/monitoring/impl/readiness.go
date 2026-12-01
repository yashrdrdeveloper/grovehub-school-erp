package impl

import (
	"time"

	"grovehub/libs/core/utils"
	"grovehub/services/audit/internal/app/services/monitoring/constants"
)

func (monitor *monitor) Probe(at time.Time, ready bool) {
	monitor.mu.Lock()
	defer monitor.mu.Unlock()
	monitor.probedAt = at
	monitor.dependenciesReady = ready
}

func (monitor *monitor) Ready() bool {
	monitor.mu.RLock()
	defer monitor.mu.RUnlock()
	return monitor.readyLocked(time.Now())
}

func (monitor *monitor) readyLocked(now time.Time) bool {
	if monitor.closed || !monitor.dependenciesReady || monitor.probedAt.IsZero() || now.Sub(monitor.probedAt) > constants.ProbeMaxAge || utils.IsEmpty(monitor.topics) {
		return false
	}
	for _, state := range monitor.topics {
		if !state.subscribed || state.failed {
			return false
		}
	}
	return true
}

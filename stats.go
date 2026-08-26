package workflow

// StatsSnapshot returns a copy of engine counters.
func (e *Engine) StatsSnapshot() Stats {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.stats
}

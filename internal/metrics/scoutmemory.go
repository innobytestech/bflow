package metrics

import "innobytes.tech/bflow/internal/store"

// ScoutBucket resume los tokens del scout de un grupo de tareas.
type ScoutBucket struct {
	Tasks     int   `json:"tasks"`
	AvgTokens int64 `json:"avg_tokens"`
}

// ScoutCompare separa las tareas cuyo scout vio memoria de las que no.
type ScoutCompare struct {
	WithoutMemory ScoutBucket `json:"without_memory"`
	WithMemory    ScoutBucket `json:"with_memory"`
}

// ScoutMemory compara los tokens del scout con y sin memoria del repo.
func ScoutMemory(entries []store.Entry, tasks []TaskStats) ScoutCompare { return ScoutCompare{} }

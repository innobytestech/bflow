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

// ScoutMemory compara los tokens del scout con y sin memoria del repo. Una
// tarea cuenta como "con memoria" si su último scout_memory trae líneas.
func ScoutMemory(entries []store.Entry, tasks []TaskStats) ScoutCompare {
	last := map[string]float64{}
	for _, en := range entries {
		if en.Event != "scout_memory" {
			continue
		}
		switch n := en.Data["lines"].(type) {
		case float64:
			last[en.ID] = n
		case int:
			last[en.ID] = float64(n)
		case int64:
			last[en.ID] = float64(n)
		}
	}
	var sum [2]int64
	var cnt [2]int
	for _, t := range tasks {
		tok := t.Agents["scout"].Total() + t.Agents["bflow-scout"].Total()
		if tok == 0 {
			continue
		}
		i := 0
		if last[t.ID] > 0 {
			i = 1
		}
		sum[i] += tok
		cnt[i]++
	}
	bucket := func(i int) ScoutBucket {
		if cnt[i] == 0 {
			return ScoutBucket{}
		}
		return ScoutBucket{Tasks: cnt[i], AvgTokens: sum[i] / int64(cnt[i])}
	}
	return ScoutCompare{WithoutMemory: bucket(0), WithMemory: bucket(1)}
}

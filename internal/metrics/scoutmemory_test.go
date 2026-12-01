package metrics

import (
	"testing"

	"innobytes.tech/bflow/internal/store"
)

func scoutTokens(n int64) map[string]Usage { return map[string]Usage{"scout": {Input: n}} }

func memEvent(id string, lines any) store.Entry {
	return store.Entry{ID: id, Event: "scout_memory", Agent: "scout", Data: map[string]any{"lines": lines}}
}

func TestScoutMemory_SplitsByLines(t *testing.T) {
	entries := []store.Entry{
		memEvent("A-1", 10),
		memEvent("A-2", float64(0)),
		memEvent("A-4", float64(0)),
		memEvent("A-4", float64(20)), // cuenta el último evento
		memEvent("A-5", 15),
		memEvent("A-6", 15),
	}
	tasks := []TaskStats{
		{ID: "A-1", Agents: scoutTokens(100)},
		{ID: "A-2", Agents: scoutTokens(300)},
		{ID: "A-3", Agents: scoutTokens(500)}, // sin evento: sin memoria
		{ID: "A-4", Agents: map[string]Usage{"scout": {Input: 200}, "bflow-scout": {Output: 100}}},
		{ID: "A-5"}, // sin tokens del scout: no cuenta
		{ID: "A-6", Agents: map[string]Usage{"implementer": {Input: 900}}},
	}
	got := ScoutMemory(entries, tasks)
	if got.WithMemory.Tasks != 2 || got.WithMemory.AvgTokens != 200 {
		t.Errorf("con memoria (A-1 100, A-4 200+100): %+v", got.WithMemory)
	}
	if got.WithoutMemory.Tasks != 2 || got.WithoutMemory.AvgTokens != 400 {
		t.Errorf("sin memoria (A-2 300, A-3 500): %+v", got.WithoutMemory)
	}
}

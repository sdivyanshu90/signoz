package implrulestatehistory

import (
	"context"
	"testing"

	"github.com/SigNoz/signoz/pkg/types/rulestatehistorytypes"
	"github.com/SigNoz/signoz/pkg/types/ruletypes"
	"github.com/stretchr/testify/require"
)

type restartHistoryStore struct {
	rulestatehistorytypes.Store
	previous []rulestatehistorytypes.RuleStateHistory
	saved    []rulestatehistorytypes.RuleStateHistory
}

func (s *restartHistoryStore) GetLastSavedRuleStateHistory(context.Context, string) ([]rulestatehistorytypes.RuleStateHistory, error) {
	return s.previous, nil
}

func (s *restartHistoryStore) AddRuleStateHistory(_ context.Context, entries []rulestatehistorytypes.RuleStateHistory) error {
	s.saved = entries
	return nil
}

func TestRestartHistoryIncludesUnchangedFiringSeries(t *testing.T) {
	for _, staysFiring := range []bool{true, false} {
		previous := []rulestatehistorytypes.RuleStateHistory{
			{Fingerprint: 1, State: ruletypes.StateFiring, OverallState: ruletypes.StateFiring},
			{Fingerprint: 2, State: ruletypes.StateFiring, OverallState: ruletypes.StateFiring},
		}
		store := &restartHistoryStore{previous: previous}
		current := []rulestatehistorytypes.RuleStateHistory{{Fingerprint: 1, State: ruletypes.StateInactive}}
		wantOverall, wantCount := ruletypes.StateInactive, 2
		if staysFiring {
			current = append(current, previous[1])
			wantOverall, wantCount = ruletypes.StateFiring, 1
		}
		require.NoError(t, (&module{store: store}).RecordRuleStateHistory(t.Context(), "rule", false, current))
		require.Len(t, store.saved, wantCount)
		for _, entry := range store.saved {
			require.Equal(t, ruletypes.StateInactive, entry.State)
			require.Equal(t, wantOverall, entry.OverallState)
			require.Equal(t, !staysFiring, entry.OverallStateChanged)
		}
	}
}

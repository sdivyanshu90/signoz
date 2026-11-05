package querier

import (
	"testing"
	"time"

	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
	"github.com/stretchr/testify/require"
)

func TestMeterPreservesOtherQueryStepWarnings(t *testing.T) {
	logQuery := func() qbtypes.QueryEnvelope {
		return qbtypes.QueryEnvelope{Type: qbtypes.QueryTypeBuilder, Spec: qbtypes.QueryBuilderQuery[qbtypes.LogAggregation]{Name: "A", StepInterval: qbtypes.Step{Duration: time.Second}}}
	}
	meterQuery := func() qbtypes.QueryEnvelope {
		return qbtypes.QueryEnvelope{Type: qbtypes.QueryTypeBuilder, Spec: qbtypes.QueryBuilderQuery[qbtypes.MetricAggregation]{Name: "B", Source: telemetrytypes.SourceMeter, StepInterval: qbtypes.Step{Duration: time.Second}}}
	}
	q := &querier{}
	start, end := uint64(1700000000000), uint64(1700003600000)
	expected := q.adjustStepInterval([]qbtypes.QueryEnvelope{logQuery()}, start, end)
	require.NotEmpty(t, expected)
	for _, queries := range [][]qbtypes.QueryEnvelope{{logQuery(), meterQuery()}, {meterQuery(), logQuery()}} {
		require.Equal(t, expected, q.adjustStepInterval(queries, start, end))
		for _, query := range queries {
			require.Greater(t, query.GetStepInterval().Seconds(), float64(1))
		}
	}
	require.Empty(t, q.adjustStepInterval([]qbtypes.QueryEnvelope{meterQuery()}, start, end))
}

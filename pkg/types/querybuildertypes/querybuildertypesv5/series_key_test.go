package querybuildertypesv5

import (
	"testing"

	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
	"github.com/stretchr/testify/require"
)

func TestUniqueSeriesKeyPreservesLabelBoundaries(t *testing.T) {
	x := telemetrytypes.TelemetryFieldKey{Name: "x"}
	y := telemetrytypes.TelemetryFieldKey{Name: "y"}
	one := &Label{Key: x, Value: "a,y=b"}
	two := &Label{Key: x, Value: "a"}
	three := &Label{Key: y, Value: "b"}
	require.NotEqual(t, GetUniqueSeriesKey([]*Label{one}), GetUniqueSeriesKey([]*Label{two, three}))
	require.Equal(t, GetUniqueSeriesKey([]*Label{two, three}), GetUniqueSeriesKey([]*Label{three, two}))
}

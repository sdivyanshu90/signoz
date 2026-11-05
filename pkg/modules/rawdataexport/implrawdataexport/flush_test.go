package implrawdataexport

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/stretchr/testify/require"
)

type failingExportWriter struct{ http.ResponseWriter }

func (w failingExportWriter) Write(p []byte) (int, error) { return 0, io.ErrClosedPipe }

func TestExecuteExportCSVFlush(t *testing.T) {
	for _, format := range []string{"csv", ""} {
		t.Run(format, func(t *testing.T) {
			for _, fail := range []bool{false, true} {
				rows := make(chan *qbtypes.RawRow, 1)
				rows <- &qbtypes.RawRow{Data: map[string]any{"body": "hello"}}
				close(rows)
				var writer http.ResponseWriter = httptest.NewRecorder()
				if fail {
					writer = failingExportWriter{writer}
				}
				complete, err := (&handler{}).executeExport(rows, nil, format, writer)
				if fail {
					require.ErrorIs(t, err, io.ErrClosedPipe)
					require.False(t, complete)
				} else {
					require.NoError(t, err)
					require.True(t, complete)
				}
			}
		})
	}
}

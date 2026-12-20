package stdio

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/metoro-io/mcp-golang/transport"
)

func TestEOFClosesTransport(t *testing.T) {
	tr := NewStdioServerTransportWithIO(strings.NewReader(""), io.Discard)
	closed := make(chan struct{}, 1)
	tr.SetCloseHandler(func() {
		// Reentrant calls must not deadlock.
		tr.SetCloseHandler(nil)
		closed <- struct{}{}
	})
	if err := tr.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	select {
	case <-tr.Done():
	case <-time.After(time.Second):
		t.Fatal("EOF did not close transport")
	}
	select {
	case <-closed:
	default:
		t.Fatal("close handler not called")
	}
	if err := tr.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-closed:
		t.Fatal("close handler called twice")
	default:
	}
}

// Readers may return the final bytes and EOF together.
type finalReader struct{ data string }

func (r *finalReader) Read(p []byte) (int, error) {
	n := copy(p, r.data)
	r.data = r.data[n:]
	return n, io.EOF
}

func TestProcessesFinalMessageBeforeEOF(t *testing.T) {
	tr := NewStdioServerTransportWithIO(&finalReader{data: "{\"jsonrpc\":\"2.0\",\"method\":\"notifications/initialized\"}\n"}, io.Discard)
	received := make(chan struct{}, 1)
	tr.SetMessageHandler(func(context.Context, *transport.BaseJsonRpcMessage) { received <- struct{}{} })
	if err := tr.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	select {
	case <-tr.Done():
	case <-time.After(time.Second):
		t.Fatal("transport did not close")
	}
	select {
	case <-received:
	default:
		t.Fatal("final message was dropped")
	}
}

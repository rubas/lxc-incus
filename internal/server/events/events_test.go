package events

import (
	"encoding/json"
	"net"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lxc/incus/v7/shared/api"
)

func newTestListener(t *testing.T) (*Server, *Listener) {
	t.Helper()

	server := NewServer(false, false, nil)
	listener, err := server.AddListener("", true, true, nil, []string{api.EventTypeOperation}, nil, nil, nil)
	require.NoError(t, err)

	return server, listener
}

// A client sends its next request as soon as it's connected, possibly before Start is called.
func TestListenerGetsEventsSentBeforeStart(t *testing.T) {
	server, listener := newTestListener(t)
	defer listener.Close()

	err := server.Send("", api.EventTypeOperation, api.Operation{ID: "foo"})
	require.NoError(t, err)

	client, conn := net.Pipe()
	listener.Start(NewSimpleListenerConnection(conn))

	event := api.Event{}
	err = json.NewDecoder(client).Decode(&event)
	require.NoError(t, err)

	op := api.Operation{}
	err = json.Unmarshal(event.Metadata, &op)
	require.NoError(t, err)
	require.Equal(t, "foo", op.ID)
}

func TestListenerClosedBeforeStart(t *testing.T) {
	_, listener := newTestListener(t)
	listener.Close()

	client, conn := net.Pipe()
	listener.Start(NewSimpleListenerConnection(conn))

	_, err := client.Read(make([]byte, 1))
	require.Error(t, err)
	listener.Wait(t.Context())
}

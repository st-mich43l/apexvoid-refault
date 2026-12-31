package ui

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"sync/atomic"

	"github.com/coder/websocket"
)

const maxTerminals = 8

type terminals struct {
	open atomic.Int32
}

// terminal joins a WebSocket to a shell in a service of the active lab. The
// guard has checked Host, the cookie and Origin.
//
// Binary messages are what is typed and what the shell prints. A text message
// {"cols":80,"rows":24} resizes the terminal.
func (s *Server) terminal(w http.ResponseWriter, r *http.Request) {
	l, err := s.active()
	if err != nil {
		fail(w, http.StatusConflict, err)
		return
	}
	project := s.runner(nil).Project(l)
	service := r.URL.Query().Get("service")
	if service == "" {
		service = l.Shell
	}
	// Only a service that the lab's own Compose file names.
	services, err := project.Services(r.Context())
	if err != nil {
		fail(w, http.StatusBadGateway, err)
		return
	}
	if !slices.Contains(services, service) {
		http.Error(w, "The active lab has no such service.", http.StatusNotFound)
		return
	}
	if s.terminals.open.Add(1) > maxTerminals {
		s.terminals.open.Add(-1)
		http.Error(w, "Close a terminal first.", http.StatusTooManyRequests)
		return
	}
	defer s.terminals.open.Add(-1)

	cols, _ := strconv.Atoi(r.URL.Query().Get("cols"))
	rows, _ := strconv.Atoi(r.URL.Query().Get("rows"))
	shell, err := project.Terminal(r.Context(), service, cols, rows)
	if err != nil {
		fail(w, http.StatusBadGateway, err)
		return
	}
	s.shells.Add(1)
	defer s.shells.Done()
	defer shell.Close() // Ends the shell when the tab closes or the server stops.

	// Accept compares Origin with Host again.
	socket, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer socket.CloseNow()
	socket.SetReadLimit(1 << 20) // A large paste.
	ctx, cancel := context.WithCancel(s.ctx)
	defer cancel()

	go func() { // The shell to the page, until the shell ends.
		defer cancel()
		b := make([]byte, 32<<10)
		for {
			n, err := shell.Read(b)
			if n > 0 && socket.Write(ctx, websocket.MessageBinary, b[:n]) != nil {
				return
			}
			if err != nil {
				_ = socket.Close(websocket.StatusNormalClosure, "the shell ended")
				return
			}
		}
	}()
	for { // The page to the shell, until the page goes.
		kind, data, err := socket.Read(ctx)
		if err != nil {
			return
		}
		if kind == websocket.MessageBinary {
			if _, err := shell.Write(data); err != nil {
				return
			}
			continue
		}
		var size struct{ Cols, Rows int }
		if json.Unmarshal(data, &size) == nil {
			_ = shell.Resize(ctx, size.Cols, size.Rows)
		}
	}
}

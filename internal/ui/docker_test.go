package ui

// The terminal against a real Docker Engine. It needs Docker and Linux images:
//
//	REFAULT_DOCKER_TEST=1 go test -v -count=1 -run RealDocker ./internal/ui

import (
	"context"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/st-mich43l/apexvoid-refault/internal/lab"
)

func TestTheTerminalOnRealDocker(t *testing.T) {
	if os.Getenv("REFAULT_DOCKER_TEST") == "" {
		t.Skip("set REFAULT_DOCKER_TEST=1 to use the real Docker")
	}
	// A lab that only tests use: one container that sleeps.
	labs, err := lab.LoadAll(os.DirFS("../cli/testdata/golden"))
	if err != nil {
		t.Fatal(err)
	}
	p := serveLabs(t, labs)
	l := labs[0]
	project := p.server.runner(nil).Project(l)
	t.Cleanup(func() {
		if err := project.Remove(context.Background()); err != nil {
			t.Error(err)
		}
	})
	p.start(l.ID)

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	open := func() (*websocket.Conn, func(string), func(string) string) {
		socket, _, err := websocket.Dial(ctx, p.url+"/api/terminal?cols=80&rows=24", &websocket.DialOptions{
			HTTPHeader: http.Header{"Cookie": {p.cookie.Name + "=" + p.cookie.Value}, "Origin": {p.url}},
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { socket.CloseNow() })
		var seen strings.Builder
		typed := func(text string) {
			if err := socket.Write(ctx, websocket.MessageBinary, []byte(text)); err != nil {
				t.Fatal(err)
			}
		}
		until := func(want string) string {
			for !strings.Contains(seen.String(), want) {
				_, data, err := socket.Read(ctx)
				if err != nil {
					t.Fatalf("waiting for %q: %v\n%s", want, err, seen.String())
				}
				seen.Write(data)
			}
			return seen.String()
		}
		return socket, typed, until
	}
	running := func() string {
		_, out, err := project.Exec(ctx, "app", "ps -o args")
		if err != nil {
			t.Fatal(err)
		}
		return out
	}

	socket, typed, until := open()
	typed("echo $((6*7))-ran; stty size\n")
	until("42-ran")
	until("24 80") // It has a terminal, of the size asked for.
	if err := socket.Write(ctx, websocket.MessageText, []byte(`{"cols":101,"rows":31}`)); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Second)
	typed("stty size\n")
	until("31 101")

	typed("sleep 1987 &\nsleep 1988\n")
	for !strings.Contains(running(), "sleep 1988") {
		time.Sleep(100 * time.Millisecond)
	}
	socket.Close(websocket.StatusNormalClosure, "") // The tab closes.
	for end := time.Now().Add(20 * time.Second); ; time.Sleep(200 * time.Millisecond) {
		left := running()
		if !strings.Contains(left, "sleep 1987") && !strings.Contains(left, "sleep 1988") {
			break
		}
		if time.Now().After(end) {
			t.Fatalf("still running after the tab closed:\n%s", left)
		}
	}

	// "exit" ends the shell, and the page is told.
	socket, typed, _ = open()
	typed("exit\n")
	for {
		_, _, err := socket.Read(ctx)
		if err == nil {
			continue
		}
		if websocket.CloseStatus(err) != websocket.StatusNormalClosure {
			t.Fatalf("got %v", err)
		}
		break
	}
}

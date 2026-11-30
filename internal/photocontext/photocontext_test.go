package photocontext

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDoWaitsOutAStoreThatIsRestarting(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	listener.Close()
	go func() {
		time.Sleep(2 * time.Second)
		restarted, err := net.Listen("tcp", address)
		if err != nil {
			t.Error(err)
			return
		}
		http.Serve(restarted, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"ok":true}`))
		}))
	}()
	var answer struct {
		OK bool `json:"ok"`
	}
	client := Client{HTTP: &http.Client{Timeout: 10 * time.Second}}
	if err := client.GetJSON("http://"+address+"/health", nil, &answer); err != nil || !answer.OK {
		t.Fatalf("GET through a restart = %v %+v, want the answer once the store is back", err, answer)
	}
	if status, _, err := client.PostJSON("http://"+address+"/x", map[string]int{"a": 1}); err != nil || status != http.StatusOK {
		t.Fatalf("POST = %d %v", status, err)
	}
}

func TestOnlyTheServicesOwnMissIsErrNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/entries/entry_000009":
			// journal-store's own miss, as it answers one.
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(`{"error":"not found: entry entry_000009"}`))
		default:
			// Go's router: no such route here.
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client := Client{HTTP: server.Client()}
	var answer struct{}
	if err := client.GetJSON(server.URL+"/entries/entry_000009", nil, &answer); err != ErrNotFound {
		t.Errorf("the service's own miss = %v, want ErrNotFound", err)
	}
	err := client.GetJSON(server.URL+"/wrong/entries/entry_000009", nil, &answer)
	if err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("a router 404 = %v, want an error that is not ErrNotFound", err)
	}
}

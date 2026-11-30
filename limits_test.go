package photostore

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// A list route answers a limit above its maximum with a 400 naming the
// maximum. It used to cap the limit quietly, and GET /face-groups dropped it
// to 100: a caller paging until a short page then read the capped page as the
// last one and stopped with rows unread.
func TestEveryListRouteRefusesALimitAboveItsMaximumAndTakesTheMaximum(t *testing.T) {
	service := newTestService(t)
	if status, body := service.call(http.MethodPost, "/imports", ImportRequest{Photos: []ImportPhoto{photoOf("one", 1000)}}, nil); status != http.StatusOK {
		t.Fatalf("POST /imports = %d %s", status, body)
	}
	var photos []Photo
	if status, body := service.call(http.MethodGet, "/photos", nil, &photos); status != http.StatusOK || len(photos) != 1 {
		t.Fatalf("GET /photos = %d %s", status, body)
	}
	photoID := photos[0].ID
	routes := []struct {
		path    string
		maximum int
	}{
		{"/photos?", maximumLimit},
		{"/photos/" + photoID + "/revisions?", maximumLimit},
		{"/sightings?", 5000},
		{"/face-scans/pending?model=test-model&", maximumLimit},
		{"/faces?", maximumFaceLimit},
		{"/photo-people?", maximumFaceLimit},
		{"/face-groups?", maximumLimit},
	}
	for _, route := range routes {
		if status, body := service.call(http.MethodGet, fmt.Sprintf("%slimit=%d", route.path, route.maximum), nil, nil); status != http.StatusOK {
			t.Errorf("GET %slimit=%d (the maximum) = %d %s, want 200", route.path, route.maximum, status, body)
		}
		status, body := service.call(http.MethodGet, fmt.Sprintf("%slimit=%d", route.path, route.maximum+1), nil, nil)
		if status != http.StatusBadRequest || !strings.Contains(string(body), fmt.Sprintf("at most %d", route.maximum)) {
			t.Errorf("GET %slimit=%d = %d %s, want 400 naming the maximum %d", route.path, route.maximum+1, status, body, route.maximum)
		}
	}
}

func TestPageLimitKeepsTheRouteDefaultWhenNoLimitIsSent(t *testing.T) {
	for _, row := range []struct{ requested, defaultRows, maximumRows, want int }{
		{0, 100, 1000, 100},
		{0, 5000, 5000, 5000},
		{1, 100, 1000, 1},
		{1000, 100, 1000, 1000},
	} {
		got, err := pageLimit(row.requested, row.defaultRows, row.maximumRows)
		if err != nil || got != row.want {
			t.Errorf("pageLimit(%d, %d, %d) = %d, %v; want %d", row.requested, row.defaultRows, row.maximumRows, got, err, row.want)
		}
	}
}

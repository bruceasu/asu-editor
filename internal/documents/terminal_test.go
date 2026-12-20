package documents

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTerminalTicketOriginAndReuse(t *testing.T) {
	host := "127.0.0.1:4173"
	api := &fileAPI{host: host}
	ticket := "test-ticket"
	api.terminal.tickets = map[string]terminalTicket{
		ticket: {expires: time.Now().Add(time.Minute)},
	}
	request := func(origin string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "http://"+host+"/api/terminal/stream", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("Sec-WebSocket-Protocol", terminalProtocol+", ticket."+ticket)
		rec := httptest.NewRecorder()
		api.serve(rec, req)
		return rec
	}

	if response := request("http://example.test"); response.Code != http.StatusForbidden {
		t.Fatalf("cross-origin request returned %d", response.Code)
	}
	if response := request("http://" + host); response.Code != http.StatusBadRequest {
		// No Upgrade headers were sent, so a valid ticket only reaches the upgrade check.
		t.Fatalf("same-origin request with fresh ticket returned %d", response.Code)
	}
	if response := request("http://" + host); response.Code != http.StatusForbidden {
		t.Fatalf("replaying a ticket returned %d", response.Code)
	}
}

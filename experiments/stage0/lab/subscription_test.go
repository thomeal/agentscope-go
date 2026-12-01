package lab

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/agentscope-ai/agentscope-go/v2/pkg/agentscope/message"
)

// fakeBackend answers like the ChatGPT Codex backend: it streams every response, with no
// Content-Type, accepts only its current token, and reports plan usage in headers.
type fakeBackend struct {
	mu      sync.Mutex
	token   string
	reqs    []*http.Request
	bodies  [][]byte
	stream  []string // queued stream bodies; the last one repeats
	on401   func()
	credits string
	// status, when set, answers every authorized request with it and statusBody, as the
	// backend answers a usage limit before any stream.
	status     int
	statusBody string
}

const completedStream = "event: response.created\ndata: {\"type\":\"response.created\",\"response\":{\"status\":\"in_progress\"}}\n\n" +
	"event: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"hel\"}\n\n" +
	"event: response.completed\ndata: {\"type\":\"response.completed\",\"response\":{\"status\":\"completed\",\"output\":[{\"type\":\"message\",\"role\":\"assistant\",\"content\":[{\"type\":\"output_text\",\"text\":\"hello\",\"annotations\":[]}]}],\"usage\":{\"input_tokens\":1000,\"input_tokens_details\":{\"cached_tokens\":900,\"cache_write_tokens\":0},\"output_tokens\":50,\"output_tokens_details\":{\"reasoning_tokens\":20}}}}\n\n"

func (f *fakeBackend) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	f.reqs = append(f.reqs, r.Clone(context.Background()))
	f.bodies = append(f.bodies, raw)
	ok := r.Header.Get("Authorization") == "Bearer "+f.token
	stream := completedStream
	if len(f.stream) > 0 {
		stream = f.stream[0]
		if len(f.stream) > 1 {
			f.stream = f.stream[1:]
		}
	}
	on401, credits, status, statusBody := f.on401, f.credits, f.status, f.statusBody
	f.mu.Unlock()
	if !ok {
		if on401 != nil {
			on401()
		}
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"detail":"Unauthorized"}`))
		return
	}
	if status != 0 {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(statusBody))
		return
	}
	if credits == "" {
		credits = "47127.25"
	}
	w.Header().Set("X-Codex-Primary-Used-Percent", "3")
	w.Header().Set("X-Codex-Credits-Balance", credits)
	_, _ = w.Write([]byte(stream))
}

func writeLogin(t *testing.T, path, token string) {
	t.Helper()
	raw, _ := json.Marshal(map[string]any{"auth_mode": "chatgpt", "tokens": map[string]string{
		"access_token": token, "account_id": "acct-1", "refresh_token": "never-used", "id_token": "x"}})
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func newSubscriptionCloud(t *testing.T, f *fakeBackend, l *Ledger) (*Cloud, string) {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	path := filepath.Join(t.TempDir(), "auth.json")
	writeLogin(t, path, f.token)
	return NewCloud(Options{Ledger: l, Arm: "MT-planned", Session: "s2-long2-a01~r1", Model: "gpt-6-luna",
		BaseURL: "https://api.invalid", APIKey: "", MaxAttempts: 3,
		Subscription: &Subscription{AuthPath: path, URL: srv.URL}}), path
}

func TestSubscriptionSendsTheAdaptersRequestToTheBackend(t *testing.T) {
	f := &fakeBackend{token: "tok-a"}
	l, _ := NewLedger("r", "", 0)
	c, _ := newSubscriptionCloud(t, f, l)
	m, err := c.ChatModel()
	if err != nil {
		t.Fatal(err)
	}
	resp, err := m.Chat(context.Background(), userMsg("hi"))
	if err != nil {
		t.Fatal(err)
	}
	if tb, ok := resp.Content[0].(message.TextBlock); !ok || tb.Text != "hello" {
		t.Fatalf("content = %#v, want the text hello", resp.Content)
	}
	if len(f.reqs) != 1 {
		t.Fatalf("backend saw %d requests, want 1", len(f.reqs))
	}
	r := f.reqs[0]
	session := cacheSession("MT-planned", "s2-long2-a01~r1")
	for h, want := range map[string]string{
		"Authorization": "Bearer tok-a", "Chatgpt-Account-Id": "acct-1", "Session-Id": session, "Accept": "text/event-stream",
	} {
		if got := r.Header.Get(h); got != want {
			t.Errorf("%s = %q, want %q", h, got, want)
		}
	}
	var body map[string]any
	if err := json.Unmarshal(f.bodies[0], &body); err != nil {
		t.Fatal(err)
	}
	if body["stream"] != true || body["store"] != false || body["prompt_cache_key"] != session || body["model"] != "gpt-6-luna" {
		t.Errorf("body = stream %v, store %v, prompt_cache_key %v, model %v", body["stream"], body["store"], body["prompt_cache_key"], body["model"])
	}
	rows := l.Rows()
	if len(rows) != 1 {
		t.Fatalf("rows = %d", len(rows))
	}
	row := rows[0]
	if row.HTTP != 200 || row.Status != "completed" || row.Input != 1000 || row.Cached != 900 || row.Output != 50 || row.Reasoning != 20 || row.UsageMissing {
		t.Errorf("row = %+v", row)
	}
	if row.CostUSD != Luna.Cost(1000, 900, 0, 50) || row.QuotaPct != 3 || row.Credits != 47127.25 {
		t.Errorf("cost %v, quota %v, credits %v", row.CostUSD, row.QuotaPct, row.Credits)
	}
}

func TestSubscriptionRereadsTheLoginAfterA401(t *testing.T) {
	f := &fakeBackend{token: "tok-b"}
	l, _ := NewLedger("r", "", 0)
	c, path := newSubscriptionCloud(t, f, l)
	// The harness read tok-a; the Codex CLI then refreshed the file to tok-b.
	writeLogin(t, path, "tok-a")
	if _, _, err := c.o.Subscription.credentials(true); err != nil {
		t.Fatal(err)
	}
	f.on401 = func() { writeLogin(t, path, "tok-b") }
	m, _ := c.ChatModel()
	if _, err := m.Chat(context.Background(), userMsg("hi")); err != nil {
		t.Fatalf("after the reread: %v", err)
	}
	if len(f.reqs) != 2 || f.reqs[1].Header.Get("Authorization") != "Bearer tok-b" {
		t.Fatalf("requests %d, want a retry with the refreshed token", len(f.reqs))
	}

	// A login that stays invalid is reread once, not in a loop.
	f.mu.Lock()
	f.token, f.reqs, f.on401 = "tok-c", nil, nil
	f.mu.Unlock()
	if _, err := m.Chat(context.Background(), userMsg("hi")); err == nil {
		t.Fatal("a rejected login gave no error")
	}
	if len(f.reqs) != 2 {
		t.Errorf("requests with a rejected login = %d, want 2", len(f.reqs))
	}
}

func TestSubscriptionRetriesAStreamThatEndsEarly(t *testing.T) {
	cut := "event: response.created\ndata: {\"type\":\"response.created\",\"response\":{\"status\":\"in_progress\"}}\n\n"
	f := &fakeBackend{token: "tok-a", stream: []string{cut, completedStream}}
	l, _ := NewLedger("r", "", 0)
	c, _ := newSubscriptionCloud(t, f, l)
	m, _ := c.ChatModel()
	if _, err := m.Chat(context.Background(), userMsg("hi")); err != nil {
		t.Fatal(err)
	}
	if rows := l.Rows(); len(rows) != 1 || rows[0].Attempt != 2 || rows[0].Status != "completed" {
		t.Fatalf("rows = %+v, want one completed row on its second attempt", rows)
	}
}

func TestSubscriptionRefusesAStreamedCall(t *testing.T) {
	f := &fakeBackend{token: "tok-a"}
	l, _ := NewLedger("r", "", 0)
	c, _ := newSubscriptionCloud(t, f, l)
	m, _ := c.ChatModel()
	ch, err := m.ChatStream(context.Background(), userMsg("hi"))
	if err == nil {
		for r := range ch {
			if r.Error != nil {
				err = r.Error
			}
		}
	}
	if err == nil || !strings.Contains(err.Error(), "buffered calls only") {
		t.Errorf("err = %v, want the refusal", err)
	}
	if len(f.reqs) != 0 {
		t.Errorf("a streamed call reached the backend")
	}
}

func TestBufferedResponseRebuildsTheBodyOrAnError(t *testing.T) {
	ev := func(typ, payload string) string {
		return "event: " + typ + "\r\ndata: {\"type\":\"" + typ + "\"" + payload + "}\r\n\r\n"
	}
	for _, tc := range []struct {
		name   string
		stream string
		status int
		want   string
	}{
		{"completed", ev("response.created", `,"response":{"status":"in_progress"}`) + ev("response.completed", `,"response":{"status":"completed","output":[]}`), 200, `"status":"completed"`},
		{"incomplete", ev("response.incomplete", `,"response":{"status":"incomplete","incomplete_details":{"reason":"max_output_tokens"}}`), 200, `"max_output_tokens"`},
		{"failed", ev("response.failed", `,"response":{"status":"failed","error":{"code":"server_error","message":"boom"}}`), 500, `"boom"`},
		{"rate limited", ev("response.failed", `,"response":{"status":"failed","error":{"code":"rate_limit_exceeded","message":"slow"}}`), 429, `"slow"`},
		{"error event", ev("error", `,"error":{"type":"server_error","message":"oops"}`), 500, `"oops"`},
		{"cut", ev("response.created", `,"response":{"status":"in_progress"}`), 502, `ended before`},
	} {
		status, body := bufferedResponse([]byte(tc.stream))
		if status != tc.status || !strings.Contains(string(body), tc.want) || !json.Valid(body) {
			t.Errorf("%s: %d %s, want %d with %s", tc.name, status, body, tc.status, tc.want)
		}
	}
}

func TestSubscriptionBodyKeepsTheRequestAndItsBytes(t *testing.T) {
	in := []byte(`{"input":[{"role":"user","content":"a<b"}],"max_output_tokens":7000,"model":"m","stream":false,"temperature":0.25}`)
	out, buffered, err := subscriptionBody(in, "sess")
	if err != nil || !buffered {
		t.Fatalf("buffered %v, err %v", buffered, err)
	}
	again, _, _ := subscriptionBody(in, "sess")
	if string(out) != string(again) {
		t.Error("the same request gave different bytes")
	}
	for _, want := range []string{`"max_output_tokens":7000`, `"temperature":0.25`, `"stream":true`, `"prompt_cache_key":"sess"`} {
		if !strings.Contains(string(out), want) {
			t.Errorf("body %s lacks %s", out, want)
		}
	}
	if _, buffered, _ := subscriptionBody([]byte(`{"stream":true}`), "sess"); buffered {
		t.Error("a streamed request read as buffered")
	}
}

func TestCacheSessionSeparatesArmsAndSessions(t *testing.T) {
	a := cacheSession("A4", "s1")
	if a != cacheSession("A4", "s1") {
		t.Fatal("not stable")
	}
	if a == cacheSession("A4", "s2") || a == cacheSession("A3-8K-own", "s1") {
		t.Fatal("shared across sessions or arms")
	}
	if len(a) != 36 || strings.Count(a, "-") != 4 {
		t.Errorf("%q is not shaped as a UUID", a)
	}
}

func TestSubscriptionHaltsTheRunAtTheUsageLimit(t *testing.T) {
	limitEvent := "event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"usage_limit_reached\",\"code\":\"usage_limit_reached\",\"message\":\"limit\"}}\n\n"
	for name, f := range map[string]*fakeBackend{
		"a 429 before the stream": {token: "tok-a", status: http.StatusTooManyRequests, statusBody: `{"error":{"type":"usage_limit_reached","message":"limit"}}`},
		"an error event":          {token: "tok-a", stream: []string{limitEvent}},
	} {
		t.Run(name, func(t *testing.T) {
			l, _ := NewLedger("r", "", 0)
			c, _ := newSubscriptionCloud(t, f, l)
			m, err := c.ChatModel()
			if err != nil {
				t.Fatal(err)
			}
			if _, err := m.Chat(context.Background(), userMsg("hi")); err == nil {
				t.Fatal("a call past the usage limit succeeded")
			}
			if !l.OverBudget() || !strings.Contains(l.Halted(), "usage or rate limit") {
				t.Errorf("ledger halted %q, over budget %v; want the run halted", l.Halted(), l.OverBudget())
			}
			if len(f.reqs) != 3 {
				t.Errorf("%d requests, want the transport's 3 attempts first", len(f.reqs))
			}
		})
	}
}

func TestSubscriptionHaltsTheRunOnALoginItStillRejects(t *testing.T) {
	f := &fakeBackend{token: "tok-b"}
	l, _ := NewLedger("r", "", 0)
	c, path := newSubscriptionCloud(t, f, l)
	writeLogin(t, path, "tok-stale")
	m, err := c.ChatModel()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Chat(context.Background(), userMsg("hi")); err == nil {
		t.Fatal("a rejected login succeeded")
	}
	if !strings.Contains(l.Halted(), "rejected the Codex login") || strings.Contains(l.Halted(), "tok-") {
		t.Errorf("halted %q; want the login named and no token", l.Halted())
	}
}

func TestSubscriptionDoesNotHaltOnARateLimitThatPasses(t *testing.T) {
	rate := "event: error\ndata: {\"type\":\"error\",\"error\":{\"type\":\"rate_limit_exceeded\",\"message\":\"slow down\"}}\n\n"
	f := &fakeBackend{token: "tok-a", stream: []string{rate, completedStream}}
	l, _ := NewLedger("r", "", 0)
	c, _ := newSubscriptionCloud(t, f, l)
	m, err := c.ChatModel()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Chat(context.Background(), userMsg("hi")); err != nil {
		t.Fatal(err)
	}
	if l.Halted() != "" || l.OverBudget() {
		t.Errorf("halted %q after a retry that passed", l.Halted())
	}
}

func TestBufferedResponseRefusesAnOverflowAndFillsAnEmptyOutput(t *testing.T) {
	for _, tc := range []struct {
		name, stream string
		status       int
	}{
		{"context overflow", `data: {"type":"response.failed","response":{"error":{"code":"context_length_exceeded","message":"too long"}}}` + "\n\n", http.StatusBadRequest},
		{"invalid request", `data: {"type":"error","error":{"type":"invalid_request_error","message":"bad"}}` + "\n\n", http.StatusBadRequest},
		{"quota", `data: {"type":"error","error":{"code":"insufficient_quota","message":"none"}}` + "\n\n", http.StatusTooManyRequests},
		{"server", `data: {"type":"response.failed","response":{"error":{"code":"server_error","message":"x"}}}` + "\n\n", http.StatusInternalServerError},
	} {
		if got, _ := bufferedResponse([]byte(tc.stream)); got != tc.status {
			t.Errorf("%s: status %d, want %d", tc.name, got, tc.status)
		}
	}
	stream := `data: {"type":"response.output_item.done","item":{"type":"message","role":"assistant","content":[{"type":"output_text","text":"from items"}]}}` + "\n\n" +
		`data: {"type":"response.completed","response":{"status":"completed","output":[],"usage":{"input_tokens":5,"output_tokens":2}}}` + "\n\n"
	status, body := bufferedResponse([]byte(stream))
	var r struct {
		Status string            `json:"status"`
		Output []json.RawMessage `json:"output"`
		Usage  map[string]any    `json:"usage"`
	}
	if err := json.Unmarshal(body, &r); err != nil || status != http.StatusOK {
		t.Fatalf("status %d, body %s: %v", status, body, err)
	}
	if len(r.Output) != 1 || !strings.Contains(string(r.Output[0]), "from items") || r.Status != "completed" || r.Usage["input_tokens"] != 5.0 {
		t.Errorf("rebuilt body %s; want the streamed item as output and the rest kept", body)
	}
	full := `data: {"type":"response.output_item.done","item":{"type":"message","content":[]}}` + "\n\n" +
		`data: {"type":"response.completed","response":{"output":[{"type":"message","content":[{"type":"output_text","text":"kept"}]}]}}` + "\n\n"
	if _, body := bufferedResponse([]byte(full)); !strings.Contains(string(body), "kept") {
		t.Errorf("a nonempty output was replaced: %s", body)
	}
}

func TestSubscriptionCheckFailsOnAMissingLogin(t *testing.T) {
	s := &Subscription{AuthPath: filepath.Join(t.TempDir(), "absent.json")}
	if err := s.Check(); err == nil {
		t.Fatal("a missing login passed the check")
	}
}

func TestSubscriptionHaltsTheRunBelowTheCreditFloor(t *testing.T) {
	for _, tc := range []struct {
		credits string
		halt    bool
	}{{"23600.5", false}, {"23499.5", true}} {
		f := &fakeBackend{token: "tok-a", credits: tc.credits}
		l, _ := NewLedger("r", "", 0)
		c, _ := newSubscriptionCloud(t, f, l)
		c.o.Subscription.CreditsFloor = 23500
		m, err := c.ChatModel()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := m.Chat(context.Background(), userMsg("hi")); err != nil {
			t.Fatal(err)
		}
		if got := l.Halted() != ""; got != tc.halt || (tc.halt && !strings.Contains(l.Halted(), "below the floor")) {
			t.Errorf("credits %s: halted %q", tc.credits, l.Halted())
		}
		if rows := l.Rows(); len(rows) != 1 || rows[0].HTTP != 200 {
			t.Errorf("credits %s: the call that reported the balance was not booked: %+v", tc.credits, rows)
		}
	}
}

func TestSubscriptionHaltsWhenTheLoginRereadFails(t *testing.T) {
	f := &fakeBackend{token: "tok-b"}
	l, _ := NewLedger("r", "", 0)
	c, path := newSubscriptionCloud(t, f, l)
	writeLogin(t, path, "tok-stale")
	// The Codex CLI is rewriting the file when the harness rereads it.
	f.on401 = func() { _ = os.Remove(path) }
	m, err := c.ChatModel()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Chat(context.Background(), userMsg("hi")); err == nil {
		t.Fatal("a call with no readable login succeeded")
	}
	if !strings.Contains(l.Halted(), "rejected the Codex login") {
		t.Errorf("halted %q after a failed reread", l.Halted())
	}
}

func TestBufferedResponseOrdersStreamedItemsByIndex(t *testing.T) {
	stream := `data: {"type":"response.output_item.done","output_index":1,"item":{"type":"function_call","name":"second"}}` + "\n\n" +
		`data: {"type":"response.output_item.done","output_index":0,"item":{"type":"reasoning","id":"first"}}` + "\n\n" +
		`data: {"type":"response.completed","response":{"status":"completed"}}` + "\n\n"
	_, body := bufferedResponse([]byte(stream))
	s := string(body)
	if i, j := strings.Index(s, `"first"`), strings.Index(s, `"second"`); i < 0 || j < 0 || i > j {
		t.Errorf("output %s; want the items in output_index order", s)
	}
}

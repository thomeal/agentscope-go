package lab

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strconv"
	"sync"
)

// SubscriptionURL is the Responses endpoint of the ChatGPT Codex backend.
const SubscriptionURL = "https://chatgpt.com/backend-api/codex/responses"

// Subscription sends cloud traffic to the ChatGPT Codex backend under the local Codex
// login instead of the Platform API with a key (prereg.md, Amendment 23). The backend
// takes the Responses request the adapter builds, with three differences that post
// handles: it only streams, it keys its prompt cache on the session-id header, and it
// reports plan usage in response headers.
//
// The login file is read on first use and again after a 401. The token is never
// refreshed here: a refresh rotates the refresh token and would sign the Codex CLI out.
// Running any Codex command refreshes the file.
type Subscription struct {
	// AuthPath is the Codex login file, auth.json under CODEX_HOME.
	AuthPath string
	// URL overrides SubscriptionURL, for tests.
	URL string
	// CreditsFloor, when positive, halts the run once a response reports a credit balance
	// below it. The call that reported it is booked as usual.
	CreditsFloor float64

	mu      sync.Mutex
	token   string
	account string
}

// Check reads the login, so a missing or broken file fails before a run starts.
func (s *Subscription) Check() error {
	_, _, err := s.credentials(false)
	return err
}

func (s *Subscription) url() string {
	if s.URL != "" {
		return s.URL
	}
	return SubscriptionURL
}

// credentials returns the access token and account ID, reading the login file when
// nothing is loaded yet or reload is set. Its errors never include a value.
func (s *Subscription) credentials(reload bool) (token, account string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.token != "" && !reload {
		return s.token, s.account, nil
	}
	raw, err := os.ReadFile(s.AuthPath)
	if err != nil {
		return "", "", fmt.Errorf("lab: read the Codex login %s: %w", s.AuthPath, err)
	}
	var f struct {
		Tokens struct {
			AccessToken string `json:"access_token"`
			AccountID   string `json:"account_id"`
		} `json:"tokens"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		return "", "", fmt.Errorf("lab: the Codex login %s is not JSON", s.AuthPath)
	}
	if f.Tokens.AccessToken == "" || f.Tokens.AccountID == "" {
		return "", "", fmt.Errorf("lab: the Codex login %s holds no ChatGPT token; run codex login", s.AuthPath)
	}
	s.token, s.account = f.Tokens.AccessToken, f.Tokens.AccountID
	return s.token, s.account, nil
}

// authorize sets the backend's headers on req. Any Authorization the adapter set, which
// holds no key in this mode, is replaced.
func (s *Subscription) authorize(req *http.Request, session string, reload bool) error {
	token, account, err := s.credentials(reload)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Chatgpt-Account-Id", account)
	req.Header.Set("Session-Id", session)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	return nil
}

// cacheSession is the backend session of one arm's session. The backend keys its prompt
// cache on it, so a participant's main calls share their cache with its forks and briefs,
// as the Platform API's prefix cache did, and no two sessions or arms share one.
func cacheSession(arm, session string) string {
	sum := sha256.Sum256([]byte("stage0\x00" + arm + "\x00" + session))
	return fmt.Sprintf("%x-%x-%x-%x-%x", sum[0:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16])
}

// subscriptionBody makes body a streamed request carrying the session as its cache key.
// buffered reports that the caller asked for a buffered response, which post rebuilds from
// the stream. Numbers keep their text and keys stay sorted, so the bytes are the same for
// the same input and a cached prefix stays stable.
func subscriptionBody(body []byte, session string) (out []byte, buffered bool, err error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		return nil, false, fmt.Errorf("lab: request is not JSON: %w", err)
	}
	stream, _ := m["stream"].(bool)
	m["stream"] = true
	m["prompt_cache_key"] = session
	out, err = json.Marshal(m)
	return out, !stream, err
}

// bufferedResponse rebuilds, from the backend's event stream, the body a buffered call
// returns: the response of the terminal event, completed or incomplete. When that response
// holds no output, the items the stream delivered one by one take its place. A failed
// response or an error event becomes an error status (see failureStatus), and a stream
// that ends without a terminal event a 502, which post retries like the Platform API's own.
func bufferedResponse(stream []byte) (int, []byte) {
	stream = bytes.ReplaceAll(stream, []byte("\r\n"), []byte("\n"))
	var items []streamedItem
	for block := range bytes.SplitSeq(stream, []byte("\n\n")) {
		var data []byte
		for line := range bytes.SplitSeq(block, []byte("\n")) {
			if rest, ok := bytes.CutPrefix(line, []byte("data:")); ok {
				if len(data) > 0 {
					data = append(data, '\n')
				}
				data = append(data, bytes.TrimSpace(rest)...)
			}
		}
		if len(data) == 0 || string(data) == "[DONE]" {
			continue
		}
		var ev struct {
			Type        string          `json:"type"`
			Response    json.RawMessage `json:"response"`
			Error       json.RawMessage `json:"error"`
			Item        json.RawMessage `json:"item"`
			OutputIndex *int            `json:"output_index"`
		}
		if json.Unmarshal(data, &ev) != nil {
			continue
		}
		switch ev.Type {
		case "response.output_item.done":
			if len(ev.Item) > 0 {
				index := len(items)
				if ev.OutputIndex != nil {
					index = *ev.OutputIndex
				}
				items = append(items, streamedItem{index: index, item: ev.Item})
			}
		case "response.completed", "response.incomplete":
			if len(ev.Response) > 0 {
				return http.StatusOK, withOutput(ev.Response, items)
			}
		case "response.failed":
			var r struct {
				Error json.RawMessage `json:"error"`
			}
			_ = json.Unmarshal(ev.Response, &r)
			return failureStatus(r.Error), errorBody(r.Error)
		case "error":
			detail := ev.Error
			if len(detail) == 0 {
				detail = data
			}
			return failureStatus(detail), errorBody(detail)
		}
	}
	return http.StatusBadGateway, errorBody(json.RawMessage(`{"message":"the stream ended before the response completed","type":"server_error"}`))
}

// streamedItem is an output item the stream delivered, with its place in the output.
type streamedItem struct {
	index int
	item  json.RawMessage
}

// withOutput fills an empty output of the terminal response with the streamed items, in
// the order of their output_index.
func withOutput(resp json.RawMessage, streamed []streamedItem) []byte {
	if len(streamed) == 0 {
		return resp
	}
	slices.SortStableFunc(streamed, func(a, b streamedItem) int { return cmp.Compare(a.index, b.index) })
	items := make([]json.RawMessage, len(streamed))
	for i, s := range streamed {
		items[i] = s.item
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(resp, &m) != nil {
		return resp
	}
	var out []json.RawMessage
	if raw, ok := m["output"]; ok && json.Unmarshal(raw, &out) == nil && len(out) > 0 {
		return resp
	}
	m["output"], _ = json.Marshal(items)
	rebuilt, err := json.Marshal(m)
	if err != nil {
		return resp
	}
	return rebuilt
}

// failureStatus maps a failure the stream reported to the status the Platform API would
// have answered with: 429 for a usage or rate limit, 400 for a request the backend refuses
// (a context overflow among them, so the agent's overflow recovery sees it at once and
// post does not resend it), and 500 for anything else, which post retries.
func failureStatus(detail json.RawMessage) int {
	var e struct {
		Code string `json:"code"`
		Type string `json:"type"`
	}
	_ = json.Unmarshal(detail, &e)
	switch {
	case e.Code == "rate_limit_exceeded" || e.Type == "rate_limit_exceeded" || e.Code == "usage_limit_reached" ||
		e.Type == "usage_limit_reached" || e.Code == "insufficient_quota" || e.Type == "insufficient_quota":
		return http.StatusTooManyRequests
	case e.Code == "context_length_exceeded" || e.Code == "invalid_prompt" || e.Type == "invalid_request_error":
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}

func errorBody(detail json.RawMessage) []byte {
	if len(detail) == 0 || !json.Valid(detail) {
		detail = json.RawMessage(`{"message":"the response failed","type":"server_error"}`)
	}
	out, _ := json.Marshal(map[string]json.RawMessage{"error": detail})
	return out
}

// quotaOf reads the plan usage the backend reports: the primary window's used percent and
// the credit balance. Absent headers read as zero.
func quotaOf(h http.Header) (usedPct, credits float64) {
	if h == nil {
		return 0, 0
	}
	usedPct, _ = strconv.ParseFloat(h.Get("X-Codex-Primary-Used-Percent"), 64)
	credits, _ = strconv.ParseFloat(h.Get("X-Codex-Credits-Balance"), 64)
	return usedPct, credits
}

// errNoSubscriptionStream reports a streamed request in subscription mode whose caller
// wanted the stream itself. Every arm makes buffered calls, and the ledger reads usage
// from a buffered body, so such a call is refused rather than booked without usage.
var errNoSubscriptionStream = errors.New("lab: subscription mode books buffered calls only")

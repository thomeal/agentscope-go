package lab

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestCallsAsToolCallsOnlyTouchesCutCalls(t *testing.T) {
	const call = `"tool_calls":[{"id":"c","type":"function","function":{"name":"write_file","arguments":"{\"a\":"}}]`
	for _, tc := range []struct{ name, in, want string }{
		{"cut call", `{"choices":[{"finish_reason":"length","message":{"content":null,` + call + `}}]}`, `{"choices":[{"finish_reason":"tool_calls","message":{"content":null,` + call + `}}]}`},
		{"cut text", `{"choices":[{"finish_reason":"length","message":{"content":"half"}}]}`, ""},
		{"whole call", `{"choices":[{"finish_reason":"tool_calls","message":{` + call + `}}]}`, ""},
		{"error body", `{"error":{"message":"no"}}`, ""},
		{"not JSON", `half`, ""},
	} {
		want := tc.want
		if want == "" {
			want = tc.in
		}
		got := string(callsAsToolCalls([]byte(tc.in)))
		if tc.want == "" {
			if got != want {
				t.Errorf("%s: the body changed to %s", tc.name, got)
			}
			continue
		}
		var g, w any
		if json.Unmarshal([]byte(got), &g) != nil || json.Unmarshal([]byte(want), &w) != nil || !reflect.DeepEqual(g, w) {
			t.Errorf("%s:\n got %s\nwant %s", tc.name, got, want)
		}
	}
}

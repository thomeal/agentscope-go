// Command turns prints the scripted turns of the long sets as JSON, task ID
// to turns, for diag/amendment24.py names:
//
//	go run ./experiments/stage0/diag/turns > turns.json
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/agentscope-ai/agentscope-go/v2/experiments/stage0/s2"
)

type turn struct {
	Index int
	Owner string
	User  string
}

func main() {
	out := map[string][]turn{}
	for _, t := range append(append(append(s2.Long4(), s2.Long3()...), s2.Long2()...), s2.Long()...) {
		for _, u := range t.Turns {
			out[t.ID] = append(out[t.ID], turn{u.Index, string(u.Owner), u.User})
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

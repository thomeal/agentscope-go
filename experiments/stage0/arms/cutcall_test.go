package arms

import (
	"context"
	"strings"
	"testing"
)

// TestACutEdgeCallDoesNotEndTheReply: an edge answer that stops on its length limit inside a
// tool call answers that call with an error and the reply goes on, for every scheme of the
// graduation reading, as in Amendment 28's build. The library since 94bd655 would end the
// reply: A4 and A3-8K-own then lose the rest of the session, and MT-planned fails over to the
// cloud (prereg.md, Amendment 29).
func TestACutEdgeCallDoesNotEndTheReply(t *testing.T) {
	if testing.Short() {
		t.Skip("runs go test on fixtures")
	}
	SetVariant(Variant{FixedOwners: true})
	t.Cleanup(func() { SetVariant(Variant{}) })
	for _, arm := range []string{ArmMTPlanned, ArmA4, ArmA38KOwn} {
		for name, text := range map[string]string{"call only": "", "text and call": "Writing the file."} {
			t.Run(arm+"/"+name, func(t *testing.T) {
				task, cloud := routedTask(true)
				f := newFake(t, modeOracle, Window8K)
				f.loadTask(task, true)
				f.cutCalls, f.cutText = 1, text
				rows, err := f.env(0).Exec(context.Background(), Job{Arm: arm, Task: &task})
				if err != nil {
					t.Fatal(err)
				}
				row := rows[0]
				if row.Error != "" || len(row.ThreadErrors) > 0 || row.S2 == nil {
					t.Fatalf("row = %+v", row)
				}
				if f.cutCalls != 0 {
					t.Fatal("no edge request was cut")
				}
				if row.S2.Passed != row.S2.Total {
					t.Errorf("passed %d of %d hidden tests", row.S2.Passed, row.S2.Total)
				}
				for k, n := range row.Counters {
					if strings.HasPrefix(k, "mt_owner_") && !strings.HasPrefix(k, "mt_owner_router_") {
						t.Errorf("%s = %d: the cut call moved a turn", k, n)
					}
				}
				if arm == ArmMTPlanned && row.Counters["mt_route_cloud"] != cloud {
					t.Errorf("cloud turns %d, want %d", row.Counters["mt_route_cloud"], cloud)
				}
			})
		}
	}
}

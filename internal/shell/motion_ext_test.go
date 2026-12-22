package shell_test

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// settleMotion advances past the longest control/overlay/scroll motion so
// assertions on resolved geometry, paint or scroll observe the settled state.
func settleMotion(tr *ui.Tester) {
	tr.Advance(250 * time.Millisecond)
}

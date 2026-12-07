package diary

import (
	"strings"
	"testing"
)

func TestIsUnfilled(t *testing.T) {
	tpl := "## Commits\nx\n\n" + emptySections
	if !IsUnfilled(tpl) {
		t.Error("fresh template must count as unfilled")
	}
	mine := strings.Replace(tpl, "<!-- What's the plan? -->", "<!-- What's the plan? -->\nZahnarzt", 1)
	ref := strings.Replace(tpl, "differently? -->\n", "differently? -->\nfrueher anfangen\n", 1)
	if IsUnfilled(mine) || IsUnfilled(ref) {
		t.Error("handwritten notes must not be replaced without confirm")
	}
}

package b

import "strings"

const (
	Zero = iota
	One
)

var table, extra = []string{"x", "y"}, 3

var ready bool

func init() { ready = true }

// Join joins the table.
func Join() string {
	if !ready {
		return ""
	}
	return strings.Join(table, ",") + string(rune('0'+extra))
}

func Unused() {}

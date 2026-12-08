package rule

// And returns a rule satisfied when both opening rules are satisfied. It
// evaluates the left rule first and skips other if the left rule is false.
// A nil rule panics when evaluated.
func (op OpenWhen) And(other OpenWhen) OpenWhen {
	return func(c Counters) bool {
		return op(c) && other(c)
	}
}

// Or returns a rule satisfied when either opening rule is satisfied. It
// evaluates the left rule first and skips other if the left rule is true.
// A nil rule panics when evaluated.
func (op OpenWhen) Or(other OpenWhen) OpenWhen {
	return func(c Counters) bool {
		return op(c) || other(c)
	}
}

// And returns a rule satisfied when both closing rules are satisfied. It
// evaluates the left rule first and skips other if the left rule is false.
// A nil rule panics when evaluated.
func (cl CloseWhen) And(other CloseWhen) CloseWhen {
	return func(c Counters) bool {
		return cl(c) && other(c)
	}
}

// Or returns a rule satisfied when either closing rule is satisfied. It
// evaluates the left rule first and skips other if the left rule is true.
// A nil rule panics when evaluated.
func (cl CloseWhen) Or(other CloseWhen) CloseWhen {
	return func(c Counters) bool {
		return cl(c) || other(c)
	}
}

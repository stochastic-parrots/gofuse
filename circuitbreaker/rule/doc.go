// Package rule provides composable circuit breaker transition rules.
//
// Rules receive a copy of counts for the current state. Counts reset on state
// transitions; outcomes from earlier generations are discarded.
// Built-in rules can be shared. A custom rule that captures mutable state must
// synchronize that state when the rule is evaluated concurrently.
package rule

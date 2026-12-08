package rule

// CloseWhen reports whether a half-open circuit should close.
type CloseWhen func(Counters) bool

// OpenWhen reports whether a circuit should open or reopen.
type OpenWhen func(Counters) bool

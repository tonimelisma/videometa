module github.com/tonimelisma/videometa

go 1.25.0

require github.com/frankban/quicktest v1.14.6

require (
	github.com/google/go-cmp v0.5.9 // indirect
	github.com/kr/pretty v0.3.1 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/rogpeppe/go-internal v1.9.0 // indirect
)

// Contains test fixtures that were replaced; use v0.3.3 or later.
retract [v0.1.0, v0.3.2]

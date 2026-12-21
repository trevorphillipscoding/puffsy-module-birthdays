module github.com/trevorphillipscoding/puffsy-module-birthdays

go 1.26

require github.com/trevorphillipscoding/puffsy-sdk v0.1.0

require (
	github.com/tetratelabs/wazero v1.12.0 // indirect
	golang.org/x/sys v0.44.0 // indirect
)

tool github.com/trevorphillipscoding/puffsy-sdk/cmd/puffsy

replace github.com/trevorphillipscoding/puffsy-sdk => ../sdk

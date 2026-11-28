module github.com/gunawanwijaya/apic/examples/swagger2-petstore

go 1.26

tool (
	github.com/gunawanwijaya/apic/cmd/apic
	go.uber.org/mock/mockgen
)

require go.uber.org/mock v0.6.0

require (
	github.com/gunawanwijaya/apic v0.0.0 // indirect
	golang.org/x/mod v0.27.0 // indirect
	golang.org/x/sync v0.16.0 // indirect
	golang.org/x/tools v0.36.0 // indirect
)

replace github.com/gunawanwijaya/apic => ../..

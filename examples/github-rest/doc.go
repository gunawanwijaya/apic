//go:generate go run ../../cmd/apic gen -in openapi.yaml -out github_gen.go -pkg main -components client,server -methods listRepoIssues,createRepoIssue
package main

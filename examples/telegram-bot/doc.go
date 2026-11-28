// Compile the upstream spec once (or when upgrading Bot API versions):
//
//	go tool apic spec -format telegram/bot -in https://core.telegram.org/bots/api.md -out openapi.json
//
// Then regenerate the tree-shaken SDK offline:
//
//go:generate go tool apic spec -format telegram/bot -in https://core.telegram.org/bots/api.md -out openapi.json
//go:generate go tool apic gen -in openapi.json -out tgbot_gen.go -pkg main -methods getMe,sendMessage,sendPhoto
//go:generate go tool mockgen -typed -destination=tgbot_mock_gen_test.go -package=main . API
package main

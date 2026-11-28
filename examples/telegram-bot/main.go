package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type BotHandler struct {
	API API
}

func (b *BotHandler) HandleUpdate(ctx context.Context, upd *Update) error {
	if upd.Message == nil {
		return nil
	}
	chatID := &Int64OrString{Int64: new(upd.Message.Chat.ID)}

	// Echo incoming photos by file_id reference (JSON body)
	if len(upd.Message.Photo) > 0 {
		_, err := b.API.SendPhoto(ctx, SendPhotoRequest{
			ChatID:  chatID,
			Photo:   InputFileOrString{String: new(upd.Message.Photo[0].FileID)},
			Caption: new("echo photo"),
		})
		return err
	}

	if upd.Message.Text == nil {
		return nil
	}

	// Upload a fresh file via multipart/form-data on "/photo"
	if *upd.Message.Text == "/photo" {
		_, err := b.API.SendPhoto(ctx, SendPhotoRequest{
			ChatID: chatID,
			Photo: InputFileOrString{
				InputFile: &InputFile{
					Filename: "hello.txt",
					Reader:   strings.NewReader("hello from apic"),
				},
			},
			Caption: new("uploaded via InputFile"),
		})
		return err
	}

	_, err := b.API.SendMessage(ctx, SendMessageRequest{
		ChatID:          chatID,
		Text:            "echo: " + *upd.Message.Text,
		ReplyParameters: &ReplyParameters{MessageID: new(upd.Message.MessageID)},
	})
	return err
}

func main() {
	hc := &http.Client{
		Timeout: 15 * time.Second,
		Transport: ServerVarTransport{
			Base: http.DefaultTransport,
			Vars: map[string]string{"token": os.Getenv("TELEGRAM_BOT_TOKEN")},
		},
	}
	cli := NewClient(hc)

	if me, err := cli.GetMe(context.Background(), GetMeRequest{}); err == nil {
		log.Printf("authorized as %s (id=%d)", me.FirstName, me.ID)
	}

	bot := &BotHandler{API: cli}
	srv := NewServer().Webhook(os.Getenv("TELEGRAM_WEBHOOK_SECRET"), bot.HandleUpdate)

	log.Println("listening on :8080 (POST /webhook)")
	log.Fatal(http.ListenAndServe(":8080", srv))
}

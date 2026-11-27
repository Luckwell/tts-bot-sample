package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"ttsbot/util"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

func main() {
	enverr := godotenv.Load()
	if enverr != nil {
		log.Println("Environment file was not found... Create .env first")
	}
	token := os.Getenv("DISCORD_TOKEN")
	dict := os.Getenv("JTALK_DICT")
	voice := os.Getenv("JTALK_VOICE")
	pool, err := util.NewPool(2, dict, voice)
	if err != nil {
		panic(err)
	}
	bot, err := util.NewBot(token, pool)
	if err != nil {
		panic(err)
	}
	fmt.Println("Starting...")

	bot.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsGuilds | discordgo.IntentsGuildVoiceStates | discordgo.IntentMessageContent
	bot.RegisterHandlers(context.Background())

	err = bot.Open()
	if err != nil {
		log.Println("Failed to connect:", err)
		return
	}

	/* Use this when you change commands.
	appID := bot.State.User.ID
	_, err = bot.ApplicationCommandBulkOverwrite(appID, "", util.Commands)
	if err != nil {
		log.Printf("Error registering commands: %v\n", err)
	}
	*/

	fmt.Println("Bot has started, press ctrl+C to exit")

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc

	bot.Close()
}

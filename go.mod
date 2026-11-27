module ttsbot

go 1.27.3

require (
	github.com/bwmarrin/discordgo v0.29.0
	github.com/hraban/opus v0.0.0-20260708213942-bde8e4304501
	github.com/joho/godotenv v1.5.1
)

require (
	github.com/cloudflare/circl v1.6.3 // indirect
	github.com/gorilla/websocket v1.5.3 // indirect
	golang.org/x/crypto v0.56.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
)

replace github.com/bwmarrin/discordgo => github.com/yeongaori/discordgo-fork v0.0.0-20260929102729-a10ba9c7ec13

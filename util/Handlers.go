package util

import (
	"context"
	"fmt"
	"ttsbot/jtalk"
	"strings"

	"github.com/bwmarrin/discordgo"
)

var Commands = []*discordgo.ApplicationCommand{
	{
		Name:        "join",
		Description: "Botをあなたが参加しているボイスチャンネルに接続させます",
	},
	{
		Name:        "leave",
		Description: "Botをボイスチャンネルから切断します",
	},
	{
		Name:        "credit",
		Description: "Bot作成の上で用いたライブラリ等のクレジット表記",
	},
}

func (b *Bot) RegisterHandlers(ctx context.Context) {
	b.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		switch i.ApplicationCommandData().Name {
		case "join":
			b.handleJoin(ctx, s, i)
		case "leave":
			b.handleLeave(ctx, s, i)
		case "credit":
			b.handleCredit(ctx, s, i)
		}
	})

	b.AddHandler(func(s *discordgo.Session, msg *discordgo.MessageCreate) {
		if msg.Author.ID == s.State.User.ID || msg.Content == "" {
			return
		}

		b.Mu.Lock()
		vs, exists := b.Sessions[msg.GuildID]
		b.Mu.Unlock()

		if !exists {
			return
		}

		if msg.ChannelID == vs.first.textch {
			select {
			case vs.first.queue <- msg.Content:
			default:
			}
		}
	})
}

func (b *Bot) handleJoin(ctx context.Context, _ *discordgo.Session, i *discordgo.InteractionCreate) {
	guildID := i.GuildID
	channelID := b.findUserVoiceChannel(guildID, i.Member.User.ID)
	if channelID == "" {
		b.respondEphemeral(i, "先にボイスチャンネルに参加してください！")
		return
	}

	b.Mu.Lock()
	defer b.Mu.Unlock()

	if _, exists := b.Sessions[guildID]; exists {
		b.respondEphemeral(i, "すでにこのサーバーのボイスチャンネルに接続しています。")
		return
	}

	vc, err := b.ChannelVoiceJoin(ctx, guildID, channelID, false, true)
	if err != nil {
		b.respondEphemeral(i, fmt.Sprintf("ボイスチャンネルへの接続に失敗しました: %v", err))
		return
	}

	enc, err := jtalk.NewOpusEncoder()
	if err != nil {
		vc.Disconnect(ctx)
		b.respondEphemeral(i, "Opusエンコーダーの初期化に失敗しました。")
		return
	}

	vs := &VoiceSession{
		vc:     vc,
		enc:    enc,
		queue:  make(chan string, 200),
		textch: i.ChannelID,
	}

	vsctx, cancel := context.WithCancel(context.Background())

	go vs.run(vsctx, b.Pool)

	b.Sessions[guildID] = pair[*VoiceSession, context.CancelFunc]{vs, cancel}
	b.respondEphemeral(i, fmt.Sprintf("接続しました！このチャンネル (<#%s>) の発言を読み上げます。", i.ChannelID))
}

func (b *Bot) handleLeave(ctx context.Context, _ *discordgo.Session, i *discordgo.InteractionCreate) {
	b.Mu.Lock()
	defer b.Mu.Unlock()

	vs, exists := b.Sessions[i.GuildID]
	if !exists {
		b.respondEphemeral(i, "ボイスチャンネルに参加していません。")
		return
	}

	vs.second()
	close(vs.first.queue)
	vs.first.vc.Disconnect(ctx)
	delete(b.Sessions, i.GuildID)

	b.respondEphemeral(i, "ボイスチャンネルから切断しました。")
}

func (b *Bot) handleCredit(ctx context.Context, _ *discordgo.Session, i *discordgo.InteractionCreate) {
	credits := []string{
		"Voice synthesize: [Open JTalk](http://hts.sp.nitech.ac.jp/)",
		"Voices: [tohoku-f01-*](https://github.com/icn-lab/htsvoice-tohoku-f01)",
		"        [NIT ATR503 M001](http://open-jtalk.sourceforge.net/)",
		"        [mei](http://www.mmdagent.jp/)",
	}
	b.respondEphemeral(i, strings.Join(credits, "\n"))
}

func (b *Bot) findUserVoiceChannel(guildID, userID string) string {
	guild, err := b.State.Guild(guildID)
	if err != nil {
		return ""
	}
	for _, vs := range guild.VoiceStates {
		if vs.UserID == userID {
			return vs.ChannelID
		}
	}
	return ""
}

func (b *Bot) respondEphemeral(i *discordgo.InteractionCreate, msg string) {
	b.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: msg,
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}

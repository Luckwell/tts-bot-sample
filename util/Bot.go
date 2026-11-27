package util

import (
	"context"
	"sync"

	"github.com/bwmarrin/discordgo"
)

type pair[T, U any] struct {
	first  T
	second U
}

type Bot struct {
	*discordgo.Session
	Dict     *Trie
	Pool     *Pool
	Sessions map[string]pair[*VoiceSession, context.CancelFunc]
	Mu       sync.Mutex
}

func NewBot(token string, pool *Pool) (*Bot, error) {
	sess, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, err
	}
	dict := NewTrie()
	// Intialization of dictionary
	return &Bot{
		Session:  sess,
		Dict:     dict,
		Pool:     pool,
		Sessions: make(map[string]pair[*VoiceSession, context.CancelFunc]),
	}, nil
}

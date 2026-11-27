package util

import (
	"context"
	"ttsbot/jtalk"

	"github.com/bwmarrin/discordgo"
)

type Pool struct {
	ch chan *jtalk.Engine
}

func NewPool(n int, dic string, voice string) (*Pool, error) {
	p := &Pool{ch: make(chan *jtalk.Engine, n)}
	for i := 0; i < n; i++ {
		e, err := jtalk.New(dic, voice)
		if err != nil {
			p.Close()
			return nil, err
		}
		p.ch <- e
	}
	return p, nil
}

func (p *Pool) Synthesize(ctx context.Context, text string) ([]int16, error) {
	select {
	case e := <-p.ch:
		defer func() { p.ch <- e }()
		return e.Synthesize(nil, text)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (p *Pool) Close() {
	for {
		select {
		case e := <-p.ch:
			e.Close()
		default:
			return
		}
	}
}

type VoiceSession struct {
	vc     *discordgo.VoiceConnection
	enc    *jtalk.OpusEncoder
	queue  chan string
	textch string
}

func (s *VoiceSession) run(ctx context.Context, pool *Pool) {
	for {
		select {
		case text := <-s.queue:
			pcm, err := pool.Synthesize(ctx, text)
			if err != nil || len(pcm) == 0 {
				continue
			}
			_ = s.vc.Speaking(true)
			_ = s.enc.Encode(pcm, func(p []byte) error {
				s.vc.OpusSend <- append([]byte(nil), p...)
				return nil
			})
			_ = s.vc.Speaking(false)
		case <-ctx.Done():
			return
		}
	}
}

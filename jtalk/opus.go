package jtalk

import (
	"errors"
	"sync"

	"github.com/hraban/opus"
)

const (
	OpusRate     = 48000
	FrameSamples = 960
	MaxPacket    = 1275
)

type OpusEncoder struct {
	mu     sync.Mutex
	enc    *opus.Encoder
	stereo [FrameSamples * 2]int16
	pkt    [MaxPacket]byte
}

func NewOpusEncoder() (*OpusEncoder, error) {
	enc, err := opus.NewEncoder(OpusRate, 2, opus.AppVoIP)
	if err != nil {
		return nil, err
	}
	if err := enc.SetBitrate(48000); err != nil {
		return nil, err
	}
	return &OpusEncoder{enc: enc}, err
}

func (e *OpusEncoder) Encode(pcm []int16, fn func(p []byte) error) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	for off := 0; off < len(pcm); off += FrameSamples {
		for i := 0; i < FrameSamples; i++ {
			var s int16
			if off+i < len(pcm) {
				s = pcm[off+i]
			}
			e.stereo[2*i] = s
			e.stereo[2*i+1] = s
		}
		n, err := e.enc.Encode(e.stereo[:], e.pkt[:])
		if err != nil {
			return err
		}
		if err := fn(e.pkt[:n]); err != nil {
			return err
		}
	}
	return nil
}

func (e *Engine) CheckOpusRate() error {
	if e.Rate != OpusRate {
		return errors.New("jtalk: voice sample rate is not 48,000Hz; resample first")
	}
	return nil
}

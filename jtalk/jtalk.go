package jtalk

/*
#cgo CFLAGS: -O2 -I${SRCDIR}/../hts_engine_API-1.10/include -I${SRCDIR}/../open_jtalk-1.11/text2mecab -I${SRCDIR}/../open_jtalk-1.11/mecab/src -I${SRCDIR}/../open_jtalk-1.11/mecab2njd -I${SRCDIR}/../open_jtalk-1.11/njd -I${SRCDIR}/../open_jtalk-1.11/njd_set_pronunciation -I${SRCDIR}/../open_jtalk-1.11/njd_set_digit -I${SRCDIR}/../open_jtalk-1.11/njd_set_accent_phrase -I${SRCDIR}/../open_jtalk-1.11/njd_set_accent_type -I${SRCDIR}/../open_jtalk-1.11/njd_set_unvoiced_vowel -I${SRCDIR}/../open_jtalk-1.11/njd_set_long_vowel -I${SRCDIR}/../open_jtalk-1.11/njd2jpcommon -I${SRCDIR}/../open_jtalk-1.11/jpcommon
#cgo LDFLAGS: -L${SRCDIR}/../open_jtalk-1.11/text2mecab -L${SRCDIR}/../open_jtalk-1.11/mecab/src -L${SRCDIR}/../open_jtalk-1.11/mecab2njd -L${SRCDIR}/../open_jtalk-1.11/njd -L${SRCDIR}/../open_jtalk-1.11/njd_set_pronunciation -L${SRCDIR}/../open_jtalk-1.11/njd_set_digit -L${SRCDIR}/../open_jtalk-1.11/njd_set_accent_phrase -L${SRCDIR}/../open_jtalk-1.11/njd_set_accent_type -L${SRCDIR}/../open_jtalk-1.11/njd_set_unvoiced_vowel -L${SRCDIR}/../open_jtalk-1.11/njd_set_long_vowel -L${SRCDIR}/../open_jtalk-1.11/njd2jpcommon -L${SRCDIR}/../open_jtalk-1.11/jpcommon -L${SRCDIR}/../hts_engine_API-1.10/lib -ltext2mecab -lmecab -lmecab2njd -lnjd -lnjd_set_pronunciation -lnjd_set_digit -lnjd_set_accent_phrase -lnjd_set_accent_type -lnjd_set_unvoiced_vowel -lnjd_set_long_vowel -lnjd2jpcommon -ljpcommon -lHTSEngine -lstdc++ -lm
#include <stdint.h>
#include <stdlib.h>
#include "jt.h"
*/
import "C"

import (
	"errors"
	"strings"
	"sync"
	"unsafe"
)

type Engine struct {
	mu   sync.Mutex
	h    *C.jt_t
	Rate int
}

func New(dicDir, voicePath string) (*Engine, error) {
	cd, cv := C.CString(dicDir), C.CString(voicePath)
	defer C.free(unsafe.Pointer(cd))
	defer C.free(unsafe.Pointer(cv))

	h := C.jt_new(cd, cv)
	if h == nil {
		return nil, errors.New("jtalk: failed to load dictionary or voice")
	}
	return &Engine{h: h, Rate: int(C.jt_rate(h))}, nil
}

// Synthesize reuses dst and returns mono PCM samples in int16 format.
func (e *Engine) Synthesize(dst []int16, text string) ([]int16, error) {
	if strings.IndexByte(text, 0) >= 0 {
		return dst[:0], errors.New("jtalk: text contains NUL byte")
	}

	// The C API reads a NUL-terminated string. The buffer contains no Go pointers.
	b := make([]byte, len(text)+1)
	copy(b, text)

	e.mu.Lock()
	defer e.mu.Unlock()
	if e.h == nil {
		return dst[:0], errors.New("jtalk: engine is closed")
	}

	var pcm *C.int16_t
	var n C.size_t
	if C.jt_synth(e.h, (*C.char)(unsafe.Pointer(&b[0])), &pcm, &n) != 0 {
		return dst[:0], errors.New("jtalk: synthesis failed")
	}
	if n == 0 {
		return dst[:0], nil
	}
	if pcm == nil || uint64(n) > uint64(^uint(0)>>1) {
		return dst[:0], errors.New("jtalk: invalid PCM buffer")
	}

	src := unsafe.Slice((*int16)(unsafe.Pointer(pcm)), int(n))
	return append(dst[:0], src...), nil
}

func (e *Engine) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.h != nil {
		C.jt_close(e.h)
		e.h = nil
	}
}

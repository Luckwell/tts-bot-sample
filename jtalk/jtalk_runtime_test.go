package jtalk

import (
	"bufio"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/hraban/opus"
)

const (
	dicName   = "open_jtalk_dic_utf_8-1.11"
	voiceDir  = "hts_voice_nitech_jp_atr503_m001-1.05"
	voiceName = "nitech_jp_atr503_m001.htsvoice"
)

func paths() (string, string) {
	root := filepath.Join("..")
	return filepath.Join(root, dicName), filepath.Join(root, voiceDir, voiceName)
}

var shared *Engine

func TestMain(m *testing.M) {
	dic, voice := paths()
	var err error
	shared, err = New(dic, voice)
	if err != nil {
		println("setup failed:", err.Error())
		os.Exit(1)
	}
	code := m.Run()
	shared.Close()
	os.Exit(code)
}

// ---- helpers ----

func stats(pcm []int16) (rms float64, peak int, clipped int) {
	var sum float64
	for _, s := range pcm {
		v := int(s)
		sum += float64(v) * float64(v)
		if v < 0 {
			v = -v
		}
		if v > peak {
			peak = v
		}
		if s == math.MaxInt16 || s == math.MinInt16 {
			clipped++
		}
	}
	return math.Sqrt(sum / float64(len(pcm))), peak, clipped
}

func equal(a, b []int16) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func synth(t testing.TB, text string) []int16 {
	t.Helper()
	pcm, err := shared.Synthesize(nil, text)
	if err != nil {
		t.Fatalf("Synthesize(%q): %v", text, err)
	}
	return pcm
}

func rssKB() int {
	b, err := os.ReadFile("/proc/self/statm")
	if err != nil {
		return -1
	}
	f := strings.Fields(string(b))
	pages, _ := strconv.Atoi(f[1])
	return pages * os.Getpagesize() / 1024
}

// ---- tests ----

func TestSampleRate(t *testing.T) {
	if shared.Rate < 8000 || shared.Rate > 96000 {
		t.Fatalf("suspicious sample rate: %d", shared.Rate)
	}
	t.Logf("sample rate: %d Hz", shared.Rate)
}

func TestAudioIsSane(t *testing.T) {
	pcm := synth(t, "こんにちは。")
	dur := float64(len(pcm)) / float64(shared.Rate)
	if dur < 0.3 || dur > 5 {
		t.Fatalf("duration out of range: %.2fs (%d samples)", dur, len(pcm))
	}
	rms, peak, clipped := stats(pcm)
	t.Logf("dur=%.2fs rms=%.0f peak=%d clipped=%d", dur, rms, peak, clipped)
	if rms < 100 || peak < 1000 {
		t.Fatalf("audio is (almost) silent: rms=%.0f peak=%d", rms, peak)
	}
	if float64(clipped)/float64(len(pcm)) > 0.001 {
		t.Fatalf("too many clipped samples: %d/%d (型変換/スケールの誤り?)", clipped, len(pcm))
	}
	dumpWAV(t, "hello.wav", pcm)
}

func TestLongerTextIsLonger(t *testing.T) {
	short := synth(t, "こんにちは。")
	long := synth(t, "今日はとても良い天気ですね。散歩に出かけましょう。")
	if len(long) < 2*len(short) {
		t.Fatalf("long text not proportionally longer: short=%d long=%d", len(short), len(long))
	}
}

func TestDeterministic(t *testing.T) {
	a := synth(t, "こんにちは。")
	b := synth(t, "こんにちは。")
	if !equal(a, b) {
		t.Fatalf("same input gave different output (len %d vs %d)", len(a), len(b))
	}
}

func TestNoStateLeak(t *testing.T) {
	a1 := synth(t, "こんにちは。")
	_ = synth(t, "さようなら、また明日会いましょう。")
	a2 := synth(t, "こんにちは。")
	if !equal(a1, a2) {
		t.Fatal("output changed after synthesizing another text: internal state not refreshed")
	}
}

func TestDstReuse(t *testing.T) {
	first := synth(t, "こんにちは。")
	buf := make([]int16, 0, len(first)*2)
	out, err := shared.Synthesize(buf, "こんにちは。")
	if err != nil {
		t.Fatal(err)
	}
	if len(out) == 0 || &out[0] != &buf[:1][0] {
		t.Fatal("dst capacity was not reused")
	}
	if !equal(out, first) {
		t.Fatal("result differs when dst is reused")
	}
}

func TestEmptyAndSymbolOnly(t *testing.T) {
	for _, s := range []string{"", " ", "。", "、、、", "!?"} {
		pcm, err := shared.Synthesize(nil, s)
		if err != nil {
			t.Errorf("%q: unexpected error: %v", s, err)
			continue
		}
		t.Logf("%q -> %d samples", s, len(pcm))
	}
	// 空入力の後でも通常合成できる
	if len(synth(t, "こんにちは。")) == 0 {
		t.Fatal("engine unusable after empty input")
	}
}

func TestNULRejected(t *testing.T) {
	if _, err := shared.Synthesize(nil, "こん\x00にちは"); err == nil {
		t.Fatal("NUL byte should be rejected")
	}
}

func TestConcurrent(t *testing.T) {
	want := synth(t, "こんにちは。")
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var buf []int16
			for i := 0; i < 10; i++ {
				var err error
				buf, err = shared.Synthesize(buf, "こんにちは。")
				if err != nil {
					t.Error(err)
					return
				}
				if !equal(buf, want) {
					t.Error("concurrent result mismatch")
					return
				}
			}
		}()
	}
	wg.Wait()
}

func TestNoMemoryLeak(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("needs /proc")
	}
	var buf []int16
	run := func(n int) {
		for i := 0; i < n; i++ {
			buf, _ = shared.Synthesize(buf, "今日はとても良い天気ですね。")
		}
	}
	run(50) // ウォームアップ
	runtime.GC()
	before := rssKB()
	run(500)
	runtime.GC()
	after := rssKB()
	t.Logf("RSS: %d KB -> %d KB", before, after)
	if after-before > 20*1024 { // 20MB超の増加はリーク疑い
		t.Fatalf("RSS grew by %d KB over 500 syntheses", after-before)
	}
}

func TestCloseIsIdempotentAndSafe(t *testing.T) {
	dic, voice := paths()
	e, err := New(dic, voice)
	if err != nil {
		t.Fatal(err)
	}
	e.Close()
	e.Close() // 二重Closeでクラッシュしない
	if _, err := e.Synthesize(nil, "こんにちは。"); err == nil {
		t.Fatal("synthesis succeeded after Close")
	}
}

func TestNewWithBadPaths(t *testing.T) {
	if _, err := New("/nonexistent/dic", "/nonexistent/voice.htsvoice"); err == nil {
		t.Fatal("expected error for bad paths")
	}
}

func writeWAV(path string, pcm []int16, rate int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)

	dataLen := uint32(len(pcm) * 2)
	hdr := []any{
		[]byte("RIFF"), uint32(36) + dataLen, []byte("WAVE"),
		[]byte("fmt "), uint32(16), uint16(1), uint16(1), // PCM, mono
		uint32(rate), uint32(rate * 2), uint16(2), uint16(16),
		[]byte("data"), dataLen,
	}
	for _, v := range hdr {
		if err := binary.Write(w, binary.LittleEndian, v); err != nil {
			return err
		}
	}
	if err := binary.Write(w, binary.LittleEndian, pcm); err != nil {
		return err
	}
	return w.Flush()
}

// ---- 耳で確認したいとき: JTALK_DUMP=1 go test ... で wav を出力 ----

func dumpWAV(t *testing.T, name string, pcm []int16) {
	if os.Getenv("JTALK_DUMP") == "" {
		return
	}
	if err := writeWAV(filepath.Join(t.TempDir(), name), pcm, shared.Rate); err != nil {
		t.Fatal(err)
	}
}

func BenchmarkSynthesize(b *testing.B) {
	var buf []int16
	b.ReportAllocs()
	for b.Loop() {
		buf, _ = shared.Synthesize(buf, "こんにちは。")
	}
}

func TestOpusRoundTrip(t *testing.T) {
	pcm := synth(t, "こんにちは。")
	enc, err := NewOpusEncoder()
	if err != nil {
		t.Fatal(err)
	}
	dec, err := opus.NewDecoder(OpusRate, 2)
	if err != nil {
		t.Fatal(err)
	}

	var out []int16
	frames := 0
	frame := make([]int16, FrameSamples*2)
	err = enc.Encode(pcm, func(p []byte) error {
		frames++
		n, err := dec.Decode(p, frame)
		if err != nil {
			return err
		}
		for i := 0; i < n; i++ {
			out = append(out, frame[2*i]) // 左チャンネル
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	want := (len(pcm) + FrameSamples - 1) / FrameSamples
	if frames != want {
		t.Fatalf("frames=%d want=%d", frames, want)
	}
	rin, _, _ := stats(pcm)
	rout, _, _ := stats(out)
	t.Logf("rms in=%.0f out=%.0f, %d packets", rin, rout, frames)
	if rout < rin*0.5 || rout > rin*1.5 {
		t.Fatalf("decoded energy differs too much")
	}
}

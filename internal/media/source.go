package media

import (
	"embed"
	"fmt"
)

//go:embed assets/jazz-pcmu.wav assets/jazz-pcma.wav
var assets embed.FS

var defaultCodecFiles = map[Codec]string{
	CodecPCMU: "assets/jazz-pcmu.wav",
	CodecPCMA: "assets/jazz-pcma.wav",
}

// Loader loads raw PCM audio data for a given Codec.
type Loader interface {
	Load(codec Codec) ([]byte, error)
}

// WavLoader loads PCM audio from embedded WAV assets keyed by Codec.
type WavLoader struct {
	files map[Codec]string
}

// NewDefaultLoader returns a WavLoader backed by the embedded assets.
func NewDefaultLoader() *WavLoader {
	return &WavLoader{files: defaultCodecFiles}
}

// Load reads and returns the raw PCM payload from the WAV asset mapped to codec.
func (w *WavLoader) Load(codec Codec) ([]byte, error) {
	name, ok := w.files[codec]
	if !ok {
		return nil, fmt.Errorf("no audio file configured for codec %q", codec)
	}
	return loadWAVFromFS(assets, name)
}

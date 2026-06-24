package media

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"log"
)

const (
	// SampleRate is the expected audio sample rate in Hz for all WAV assets.
	SampleRate = 8000
	riff       = "RIFF"
	wave       = "WAVE"
	data       = "data"
)

// loadWAVFromFS reads a WAV file from an fs.FS and returns its raw PCM payload.
func loadWAVFromFS(fsys fs.FS, name string) ([]byte, error) {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}
	data, err := readWAVData(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	log.Printf("wav: loaded %s — %d bytes (%.1fs)", name, len(data), float64(len(data))/SampleRate)
	return data, nil
}

// readWAVData walks RIFF chunks and returns the raw PCM payload from the "data" chunk.
func readWAVData(f io.ReadSeeker) ([]byte, error) {
	hdr := make([]byte, 12)
	if _, err := io.ReadFull(f, hdr); err != nil {
		return nil, err
	}
	if string(hdr[0:4]) != riff || string(hdr[8:12]) != wave {
		return nil, fmt.Errorf("not a WAV file")
	}

	chunk := make([]byte, 8)
	for {
		if _, err := io.ReadFull(f, chunk); err != nil {
			return nil, fmt.Errorf("data chunk not found")
		}
		size := binary.LittleEndian.Uint32(chunk[4:8])
		if string(chunk[0:4]) == data {
			payload := make([]byte, size)
			if _, err := io.ReadFull(f, payload); err != nil {
				return nil, err
			}
			return payload, nil
		}
		if _, err := f.Seek(int64(size), io.SeekCurrent); err != nil {
			return nil, err
		}
	}
}

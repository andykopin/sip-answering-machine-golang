package media

import (
	"bytes"
	"encoding/binary"
	"testing"
	"testing/fstest"
)

// makeWAVBytes builds a minimal valid WAV file in memory with the given payload.
func makeWAVBytes(payload []byte) []byte {
	var buf bytes.Buffer
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(4+8+len(payload)))
	buf.WriteString("WAVE")
	buf.WriteString("data")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(payload)))
	buf.Write(payload)
	return buf.Bytes()
}

// makeWAVWithFmtChunk builds a WAV file with a fmt chunk before the data chunk.
func makeWAVWithFmtChunk(payload []byte) []byte {
	fmtBody := make([]byte, 16)
	var buf bytes.Buffer
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(4+8+len(fmtBody)+8+len(payload)))
	buf.WriteString("WAVE")
	buf.WriteString("fmt ")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(fmtBody)))
	buf.Write(fmtBody)
	buf.WriteString("data")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(payload)))
	buf.Write(payload)
	return buf.Bytes()
}

// ---- readWAVData ----

func TestReadWAVData_Valid(t *testing.T) {
	payload := []byte{1, 2, 3, 4, 5}
	data, err := readWAVData(bytes.NewReader(makeWAVBytes(payload)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !bytes.Equal(data, payload) {
		t.Errorf("expected %v, got %v", payload, data)
	}
}

func TestReadWAVData_NonDataChunkSkipped(t *testing.T) {
	payload := []byte{10, 20, 30}
	data, err := readWAVData(bytes.NewReader(makeWAVWithFmtChunk(payload)))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !bytes.Equal(data, payload) {
		t.Errorf("expected %v, got %v", payload, data)
	}
}

func TestReadWAVData_NotWAV(t *testing.T) {
	_, err := readWAVData(bytes.NewReader([]byte("not a wav file content here!!")))
	if err == nil {
		t.Fatal("expected error for non-WAV data")
	}
}

func TestReadWAVData_TooShortHeader(t *testing.T) {
	_, err := readWAVData(bytes.NewReader([]byte("RIFF"))) // need 12 bytes
	if err == nil {
		t.Fatal("expected error for too-short header")
	}
}

func TestReadWAVData_DataChunkNotFound(t *testing.T) {
	// Valid RIFF/WAVE header but no chunks follow.
	var buf bytes.Buffer
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(4))
	buf.WriteString("WAVE")
	_, err := readWAVData(bytes.NewReader(buf.Bytes()))
	if err == nil {
		t.Fatal("expected error when data chunk is absent")
	}
}

func TestReadWAVData_TruncatedPayload(t *testing.T) {
	var buf bytes.Buffer
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(4+8+100))
	buf.WriteString("WAVE")
	buf.WriteString("data")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(100))
	buf.Write(make([]byte, 3)) // only 3 of the declared 100 bytes
	_, err := readWAVData(bytes.NewReader(buf.Bytes()))
	if err == nil {
		t.Fatal("expected error for truncated data payload")
	}
}

// ---- loadWAVFromFS ----

func TestLoadWAVFromFS_Valid(t *testing.T) {
	payload := []byte{5, 6, 7, 8}
	fsys := fstest.MapFS{
		"audio.wav": &fstest.MapFile{Data: makeWAVBytes(payload)},
	}
	data, err := loadWAVFromFS(fsys, "audio.wav")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !bytes.Equal(data, payload) {
		t.Errorf("expected %v, got %v", payload, data)
	}
}

func TestLoadWAVFromFS_FileNotFound(t *testing.T) {
	_, err := loadWAVFromFS(fstest.MapFS{}, "missing.wav")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestLoadWAVFromFS_InvalidWAV(t *testing.T) {
	fsys := fstest.MapFS{
		"bad.wav": &fstest.MapFile{Data: []byte("not a wav")},
	}
	_, err := loadWAVFromFS(fsys, "bad.wav")
	if err == nil {
		t.Fatal("expected error for invalid WAV content")
	}
}

// ---- WavLoader / NewDefaultLoader ----

func TestNewDefaultLoader_LoadPCMU(t *testing.T) {
	loader := NewDefaultLoader()
	data, err := loader.Load(CodecPCMU)
	if err != nil {
		t.Fatalf("unexpected error loading PCMU: %v", err)
	}
	if len(data) == 0 {
		t.Error("expected non-empty PCM data for PCMU")
	}
}

func TestNewDefaultLoader_LoadPCMA(t *testing.T) {
	loader := NewDefaultLoader()
	data, err := loader.Load(CodecPCMA)
	if err != nil {
		t.Fatalf("unexpected error loading PCMA: %v", err)
	}
	if len(data) == 0 {
		t.Error("expected non-empty PCM data for PCMA")
	}
}

func TestWavLoader_Load_UnknownCodec(t *testing.T) {
	loader := &WavLoader{files: map[Codec]string{}}
	_, err := loader.Load(CodecPCMU)
	if err == nil {
		t.Fatal("expected error for codec with no configured file")
	}
}

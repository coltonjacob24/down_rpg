package audio

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

func loadWAV(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	header := make([]byte, 12)
	if _, err := io.ReadFull(file, header); err != nil {
		return nil, err
	}

	if string(header[:4]) != "RIFF" ||
		string(header[8:12]) != "WAVE" {
		return nil, fmt.Errorf("%s: not a RIFF/WAVE file", path)
	}

	var format uint16
	var channelCount uint16
	var rate uint32
	var bits uint16
	var pcm []byte

	for {
		chunk := make([]byte, 8)

		if _, err := io.ReadFull(file, chunk); err != nil {
			break
		}

		size := binary.LittleEndian.Uint32(chunk[4:])

		switch string(chunk[:4]) {
		case "fmt ":
			if size < 16 {
				return nil, ErrUnsupportedWAV
			}

			data := make([]byte, size)

			if _, err := io.ReadFull(file, data); err != nil {
				return nil, err
			}

			format = binary.LittleEndian.Uint16(data[0:2])
			channelCount = binary.LittleEndian.Uint16(data[2:4])
			rate = binary.LittleEndian.Uint32(data[4:8])
			bits = binary.LittleEndian.Uint16(data[14:16])

		case "data":
			pcm = make([]byte, size)

			if _, err := io.ReadFull(file, pcm); err != nil {
				return nil, err
			}

		default:
			if _, err := io.CopyN(io.Discard, file, int64(size)); err != nil {
				return nil, err
			}
		}

		// WAV chunks are padded to even byte boundaries.
		if size%2 == 1 {
			_, _ = file.Seek(1, io.SeekCurrent)
		}

		if len(pcm) > 0 && format != 0 {
			break
		}
	}

	if format != 1 ||
		bits != 16 ||
		rate != sampleRate ||
		(channelCount != 1 && channelCount != 2) ||
		len(pcm) == 0 {
		return nil, ErrUnsupportedWAV
	}

	// Stereo files can be used directly.
	if channelCount == 2 {
		return pcm, nil
	}

	// Duplicate each mono sample into left and right channels.
	stereo := make([]byte, len(pcm)*2)

	for i := 0; i+1 < len(pcm); i += 2 {
		stereo[i*2] = pcm[i]
		stereo[i*2+1] = pcm[i+1]
		stereo[i*2+2] = pcm[i]
		stereo[i*2+3] = pcm[i+1]
	}

	return stereo, nil
}

// loopReader continuously repeats PCM data.
type loopReader struct {
	data []byte
	pos  int
}

func (r *loopReader) Read(p []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, io.EOF
	}

	written := 0

	for written < len(p) {
		n := copy(p[written:], r.data[r.pos:])

		written += n
		r.pos += n

		if r.pos >= len(r.data) {
			r.pos = 0
		}
	}

	return written, nil
}

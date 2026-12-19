package transport

import (
	"encoding/binary"
	"fmt"
	"io"
	"time"

	"github.com/jamp/jampD/pkg/protocol"
)

// FrameWriter пишет бинарные кадры в поток
type FrameWriter struct {
	w io.Writer
}

// FrameReader читает бинарные кадры из потока
type FrameReader struct {
	r io.Reader
}

// NewFrameWriter создаёт writer для бинарных кадров
func NewFrameWriter(w io.Writer) *FrameWriter {
	return &FrameWriter{w: w}
}

// NewFrameReader создаёт reader для бинарных кадров
func NewFrameReader(r io.Reader) *FrameReader {
	return &FrameReader{r: r}
}

// WriteFrame пишет кадр: [2 bytes big-endian length][packet]
// Длина включает все байты после заголовка.
// Пример: len=256 → [0x01, 0x00][packet]
func (fw *FrameWriter) WriteFrame(data []byte) error {
	if len(data) > protocol.MaxFrameSize {
		return fmt.Errorf("frame too large: %d > %d", len(data), protocol.MaxFrameSize)
	}

	// Заголовок: 2 байта big-endian length
	header := make([]byte, protocol.FramingHeaderSize)
	binary.BigEndian.PutUint16(header, uint16(len(data)))

	// Пишем заголовок + данные
	if _, err := fw.w.Write(header); err != nil {
		return fmt.Errorf("write frame header: %w", err)
	}
	if _, err := fw.w.Write(data); err != nil {
		return fmt.Errorf("write frame data: %w", err)
	}

	return nil
}

// ReadFrame читает кадр: [2 bytes big-endian length][packet]
func (fr *FrameReader) ReadFrame() ([]byte, error) {
	// Читаем заголовок (2 байта)
	header := make([]byte, protocol.FramingHeaderSize)
	if _, err := io.ReadFull(fr.r, header); err != nil {
		return nil, fmt.Errorf("read frame header: %w", err)
	}

	// Парсим длину
	length := binary.BigEndian.Uint16(header)
	if length == 0 {
		return nil, fmt.Errorf("zero-length frame")
	}
	if int(length) > protocol.MaxFrameSize {
		return nil, fmt.Errorf("frame too large: %d", length)
	}

	// Читаем данные
	data := make([]byte, length)
	if _, err := io.ReadFull(fr.r, data); err != nil {
		return nil, fmt.Errorf("read frame data: %w", err)
	}

	return data, nil
}

// ReadFrameTimeout читает кадр с таймаутом
func (fr *FrameReader) ReadFrameTimeout(timeout time.Duration) ([]byte, error) {
	// В реализации — net.Conn.SetReadDeadline
	// Для v0.1 — заглушка
	return fr.ReadFrame()
}

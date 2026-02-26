package framing

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"math/big"
)

var (
	ErrFrameTooShort        = errors.New("frame too short")
	ErrInvalidPaddingLength = errors.New("invalid padding length")
	ErrInvalidFrameLength   = errors.New("invalid frame length")
)

// EncodeFrame builds a frame with a random padding length (0–255 bytes).
// Frame format: [2-byte Padding Length][2-byte Payload Length][Payload][Padding].
func EncodeFrame(payload []byte) []byte {
	// Random padding length between 0 and 255 inclusive.
	padLenBig, _ := rand.Int(rand.Reader, big.NewInt(256))
	padLen := uint16(padLenBig.Int64())

	// Header: 4 bytes.
	header := make([]byte, 4)
	binary.BigEndian.PutUint16(header[0:2], padLen)
	binary.BigEndian.PutUint16(header[2:4], uint16(len(payload)))

	// Random padding bytes.
	padding := make([]byte, padLen)
	_, _ = rand.Read(padding)

	// Assemble frame.
	frame := make([]byte, 0, 4+len(payload)+int(padLen))
	frame = append(frame, header...)
	frame = append(frame, payload...)
	frame = append(frame, padding...)

	return frame
}

// DecodeFrame parses a frame and returns the original payload.
// It validates the frame length and padding length.
func DecodeFrame(frame []byte) ([]byte, error) {
	if len(frame) < 4 {
		return nil, ErrFrameTooShort
	}

	padLen := binary.BigEndian.Uint16(frame[0:2])
	if padLen > 255 {
		return nil, ErrInvalidPaddingLength
	}
	payloadLen := binary.BigEndian.Uint16(frame[2:4])

	expectedLen := 4 + int(payloadLen) + int(padLen)
	if len(frame) != expectedLen {
		return nil, ErrInvalidFrameLength
	}

	payload := make([]byte, payloadLen)
	copy(payload, frame[4:4+payloadLen])

	return payload, nil
}

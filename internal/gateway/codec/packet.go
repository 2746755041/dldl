package codec

import (
	"fmt"
	"io"

	"dldlserver/internal/gateway/router"
)

func ReadPacket(r io.Reader) (router.Packet, error) {
	frameLen, _, err := readFrameLength(r)
	if err != nil {
		return router.Packet{}, err
	}
	if frameLen < 3 {
		return router.Packet{}, fmt.Errorf("invalid frame length: %d", frameLen)
	}

	frame := make([]byte, frameLen)
	if _, err := io.ReadFull(r, frame); err != nil {
		return router.Packet{}, err
	}

	reader := NewReader(frame)
	if _, err := reader.ReadInt(); err != nil {
		return router.Packet{}, err
	}
	mid, err := reader.ReadShort()
	if err != nil {
		return router.Packet{}, err
	}

	return router.Packet{
		Mid:  router.Mid(mid),
		Body: append([]byte(nil), reader.Bytes()...),
	}, nil
}

func WritePacket(w io.Writer, packet router.Packet) error {
	body := NewWriter(len(packet.Body) + 16)
	body.WriteInt(0)
	body.WriteShort(int16(packet.Mid))
	body.WriteRaw(packet.Body)

	frame := NewWriter(body.Len() + 8)
	frame.WriteInt(int32(body.Len()))
	frame.WriteRaw(body.Bytes())

	_, err := w.Write(frame.Bytes())
	return err
}

func readFrameLength(r io.Reader) (int, int, error) {
	var value uint64
	var shift uint
	var read int
	for i := 0; i < 5; i++ {
		var raw [1]byte
		if _, err := io.ReadFull(r, raw[:]); err != nil {
			return 0, read, err
		}
		read++
		value |= uint64(raw[0]&0x7f) << shift
		if raw[0] < 0x80 {
			return int(decodeZigZag32(uint32(value))), read, nil
		}
		shift += 7
	}
	return 0, read, fmt.Errorf("frame length varint overflow")
}

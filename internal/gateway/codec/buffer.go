package codec

import (
	"encoding/binary"
	"fmt"
)

type Reader struct {
	buf []byte
	pos int
}

func NewReader(buf []byte) *Reader {
	return &Reader{buf: buf}
}

func (r *Reader) Remaining() int {
	return len(r.buf) - r.pos
}

func (r *Reader) Bytes() []byte {
	return r.buf[r.pos:]
}

func (r *Reader) ReadByte() (byte, error) {
	if r.pos >= len(r.buf) {
		return 0, fmt.Errorf("buffer underflow")
	}
	value := r.buf[r.pos]
	r.pos++
	return value, nil
}

func (r *Reader) ReadBool() (bool, error) {
	value, err := r.ReadByte()
	if err != nil {
		return false, err
	}
	return value == 1, nil
}

func (r *Reader) ReadShort() (int16, error) {
	if r.Remaining() < 2 {
		return 0, fmt.Errorf("buffer underflow")
	}
	value := int16(binary.BigEndian.Uint16(r.buf[r.pos:]))
	r.pos += 2
	return value, nil
}

func (r *Reader) ReadUShort() (uint16, error) {
	if r.Remaining() < 2 {
		return 0, fmt.Errorf("buffer underflow")
	}
	value := binary.BigEndian.Uint16(r.buf[r.pos:])
	r.pos += 2
	return value, nil
}

func (r *Reader) ReadInt() (int32, error) {
	value, err := r.readVarint()
	if err != nil {
		return 0, err
	}
	return decodeZigZag32(uint32(value)), nil
}

func (r *Reader) ReadLong() (int64, error) {
	value, err := r.readVarint()
	if err != nil {
		return 0, err
	}
	return decodeZigZag64(value), nil
}

func (r *Reader) ReadString() (string, error) {
	size, err := r.ReadInt()
	if err != nil {
		return "", err
	}
	if size < 0 {
		return "", fmt.Errorf("invalid string size: %d", size)
	}
	if r.Remaining() < int(size) {
		return "", fmt.Errorf("buffer underflow")
	}
	value := string(r.buf[r.pos : r.pos+int(size)])
	r.pos += int(size)
	return value, nil
}

func (r *Reader) ReadStringList() ([]string, error) {
	size, err := r.readTypedListHeader(-18)
	if err != nil {
		return nil, err
	}
	values := make([]string, 0, size)
	for i := 0; i < size; i++ {
		value, err := r.ReadString()
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, nil
}

func (r *Reader) ReadPlainStringList() ([]string, error) {
	size, err := r.ReadInt()
	if err != nil {
		return nil, err
	}
	if size < 0 {
		return nil, fmt.Errorf("invalid string list size: %d", size)
	}
	values := make([]string, 0, int(size))
	for i := 0; i < int(size); i++ {
		value, err := r.ReadString()
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, nil
}

func (r *Reader) ReadTypedStringList() ([]string, error) {
	return r.ReadStringList()
}

func (r *Reader) ReadIntList() ([]int32, error) {
	size, err := r.readTypedListHeader(-14)
	if err != nil {
		return nil, err
	}
	values := make([]int32, 0, size)
	for i := 0; i < size; i++ {
		value, err := r.ReadInt()
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, nil
}

func (r *Reader) ReadPlainIntList() ([]int32, error) {
	size, err := r.ReadInt()
	if err != nil {
		return nil, err
	}
	if size < 0 {
		return nil, fmt.Errorf("invalid int list size: %d", size)
	}
	values := make([]int32, 0, int(size))
	for i := 0; i < int(size); i++ {
		value, err := r.ReadInt()
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, nil
}

func (r *Reader) ReadTypedIntList() ([]int32, error) {
	return r.ReadIntList()
}

func (r *Reader) ReadLongList() ([]int64, error) {
	size, err := r.readTypedListHeader(-15)
	if err != nil {
		return nil, err
	}
	values := make([]int64, 0, size)
	for i := 0; i < size; i++ {
		value, err := r.ReadLong()
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, nil
}

func (r *Reader) ReadPlainLongList() ([]int64, error) {
	size, err := r.ReadInt()
	if err != nil {
		return nil, err
	}
	if size < 0 {
		return nil, fmt.Errorf("invalid long list size: %d", size)
	}
	values := make([]int64, 0, int(size))
	for i := 0; i < int(size); i++ {
		value, err := r.ReadLong()
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, nil
}

func (r *Reader) ReadTypedLongList() ([]int64, error) {
	return r.ReadLongList()
}

func (r *Reader) readTypedListHeader(expectedType int16) (int, error) {
	header, err := r.ReadShort()
	if err != nil {
		return 0, err
	}
	if header == -1 {
		return 0, nil
	}
	if header != -22 {
		return 0, fmt.Errorf("unexpected typed list header: %d", header)
	}
	size, err := r.ReadInt()
	if err != nil {
		return 0, err
	}
	if size < 0 {
		return 0, fmt.Errorf("invalid typed list size: %d", size)
	}
	if size == 0 {
		return 0, nil
	}
	mode, err := r.ReadByte()
	if err != nil {
		return 0, err
	}
	if mode != 1 {
		return 0, fmt.Errorf("unexpected typed list mode: %d", mode)
	}
	typeID, err := r.ReadShort()
	if err != nil {
		return 0, err
	}
	if typeID != expectedType {
		return 0, fmt.Errorf("unexpected typed list element type: %d", typeID)
	}
	return int(size), nil
}

func (r *Reader) readVarint() (uint64, error) {
	var value uint64
	var shift uint
	for i := 0; i < 10; i++ {
		b, err := r.ReadByte()
		if err != nil {
			return 0, err
		}
		value |= uint64(b&0x7f) << shift
		if b < 0x80 {
			return value, nil
		}
		shift += 7
	}
	return 0, fmt.Errorf("varint overflow")
}

type Writer struct {
	buf []byte
}

func NewWriter(capacity int) *Writer {
	if capacity < 0 {
		capacity = 0
	}
	return &Writer{buf: make([]byte, 0, capacity)}
}

func (w *Writer) Bytes() []byte {
	return w.buf
}

func (w *Writer) Len() int {
	return len(w.buf)
}

func (w *Writer) WriteRaw(value []byte) {
	w.buf = append(w.buf, value...)
}

func (w *Writer) WriteByte(value byte) {
	w.buf = append(w.buf, value)
}

func (w *Writer) WriteBool(value bool) {
	if value {
		w.WriteByte(1)
		return
	}
	w.WriteByte(0)
}

func (w *Writer) WriteShort(value int16) {
	var raw [2]byte
	binary.BigEndian.PutUint16(raw[:], uint16(value))
	w.buf = append(w.buf, raw[:]...)
}

func (w *Writer) WriteUShort(value uint16) {
	var raw [2]byte
	binary.BigEndian.PutUint16(raw[:], value)
	w.buf = append(w.buf, raw[:]...)
}

func (w *Writer) WriteInt(value int32) {
	w.writeVarint(encodeZigZag32(value))
}

func (w *Writer) WriteLong(value int64) {
	w.writeVarint(encodeZigZag64(value))
}

func (w *Writer) WriteString(value string) {
	w.WriteInt(int32(len(value)))
	w.WriteRaw([]byte(value))
}

func (w *Writer) WriteStringList(values []string) {
	w.writeTypedListHeader(-18, len(values))
	for _, value := range values {
		w.WriteString(value)
	}
}

func (w *Writer) WriteIntList(values []int32) {
	w.writeTypedListHeader(-14, len(values))
	for _, value := range values {
		w.WriteInt(value)
	}
}

func (w *Writer) WriteLongList(values []int64) {
	w.writeTypedListHeader(-15, len(values))
	for _, value := range values {
		w.WriteLong(value)
	}
}

func (w *Writer) WriteTypedLongList(values []int64) {
	w.WriteLongList(values)
}

func (w *Writer) WriteNilStringList() {
	w.WriteShort(-1)
}

func (w *Writer) WriteNilIntList() {
	w.WriteShort(-1)
}

func (w *Writer) WriteNilLongList() {
	w.WriteShort(-1)
}

func (w *Writer) writeTypedListHeader(typeID int16, count int) {
	if count == 0 {
		w.WriteShort(-22)
		w.WriteInt(0)
		return
	}
	w.WriteShort(-22)
	w.WriteInt(int32(count))
	w.WriteByte(1)
	w.WriteShort(typeID)
}

func (w *Writer) writeVarint(value uint64) {
	for value >= 0x80 {
		w.buf = append(w.buf, byte(value)|0x80)
		value >>= 7
	}
	w.buf = append(w.buf, byte(value))
}

func encodeZigZag32(value int32) uint64 {
	return uint64(uint32(value<<1) ^ uint32(value>>31))
}

func encodeZigZag64(value int64) uint64 {
	return uint64(value<<1) ^ uint64(value>>63)
}

func decodeZigZag32(value uint32) int32 {
	return int32((value >> 1) ^ uint32(-(int32(value & 1))))
}

func decodeZigZag64(value uint64) int64 {
	return int64((value >> 1) ^ uint64(-(int64(value & 1))))
}

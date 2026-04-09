package markbin

import (
	"encoding/binary"
	"io"
)

// varIntEncode 编码变长整数
// 每字节使用 7 位数据位，最高位为继续位
func varIntEncode(w io.Writer, value uint64) (int, error) {
	if value == 0 {
		b := []byte{0}
		return w.Write(b)
	}

	var buf [5]byte
	n := 0

	for value > 0 {
		b := byte(value & 0x7f)
		value >>= 7
		if value > 0 {
			b |= 0x80 // 设置继续位
		}
		buf[n] = b
		n++
	}

	return w.Write(buf[:n])
}

// varIntDecode 解码变长整数
func varIntDecode(r io.Reader) (uint64, error) {
	var result uint64
	var shift uint = 0

	for {
		buf := make([]byte, 1)
		_, err := io.ReadFull(r, buf)
		if err != nil {
			return 0, err
		}

		b := buf[0]
		result |= uint64(b&0x7f) << shift

		if b&0x80 == 0 {
			break
		}

		shift += 7
		if shift > 35 { // 防止溢出
			return 0, ErrTruncatedData
		}
	}

	return result, nil
}

// VarIntEncode 公有的编码函数
func VarIntEncode(w io.Writer, value uint64) (int, error) {
	return varIntEncode(w, value)
}

// VarIntDecode 公有的解码函数
func VarIntDecode(r io.Reader) (uint64, error) {
	return varIntDecode(r)
}

// EncodeUint32 编码 uint32
func EncodeUint32(v uint32) []byte {
	buf := make([]byte, 4)
	binary.LittleEndian.PutUint32(buf, v)
	return buf
}

// DecodeUint32 解码 uint32
func DecodeUint32(b []byte) uint32 {
	return binary.LittleEndian.Uint32(b)
}

// EncodeUint64 编码 uint64
func EncodeUint64(v uint64) []byte {
	buf := make([]byte, 8)
	binary.LittleEndian.PutUint64(buf, v)
	return buf
}

// DecodeUint64 解码 uint64
func DecodeUint64(b []byte) uint64 {
	return binary.LittleEndian.Uint64(b)
}

package markbin

import "bytes"

// RLEEncode 游程编码
// 对重复字符进行压缩：4 个及以上重复字符编码为 [0xFF][count][char]
func RLEEncode(data []byte) []byte {
	if len(data) == 0 {
		return nil
	}

	var buf bytes.Buffer
	buf.Grow(len(data))

	i := 0
	for i < len(data) {
		char := data[i]
		count := 1

		// 计算重复字符数
		for i+count < len(data) && data[i+count] == char && count < 255 {
			count++
		}

		// 4 个及以上重复使用 RLE 编码
		if count >= 4 {
			buf.WriteByte(0xFF)
			buf.WriteByte(byte(count))
			buf.WriteByte(char)
		} else {
			// 直接输出
			for j := 0; j < count; j++ {
				buf.WriteByte(char)
			}
		}

		i += count
	}

	return buf.Bytes()
}

// RLEDecode 游程解码
func RLEDecode(data []byte) []byte {
	if len(data) == 0 {
		return nil
	}

	var buf bytes.Buffer

	i := 0
	for i < len(data) {
		if data[i] == 0xFF && i+2 < len(data) {
			// RLE 编码的字符
			count := int(data[i+1])
			char := data[i+2]
			for j := 0; j < count; j++ {
				buf.WriteByte(char)
			}
			i += 3
		} else {
			buf.WriteByte(data[i])
			i++
		}
	}

	return buf.Bytes()
}

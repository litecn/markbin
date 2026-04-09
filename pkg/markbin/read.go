package markbin

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"os"
)

// ReadConfig 读取配置
type ReadConfig struct {
	Password string
}

// Read 将二进制文件读取为 Markdown
func Read(inputPath string, config ReadConfig) ([]byte, error) {
	data, err := os.ReadFile(inputPath)
	if err != nil {
		return nil, err
	}

	if string(data[0:4]) != Magic {
		return nil, ErrInvalidMagic
	}

	version := binary.LittleEndian.Uint32(data[4:8])
	if version != Version {
		return nil, ErrVersionMismatch
	}

	flag := data[8]
	if flag&FlagEncrypted == 0 {
		dataLen := binary.LittleEndian.Uint32(data[9:13])
		return data[HeaderSize : HeaderSize+dataLen], nil
	}

	salt := data[22:38]
	nonce := data[38:50]

	key, err := DeriveKey(config.Password, salt)
	if err != nil {
		return nil, err
	}

	encryptedDataLen := binary.LittleEndian.Uint32(data[9:13])
	encryptedData := data[HeaderSize : HeaderSize+encryptedDataLen]

	plaintext, err := decryptData(key, encryptedData, nonce)
	if err != nil {
		return nil, ErrDecryptionFailed
	}

	return plaintext, nil
}

// decryptData 使用 AES-256-GCM 解密数据
func decryptData(key []byte, ciphertext []byte, nonce []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	return gcm.Open(nil, nonce, ciphertext, nil)
}

// Validate 验证二进制文件完整性
func Validate(inputPath string) (bool, error) {
	data, err := os.ReadFile(inputPath)
	if err != nil {
		return false, err
	}

	if string(data[0:4]) != Magic {
		return false, ErrInvalidMagic
	}

	version := binary.LittleEndian.Uint32(data[4:8])
	if version != Version {
		return false, ErrVersionMismatch
	}

	encryptedDataLen := binary.LittleEndian.Uint32(data[9:13])
	encryptedEnd := HeaderSize + encryptedDataLen
	summaryStart := encryptedEnd
	summaryEnd := summaryStart + 32
	storedSummary := data[summaryStart:summaryEnd]
	computedSummary := ComputeSHA256(data[HeaderSize : HeaderSize+encryptedDataLen])
	if string(storedSummary) != string(computedSummary) {
		return false, ErrChecksumMismatch
	}

	crcStart := summaryEnd
	crcEnd := crcStart + 4
	storedCRC := binary.LittleEndian.Uint32(data[crcStart:crcEnd])
	computedCRC := ComputeCRC32(data[HeaderSize : HeaderSize+encryptedDataLen])

	return storedCRC == computedCRC, nil
}

// DecryptFile 将二进制文件解密为 Markdown
func DecryptFile(inputPath, outputPath string, password string) error {
	plaintext, err := Read(inputPath, ReadConfig{Password: password})
	if err != nil {
		return err
	}

	return os.WriteFile(outputPath, plaintext, 0644)
}

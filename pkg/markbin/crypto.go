package markbin

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"hash/crc32"
	"io"
	"os"
)

const (
	Magic      = "MBN\x00"
	Version    = 1
	SaltSize   = 16
	NonceSize  = 12
	KeySize    = 32
	HeaderSize = 50
)

// Flag 文件标志位
const (
	FlagEncrypted  = 1 << 0
	FlagCompressed = 1 << 1
)

// CompileConfig 编译配置
type CompileConfig struct {
	Encrypt  bool   // 是否加密
	Password string // 加密密码
}

// Compile 将 Markdown 文件编译为二进制格式
func Compile(inputPath, outputPath string, config CompileConfig) error {
	markdownData, err := os.ReadFile(inputPath)
	if err != nil {
		return err
	}

	var encryptedData []byte
	var salt []byte
	var nonce []byte

	if config.Encrypt {
		var err error
		salt, err = GenerateSalt()
		if err != nil {
			return err
		}

		nonce, err = GenerateNonce()
		if err != nil {
			return err
		}

		key, err := DeriveKey(config.Password, salt)
		if err != nil {
			return err
		}

		encryptedData, err = Encrypt(key, markdownData, nonce)
		if err != nil {
			return err
		}
	} else {
		encryptedData = markdownData
	}

	summary := ComputeSHA256(encryptedData)
	fileCRC := ComputeCRC32(encryptedData)

	header := make([]byte, HeaderSize)
	copy(header[0:4], Magic)
	binary.LittleEndian.PutUint32(header[4:8], Version)
	header[8] = 0
	if config.Encrypt {
		header[8] |= FlagEncrypted
	}
	binary.LittleEndian.PutUint32(header[9:13], uint32(len(encryptedData)))
	header[13] = 0
	copy(header[14:22], make([]byte, 8))
	if config.Encrypt {
		copy(header[22:38], salt)
		copy(header[38:50], nonce)
	}

	outFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	_, err = outFile.Write(header)
	if err != nil {
		return err
	}

	_, err = outFile.Write(encryptedData)
	if err != nil {
		return err
	}

	_, err = outFile.Write(summary)
	if err != nil {
		return err
	}

	crcBytes := make([]byte, 4)
	binary.LittleEndian.PutUint32(crcBytes, fileCRC)
	_, err = outFile.Write(crcBytes)
	if err != nil {
		return err
	}

	return nil
}

// DecryptConfig 解密配置
type DecryptConfig struct {
	Password string
}

// Decrypt 将二进制文件解密为 Markdown
func Decrypt(inputPath, outputPath string, config DecryptConfig) error {
	data, err := os.ReadFile(inputPath)
	if err != nil {
		return err
	}

	if string(data[0:4]) != Magic {
		return ErrInvalidMagic
	}

	version := binary.LittleEndian.Uint32(data[4:8])
	if version != Version {
		return ErrVersionMismatch
	}

	flag := data[8]
	if flag&FlagEncrypted == 0 {
		encryptedData := data[HeaderSize : len(data)-36]
		return os.WriteFile(outputPath, encryptedData, 0644)
	}

	salt := data[22:38]
	nonce := data[38:50]

	key, err := DeriveKey(config.Password, salt)
	if err != nil {
		return err
	}

	encryptedData := data[HeaderSize : len(data)-36]
	plaintext, err := DecryptData(key, encryptedData, nonce)
	if err != nil {
		return ErrDecryptionFailed
	}

	return os.WriteFile(outputPath, plaintext, 0644)
}

// GenerateSalt 生成随机盐
func GenerateSalt() ([]byte, error) {
	salt := make([]byte, SaltSize)
	_, err := io.ReadFull(rand.Reader, salt)
	if err != nil {
		return nil, err
	}
	return salt, nil
}

// GenerateNonce 生成随机 nonce
func GenerateNonce() ([]byte, error) {
	nonce := make([]byte, NonceSize)
	_, err := io.ReadFull(rand.Reader, nonce)
	if err != nil {
		return nil, err
	}
	return nonce, nil
}

// DeriveKey 密钥派生
func DeriveKey(password string, salt []byte) ([]byte, error) {
	hash := sha256.Sum256(append([]byte(password), salt...))
	return hash[:KeySize], nil
}

// Encrypt 使用 AES-256-GCM 加密
func Encrypt(key []byte, plaintext []byte, nonce []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)
	return ciphertext, nil
}

// DecryptData 使用 AES-256-GCM 解密数据
func DecryptData(key []byte, ciphertext []byte, nonce []byte) ([]byte, error) {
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

// ComputeSHA256 计算 SHA256 摘要
func ComputeSHA256(data []byte) []byte {
	hash := sha256.Sum256(data)
	return hash[:]
}

// ComputeCRC32 计算 CRC32
func ComputeCRC32(data []byte) uint32 {
	return crc32.ChecksumIEEE(data)
}

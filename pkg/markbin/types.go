package markbin

import (
	"io"
	"os"
)

// Block 块结构（简化版，用于未来扩展）
type Block struct {
	Type     BlockType
	Level    uint8
	Data     []byte
	Position uint32
	Anchor   string
	Metadata []byte
	Checksum uint32
}

// BlockType 块类型
type BlockType uint8

const (
	BlockRaw      BlockType = 0x00
	BlockHeader   BlockType = 0x01
	BlockLine     BlockType = 0x02
	BlockList     BlockType = 0x03
	BlockCode     BlockType = 0x04
	BlockQuote    BlockType = 0x05
	BlockTable    BlockType = 0x06
	BlockLink     BlockType = 0x07
	BlockImg      BlockType = 0x08
	BlockRawText  BlockType = 0x10
	BlockMetadata BlockType = 0xFF
)

// WriterConfig 写入配置
type WriterConfig struct {
	Encrypt  bool   `json:"encrypt"`
	Password string `json:"password"`
	Compress bool   `json:"compress"`
}

// ReaderConfig 读取配置
type ReaderConfig struct {
	Password string `json:"password"`
}

// Writer 接口
type WriterInterface interface {
	WriteDocument(content string) error
	WriteMarkdownFile(path string) error
	Close() error
}

// Reader 接口
type ReaderInterface interface {
	ReadAll() []Block
	ReadBlock() (*Block, error)
	Seek(index int) error
	DecodeBlock(block *Block) (string, error)
	GetBlockSummary(index int) string
	Close() error
}

// StreamWriter 流式写入器
type StreamWriter interface {
	BeginDocument() error
	WriteBlock(t BlockType, data []byte, metadata []byte) error
	EndDocument() error
	Close() error
}

// StreamingReader 流式读取器
type StreamingReader interface {
	Next() (*Block, error)
	Skip(n int) error
	FindBlock(blockType BlockType) (*Block, error)
}

// Header 文件头结构
type Header struct {
	Version      uint32
	Flag         uint8
	BlockCount   uint32
	BlockSize    uint32
	ChecksumType ChecksumType
	Salt         []byte
	Nonce        []byte
	HeaderLen    uint32
	HeaderData   []byte
}

// ChecksumType 校验和类型
type ChecksumType uint8

const (
	ChecksumCRC32  ChecksumType = 0
	ChecksumSHA256 ChecksumType = 1
)

// Writer 写入器实现
type Writer struct {
	w      io.Writer
	config WriterConfig
	blocks []Block
	header Header
	salt   []byte
	key    []byte
	closed bool
}

// NewWriter 创建写入器
func NewWriter(w io.Writer, config WriterConfig) (*Writer, error) {
	if config.Encrypt && config.Password == "" {
		return nil, ErrInvalidPassword
	}

	var salt []byte
	var key []byte
	if config.Encrypt {
		var err error
		salt, err = GenerateSalt()
		if err != nil {
			return nil, err
		}
		key, err = DeriveKey(config.Password, salt)
		if err != nil {
			return nil, err
		}
	}

	return &Writer{
		w:      w,
		config: config,
		salt:   salt,
		key:    key,
	}, nil
}

// WriteDocument 写入文档内容
func (w *Writer) WriteDocument(content string) error {
	blocks := ParseMarkdown(content)
	w.blocks = blocks
	return nil
}

// WriteMarkdownFile 从文件读取并写入
func (w *Writer) WriteMarkdownFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return w.WriteDocument(string(data))
}

// Close 写入文件头和块数据
func (w *Writer) Close() error {
	if w.closed {
		return nil
	}
	w.closed = true

	w.buildHeader()
	return w.writeToFile()
}

// buildHeader 构建文件头
func (w *Writer) buildHeader() {
	header := Header{
		Version:      1,
		BlockCount:   uint32(len(w.blocks)),
		BlockSize:    0,
		ChecksumType: ChecksumCRC32,
	}

	if w.config.Encrypt {
		header.Flag |= FlagEncrypted
		header.Salt = w.salt
		header.Nonce, _ = GenerateNonce()
	}

	w.header = header
}

// writeToFile 写入文件内容
func (w *Writer) writeToFile() error {
	_, err := w.w.Write([]byte(Magic))
	if err != nil {
		return err
	}

	version := EncodeUint32(1)
	_, err = w.w.Write(version)
	if err != nil {
		return err
	}

	flag := []byte{byte(w.header.Flag)}
	_, err = w.w.Write(flag)
	if err != nil {
		return err
	}

	blockCount := EncodeUint32(w.header.BlockCount)
	_, err = w.w.Write(blockCount)
	if err != nil {
		return err
	}

	blockSize := EncodeUint32(w.header.BlockSize)
	_, err = w.w.Write(blockSize)
	if err != nil {
		return err
	}

	checksumType := []byte{byte(w.header.ChecksumType)}
	_, err = w.w.Write(checksumType)
	if err != nil {
		return err
	}

	reserved := make([]byte, 8)
	_, err = w.w.Write(reserved)
	if err != nil {
		return err
	}

	if w.config.Encrypt {
		_, err = w.w.Write(w.salt)
		if err != nil {
			return err
		}
	} else {
		_, err = w.w.Write(make([]byte, 16))
		if err != nil {
			return err
		}
	}

	if w.config.Encrypt {
		_, err = w.w.Write(w.header.Nonce)
	} else {
		_, err = w.w.Write(make([]byte, 12))
	}
	if err != nil {
		return err
	}

	for i, block := range w.blocks {
		err = w.writeBlock(block, uint32(i))
		if err != nil {
			return err
		}
	}

	return nil
}

// writeBlock 写入单个块
func (w *Writer) writeBlock(block Block, index uint32) error {
	_, err := w.w.Write([]byte{byte(block.Type)})
	if err != nil {
		return err
	}

	_, err = w.w.Write([]byte{block.Level})
	if err != nil {
		return err
	}

	_, err = VarIntEncode(w.w, uint64(len(block.Data)))
	if err != nil {
		return err
	}

	_, err = w.w.Write(EncodeUint32(block.Position))
	if err != nil {
		return err
	}

	_, err = w.w.Write(block.Data)
	if err != nil {
		return err
	}

	metaLen := len(block.Metadata)
	_, err = w.w.Write([]byte{byte(metaLen)})
	if err != nil {
		return err
	}

	if metaLen > 0 {
		_, err = w.w.Write(block.Metadata)
		if err != nil {
			return err
		}
	}

	blockChecksum := EncodeUint32(block.Checksum)
	_, err = w.w.Write(blockChecksum)
	if err != nil {
		return err
	}

	return nil
}

// NewReader 创建读取器
func NewReader(r io.Reader, config ReaderConfig) (ReaderInterface, error) {
	return nil, nil
}

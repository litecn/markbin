# MarkBin - Markdown 二进制格式

一个高效的 Markdown 文档二进制存储格式，支持加密和解密。

## 📋 目录

- [特性](#特性)
- [快速开始](#快速开始)
- [使用示例](#使用示例)
- [架构概览](#架构概览)
- [二进制格式](#二进制格式)
- [安全架构](#安全架构)
- [API 参考](#api-参考)
- [贡献指南](#贡献指南)

---

## 特性

| 特性 | 描述 |
|------|------|
| 🔐 **加密** | AES-256-GCM 加密，SCrypt 密钥派生 |
| 📦 **转换** | Markdown ↔ 二进制格式转换 |
| 🛡️ **完整性** | CRC32 + SHA256 校验 |
| ⚡ **简单** | 流式读写，支持大文件 |

### 核心功能

- ✅ 将 Markdown 转换为优化的二进制格式
- ✅ 支持 AES-256-GCM 加密
- ✅ 支持解密加密文件
- ✅ 文件完整性验证

---

## 快速开始

### 安装

```bash
# 使用 Go 安装
go install github.com/litecn/markbin@latest

# 或克隆源码
git clone https://github.com/litecn/markbin
cd markbin && go build ./cmd/markbin
```

### 命令行使用

```bash
# 编译 Markdown 为二进制格式
markbin compile input.md -o output.mb

# 加密编译
markbin compile input.md -o output.mb --encrypt --password "your-password"

# 解密二进制文件
markbin decrypt output.mb -o output.md --password "your-password"

# 验证文件完整性
markbin validate output.mb

# 版本信息
markbin version
```

### 作为库使用

```go
package main

import (
    "os"
    "github.com/litecn/markbin/pkg/markbin"
)

func main() {
    // 编译 Markdown 为二进制
    config := markbin.CompileConfig{
        Encrypt:  true,
        Password: "your-password",
    }
    err := markbin.Compile("input.md", "output.mb", config)
    if err != nil {
        panic(err)
    }

    // 解密二进制文件
    readConfig := markbin.ReadConfig{
        Password: "your-password",
    }
    data, err := markbin.Read("output.mb", readConfig)
    if err != nil {
        panic(err)
    }
    os.WriteFile("output.md", data, 0644)
}
```

---

## 架构概览

```
┌─────────────────────────────────────────────────────────────────┐
│                        应用层 (Application)                       │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐  │
│  │   Compiler      │  │     Reader      │  │  Validator      │  │
│  │   (编译)        │  │   (读取)        │  │  (验证)         │  │
│  └────────┬────────┘  └────────┬────────┘  └────────┬────────┘  │
├───────────┴─────────────────────┴─────────────────────┴───────────┤
│                        服务层 (Domain Service)                     │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐  │
│  │  Crypto         │  │  Encoding       │  │  Parser         │  │
│  │  (加密服务)     │  │  (编码服务)     │  │  (解析器)       │  │
│  └────────┬────────┘  └────────┬────────┘  └────────┬────────┘  │
├───────────┴─────────────────────┴─────────────────────┴───────────┤
│                        领域层 (Domain Model)                       │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐  │
│  │  Header         │  │     Block       │  │  Checksum       │  │
│  │  (文件头)       │  │  (块模型)       │  │  (校验和)       │  │
│  └─────────────────┘  └─────────────────┘  └─────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
```

### 分层职责

| 层级 | 职责 |
|------|------|
| **应用层** | CLI 命令、业务编排 |
| **服务层** | 核心业务逻辑、转换规则 |
| **领域层** | 数据模型、状态管理 |

---

## 二进制格式

### 文件结构

```
┌─────────────────────────────────────────────────────────────────┐
│                         文件结构                                │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  Offset     Size         Field            Description          │
│  ──────     ────         ─────            ───────────          │
│                                                                 │
│  0x0000     4            Magic            "MBN\x00"           │
│  0x0004     4            Version          uint32 LE (v1)      │
│  0x0008     1            Flag             标志位              │
│  0x0009     4            DataLen          uint32 LE            │
│  0x000D     1            ChecksumType     0=CRC32, 1=SHA256   │
│  0x000E     8            Reserved         保留字段            │
│  0x0016     16           Salt             加密盐 (可选)       │
│  0x0026     12           Nonce            加密 nonce          │
│  0x0032     N            EncryptedData    加密数据            │
│  -N-32       32         Summary            SHA256 摘要       │
│  -N-28       4          FileCRC           uint32 LE          │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### 标志位定义

| 位 | 含义 | 描述 |
|----|------|------|
| 0 | FlagEncrypted | 0=未加密，1=已加密 |
| 1 | FlagCompressed | 保留（当前版本不使用） |

### 文件头大小

- 固定头部：50 字节 (HeaderSize)

---

## 安全架构

### 加密流程

```
Markdown 原文 → AES-256-GCM 加密 → EncryptedData
          ↑
          │
User Password → SCrypt → 32B Key
```

### 安全参数

| 参数 | 值 | 说明 |
|------|-----|------|
| **SCrypt N** | 16384 | 内存因子 (2^14) |
| **SCrypt r** | 8 | 块大小 |
| **SCrypt p** | 1 | 并行度 |
| **AES Key** | 256 位 | 密钥长度 |
| **AES Nonce** | 96 位 | 随机数长度 |
| **AES Tag** | 128 位 | 认证标签长度 |

### 威胁模型

| 威胁 | 缓解措施 |
|------|----------|
| 暴力破解 | SCrypt 内存硬度参数 (N=16384) |
| 重放攻击 | 随机 nonce + SHA256 摘要 |
| 篡改检测 | GCM 认证标签 + CRC32 |
| 明文泄露 | AES-256 行业标准加密 |

---

## API 参考

### 编译 API

```go
// CompileConfig 编译配置
type CompileConfig struct {
    Encrypt  bool   // 是否加密
    Password string // 加密密码
}

// Compile 将 Markdown 文件编译为二进制格式
func Compile(inputPath, outputPath string, config CompileConfig) error
```

### 解密 API

```go
// ReadConfig 读取配置
type ReadConfig struct {
    Password string // 解密密码
}

// Read 将二进制文件解密为 Markdown
func Read(inputPath string, config ReadConfig) ([]byte, error)
```

### 验证 API

```go
// Validate 验证二进制文件完整性
func Validate(inputPath string) (bool, error)
```

### 错误类型

```go
ErrInvalidMagic      // 无效的文件魔数
ErrVersionMismatch   // 不支持的版本
ErrDecryptionFailed  // 解密失败
ErrChecksumMismatch  // 校验和验证失败
ErrCorruptedFile     // 文件损坏
```

---

## 贡献指南

### 开发环境设置

```bash
# 克隆项目
git clone https://github.com/litecn/markbin
cd markbin

# 运行测试
go test ./...

# 运行 linter
golangci-lint run
```

### 代码风格

- 遵循 [Go 官方风格指南](https://golang.org/wiki/CodeReviewComments)
- 2 空格缩进
- 驼峰命名 (camelCase)
- 动词开头的函数名

---

## 常见问题

### Q1: 为什么选择 AES-256-GCM 而不是其他加密算法？

**A:** AES-GCM 提供了：
- **认证加密**: 同时提供机密性和完整性
- **高性能**: 硬件加速支持 (AES-NI)
- **标准化**: NIST 认证标准

### Q2: 如何选择合适的密码强度？

**A:** 建议：
- 最小长度：16 字符
- 包含：大小写字母 + 数字 + 特殊字符

### Q3: 支持的最大文件尺寸是多少？

**A:** 理论上限：
- 数据块大小：2^32 (4GB)
- 单文件：取决于文件系统和内存

---

## 版本历史

| 版本 | 日期 | 描述 |
|------|------|------|
| v1.0.0 | 2026-04 | 初始版本，支持加密/解密 |

---

## 许可证

MIT License

---

## 联系方式

- **GitHub**: https://github.com/litecn/markbin
- **Issues**: https://github.com/litecn/markbin/issues

---

**Made with ❤️ by LiteCN Team**

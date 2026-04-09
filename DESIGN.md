# Markdown 二进制格式设计文档（简化版）

## 1. 概述

### 1.1 项目背景

本项目旨在设计并实现一种简单的 Markdown 文档二进制存储格式，支持**加密和解密**。该格式适用于需要高安全性保护的 Markdown 文档场景。

### 1.2 设计目标

| 目标 | 描述 | 优先级 |
|------|------|--------|
| **加密** | AES-256-GCM 加密，SCrypt 密钥派生 | P0 |
| **解密** | 支持密码解密读取 | P0 |
| **文件转换** | Markdown ↔ 二进制格式转换 | P0 |
| **完整性校验** | CRC32 + SHA256 摘要 | P1 |

### 1.3 非目标

- 不支持实时协作编辑
- 不支持块级随机访问
- 不支持压缩功能
- 不处理二进制 Markdown 扩展（图片等内联二进制）

---

## 2. 文件格式规范

### 2.1 文件结构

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
│  0x0009     4            DataLen          uint32 LE (数据长度)│
│  0x000D     1            ChecksumType     0=CRC32, 1=SHA256  │
│  0x000E     8            Reserved         保留字段            │
│  0x0016     16           Salt             加密盐              │
│  0x0026     12           Nonce            加密 nonce          │
│  0x0032     N            EncryptedData    加密的 Markdown 数据│
│  -N-32       32         Summary            SHA256 摘要       │
│  -N-28       4          FileCRC           uint32 LE          │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### 2.2 标志位定义

| 位 | 含义 | 描述 |
|----|------|------|
| 0 | FlagEncrypted | 0=未加密, 1=已加密 |
| 1 | FlagCompressed | 保留（当前版本不使用） |

### 2.3 数据存储规则

- **未加密文件**：Markdown 原文直接存储在 EncryptedData 字段
- **加密文件**：Markdown 原文经 AES-256-GCM 加密后存储

---

## 3. 安全架构

### 3.1 加密流程

```
Markdown 原文 → AES-256-GCM 加密 → EncryptedData
         ↑
         │
User Password → SCrypt → 32B Key
```

### 3.2 安全参数

| 参数 | 值 | 说明 |
|------|-----|------|
| **SCrypt N** | 16384 | 内存因子 (2^14) |
| **SCrypt r** | 8 | 块大小 |
| **SCrypt p** | 1 | 并行度 |
| **AES Key** | 256 位 | 密钥长度 |
| **AES Nonce** | 96 位 | 随机数长度 |
| **AES Tag** | 128 位 | 认证标签长度 |

### 3.3 完整性校验

- **文件级校验**：SHA256 摘要（最后 32 字节）
- **数据校验**：CRC32（最后 4 字节）

---

## 4. API 设计

### 4.1 编译函数

```go
// Compile 将 Markdown 文件编译为二进制格式
func Compile(inputPath, outputPath string, config CompileConfig) error

// CompileConfig 编译配置
type CompileConfig struct {
    Encrypt   bool   // 是否加密
    Password  string // 加密密码
    KeepRaw   bool   // 保留原文本（用于验证）
}
```

### 4.2 解密函数

```go
// Decrypt 将二进制文件解密为 Markdown
func Decrypt(inputPath, outputPath string, password string) error

// DecryptConfig 解密配置
type DecryptConfig struct {
    Password string // 解密密码
}
```

### 4.3 验证函数

```go
// Validate 验证二进制文件完整性
func Validate(inputPath string) (bool, error)
```

---

## 5. 错误处理

| 错误类型 | 描述 |
|----------|------|
| ErrInvalidMagic | 无效的文件魔数 |
| ErrVersionMismatch | 不支持的版本 |
| ErrDecryptionFailed | 解密失败（密码错误或数据损坏） |
| ErrChecksumMismatch | 校验和验证失败 |
| ErrCorruptedFile | 文件损坏 |

---

## 6. 命令行工具

```bash
# 编译 Markdown 为二进制格式
markbin compile input.md -o output.mb

# 加密编译
markbin compile input.md -o output.mb --encrypt --password "your-password"

# 解密二进制文件
markbin decrypt input.mb -o output.md --password "your-password"

# 验证文件完整性
markbin validate input.mb

# 版本信息
markbin version
```

---

## 7. 测试策略

### 7.1 基本测试

- ✅ Markdown → 二进制 → Markdown（无加密）
- ✅ Markdown → 加密二进制 → 解密 → Markdown
- ✅ 密码错误时的错误处理
- ✅ 文件损坏时的错误处理

### 7.2 性能测试

- 编译 100KB 文档 < 100ms
- 解密 100KB 文档 < 100ms

---

## 8. 版本管理

| 版本 | 变更 | 兼容性 |
|------|------|--------|
| v1.0 | 初始版本，支持加密/解密 | ✓ |

---

## 9. 参考文献

1. **AES-GCM**: [NIST SP 800-38D](https://csrc.nist.gov/publications/detail/sp/800-38d/final)
2. **SCrypt**: [RFC 7919](https://datatracker.ietf.org/doc/html/rfc7919)
3. **Markdown 规范**: [GitHub Flavored Markdown](https://github.github.com/gfm/)

---

**文档版本**: v1.0  
**最后更新**: 2024 年 1 月  
**维护者**: LiteCN Team

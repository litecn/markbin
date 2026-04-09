package markbin

import "regexp"

// ParseMarkdown 解析 Markdown 文本为块
func ParseMarkdown(content string) []Block {
	var blocks []Block
	lines := splitLines(content)

	for i, line := range lines {
		block := parseLine(line)
		if block != nil {
			block.Position = uint32(i)
			blocks = append(blocks, *block)
		}
	}

	return blocks
}

// splitLines 分割文本为行
func splitLines(text string) []string {
	var lines []string
	start := 0

	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			if i > start {
				lines = append(lines, text[start:i])
			}
			start = i + 1
		}
	}

	// 添加最后一行
	if start < len(text) {
		lines = append(lines, text[start:])
	}

	return lines
}

// parseLine 解析单行
func parseLine(line string) *Block {
	// 按优先级解析

	// 1. 代码块
	if line == "```" {
		return &Block{Type: BlockCode}
	}

	// 2. 标题
	if len(line) >= 2 && line[0] == '#' {
		level := 1
		for i := 1; i < len(line); i++ {
			if line[i] == ' ' {
				break
			}
			if line[i] == '#' {
				level++
			}
		}
		if level > 6 {
			level = 6
		}
		return &Block{Type: BlockHeader, Level: uint8(level), Data: []byte(line)}
	}

	// 3. 引用
	if len(line) > 0 && line[0] == '>' {
		return &Block{Type: BlockQuote, Data: []byte(line)}
	}

	// 4. 列表
	if len(line) > 1 {
		if (line[0] == '-' || line[0] == '*') && line[1] == ' ' {
			return &Block{Type: BlockList, Data: []byte(line)}
		}
		if len(line) > 2 && line[1] == '.' && line[2] == ' ' {
			if isDigit(line[0]) {
				return &Block{Type: BlockList, Data: []byte(line)}
			}
		}
	}

	// 5. 链接
	re := regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	if re.MatchString(line) {
		matches := re.FindStringSubmatch(line)
		if len(matches) == 3 {
			return &Block{Type: BlockLink, Data: []byte(matches[1])}
		}
	}

	// 6. 图片
	if len(line) > 0 && line[0] == '!' {
		re := regexp.MustCompile(`!\[([^\]]*)\]\(([^)]+)\)`)
		if re.MatchString(line) {
			matches := re.FindStringSubmatch(line)
			if len(matches) == 3 {
				return &Block{Type: BlockImg, Data: []byte(matches[1])}
			}
		}
	}

	// 7. 默认段落
	if len(line) > 0 {
		return &Block{Type: BlockLine, Data: []byte(line)}
	}

	return nil
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

package parser

import (
	"regexp"

	"github.com/litecn/markbin/pkg/markbin"
)

// ParseHandler 解析处理器
type ParseHandler func(line string) (*markbin.Block, error)

// Parser Markdown 解析器
type Parser struct {
	handlers map[string]ParseHandler
}

// NewParser 创建解析器
func NewParser() *Parser {
	p := &Parser{
		handlers: make(map[string]ParseHandler),
	}
	p.registerBuiltins()
	return p
}

// registerBuiltins 注册内置解析器
func (p *Parser) registerBuiltins() {
	// 代码块
	p.handlers["code"] = func(line string) (*markbin.Block, error) {
		if line == "```" {
			return &markbin.Block{Type: markbin.BlockCode}, nil
		}
		return nil, nil
	}

	// 标题
	p.handlers["header"] = func(line string) (*markbin.Block, error) {
		if len(line) < 2 {
			return nil, nil
		}
		if line[0] == '#' {
			level := 1
			for i, c := range line {
				if c == ' ' {
					if i > 0 && line[i-1] == '#' {
						level++
					}
					break
				}
			}
			if level > 6 {
				level = 6
			}
			return &markbin.Block{Type: markbin.BlockHeader, Level: uint8(level)}, nil
		}
		return nil, nil
	}

	// 引用
	p.handlers["quote"] = func(line string) (*markbin.Block, error) {
		if len(line) > 0 && line[0] == '>' {
			return &markbin.Block{Type: markbin.BlockQuote}, nil
		}
		return nil, nil
	}

	// 列表
	p.handlers["list"] = func(line string) (*markbin.Block, error) {
		if len(line) > 1 {
			if (line[0] == '-' || line[0] == '*') && line[1] == ' ' {
				return &markbin.Block{Type: markbin.BlockList}, nil
			}
			if len(line) > 2 && line[1] == '.' && line[2] == ' ' {
				// 有序列表
				if isDigit(line[0]) {
					return &markbin.Block{Type: markbin.BlockList}, nil
				}
			}
		}
		return nil, nil
	}

	// 链接
	p.handlers["link"] = func(line string) (*markbin.Block, error) {
		re := regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
		if re.MatchString(line) {
			matches := re.FindStringSubmatch(line)
			if len(matches) == 3 {
				return &markbin.Block{Type: markbin.BlockLink, Data: []byte(matches[1])}, nil
			}
		}
		return nil, nil
	}

	// 图片
	p.handlers["image"] = func(line string) (*markbin.Block, error) {
		if len(line) > 0 && line[0] == '!' {
			re := regexp.MustCompile(`!\[([^\]]*)\]\(([^)]+)\)`)
			if re.MatchString(line) {
				matches := re.FindStringSubmatch(line)
				if len(matches) == 3 {
					return &markbin.Block{Type: markbin.BlockImg, Data: []byte(matches[1])}, nil
				}
			}
		}
		return nil, nil
	}
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

// Parse 解析单行
func (p *Parser) Parse(line string) *markbin.Block {
	// 按优先级解析
	patterns := []string{"code", "header", "quote", "list", "link", "image"}

	for _, pattern := range patterns {
		handler := p.handlers[pattern]
		if handler != nil {
			block, _ := handler(line)
			if block != nil {
				return block
			}
		}
	}

	// 默认段落
	if len(line) > 0 {
		return &markbin.Block{Type: markbin.BlockLine, Data: []byte(line)}
	}

	return nil
}

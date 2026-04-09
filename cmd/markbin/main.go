package main

import (
	"fmt"
	"os"

	"github.com/litecn/markbin/pkg/markbin"
	"github.com/spf13/pflag"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "version":
		fmt.Println("markbin v1.0.0")

	case "compile":
		if len(os.Args) < 3 {
			fmt.Println("Usage: markbin compile <input.md> -o output.mb [--encrypt] [--password]")
			os.Exit(1)
		}
		cmdCompile(os.Args[2:])

	case "decrypt":
		if len(os.Args) < 3 {
			fmt.Println("Usage: markbin decrypt <input.mb> -o output.md --password")
			os.Exit(1)
		}
		cmdDecrypt(os.Args[2:])

	case "validate":
		if len(os.Args) < 3 {
			fmt.Println("Usage: markbin validate <file.mb>")
			os.Exit(1)
		}
		cmdValidate(os.Args[2:])

	case "help", "-h", "--help":
		printUsage()

	default:
		fmt.Printf("Unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`MarkBin - Markdown Binary Format

Usage:
  markbin <command> [options]

Commands:
  compile   编译 Markdown 为二进制格式
  decrypt   解密二进制文件为 Markdown
  validate  验证文件完整性
  version   显示版本信息
  help      显示帮助信息

Compile Options:
  -o, --output    输出文件路径
  --encrypt       启用加密
  --password      加密密码

Decrypt Options:
  -o, --output    输出文件路径
  --password      解密密码

Examples:
  markbin compile input.md -o output.mb
  markbin compile input.md -o output.mb --encrypt --password "my-secret"
  markbin decrypt input.mb -o output.md --password "my-secret"
  markbin validate output.mb`)
}

func cmdCompile(args []string) {
	fs := pflag.NewFlagSet("compile", pflag.ContinueOnError)
	output := fs.StringP("output", "o", "", "输出文件路径")
	encrypt := fs.Bool("encrypt", false, "启用加密")
	password := fs.String("password", "", "加密密码")

	fs.Parse(args)

	if fs.NArg() < 1 {
		fmt.Println("Error: input file required")
		os.Exit(1)
	}

	inputFile := fs.Arg(0)
	outputPath := *output
	if outputPath == "" {
		outputPath = inputFile + ".mb"
	}

	// // 检查所有解析的标志
	// fs.Visit(func(f *pflag.Flag) {
	// 	fmt.Printf("Parsed flag: %s = %s\n", f.Name, f.Value.String())
	// })

	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		os.Exit(1)
	}

	config := markbin.CompileConfig{
		Encrypt:  *encrypt,
		Password: *password,
	}

	err = markbin.Compile(inputFile, outputPath, config)
	if err != nil {
		fmt.Printf("Error compiling: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Compiled %d bytes from %s to %s\n", len(data), inputFile, outputPath)
	if info, err := os.Stat(outputPath); err == nil {
		fmt.Printf("Output file size: %d bytes\n", info.Size())
	}
}

func cmdDecrypt(args []string) {
	fs := pflag.NewFlagSet("decrypt", pflag.ExitOnError)
	output := fs.StringP("output", "o", "", "输出文件路径")
	password := fs.String("password", "", "解密密码")
	fs.Parse(args)

	if fs.NArg() < 1 {
		fmt.Println("Error: input file required")
		os.Exit(1)
	}

	inputFile := fs.Arg(0)
	outputPath := *output
	if outputPath == "" {
		outputPath = inputFile + ".md"
	}

	err := markbin.DecryptFile(inputFile, outputPath, *password)
	if err != nil {
		fmt.Printf("Error decrypting: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Decrypted %s to %s\n", inputFile, outputPath)
}

func cmdValidate(args []string) {
	if len(args) < 1 {
		fmt.Println("Error: input file required")
		os.Exit(1)
	}

	inputFile := args[0]
	valid, err := markbin.Validate(inputFile)
	if err != nil {
		fmt.Printf("Validation error: %v\n", err)
		os.Exit(1)
	}

	if valid {
		fmt.Printf("%s: Valid\n", inputFile)
	} else {
		fmt.Printf("%s: Invalid (checksum mismatch)\n", inputFile)
		os.Exit(1)
	}
}

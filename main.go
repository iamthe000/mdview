package main

import (
	"fmt"
	"os"

	"github.com/charmbracelet/glamour"
)

func main() {
	// 1. 引数のチェック（ファイル名が渡されているか）
	if len(os.Args) < 2 {
		fmt.Println("Usage: mdview <filename.md>")
		os.Exit(1)
	}

	fileName := os.Args[1]

	// 2. マークダウンファイルの読み込み
	content, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		os.Exit(1)
	}

	// 3. レンダラー（描画エンジン）の初期化
	// "Dark" スタイルを指定していますが、"Light" や "Auto" も選べます
	r, err := glamour.NewTermRenderer(
		glamour.WithAutoStyle(), // ターミナルの背景色に合わせてスタイルを自動調整
		glamour.WithWordWrap(80), // 80文字で折り返し
	)
	if err != nil {
		fmt.Printf("Error initializing renderer: %v\n", err)
		os.Exit(1)
	}

	// 4. マークダウンをターミナル用文字列に変換
	out, err := r.Render(string(content))
	if err != nil {
		fmt.Printf("Error rendering markdown: %v\n", err)
		os.Exit(1)
	}

	// 5. 結果を出力
	fmt.Print(out)
}
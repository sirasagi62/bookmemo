package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"time"
)

type GoogleBooksResponse struct {
	Items []struct {
		VolumeInfo struct {
			Title         string   `json:"title"`
			Authors       []string `json:"authors"`
			PublishedDate string   `json:"publishedDate"`
		} `json:"volumeInfo"`
	} `json:"items"`
}

func fetchBookInfo(isbn string) (title, author, published string, err error) {
	url := fmt.Sprintf("https://www.googleapis.com/books/v1/volumes?q=isbn:%s", isbn)
	resp, err := http.Get(url)
	if err != nil {
		return "", "", "", err
	}
	defer resp.Body.Close()

	var data GoogleBooksResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", "", "", err
	}

	if len(data.Items) > 0 {
		info := data.Items[0].VolumeInfo
		title = info.Title
		author = strings.Join(info.Authors, ", ")
		published = info.PublishedDate
		return title, author, published, nil
	}
	return "", "", "", fmt.Errorf("book not found")
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	// 1. ISBNの入力
	fmt.Print("ISBN: ")
	isbn, _ := reader.ReadString('\n')
	isbn = strings.TrimSpace(isbn)

	// 2. 情報の取得
	title, author, published, err := fetchBookInfo(isbn)
	if err != nil {
		fmt.Println("⚠️  情報が見つかりませんでした。手動入力してください。")
		fmt.Print("Title: ")
		title, _ = reader.ReadString('\n')
		title = strings.TrimSpace(title)
		fmt.Print("Author: ")
		author, _ = reader.ReadString('\n')
		author = strings.TrimSpace(author)
		fmt.Print("Published (YYYY-MM-DD): ")
		published, _ = reader.ReadString('\n')
		published = strings.TrimSpace(published)
	} else {
		fmt.Printf("✅ Found: %s / %s (%s)\n", title, author, published)
	}

	// 3. ファイル名用の英語名入力
	fmt.Print("File ID (English Title): ")
	fileID, _ := reader.ReadString('\n')
	fileID = strings.TrimSpace(fileID)

	// 4. パスの準備
	usr, _ := user.Current()
	dir := filepath.Join(usr.HomeDir, "project", "reading-memo")

	// ディレクトリがない場合に作成
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		os.MkdirAll(dir, 0755)
	}

	fileName := fmt.Sprintf("%s-%s.md", fileID, title)
	filePath := filepath.Join(dir, fileName)

	// 5. 書き込み
	today := time.Now().Format("2006-01-02")
	content := fmt.Sprintf(`---
isbn: %s
author: %s
title: %s
published: %s
date_read: %s
---

# %s
`, isbn, author, title, published, today, title)

	err = os.WriteFile(filePath, []byte(content), 0644)
	if err != nil {
		fmt.Printf("Error writing file: %v\n", err)
		return
	}

	fmt.Printf("✨ Created: %s\n", filePath)

	// 6. 実行ディレクトリを移動
	err = os.Chdir(dir)
	if err != nil {
		fmt.Printf("Error changing directory: %v\n", err)
		return
	}

	// 7. nvimを起動 (パスはディレクトリ内なのでファイル名だけでOK)
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "nvim" // デフォルト
	}
	cmd := exec.Command(editor, fileName)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err = cmd.Run()
	if err != nil {
		fmt.Printf("Error starting nvim: %v\n", err)
	}
}

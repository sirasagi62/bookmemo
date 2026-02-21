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

	"github.com/BurntSushi/toml" // go get github.com/BurntSushi/toml が必要です
)

// Config 構造体
type Config struct {
	MemoDir       string `toml:"memo_dir"`
	DefaultEditor string `toml:"default_editor"`
}

type GoogleBooksResponse struct {
	Items []struct {
		VolumeInfo struct {
			Title         string   `json:"title"`
			Authors       []string `json:"authors"`
			PublishedDate string   `json:"publishedDate"`
		} `json:"volumeInfo"`
	} `json:"items"`
}

func loadConfig() (*Config, error) {
	usr, _ := user.Current()
	configDir := filepath.Join(usr.HomeDir, ".config", "bookmemo")
	configPath := filepath.Join(configDir, "config.toml")

	// デフォルト設定
	defaultMemoDir := filepath.Join(usr.HomeDir, "project", "reading-memo")
	cfg := &Config{
		MemoDir:       defaultMemoDir,
		DefaultEditor: "nvim",
	}

	// 設定ディレクトリがない場合は作成
	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		os.MkdirAll(configDir, 0755)
	}

	// 設定ファイルがない場合は作成
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		f, err := os.Create(configPath)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		if err := toml.NewEncoder(f).Encode(cfg); err != nil {
			return nil, err
		}
		fmt.Printf("Created default config: %s\n", configPath)
	} else {
		// 存在する場合は読み込み
		if _, err := toml.DecodeFile(configPath, cfg); err != nil {
			return nil, err
		}
	}

	return cfg, nil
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
	// 0. 設定の読み込み
	cfg, err := loadConfig()
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		return
	}

	reader := bufio.NewReader(os.Stdin)

	// 1. ISBNの入力
	fmt.Print("ISBN: ")
	isbn, _ := reader.ReadString('\n')
	isbn = strings.TrimSpace(isbn)

	// 2. 情報の取得
	title, author, published, err := fetchBookInfo(isbn)
	if err != nil {
		fmt.Println("⚠️  Book info not found. Please enter manually.")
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

	// 4. パスの準備 (設定から取得)
	dir := cfg.MemoDir
	if strings.HasPrefix(dir, "~/") {
		usr, _ := user.Current()
		dir = filepath.Join(usr.HomeDir, dir[2:])
	}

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
	os.Chdir(dir)

	// 7. エディタの決定 ($EDITOR > Config > nvim)
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = cfg.DefaultEditor
	}

	// 8. 起動
	cmd := exec.Command(editor, fileName)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("Error starting editor (%s): %v\n", editor, err)
	}
}

// 檔案: cmd/main.go
package main

import (
	"fmt"
	"go-journal-app/internal/api" // 導入 API 套件
	"go-journal-app/internal/database"
)

const listenAddr = ":8080" // 設定伺服器監聽地址

func main() {
	fmt.Println("正在啟動日誌應用程式伺服器...")

	// 1. 初始化資料庫
	database.InitDB()

	// 2. 建立 API 伺服器
	server := api.NewServer()

	// 3. 啟動伺服器 (將會阻塞在這裡，直到伺服器停止)
	server.Start(listenAddr)

	// 程式碼不會到達這裡，除非伺服器停止
	fmt.Println("伺服器準備完畢。")
}

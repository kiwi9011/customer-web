// 檔案: internal/database/db.go
package database

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3" // 導入 SQLite 驅動
)

// DB 是我們的資料庫連線物件，供其他函式使用
var DB *sql.DB

// InitDB 負責初始化資料庫連線與表格
func InitDB() {
	var err error
	// 1. 開啟或創建資料庫文件 (journal.db)
	DB, err = sql.Open("sqlite3", "file:journal.db?_foreign_keys=on")
	if err != nil {
		log.Fatalf("無法連線到資料庫: %v", err)
	}

	// 2. 測試連線
	if err = DB.Ping(); err != nil {
		log.Fatalf("資料庫連線失敗: %v", err)
	}
	log.Println("資料庫連線成功！")

	// 3. 創建表格
	createTables()
}

func createTables() {
	// 1. 用戶表格 (處理登入註冊)
	createUserTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		hashed_password TEXT NOT NULL
	);`

	// 2. 日誌表格 (user_id 外鍵關聯 users 表)
	createEntriesTable := `
	CREATE TABLE IF NOT EXISTS entries (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		content TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	_, err := DB.Exec(createUserTable)
	if err != nil {
		log.Fatalf("無法建立用戶表格: %v", err)
	}

	_, err = DB.Exec(createEntriesTable)
	if err != nil {
		log.Fatalf("無法建立日誌表格: %v", err)
	}

	log.Println("資料庫表格檢查完畢。")
}

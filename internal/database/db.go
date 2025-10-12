// 檔案: internal/database/db.go
package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3" // 導入 SQLite 驅動
)

// DB 是我們的資料庫連線物件，供其他函式使用
var DB *sql.DB

type User struct {
	ID             int
	Username       string
	HashedPassword string
}

// Entry 結構體：代表一條日誌條目
type Entry struct {
	ID        int
	UserID    int // 關聯到哪個用戶
	Title     string
	Content   string
	CreatedAt time.Time // 確保引入 time 包
}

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

	// 2. 日誌表格 (使用 DATETIME 類型儲存時間)
	createEntriesTable := `
    CREATE TABLE IF NOT EXISTS entries (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        user_id INTEGER NOT NULL,
        title TEXT NOT NULL,
        content TEXT NOT NULL,
        created_at DATETIME NOT NULL,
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

// SaveEntry 將新的日誌條目儲存到資料庫
func SaveEntry(userID int, title, content string) (*Entry, error) {
	entry := &Entry{
		UserID:    userID,
		Title:     title,
		Content:   content,
		CreatedAt: time.Now(), // 使用 Go 的 time.Now()
	}

	// 使用 SQLITE 的 DATETIME 格式
	stmt, err := DB.Prepare("INSERT INTO entries (user_id, title, content, created_at) VALUES (?, ?, ?, ?)")
	if err != nil {
		return nil, fmt.Errorf("準備插入語句失敗: %w", err)
	}
	defer stmt.Close()

	res, err := stmt.Exec(entry.UserID, entry.Title, entry.Content, entry.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("執行插入操作失敗: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("獲取最後插入 ID 失敗: %w", err)
	}
	entry.ID = int(id)

	return entry, nil
}

// GetEntriesByUserID 查詢某個用戶的所有日誌條目 (按時間倒序)
func GetEntriesByUserID(userID int) ([]Entry, error) {
	// ORDER BY created_at DESC 確保最新的日誌在最前面
	rows, err := DB.Query("SELECT id, user_id, title, content, created_at FROM entries WHERE user_id = ? ORDER BY created_at DESC", userID)
	if err != nil {
		return nil, fmt.Errorf("查詢日誌條目失敗: %w", err)
	}
	defer rows.Close()

	var entries []Entry
	for rows.Next() {
		var entry Entry
		if err := rows.Scan(&entry.ID, &entry.UserID, &entry.Title, &entry.Content, &entry.CreatedAt); err != nil {
			return nil, fmt.Errorf("掃描日誌條目失敗: %w", err)
		}
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Rows 錯誤: %w", err)
	}

	return entries, nil
}

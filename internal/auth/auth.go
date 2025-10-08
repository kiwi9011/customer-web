// 檔案: internal/auth/auth.go
package auth

import (
	"database/sql"
	"errors"
	"go-journal-app/internal/database" // 引用資料庫連線
	"log"

	"golang.org/x/crypto/bcrypt" // 處理密碼安全雜湊
)

// User 結構體，代表資料庫中的一條使用者記錄
type User struct {
	ID       int
	Username string
}

// RegisterUser 註冊新用戶
// 接收使用者名稱和明文密碼，將雜湊後的密碼存入資料庫
func RegisterUser(username, password string) (User, error) {
	// 1. 將密碼雜湊
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, errors.New("無法安全雜湊密碼")
	}

	// 2. 準備 SQL 插入語句
	query := "INSERT INTO users (username, hashed_password) VALUES (?, ?)"

	// 3. 執行插入操作
	result, err := database.DB.Exec(query, username, string(hashedPassword))
	if err != nil {
		// 檢查是否為用戶名重複錯誤 (SQLite 錯誤碼通常不是標準的，這裡暫時使用通用錯誤)
		return User{}, errors.New("用戶名已存在或資料庫錯誤")
	}

	// 4. 取得新用戶的 ID
	id, err := result.LastInsertId()
	if err != nil {
		return User{}, errors.New("無法取得新用戶 ID")
	}

	log.Printf("成功註冊新用戶: %s (ID: %d)", username, id)
	return User{ID: int(id), Username: username}, nil
}

// Authenticate 驗證用戶憑證
// 接收使用者名稱和明文密碼，返回用戶結構體或錯誤
func Authenticate(username, password string) (User, error) {
	var user User
	var hashedPassword string

	// 1. 查詢用戶
	row := database.DB.QueryRow("SELECT id, username, hashed_password FROM users WHERE username = ?", username)
	err := row.Scan(&user.ID, &user.Username, &hashedPassword)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, errors.New("用戶名或密碼不正確")
		}
		return User{}, errors.New("查詢資料庫時發生錯誤")
	}

	// 2. 比較密碼
	// 比較明文密碼與資料庫中的雜湊密碼
	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))

	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return User{}, errors.New("用戶名或密碼不正確")
		}
		return User{}, errors.New("密碼驗證錯誤")
	}

	// 3. 驗證成功
	return user, nil
}

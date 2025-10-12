// 檔案: internal/api/server.go
// 檔案: internal/api/server.go (更新 import 區塊)
package api

import (
	"encoding/json" // 新增: 處理 JSON
	"fmt"
	"go-journal-app/internal/auth" // 新增: 導入認證套件
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

// ... 檔案其餘部分不變

// Server 結構體用於儲存路由、配置及任何依賴
type Server struct {
	router *chi.Mux // Go-Chi 路由器
}

// NewServer 初始化並配置伺服器
func NewServer() *Server {
	s := &Server{
		router: chi.NewRouter(),
	}
	s.setupRoutes() // 設定路由
	return s
}

// setupRoutes 設定所有 HTTP 路由
func (s *Server) setupRoutes() {
	// 1. 靜態檔案服務：將 /static/ 路徑對應到 web/assets/
	// 這樣瀏覽器才能載入 app.js 和 css/ 等檔案
	fileServer := http.FileServer(http.Dir("./web/assets"))
	s.router.Handle("/static/*", http.StripPrefix("/static/", fileServer))

	// 2. 頁面路由：處理 HTML 頁面
	s.router.Get("/", s.handlePageLogin)                               // 根路徑導向登入頁
	s.router.With(s.AuthMiddleware).Get("/editor", s.handlePageEditor) // 應用中間件

	// 3. 認證 API 路由 (JSON 互動)
	s.router.Post("/register", s.handleRegister)
	s.router.Post("/login", s.handleLogin)
	s.router.Post("/logout", s.handleLogout)

	// 待辦：日誌條目 API 路由
}

// handleHome 處理根路徑 (簡單回應)
func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Go Journal App 伺服器運行中!"))
}

type UserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// handleRegister 處理用戶註冊請求
func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req UserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, "無效的請求格式")
		return
	}

	// 後端基本驗證 (即使前端做了，後端也必須再次驗證)
	if len(req.Username) < 3 || len(req.Username) > 20 {
		s.writeError(w, http.StatusBadRequest, "用戶名長度必須在 3 到 20 個字元之間。")
		return
	}
	if len(req.Password) < 6 {
		s.writeError(w, http.StatusBadRequest, "密碼長度至少需要 6 個字元。")
		return
	}

	user, err := auth.RegisterUser(req.Username, req.Password)
	if err != nil {
		s.writeError(w, http.StatusConflict, err.Error())
		return
	}

	s.writeJSON(w, http.StatusCreated, map[string]any{
		"message": "用戶註冊成功",
		"user_id": user.ID,
	})
}

// handleLogin 處理用戶登入請求
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req UserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, "無效的請求格式")
		return
	}

	// 後端基本驗證
	if len(req.Username) < 3 || len(req.Username) > 20 {
		s.writeError(w, http.StatusBadRequest, "用戶名長度必須在 3 到 20 個字元之間。")
		return
	}
	if len(req.Password) < 6 {
		s.writeError(w, http.StatusBadRequest, "密碼長度至少需要 6 個字元。")
		return
	}

	user, err := auth.Authenticate(req.Username, req.Password)
	if err != nil {
		s.writeError(w, http.StatusUnauthorized, "用戶名或密碼不正確")
		return
	}

	cookie := http.Cookie{
		Name:     "session_id",
		Value:    fmt.Sprintf("%d", user.ID),
		Path:     "/",
		Expires:  time.Now().Add(24 * time.Hour),
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	}

	http.SetCookie(w, &cookie)

	s.writeJSON(w, http.StatusOK, map[string]any{
		"message":  "登入成功",
		"user_id":  user.ID,
		"username": user.Username,
	})
}
func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	// 透過設置一個過期時間在過去的 Cookie 來強制瀏覽器刪除它
	expiredCookie := http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0), // 設置為 1970/1/1
		HttpOnly: true,
	}

	http.SetCookie(w, &expiredCookie)

	s.writeJSON(w, http.StatusOK, map[string]string{
		"message": "登出成功",
	})
}

// handlePageLogin 處理登入頁面的請求
func (s *Server) handlePageLogin(w http.ResponseWriter, r *http.Request) {
	// 只是讀取並回傳靜態 HTML 檔案
	http.ServeFile(w, r, "web/templates/login.html")
}

// handlePageEditor 處理日誌編輯器頁面的請求 (待實作驗證)
func (s *Server) handlePageEditor(w http.ResponseWriter, r *http.Request) {
	// 待辦: 驗證用戶是否已登入
	http.ServeFile(w, r, "web/templates/editor.html")
}

// Start 啟動 HTTP 伺服器
func (s *Server) Start(addr string) {
	log.Printf("伺服器正在 %s 上監聽...", addr)

	server := &http.Server{
		Addr:         addr,
		Handler:      s.router,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("無法啟動伺服器: %v", err)
	}
}

// 檔案: internal/api/server.go (加入以下兩個函式)

// writeJSON 寫入成功的 JSON 回應
func (s *Server) writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	// 使用 json.NewEncoder 寫入，並處理編碼錯誤
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("寫入 JSON 回應時發生錯誤: %v", err)
		// 雖然此時已經發送了狀態碼，但仍嘗試寫入一個底層錯誤訊息
		// 實際應用中會加入更優雅的錯誤處理
	}
}

// writeError 寫入 JSON 格式的錯誤回應
func (s *Server) writeError(w http.ResponseWriter, status int, msg string) {
	s.writeJSON(w, status, map[string]string{"error": msg})
}

// AuthMiddleware 檢查用戶是否已登入 (是否有有效的 session_id cookie)
func (s *Server) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. 嘗試從請求中獲取 session_id Cookie
		cookie, err := r.Cookie("session_id")

		if err != nil {
			// 如果找不到 Cookie，表示未登入
			// 導向回登入頁面
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}

		// 2. 檢查 Cookie 的值 (這裡我們假設 Cookie 的值就是 User ID)
		userID, err := strconv.Atoi(cookie.Value)
		if err != nil || userID <= 0 {
			// Cookie 值無效 (例如不是數字或 ID 無效)
			// 導向回登入頁面
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}

		// 3. (可選優化): 實際應用中，這裡會查資料庫確認 session 是否有效且未過期
		// 為了簡化，我們暫時假設 ID 存在就有效。

		// 4. 驗證成功：繼續執行鏈中的下一個 Handler (即 handlePageEditor)
		next.ServeHTTP(w, r)
	})
}

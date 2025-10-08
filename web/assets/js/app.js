// 檔案: web/assets/js/app.js

const API_URL = 'http://localhost:8080';
const authForm = document.getElementById('authForm');
const registerBtn = document.getElementById('registerBtn');
const loginBtn = document.getElementById('loginBtn');
const messageElement = document.getElementById('message');

// 輔助函式：發送 API 請求
async function sendRequest(endpoint, method, data) {
    try {
        const response = await fetch(`${API_URL}${endpoint}`, {
            method: method,
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(data)
        });

        // 檢查 HTTP 狀態碼
        if (!response.ok) {
            const errorData = await response.json();
            throw new Error(errorData.error || `HTTP 錯誤：${response.status}`);
        }

        return response.json(); // 返回 JSON 資料
    } catch (error) {
        messageElement.textContent = `錯誤: ${error.message}`;
        return null;
    }
}

// 函式：處理表單提交（登入/註冊的通用邏輯）
async function handleAuth(isRegister) {
    const username = document.getElementById('username').value;
    const password = document.getElementById('password').value;

    if (!username || !password) {
        messageElement.textContent = "請輸入用戶名和密碼。";
        return;
    }

    const endpoint = isRegister ? '/register' : '/login';
    const actionName = isRegister ? '註冊' : '登入';

    // 呼叫 sendRequest 發送請求
    const result = await sendRequest(endpoint, 'POST', { username, password });

    if (result) {
        messageElement.textContent = `${actionName}成功！`;
        messageElement.style.color = 'green';
        
        // 登入成功後，導向到編輯器頁面
        if (!isRegister) {
            window.location.href = '/editor'; 
        }
    }
}

// 事件監聽：處理註冊按鈕點擊
if (registerBtn) {
    registerBtn.addEventListener('click', (e) => {
        e.preventDefault(); // 阻止表單預設行為
        messageElement.textContent = '正在註冊...';
        handleAuth(true);
    });
}

// 事件監聽：處理登入按鈕點擊 (使用表單的 submit 事件更標準)
if (authForm) {
    authForm.addEventListener('submit', (e) => {
        e.preventDefault(); // 阻止表單預設提交
        messageElement.textContent = '正在登入...';
        handleAuth(false);
    });
}
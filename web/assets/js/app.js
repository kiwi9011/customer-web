// 檔案: web/assets/js/app.js
const API_URL = 'http://localhost:8080';
const authForm = document.getElementById('authForm');
const registerBtn = document.getElementById('registerBtn');
const loginBtn = document.getElementById('loginBtn');
const messageElement = document.getElementById('message'); // 訊息顯示元素

// 輔助函式：顯示訊息
function showMessage(msg, isSuccess = false) {
    messageElement.textContent = msg;
    messageElement.style.display = 'block'; // 顯示訊息元素
    if (isSuccess) {
        messageElement.className = 'success'; // 設置成功樣式
    } else {
        messageElement.className = ''; // 移除成功樣式 (恢復錯誤樣式)
    }
}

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

        const responseData = await response.json(); // 無論成功失敗都嘗試解析 JSON

        if (!response.ok) {
            throw new Error(responseData.error || `HTTP 錯誤：${response.status}`);
        }

        return responseData; // 返回 JSON 資料
    } catch (error) {
        showMessage(`錯誤: ${error.message}`, false); // 顯示錯誤訊息
        return null;
    }
}

// 函式：前端驗證
function validateInput(username, password) {
    if (!username || !password) {
        showMessage("用戶名和密碼不能為空！", false);
        return false;
    }
    if (username.length < 3 || username.length > 20) {
        showMessage("用戶名長度必須在 3 到 20 個字元之間。", false);
        return false;
    }
    if (password.length < 6) {
        showMessage("密碼長度至少需要 6 個字元。", false);
        return false;
    }
    // 可以添加更多複雜的密碼規則 (大小寫、數字、特殊字元)
    return true;
}
function logout() {
    // 呼叫後端 /logout API
    sendRequest('/logout', 'POST', {})
        .then(result => {
            if (result) {
                // 登出成功，導向回登入頁面
                window.location.href = '/'; 
            }
        });
}
// 函式：處理表單提交（登入/註冊的通用邏輯）
async function handleAuth(isRegister) {
    const username = document.getElementById('username').value.trim(); // 移除前後空白
    const password = document.getElementById('password').value;

    if (!validateInput(username, password)) {
        return; // 如果前端驗證失敗，直接返回
    }

    showMessage(isRegister ? '正在註冊...' : '正在登入...', false); // 顯示處理中訊息

    const endpoint = isRegister ? '/register' : '/login';
    const actionName = isRegister ? '註冊' : '登入';

    const result = await sendRequest(endpoint, 'POST', { username, password });

    if (result) {
        showMessage(`${actionName}成功！`, true); // 顯示成功訊息
        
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
        handleAuth(true);
    });
}

// 事件監聽：處理登入按鈕點擊 (使用表單的 submit 事件更標準)
if (authForm) {
    authForm.addEventListener('submit', (e) => {
        e.preventDefault(); // 阻止表單預設提交
        handleAuth(false);
    });
}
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
async function sendRequest(url, method, data = null) {
    const options = {
        method: method,
        headers: {
            'Content-Type': 'application/json',
        },
    };

    if (data) {
        options.body = JSON.stringify(data);
    }

    try {
        const response = await fetch(url, options);
        if (response.ok) {
            return await response.json();
        } else {
            // 處理非 2xx 的 HTTP 狀態碼
            const error = await response.json();
            alert(`操作失敗: ${error.message || response.statusText}`);
            return null;
        }
    } catch (error) {
        // 處理網路錯誤（例如連線中斷）
        console.error('網路請求錯誤:', error);
        alert('網路連線或伺服器錯誤！');
        return null;
    }
}
// 輔助函式：收集日誌內容
function collectEntryData() {
    // 【修正點 1】: 抓取 ID 為 'titleInput' 的元素值 (與 editor.html 匹配)
    const entryTitle = document.getElementById('titleInput').value; 
    
    // 【修正點 2】: 抓取所有類別為 'entry-item' 的日誌容器 (與 editor.html 匹配)
    const contentContainers = document.querySelectorAll('.entry-item');
    
    const entries = [];
    contentContainers.forEach(container => {
        // 抓取每個 item 裡面的 input 標籤
        const input = container.querySelector('input');
        if (input && input.value.trim() !== '') {
            entries.push(input.value.trim());
        }
    });

    // 驗證邏輯
    if (entryTitle.trim() === '' || entries.length === 0) {
        alert('請輸入日誌標題和至少一個日誌條目！'); 
        return null;
    }

    // 將日誌條目陣列轉換為 JSON 字符串，以儲存在單一個 Entry.Content 欄位
    // 後端 Go 程式碼將解析這個 JSON 字符串
    return {
        title: entryTitle.trim(),
        content: JSON.stringify(entries) 
    };
}
// 函式：處理儲存日誌 (由 editor.html 的按鈕呼叫)
async function saveEntry() {
    const entryData = collectEntryData();

    if (!entryData) {
        // 如果數據為空（例如標題或內容沒填），則 collectEntryData 會返回 null 並跳出 alert
        return;
    }

    const saveBtn = document.getElementById('saveBtn');
    saveBtn.disabled = true;
    saveBtn.textContent = '儲存中...';

    // 發送 POST 請求到後端 /entries 路由
    const result = await sendRequest('/entries', 'POST', entryData);

    saveBtn.disabled = false;
    saveBtn.textContent = '儲存日誌';

    if (result) {
        // 成功後提示
        alert('日誌儲存成功！Entry ID: ' + result.entry_id);
    } 
    // 失敗會由 sendRequest 內的 alert 處理
}


// 登入頁的初始化函式 (保持不變)
document.addEventListener('DOMContentLoaded', () => {
    // 這裡通常是 login.html 的邏輯，如果當前頁面是 login.html 才執行

    const authForm = document.getElementById('authForm');
    if (authForm) {
        // ... (login/register 邏輯) ...
    }
});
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
// 登出函式 (由 editor.html 的按鈕呼叫)
function logout() {
    sendRequest('/logout', 'POST').then(result => {
        if (result) {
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
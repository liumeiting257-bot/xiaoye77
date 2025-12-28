# 认证系统 API 文档

## 概述

后端已实现完整的 JWT 认证系统，支持刷新令牌旋转、单设备限制与令牌吊销。

**令牌有效期**：
- `access_token`: 7 天（用于 API 请求）
- `refresh_token`: 30 天（用于刷新访问令牌）

---

## 接口列表

### 1. 注册 `POST /api/register`

创建新用户账户并发放令牌。

**请求体**：
```json
{
  "username": "john_doe",
  "email": "john@example.com",
  "password": "securePassword123",
  "deviceId": "device-uuid-or-stable-id"  // 可选，缺省自动生成
}
```

**成功响应 (201)**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "user": {
      "id": "user-uuid",
      "username": "john_doe",
      "email": "john@example.com",
      "created_at": "2025-12-11T10:00:00Z"
    },
    "access_token": "eyJhbGc...",
    "refresh_token": "uuid-refresh-token",
    "expires_in": 604800,           // 7 天（秒）
    "refresh_expires_in": 2592000   // 30 天（秒）
  }
}
```

**失败响应**：
- 邮箱已存在：`409 { "code": "EMAIL_ALREADY_EXISTS", "message": "该邮箱已被注册" }`
- 用户名已存在：`409 { "code": "USERNAME_ALREADY_EXISTS", "message": "该用户名已被使用" }`
- 参数无效：`400 { "code": "INVALID_INPUT", ... }`

---

### 2. 登录 `POST /api/login`

用户登录获取访问与刷新令牌。

**请求体**：
```json
{
  "username": "john_doe",          // 用户名或邮箱
  "password": "securePassword123",
  "deviceId": "device-uuid"        // 可选，同一设备将撤销旧 token
}
```

**成功响应 (200)**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "user": {
      "id": "user-uuid",
      "username": "john_doe",
      "email": "john@example.com"
    },
    "access_token": "eyJhbGc...",
    "refresh_token": "uuid-refresh-token",
    "expires_in": 604800,
    "refresh_expires_in": 2592000
  }
}
```

**失败响应**：
- 用户不存在：`404 { "code": "USER_NOT_FOUND", "message": "用户不存在" }`
- 密码错误：`401 { "code": "INCORRECT_PASSWORD", "message": "密码错误" }`
- 参数无效：`400 { "code": "INVALID_INPUT", ... }`

---

### 3. 刷新令牌 `POST /api/auth/refresh`

使用刷新令牌获取新的访问令牌与刷新令牌（旋转机制）。

**请求体**：
```json
{
  "refresh_token": "uuid-refresh-token",
  "deviceId": "device-uuid"  // 可选；缺省会进行 UA+IP hash 验证
}
```

**成功响应 (200)**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "access_token": "new-eyJhbGc...",
    "refresh_token": "new-uuid-refresh-token",  // 新令牌，旧令牌已吊销
    "expires_in": 604800,
    "refresh_expires_in": 2592000
  }
}
```

**失败响应**：
- 刷新令牌无效/过期/已吊销：`401 { "code": "INVALID_TOKEN", "message": "刷新令牌无效或已过期" }`
- 设备不匹配（单设备模式）：`401 { "code": "INVALID_TOKEN", "message": "刷新令牌无效或已过期" }`
- 设备ID缺失：`401 { "code": "INVALID_TOKEN", ... }`
- 参数无效：`400 { "code": "INVALID_INPUT", ... }`

---

### 4. 登出 `POST /api/auth/logout`

吊销当前刷新令牌，使其失效。

**请求体**：
```json
{
  "refresh_token": "uuid-refresh-token",
  "deviceId": "device-uuid"  // 可选
}
```

**成功响应 (200)**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "message": "logged out"
  }
}
```

**失败响应**：
- 服务器错误：`500 { "code": "INTERNAL_SERVER_ERROR", "message": "登出失败", ... }`

---

## 令牌使用

### 发送请求

在所有需要认证的 API 请求中，在 `Authorization` 头中包含 `access_token`：

```http
GET /api/profile HTTP/1.1
Authorization: Bearer eyJhbGc...
```

### 处理过期

当 `access_token` 过期（401 响应），前端应：
1. 自动调用 `/auth/refresh` 刷新令牌
2. 重试原请求
3. 若刷新失败，清空本地状态并跳转至登录页

---

## 前端实现指南

### 1. 存储策略

| 令牌 | 存储位置 | 安全建议 |
|------|---------|---------|
| access_token | 内存 / LocalStorage | 短时效（7 天），内存优先避免 XSS |
| refresh_token | 安全存储 | 使用 HttpOnly Cookie（Web）或 Keychain/Keystore（移动） |
| deviceId | LocalStorage / 持久化存储 | 稳定标识，首次安装生成 UUID |

### 2. 登录流程

```typescript
async function login(username: string, password: string, deviceId?: string) {
  const res = await fetch('/api/login', {
    method: 'POST',
    body: JSON.stringify({
      username,
      password,
      deviceId: deviceId || getOrGenerateDeviceId()
    })
  });
  
  if (res.ok) {
    const { data } = await res.json();
    
    // 存储令牌
    setAccessToken(data.access_token);
    setRefreshToken(data.refresh_token);
    setDeviceId(data.deviceId || getOrGenerateDeviceId());
    
    // 记录过期时间
    setTokenExpiry(Date.now() + data.expires_in * 1000);
    setRefreshTokenExpiry(Date.now() + data.refresh_expires_in * 1000);
    
    return data.user;
  }
  
  // 错误处理
  const error = await res.json();
  throw new Error(error.data.message);
}
```

### 3. 刷新令牌拦截器

```typescript
// axios 示例
const api = axios.create();

api.interceptors.response.use(
  response => response,
  async error => {
    const originalRequest = error.config;
    
    // 检测 401 且未重试过
    if (error.response?.status === 401 && !originalRequest._retry) {
      originalRequest._retry = true;
      
      try {
        const refreshToken = getRefreshToken();
        const deviceId = getDeviceId();
        
        const { data } = await axios.post('/api/auth/refresh', {
          refresh_token: refreshToken,
          deviceId
        });
        
        // 更新令牌
        setAccessToken(data.access_token);
        setRefreshToken(data.refresh_token);
        
        // 更新请求头并重试
        originalRequest.headers.Authorization = `Bearer ${data.access_token}`;
        return api(originalRequest);
      } catch (refreshError) {
        // 刷新失败，清空状态
        clearTokens();
        window.location.href = '/login';
        return Promise.reject(refreshError);
      }
    }
    
    return Promise.reject(error);
  }
);
```

### 4. 启动时验证

```typescript
async function verifyTokenOnStartup() {
  const accessToken = getAccessToken();
  const refreshToken = getRefreshToken();
  
  if (!accessToken || !refreshToken) {
    // 未登录
    return false;
  }
  
  // 检查 access_token 是否即将过期（距离过期<5分钟）
  const expiry = getTokenExpiry();
  if (Date.now() > expiry - 5 * 60 * 1000) {
    try {
      // 主动刷新
      const res = await fetch('/api/auth/refresh', {
        method: 'POST',
        body: JSON.stringify({
          refresh_token: refreshToken,
          deviceId: getDeviceId()
        })
      });
      
      if (res.ok) {
        const { data } = await res.json();
        setAccessToken(data.access_token);
        setRefreshToken(data.refresh_token);
        return true;
      }
    } catch (e) {
      clearTokens();
      return false;
    }
  }
  
  return true;
}
```

### 5. 登出流程

```typescript
async function logout() {
  try {
    await fetch('/api/auth/logout', {
      method: 'POST',
      body: JSON.stringify({
        refresh_token: getRefreshToken(),
        deviceId: getDeviceId()
      })
    });
  } catch (e) {
    console.warn('Logout request failed:', e);
  } finally {
    // 无论如何都清空本地状态
    clearTokens();
    window.location.href = '/login';
  }
}
```

### 6. 并发刷新防抖

```typescript
let refreshPromise: Promise<string> | null = null;

async function getValidAccessToken() {
  const token = getAccessToken();
  const expiry = getTokenExpiry();
  
  // Token 仍有效
  if (Date.now() < expiry) {
    return token;
  }
  
  // 避免多个请求同时触发刷新
  if (!refreshPromise) {
    refreshPromise = (async () => {
      try {
        const res = await fetch('/api/auth/refresh', {
          method: 'POST',
          body: JSON.stringify({
            refresh_token: getRefreshToken(),
            deviceId: getDeviceId()
          })
        });
        
        if (res.ok) {
          const { data } = await res.json();
          setAccessToken(data.access_token);
          setRefreshToken(data.refresh_token);
          return data.access_token;
        } else {
          throw new Error('refresh failed');
        }
      } finally {
        refreshPromise = null;
      }
    })();
  }
  
  return refreshPromise;
}
```

---

## 设备ID策略

### Web 端
```typescript
function getOrGenerateDeviceId(): string {
  let deviceId = localStorage.getItem('deviceId');
  if (!deviceId) {
    deviceId = generateUUID();
    localStorage.setItem('deviceId', deviceId);
  }
  return deviceId;
}
```

### 移动端（Flutter/React Native）
```dart
// Flutter 示例
final deviceId = await getDeviceInfo(); // 使用设备唯一标识
// 或手动生成一次性 UUID 存入 SecureStorage
```

---

## 错误码参考

| 错误码 | HTTP | 说明 | 处理建议 |
|--------|------|------|---------|
| USER_NOT_FOUND | 404 | 用户不存在 | 提示用户并清空表单 |
| INCORRECT_PASSWORD | 401 | 密码错误 | 提示用户重新输入 |
| EMAIL_ALREADY_EXISTS | 409 | 邮箱已注册 | 提示用户使用其他邮箱或直接登录 |
| USERNAME_ALREADY_EXISTS | 409 | 用户名已使用 | 提示用户使用其他用户名 |
| INVALID_TOKEN | 401 | Token 无效/过期 | 清空状态，跳转登录 |
| INVALID_INPUT | 400 | 参数无效 | 检查请求体格式 |
| INTERNAL_SERVER_ERROR | 500 | 服务器错误 | 重试或联系支持 |

---

## 安全建议

1. **HTTPS only**: 所有认证请求必须通过 HTTPS。
2. **避免在 URL 中传递 token**：使用请求头或请求体。
3. **定期主动刷新**：在用户活跃时每 6 天（或自定义间隔）刷新一次 refresh_token。
4. **多设备管理**（可选）：前端传递 `deviceId` 时，后端单设备模式会自动吊销同设备的旧 token。
5. **清理过期 token**：定期清理本地存储中的过期令牌记录。

---

## 常见问题

**Q: 为什么刷新失败会返回 401？**  
A: 刷新令牌已过期（30 天）、被吊销或被重放攻击检测。此时需要用户重新登录。

**Q: 同一用户登录多个设备后会发生什么？**  
A: 默认支持多设备并存。如前端传递 `deviceId`，新登录会吊销该设备的旧 refresh_token。

**Q: 刷新令牌旋转是什么意思？**  
A: 每次刷新后，旧的 refresh_token 立即失效，返回新的 refresh_token。这防止了重放攻击。

**Q: 如何处理时钟不同步的问题？**  
A: 后端使用服务器时间验证令牌。若客户端时钟严重偏差，建议同步系统时间。

---

## 更新日志

**v1.0.0 (2025-12-11)**
- ✅ 基础认证（注册、登录）
- ✅ 刷新令牌旋转机制
- ✅ 单设备令牌限制
- ✅ 令牌吊销与登出

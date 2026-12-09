# Expense App

Ứng dụng quản lý chi tiêu cá nhân đa người dùng (multi-user), tách biệt dữ liệu tuyệt đối theo từng tài khoản.

## Công nghệ sử dụng

- **Backend**: Go 1.26 (`net/http` ServeMux), SQLite (`modernc.org/sqlite`), bcrypt, HttpOnly session cookie.
- **Frontend**: Angular (standalone components), TypeScript, SCSS, Chart.js.
- **Kiểm thử**: `go test`, Vitest/Angular CLI, Playwright E2E.

## Yêu cầu môi trường (Local)

- Go `1.22+` (khuyến nghị `1.26`)
- Node.js `20+` / `22+` và npm

## Biến môi trường

Xem mẫu tại [`.env.example`](.env.example):

| Biến | Mặc định | Mô tả |
|---|---|---|
| `PORT` | `8080` | Cổng HTTP của Go server |
| `DB_PATH` | `./data/expense.db` | Đường dẫn file SQLite |
| `COOKIE_SECURE` | `true` | Đặt `false` khi chạy HTTP ở local; giữ `true` khi deploy HTTPS (Render) |
| `SESSION_TTL_HOURS` | `720` | Thời hạn phiên đăng nhập (giờ) |
| `STATIC_DIR` | `../web/dist/web/browser` | Thư mục chứa bản build Angular để Go phục vụ trực tiếp |

## Chạy ở môi trường Local (Development)

1. **Chạy Backend (Go)** (cần đặt `COOKIE_SECURE=false` nếu dùng HTTP):
   ```powershell
   cd api
   $env:COOKIE_SECURE="false"
   go run ./cmd/server
   ```
2. **Chạy Frontend (Angular dev server)** ở terminal thứ hai:
   ```powershell
   cd web
   npm install
   npm start
   ```
   Mở trình duyệt tại `http://localhost:4200` (Angular proxy tự chuyển `/api/*` sang `http://127.0.0.1:8080`).

## Chạy toàn bộ kiểm thử

```powershell
# 1. Backend Go
cd api
go build ./...
go vet ./...
go test ./...

# 2. Frontend Angular
cd ..\web
npm run lint
npm test -- --watch=false
npm run build

# 3. E2E Playwright (cần build web trước để Go serve giao diện)
cd ..\e2e
npx playwright test
```

## Build & Chạy bằng Docker

```bash
docker build -t expense-app .
docker run -p 8080:8080 -e COOKIE_SECURE=false -v expense_data:/app/data expense-app
```

Truy cập `http://localhost:8080`.

## Deploy lên Render.com

1. Push repository (có `Dockerfile`) lên GitHub/GitLab.
2. Trên Render Dashboard: **New + → Web Service** → chọn repo → **Language: Docker**.
3. Đặt **Health Check Path**: `/api/health`.
4. Thêm Environment Variables:
   - `COOKIE_SECURE=true`
   - `SESSION_TTL_HOURS=720`
   - `STATIC_DIR=/app/static`
   - `DB_PATH=/var/data/expense.db` *(nếu gắn Persistent Disk tại `/var/data`)*
5. **Lưu ý về SQLite**: Gói Free của Render không giữ dữ liệu ổ đĩa khi sleep/redeploy; để lưu dữ liệu lâu dài, sử dụng Render Persistent Disk gắn vào `/var/data`.
# Lab 11 — RESTful Order Management Service & OpenAPI 3.0

## 1. Ý tưởng trình bày (4 tiêu chí cốt lõi)
- **Chuẩn REST Richardson Level 2+**: Định danh tài nguyên bằng danh từ `/api/v1/orders/{id}`, dùng đúng HTTP Verb (`GET, POST, PUT, DELETE`) và mã trạng thái ngữ nghĩa (`200, 201, 400, 401, 404, 409 Conflict`).
- **HATEOAS (Richardson Level 3)**: Trường `_links` tự động thay đổi theo trạng thái đơn hàng:
  - Khi `CREATED`: gợi ý `pay`, `cancel`, `delete`.
  - Khi `PAID`: ẩn `delete`/`pay`, chỉ mở link `ship` (nếu cố gọi `DELETE` sẽ trả `409 Conflict`).
- **JWT Bearer Filter**: Ký và xác thực token chuẩn `HS256` (HMAC-SHA256) trên mọi API bảo vệ.
- **Contract-First với OpenAPI 3.0**: Đặc tả đầy đủ schema, security và paths trong file `openapi.yaml`.

## 2. Cách chạy
```powershell
cd Lab_11
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

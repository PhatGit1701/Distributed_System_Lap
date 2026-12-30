# Lab 11 — RESTful Order Management & OpenAPI 3.0

## 1. Ý tưởng trình bày
- Viết bằng **Go + Gin**, đúng stack đề yêu cầu.
- **REST Level 2**: danh từ `/api/v1/orders/{id}`, đúng HTTP verb và status code (200, 201, 400, 401, 404, 405, 409).
- **HATEOAS (Level 3)**: `_links` chỉ hiện các thao tác hợp lệ ở trạng thái hiện tại. Link và handler cùng đọc một bảng `transitions` nên không lệch nhau.
- **JWT HS256**: filter chạy trước mọi API đơn hàng, kiểm tra chữ ký và hạn dùng.
- **OpenAPI 3.0**: file `openapi.yaml`, tải được tại `/openapi.yaml`. Có test so khớp với router.

## 2. Cách chạy
```powershell
cd Lab_11
go run .          # chạy kịch bản demo
go run . serve    # chạy server thật ở http://127.0.0.1:8081
```
Chạy kiểm thử:
```powershell
go test -v ./...
```
Lần chạy đầu Go sẽ tải Gin nên cần có mạng.

Gọi thử khi server đang chạy (dán token mà server in ra):
```powershell
$h = @{ Authorization = "Bearer <token>" }
Invoke-RestMethod http://127.0.0.1:8081/api/v1/orders/101 -Headers $h
Invoke-RestMethod http://127.0.0.1:8081/api/v1/orders/101/pay -Method Post -Headers $h
```

## 3. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| RESTful Resource Design & HTTP Verbs (35%) | `Router()`, các handler; test `TestStatusCodes` |
| HATEOAS & State Transitions (25%) | `transitions`, `withLinks()`; test `TestLinksMatchBehaviour` |
| JWT Filter & Error Handling (25%) | `jwtFilter()`, `verifyJWT()`, `abort()` |
| OpenAPI 3.0 & Documentation (15%) | `openapi.yaml`, REPORT.md |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)

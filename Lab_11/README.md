# Lab 11 — RESTful Order Management & OpenAPI 3.0

## 1. Thông tin chung
| | |
| :--- | :--- |
| **Trường** | Khoa Công nghệ Thông tin 2, Học viện Công nghệ Bưu chính Viễn thông - Phân viện Thành phố Hồ Chí Minh |
| **Môn học phần** | INT1405 - Hệ thống Phân tán |
| **Giảng viên** | Lê Hà Thanh |
| **Mã sinh viên** | N23DCCN113 |
| **Họ và tên** | Trần Tấn Phát |
| **Email trường** | n23dccn113@student.ptithcm.edu.vn |
| **Email tạo repo** | tahpnatnart@gmail.com |

## 2. Mô tả bài tập
- **Thuộc**: Chương 11 (Lecture 11) - Web Services and SOA
- **Tên bài**: RESTful Order Management & OpenAPI Simulator
- **Nhiệm vụ**: Xây dựng REST service quản lý đơn hàng đạt Richardson Level 2+, có tài liệu OpenAPI 3.0.
- **Yêu cầu**:
  - Tài nguyên `/api/v1/orders` với GET, POST, PUT, DELETE.
  - Đúng status code: 200, 201, 400, 404, 409.
  - Bộ lọc xác thực JWT Bearer Token.
  - HATEOAS `_links` cho các chuyển trạng thái Pay, Cancel, Ship.
  - Xuất file đặc tả OpenAPI 3.0 YAML hợp lệ.
- **Sản phẩm cần nộp**: Mã nguồn REST service, file OpenAPI 3.0 YAML, trace HTTP.
- **Ngôn ngữ**: Go

## 3. Ý tưởng
- Viết bằng **Go + Gin**, đúng stack đề yêu cầu.
- **REST Level 2**: danh từ `/api/v1/orders/{id}`, đúng HTTP verb và status code (200, 201, 400, 401, 404, 405, 409).
- **HATEOAS (Level 3)**: `_links` chỉ hiện các thao tác hợp lệ ở trạng thái hiện tại. Link và handler cùng đọc một bảng `transitions` nên không lệch nhau.
- **JWT HS256**: filter chạy trước mọi API đơn hàng, kiểm tra chữ ký và hạn dùng.
- **OpenAPI 3.0**: file `openapi.yaml`, tải được tại `/openapi.yaml`. Có test so khớp với router.

## 4. Cài đặt và cách chạy
**Cài đặt**

1. Cài Go 1.22 trở lên từ https://go.dev/dl, mở terminal mới và kiểm tra bằng `go version`.
2. Tải mã nguồn:
```powershell
git clone -b Lab_11 https://github.com/PhatGit1701/Distributed_System_Lap.git
cd Distributed_System_Lap
```
Lab này dùng thư viện Gin, nên lần chạy đầu cần có mạng để Go tự tải về.

**Chạy chương trình**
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

## 5. Ảnh chụp màn hình
![Kết quả chạy Lab 11](./images/run.png)

## 6. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| RESTful Resource Design & HTTP Verbs (35%) | `Router()`, các handler; test `TestStatusCodes` |
| HATEOAS & State Transitions (25%) | `transitions`, `withLinks()`; test `TestLinksMatchBehaviour` |
| JWT Filter & Error Handling (25%) | `jwtFilter()`, `verifyJWT()`, `abort()` |
| OpenAPI 3.0 & Documentation (15%) | `openapi.yaml`, REPORT.md |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)

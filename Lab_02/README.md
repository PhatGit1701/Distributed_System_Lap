# Lab 02 — Communication & Naming (RPC Stub + Mini Chord DHT)

## 1. Ý tưởng trình bày
- **RPC stub tự viết**: client stub đóng gói tham số thành khung `[4 byte độ dài][JSON]`, server stub mở gói và gọi thủ tục cục bộ.
- **Mini-DHT**: tên dịch vụ được băm SHA-1 lên vòng 0..255, khóa `k` lưu tại successor của `k`.
- **Finger Table**: mỗi bước nhảy tới finger xa nhất nên tra cứu mất `O(log N)` hop. Có cả **iterative** và **recursive**.
- **Messaging client**: gửi message theo tên. Khi đích đổi IP và đăng ký lại, client vẫn tìm được.
- **Chịu lỗi**: mỗi bản ghi có 2 bản sao trên successor list, node chủ sập vẫn tra cứu được.

## 2. Cách chạy
```powershell
cd Lab_02
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 3. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| RPC Stub / DNS Zone Configuration (40%) | `Call()`, `Serve()`, `writeFrame()`, `readFrame()`; chọn hướng RPC stub |
| Resolution & Query Trace Verification (40%) | trace mục [2] iterative, [3] recursive, [4] RPC end-to-end |
| Short Lab Summary (20%) | REPORT.md |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)

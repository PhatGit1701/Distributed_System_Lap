# Lab 02 — Mini Chord DHT (Định Danh & Định Tuyến Phân Tán)

## 1. Ý tưởng trình bày (4 ý cốt lõi)
- **Định danh độc lập vị trí**: Mỗi node và mỗi tên service được băm bằng **SHA-1** lên vòng định danh `0..255` (`M = 8` bit).
- **Quy tắc lưu trữ Chord**: Khóa `k` được lưu tại **Successor** — node đầu tiên theo chiều kim đồng hồ có `nodeID >= keyID`.
- **Định tuyến `O(log N)` bằng Finger Table**: Mỗi node giữ bảng `M` dòng (`start = (ID + 2^i) mod 256`). Khi tìm khóa ở xa, node nhảy bước lớn qua `closestPrecedingFinger` thay vì đi tuần tự từng node.
- **Chịu được thay đổi IP/Port**: Khi service đổi địa chỉ vật lý, chỉ cần cập nhật bản ghi trên DHT, client tra cứu theo tên logic vẫn tìm thấy địa chỉ mới.

## 2. Cách chạy
```powershell
cd Lab_02
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

# Lab 03 — Logical Clock Simulator (Lamport & Vector Clocks)

## 1. Ý tưởng trình bày (3 công thức cốt lõi)
- **Giao tiếp qua Queue**: 3 tiến trình `P0, P1, P2` chạy trên 3 goroutine độc lập, chỉ trao đổi qua channel `Inbox` (không chia sẻ biến đồng hồ toàn cục).
- **Lamport Clock (số nguyên `L`)**:
  - Sự kiện `Local` / `Send`: `L = L + 1`
  - Sự kiện `Receive`: `L = max(L, L_msg) + 1`
- **Vector Clock (mảng `V[3]`) & Phát hiện xung đột đồng thời (`||`)**:
  - `Receive`: lấy `max` từng phần tử `V[k] = max(V[k], V_msg[k])`, sau đó `V[i]++`.
  - Hai vector `A` và `B` **đồng thời (`A || B`)** khi `!(A <= B)` và `!(B <= A)` (tức không có quan hệ nhân quả, ví dụ `[0,0,1] || [2,1,0]`).

## 2. Cách chạy
```powershell
cd Lab_03
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

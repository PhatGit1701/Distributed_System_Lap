# Lab 10 — Secure Group Multicast (LKH) & ABAC

## 1. Ý tưởng trình bày
- Key Server giữ cây khóa nhị phân cho 8 thành viên (h = 3). Mỗi client giữ khóa lá, các KEK trên đường đi và khóa gốc `K_0`.
- **Join: 3 khối** (`h`). Khóa mới của mỗi nút được mã hóa bằng khóa cũ của chính nút đó.
- **Leave: 5 khối** (tối đa `2h = 6`). Khóa mới được mã hóa bằng khóa các nút con, bỏ lá vừa rời.
- Nội dung multicast mã hóa AES-256-GCM bằng `K_0`.
- **ABAC**: cho phép khi `Role == Publisher`, `Action == MULTICAST` và giờ trong khoảng 08:00 đến 18:00.

## 2. Cách chạy
```powershell
cd Lab_10
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 3. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| LKH Binary Tree & Rekeying (35%) | `KeyServer.join()`, `leave()`, `Client.receive()` |
| AES Multicast Encryption (30%) | `seal()`, `open()`; trace `[VERIFY]` |
| ABAC Policy Engine (25%) | `Evaluate()`; trace phần 3 |
| Code Structure & Design Report (10%) | REPORT.md |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)

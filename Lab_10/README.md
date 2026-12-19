# Lab 10 — Secure Group Multicast (LKH) & ABAC Policy Simulator

## 1. Ý tưởng trình bày (3 ý cốt lõi)
- **Cây khóa nhị phân LKH (`N = 8` thành viên, chiều cao `h = 3`)**:
  - Nếu dùng nhóm phẳng thông thường, mỗi lần 1 người rời nhóm phải gửi riêng `N - 1` bản mã đổi khóa (`O(N)`).
  - Với cây LKH, mỗi thành viên chỉ giữ khóa lá + các khóa KEK trên đường lên gốc `K_0` (`h + 1` khóa). Khi **Join** hoặc **Leave**, Key Server chỉ cần cập nhật dọc nhánh đó với tối đa `2 * log2(N)` khối mã hóa (`O(log N)`).
- **Forward & Backward Secrecy + AES-256-GCM**:
  - Thành viên mới vào không đọc được tin cũ (**Forward Secrecy**); thành viên vừa rời (`CLIENT_7`) không giải mã được bản tin multicast mới mã hóa bằng `K_0` mới (**Backward Secrecy**).
- **ABAC Policy Engine**: Kiểm tra thuộc tính động trước khi phát tin: chỉ cho phép khi `Role == "Publisher"` VÀ thời gian nằm trong giờ hành chính `08:00 – 18:00`.

## 2. Cách chạy
```powershell
cd Lab_10
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

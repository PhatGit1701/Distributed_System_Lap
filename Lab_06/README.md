# Lab 06 — Quorum-Based Key-Value Store (Gifford)

## 1. Ý tưởng trình bày
- Mỗi replica 1 phiếu. Đọc cần `NR` phiếu, ghi cần `NW` phiếu, trên tổng `N`.
- **Luật 1** `NR + NW > N`: tập đọc luôn chung ít nhất 1 replica với lần ghi mới nhất, nên luôn thấy version mới nhất.
- **Luật 2** `NW > N/2`: hai lần ghi luôn chung ít nhất 1 replica, nên không thể có hai giá trị khác nhau cùng version.
- Đọc: hỏi `NR` replica, lấy version cao nhất. Ghi: xin đủ `NW` phiếu trước, rồi ghi version lớn nhất + 1.
- **Đánh đổi**: `NR` nhỏ thì đọc rẻ và chịu lỗi đọc tốt, nhưng ghi đắt và dễ bị chặn.

## 2. Cách chạy
```powershell
cd Lab_06
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 3. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| Gifford Quorum Inequality Validation (45%) | `Config.Validate()`; phần A; test vét cạn `TestValidatorMatchesExhaustiveBehaviour` |
| Read/Write Configuration Tests (35%) | phần B (read-heavy, write-heavy), phần D (crash tolerance) |
| Documentation & Trace Output (20%) | REPORT.md, output/trace.txt |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)

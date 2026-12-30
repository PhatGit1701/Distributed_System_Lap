# Lab 04 — Distributed Leader Election (Bully)

## 1. Ý tưởng trình bày
- 5 tiến trình `P1..P5` giao tiếp qua TCP socket, ID lớn nhất còn sống làm leader. Ban đầu là `P5`.
- **Phát hiện lỗi tự động**: mỗi node chạy vòng heartbeat `PING` leader, quá 150 ms không trả lời thì phát động bầu cử.
- **Bully**: gửi `ELECTION` lên các ID lớn hơn. Có ai trả `OK` thì nhường, không ai trả lời thì tự thắng và gửi `COORDINATOR`.
- Đã nhận `OK` mà chờ 1,5 giây không thấy `COORDINATOR` thì bầu lại, phòng khi node lớn hơn cũng sập giữa chừng.

## 2. Cách chạy
```powershell
cd Lab_04
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```

## 3. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| Election Protocol Logic (40%) | `StartElection()`, `challenge()`, `serve()` |
| Automated Failure Detection (30%) | `heartbeatLoop()`; không có lệnh nào gọi bầu cử bằng tay |
| Execution Trace Output (20%) | output/trace.txt |
| Design Report (10%) | REPORT.md và bản Word 2 trang `REPORT.docx` |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)

# Lab 03 — Logical Clock Simulator (Lamport & Vector Clocks)

## 1. Ý tưởng trình bày
- 3 worker `P0, P1, P2` là 3 goroutine, mỗi worker giữ đồng hồ riêng và chỉ trao đổi qua channel.
- **Lamport**: Local/Send `L = L + 1`; Receive `L = max(L, L_msg) + 1`.
- **Vector**: Receive lấy max từng phần tử rồi `V[i]++`.
- **Conflict** `A || B` khi không có `A <= B` và cũng không có `B <= A`. Khi nhận message, chương trình so vector của message với vector cục bộ **trước khi merge**.
- Phần A chạy đúng trace trong slide, phần B là bộ sinh sự kiện ngẫu nhiên.

## 2. Cách chạy
```powershell
cd Lab_03
go run .
```
Chạy kiểm thử:
```powershell
go test -v ./...
```
Chạy lại đúng một kịch bản ngẫu nhiên: `go run . -seed 42 -events 10`. Cùng seed cho cùng lựa chọn của từng worker, nhưng thứ tự xen kẽ giữa các worker vẫn do bộ lập lịch quyết định.

## 3. Đối chiếu rubric
| Tiêu chí | Nằm ở đâu |
| :--- | :--- |
| Lamport Clock Update Mechanics (25%) | `tick()`, `Receive()`; test `TestReceiveRules` |
| Vector Clock Merge Logic (35%) | `Merge()`; test `TestRandomSimulationInvariants` |
| Concurrency Conflict Detection (20%) | `IsConcurrent()`, `Event.Conflict()` |
| Code Quality & Logging (20%) | `sink()`, output/trace.txt |

Báo cáo thiết kế: [REPORT.md](./REPORT.md) · Trace mẫu: [output/trace.txt](./output/trace.txt)

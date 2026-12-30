# Lab 07: Thiết kế Session Proxy

## 1. Kiến trúc

```
  CLIENT_A --> SessionProxy A (V_read, V_write) --+
                                                  |    +----+
  CLIENT_B --> SessionProxy B (V_read, V_write) --+--> | S1 | clock, log, data
                                                  +--> | S2 |
                                                  +--> | S3 |
                                                       +----+
```

`clock[i]` của một replica là số thao tác ghi khởi phát tại S(i+1) mà nó đã áp dụng. `log` giữ các thao tác theo đúng thứ tự áp dụng.

## 2. Quy trình đọc

1. Hỏi clock của replica đích.
2. Kiểm tra `clock >= V_write` (Read-Your-Writes) và `clock >= V_read` (Monotonic Reads).
3. Nếu thiếu: gửi clock của đích cho từng replica khác qua `FETCH_OPS`, nhận về đúng các thao tác còn thiếu, áp vào đích. Lặp lại mỗi 50 ms tới khi đủ, tối đa 2 giây.
4. Đọc và cập nhật `V_read = max(V_read, clock)`.

## 3. Vì sao cần hai vector

Client B ghi ở S2, Client A đọc thấy ở S2 rồi chuyển sang S3. A không ghi gì nên `V_write` không phát hiện được S3 bị cũ, chỉ `V_read` phát hiện được. Test `TestMonotonicReads` kiểm tra đúng trường hợp này.

## 4. Các quyết định thiết kế

| Vấn đề | Cách làm |
| :--- | :--- |
| Áp thao tác cách quãng làm clock sai | chỉ nhận thao tác có `Seq = clock[origin] + 1` |
| Hai client ghi cùng key ở hai replica | mỗi thao tác có Lamport timestamp, bản lớn hơn thắng ở mọi replica |
| Client đọc bản mới ở S2 rồi ghi ở S3 đang cũ | proxy gửi kèm Lamport đã thấy, nên bản ghi sau vẫn thắng |
| Replica nguồn sập | thử các replica khác; hết 2 giây thì trả `ErrStale` |

## 5. Kết quả

| Kịch bản | Đọc thẳng replica | Qua proxy |
| :--- | :--- | :--- |
| Ghi S1, đọc S2 | rỗng | 'Alice' |
| Đọc S2 thấy 'Alice Nguyen', chuyển sang S3 | rỗng | 'Alice Nguyen' |
| S1 sập khi chỉ mình nó có bản mới | bản cũ | từ chối sau 2 giây |

## 6. Giới hạn

Proxy chọn nhất quán thay vì sẵn sàng khi thiếu dữ liệu. Log không được thu gọn nên tăng mãi. Bài chỉ cài hai trong bốn session guarantee, đúng yêu cầu đề.

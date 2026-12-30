# Lab 06: Gifford Quorum Key-Value Store

Slide Lecture 06 không có trang đề lab riêng, nên bài làm theo bảng rubric và Slide 37, 38.

## 1. Luồng đọc và ghi (N = 5, NR = 3, NW = 3)

```
   WRITE "Alice"                          READ
        |                                   |
   +----+----+                         +----+----+
   v    v    v                         v    v    v
  S1   S2   S3   S4   S5       S1  S2  S3   S4   S5
  v1   v1   v1   v0   v0       v1  v1  v1   v0   v0
                                       ^^
                         phần giao nhau, version cao nhất = v1
```

## 2. Hai bất đẳng thức

Write quorum có NW phần tử, read quorum có NR phần tử, cùng lấy từ N replica. Nếu chúng không giao nhau thì cần ít nhất NR + NW replica. Vậy `NR + NW > N` buộc chúng phải giao nhau. Lập luận tương tự cho hai write quorum: `2 x NW > N`.

Code so sánh `2*NW > N` thay vì `NW > N/2`, vì phép chia nguyên của Go làm tròn xuống. Với N = 5, `N/2` ra 2 thay vì 2,5.

Để chắc validator đúng, test duyệt **mọi** cấu hình N từ 1 đến 5 và **mọi** cặp quorum có thể, rồi so với kết quả đọc ghi thực tế. Hai bên khớp hoàn toàn.

## 3. So sánh cấu hình

10.000 thao tác, quorum chọn ngẫu nhiên. "Chi phí" là số replica trung bình phải liên lạc mỗi thao tác.

| Cấu hình | Hợp lệ | Chi phí khi 90% đọc | Chi phí khi 90% ghi | Lần đọc cũ (90% đọc) |
| :--- | :---: | ---: | ---: | ---: |
| NR=1, NW=5 | có | **1.41** | 4.62 | 0 |
| NR=2, NW=4 | có | 2.20 | 3.81 | 0 |
| NR=3, NW=3 | có | 3.00 | **3.00** | 0 |
| NR=2, NW=2 | không | 2.00 | 2.00 | 3351 |

- Tải đọc nhiều: chọn NR=1, NW=5.
- Tải ghi nhiều: chọn NR=3, NW=3. Đây là NW nhỏ nhất mà Luật 2 cho phép với N = 5. NW=1, NR=5 ghi rẻ nhất nhưng vi phạm Luật 2, hai client có thể ghi hai giá trị khác nhau cùng version.
- NR=2, NW=2 trông rẻ nhưng khoảng 37% số lần đọc trả dữ liệu cũ.

## 4. Chịu lỗi

| Cấu hình | Đọc được khi sập tối đa | Ghi được khi sập tối đa |
| :--- | :---: | :---: |
| NR=1, NW=5 | 4 | 0 |
| NR=2, NW=4 | 3 | 1 |
| NR=3, NW=3 | 2 | 2 |

Công thức: đọc chịu được N − NR, ghi chịu được N − NW. Khi thiếu quorum, thao tác bị từ chối và không replica nào bị ghi dở.

## 5. Giới hạn

Các replica nằm trong một tiến trình và các thao tác chạy tuần tự, để tập trung vào luật quorum. Bản dùng TCP socket, có gossip và tombstone nằm ở Lab 08. Hai client ghi đồng thời thật sự cần thêm khóa hoặc hai pha trên write quorum.

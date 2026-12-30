# Lab 10: Thiết kế LKH Multicast & ABAC

## 1. Cây khóa

```
                       1 (K_0, khóa gốc)
               /                       \
              2                         3
           /     \                   /     \
          4       5                 6       7
        /  \    /  \             /  \    /  \
       8    9  10   11          12   13  14   15
       C0   C1  C2   C3         C4   C5  C6   C7
```

C3 giữ khóa của các nút 11, 5, 2, 1. Client nói chuyện với Key Server qua TCP bằng ba lệnh JOIN, LEAVE, SEND, mỗi lệnh được mã hóa bằng khóa lá nên không ai giả danh được.

## 2. Rekey khi Join (C3 vào nhóm)

| Khối | Khóa mới của nút | Mã hóa bằng | Ai mở được |
| :---: | :---: | :--- | :--- |
| 1 | 5 | khóa cũ của nút 5 | C2 |
| 2 | 2 | khóa cũ của nút 2 | C0, C1, C2 |
| 3 | 1 | khóa cũ của nút 1 | mọi thành viên cũ |

Tổng h = 3 khối, đúng như slide. C3 nhận riêng ba khóa mới, mã hóa bằng khóa lá. C3 không biết khóa cũ nên không đọc được tin đã ghi lại trước đó.

## 3. Rekey khi Leave (C7 rời nhóm)

Không dùng khóa cũ được vì C7 đang giữ chúng.

| Khối | Khóa mới của nút | Mã hóa bằng |
| :---: | :---: | :--- |
| 1 | 7 | khóa lá 14 (C6) |
| 2, 3 | 3 | khóa nút 6, khóa **mới** nút 7 |
| 4, 5 | 1 | khóa nút 2, khóa **mới** nút 3 |

Slide ghi 6 khối theo công thức d x h = 2 x 3. Công thức đó đếm cả khối mã hóa bằng khóa lá 15 của C7. Bài này bỏ khối đó, vì gửi nó đi thì C7 giải mã được khóa mới của nút 7, rồi lần lượt nút 3 và khóa gốc. Do đó số khối thực tế là 2h − 1 = 5, vẫn O(log N). Nhóm phẳng cần N − 1 = 7 khối, và khoảng cách tăng nhanh theo N: với 1024 thành viên là 19 so với 1023.

## 4. Tên gọi Forward và Backward Secrecy

Bảng đề bài gọi Join là Forward Secrecy và Leave là Backward Secrecy, code theo cách gọi đó. Nhiều tài liệu dùng ngược lại: *backward secrecy* là người mới không đọc được tin cũ, *forward secrecy* là người đã rời không đọc được tin mới. Cả hai tính chất đều được cài và kiểm chứng.

## 5. ABAC

| Thuộc tính | Nguồn | Điều kiện |
| :--- | :--- | :--- |
| Subject.Role | tài khoản lưu ở server, client không tự khai | Publisher |
| Action | trong yêu cầu đã xác thực | MULTICAST |
| Time | đồng hồ server | 08:00 đến 18:00, tính cả hai đầu |

## 6. Kiểm chứng

- C3 thử giải mã mọi gói đã phát trước khi vào nhóm: 0 tin.
- C7 nghe lén cả gói rekey lẫn multicast sau khi rời: 0 tin.
- C6 và C7 cùng rời, sau đó C7 vào lại: các thành viên khác vẫn đọc bình thường.
- C2 giả làm Publisher C1: bị từ chối.

## 7. Giới hạn

Multicast được mô phỏng bằng nhiều kết nối TCP. Client mất kết nối đúng lúc rekey sẽ lỡ khóa mới và phải vào lại nhóm. Lệnh gửi lên server chưa có nonce chống replay (cơ chế đó nằm ở Lab 09).

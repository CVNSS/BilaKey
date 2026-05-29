# BilaKey

**BilaKey** là bộ gõ tiếng Việt tối giản cho Windows 64-bit, tập trung vào một mục tiêu duy nhất:

> **Unicode-only · CVNSS4.0 → Unicode · một file BilaKey.exe**

BilaKey được thiết kế theo hướng gọn nhẹ, dễ kiểm tra, dễ công bố mã nguồn và dễ dùng trong môi trường học tập, văn phòng và thử nghiệm công nghệ số.

## Điểm chính

- Chỉ dùng **Unicode**.
- Chỉ giữ **một kiểu gõ duy nhất: CVNSS4.0 → Unicode**.
- Không còn bảng mã cũ: TCVN3, VNI Windows, VPS, VISCII, BK HCM, Vietware...
- Không còn các kiểu gõ phụ như VIQR, Microsoft hoặc tự định nghĩa.
- Chạy ở **khay hệ thống Windows** với icon chữ **B**.
- Click icon **B** để mở/ẩn bảng điều khiển.
- Không cài service nền.
- Không ghi registry bắt buộc.
- Hướng tới bản portable: tải về, chạy `BilaKey.exe`.

## Bảng điều khiển

Bảng điều khiển được tinh giản còn các nội dung chính:

- **Bảng mã:** Unicode.
- **Kiểu gõ:** CVNSS4.0 → Unicode.
- **Phím chuyển:** Ctrl + Shift hoặc Alt + Z.
- **Hướng dẫn:** cách gõ tốc ký chữ Việt không dấu thời công nghệ số, chỉ dùng 26 chữ cái Latinh.
- **Thông tin:** Theo Bộ Quy tắc do hai tác giả Trần Tư Bình và Kiều Trường Lâm được cấp bản quyền SHTT năm 2020.
- **Nguồn:** Phần mềm được phát triển nhằm hỗ trợ gõ tiếng Việt Unicode có tích hợp CVNSS4.0 bởi Long Ngo.

## Cách build trên Windows

Yêu cầu:

- Windows 10/11 64-bit.
- Go 1.22 hoặc mới hơn.
- Git.

Chạy:

```bat
scripts\build_windows.cmd
```

File xuất ra:

```text
dist\BilaKey.exe
```

## Upload lên GitHub một lệnh

Cài GitHub CLI trước nếu chưa có:

```bat
winget install GitHub.cli
```

Sau đó chạy:

```bat
UPLOAD_TO_GITHUB.cmd
```

Mặc định script sẽ tạo/push repo:

```text
https://github.com/CVNSS/BilaKey
```

Nếu tài khoản của bạn chưa có quyền tạo repo trong tổ chức `CVNSS`, hãy đăng nhập bằng tài khoản có quyền hoặc đổi biến `ORG` trong file `UPLOAD_TO_GITHUB.cmd` thành namespace cá nhân.

## Giấy phép

Mã nguồn BilaKey được phát hành theo giấy phép MIT để thuận tiện cho học tập, kiểm thử, fork và phát triển tiếp.

## Lưu ý kỹ thuật

BilaKey hiện là tiện ích portable dùng low-level keyboard hook và SendInput Unicode. Đây chưa phải Windows TSF IME cài sâu vào hệ thống. Thiết kế này ưu tiên sự gọn nhẹ, minh bạch, dễ chạy và dễ gỡ bỏ.

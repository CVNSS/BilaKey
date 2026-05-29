# Kiến trúc BilaKey

BilaKey được tinh giản thành một tiến trình duy nhất:

```text
BilaKey.exe
├─ WinAPI tray icon
├─ Control panel UI
├─ Low-level keyboard hook
├─ CVNSS4.0 → Unicode engine
├─ SendInput Unicode output
└─ Clean shutdown
```

## Nguyên tắc thiết kế

1. Unicode-only.
2. CVNSS4.0-only.
3. Một file EXE duy nhất.
4. Không cài service nền.
5. Không ghi registry bắt buộc.
6. Click icon B để mở/ẩn bảng điều khiển.
7. Thoát sạch: gỡ hook, xóa tray icon, giải phóng tài nguyên GDI.

## Vì sao không dùng nhiều bảng mã?

Các bảng mã cũ như TCVN3, VNI Windows, VPS, VISCII, BK HCM, Vietware đã có giá trị lịch sử, nhưng không còn là trọng tâm của môi trường số hiện đại. BilaKey ưu tiên một đường thẳng: nhập theo CVNSS4.0 và xuất Unicode.

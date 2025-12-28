# VIETNAMESE TO CHINESE TRANSLATOR (Go Version)

Ứng dụng tự động dịch tài liệu tiếng Việt sang tiếng Trung (Phồn thể - Đài Loan), chuyên dùng cho môi trường sản xuất, nhà máy (QC, QA, Kỹ thuật). 

Ứng dụng sử dụng công nghệ AI (Google Gemini) để dịch thuật ngữ cảnh thông minh, kết hợp với bộ lọc Regex để giữ nguyên các mã hàng, tên riêng và thuật ngữ chuyên ngành.

## 🚀 Tính năng chính

*   **Dịch thông minh:** Hiểu ngữ cảnh sản xuất (ví dụ: "Housing" dây điện khác "Housing" đèn xe).
*   **Bảo toàn dữ liệu:** Tự động phát hiện và giữ nguyên Mã sản phẩm, Tên riêng, Tên viết tắt (SOP, NG, OK...), Số liệu.
*   **Hỗ trợ đa nền tảng:** Chạy trực tiếp trên Windows (bao gồm Windows 7) và Linux mà không cần cài đặt phức tạp.
*   **Dễ dàng tùy chỉnh:** Người dùng có thể tự sửa prompt (cách dịch) và template (định dạng) thông qua các file text đi kèm.

---

## 📦 Hướng dẫn cài đặt & Sử dụng

### 1. Tải về
Tải file nén `.zip` (bản Windows) hoặc `.tar.gz` (bản Linux) từ mục **Releases**.

### 2. Giải nén
Giải nén file vừa tải về. Bạn sẽ thấy cấu trúc thư mục như sau:

```text
translator-app/
├── translator-go.exe        (File chạy chính)
├── .env.example             (File cấu hình mẫu)
└── prompt/                  (Thư mục chứa luật dịch - KHÔNG XÓA)
    ├── system_prompt_v3.md
    └── translation_template.md
```

### 3. Cấu hình API Key
1.  Đổi tên file `.env.example` thành `.env`.
2.  Mở file `.env` bằng Notepad (hoặc bất kỳ trình soạn thảo văn bản nào).
3.  Dán API Key của bạn vào dòng `GOOGLE_API_KEY`:

```env
GOOGLE_API_KEY=AIzaSyDxxxxxxxxx...
DEFAULT_MODEL=gemini-2.5-flash
```
*(Nếu chưa có API Key, bạn có thể lấy miễn phí tại: https://aistudio.google.com/app/apikey)*

### 4. Chạy ứng dụng
*   **Bước 1:** Copy file cần dịch (ví dụ: `original.txt`) vào cùng thư mục với file `.exe`.
*   **Bước 2:** Click đúp vào `translator-go.exe` để chạy.
*   **Kết quả:** File dịch sẽ được tạo ra với tên `output_final.txt`.

---

## ⚙️ Tùy chỉnh nâng cao (Dành cho Admin/Dev)

*   **Sửa cách dịch:** Mở file `prompt/system_prompt_v3.md` để thêm từ vựng mới hoặc điều chỉnh văn phong.
*   **Sửa định dạng:** Mở file `prompt/translation_template.md` để chỉnh sửa cấu trúc bản dịch đầu ra.
*   **Chạy dòng lệnh (CMD/Terminal):**
    Bạn có thể chạy với các tham số tùy chỉnh:
    ```bash
    translator-go.exe -input="input.txt" -output="ketqua.txt" -model="gemini-1.5-pro"
    ```

## 🛠 Yêu cầu hệ thống
*   **Windows:** Windows 7 SP1 trở lên (64-bit).
*   **Linux:** Các distro phổ biến (Ubuntu, CentOS, Debian...).
*   **Internet:** Cần kết nối mạng để gọi Google Gemini API.

---
**Lưu ý:** Giữ nguyên cấu trúc thư mục `prompt/` đi kèm file chạy để ứng dụng hoạt động chính xác.


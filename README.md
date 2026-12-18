# MASK Web v0.1.1

**Trợ lý AI tiếng Việt có avatar, giọng nói và hội thoại thời gian thực.**

Mở [MASK Web](https://xulytiengviet.github.io/mask/) trực tiếp. Không cần EXE, extension, localhost hay backend riêng.

## Sử dụng

1. Mở Chrome hoặc Edge qua HTTPS. Cho phép microphone khi muốn nói.
2. Tạo API key cá nhân tại https://openrouter.ai/keys (nên giới hạn chi phí), nhập khóa và bấm Nạp khóa vào phiên hoặc Kiểm tra API.
3. Chọn mô hình, mặc định `openrouter/free` (không đảm bảo luôn khả dụng). Nhấn Bắt đầu Chat live hoặc nhập câu hỏi. Avatar và công cụ đọc văn bản dùng được không cần khóa.
4. Nhấn dừng để ngắt, hoặc Xóa khóa để đóng phiên API.

## Kiến trúc

- Tái sử dụng renderer Canvas, Face Mesh, viseme timeline, chớp mắt, gaze, mic/STT, TTS, nhân vật, ảnh và ghi âm/video từ CyberGirl v4.0.2 (tree 284cec99ed4849718c8562c64033d13dc3d11078).
- Browser Web Speech vi-VN; ưu tiên giọng Hoài My nếu trình duyệt cung cấp, nếu không dùng voice vi-VN khả dụng. STT/TTS phụ thuộc browser/OS và có thể dùng dịch vụ mạng.
- OpenRouter Chat Completions SSE: văn bản hiển thị theo delta; đọc sau khi nhận xong; ngắt yêu cầu bằng AbortController. Khẩu hình TTS ước lượng, không phải PCM/phoneme chính xác. Không bảo đảm đảo lượt tự nhiên trên mọi thiết bị.
- Khóa chỉ giữ RAM của tab, gửi trực tiếp đến hostname cố định OpenRouter; không ghi localStorage/sessionStorage, không commit khóa. Mô hình nhận văn bản và lịch sử ngắn. Chỉ dùng khóa cá nhân giới hạn chi phí; triển khai tổ chức nên dùng backend xác thực giữ khóa phía server.
- Mô hình miễn phí có thể giới hạn yêu cầu hoặc không khả dụng. Nhận dạng tiếng nói cần quyền mic và Chrome/Edge phù hợp. Không cam kết giọng Hoài My có trên Chrome.
- Ảnh xử lý cục bộ; Face Mesh vendored bằng npm lockfile khi build. Không dùng tính năng native GGUF, Whisper, SQLite, Piper trong Web.
- Đây là trợ lý AI, không phải người thật.

## Build & test

```sh
npm ci
npm run vendor
npm test
npm run check
python3 -m http.server 8080
```

Mở http://localhost:8080/ để phát triển. GitHub Pages dùng **Deploy from a branch → main → /(root)**. `index.html` ở gốc là giao diện duy nhất; `/web/` chuyển về gốc. Workflow `.github/workflows/pages.yml` kiểm thử và đồng bộ Face Mesh đã khóa phiên bản vào `web/vendor/face_mesh/`, trước khi xuất bản từ main. Không cần Jekyll.

## Nguồn và giấy phép

Từ [CyberGirl](https://github.com/xulytiengviet/CyberGirl), Copyright 2026 Long Ngo, MIT; giữ nguyên LICENSE và THIRD_PARTY_NOTICES.md. MediaPipe theo giấy phép riêng.

### Avatar và môi trường trình duyệt
Ảnh mẫu khởi động tức thì với mốc mắt/môi đã hiệu chỉnh; nhận diện tự động là tùy chọn cần WebGL. Bộ MediaPipe chạy trong iframe sandbox riêng không có quyền đọc khóa API từ trang chính; CSP trang chính không cho phép `unsafe-eval`. Trên trình duyệt không có WebGL, dùng Chỉnh 5 điểm cho ảnh riêng. Nếu không có giọng vi-VN, trang báo rõ thay vì chọn giọng ngoại ngữ.

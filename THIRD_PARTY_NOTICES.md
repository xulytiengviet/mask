# Thành phần và dịch vụ bên thứ ba

## MediaPipe Face Mesh

CyberGirl dùng gói `@mediapipe/face_mesh` trong bản extension đã build. Gói này thuộc dự án MediaPipe của Google và tuân theo giấy phép của chính gói/phân phối đó. Tệp WASM/data được lấy từ npm tại thời điểm build, không thuộc bản quyền MIT của CyberGirl.

## Microsoft Edge và Web Speech

`SpeechRecognition`, `speechSynthesis`, các voice font Online (Natural) và tên giọng Hoài My do Microsoft Edge/Windows cung cấp, chịu điều khoản và chính sách dữ liệu của Microsoft. Kho mã nguồn không phân phối giọng Hoài My.

## OpenRouter và OpenAI

OpenRouter/OpenAI là dịch vụ API bên ngoài, không thuộc dự án. Người dùng tự cung cấp khóa và chịu giá, hạn mức, điều khoản, chính sách dữ liệu của dịch vụ/model đã chọn.

Adapter `gpt-4o-mini-tts` phải hiển thị công bố rõ rằng âm thanh là giọng AI tổng hợp, phù hợp yêu cầu tài liệu OpenAI.

## Qwen3-TTS, NumPy, SciPy và PyTorch

Các adapter Python là tùy chọn và chỉ chứa mã tích hợp. Mô hình/thư viện phải được cài riêng và giữ nguyên giấy phép tương ứng.


MASK Web distributes the pinned npm package `@mediapipe/face_mesh@0.4.1633559619` unchanged inside `web/vendor/face_mesh/`. License: Apache-2.0, see `web/vendor/face_mesh/LICENSE.txt`. MediaPipe copyright remains with its respective contributors. No browser API keys are included.

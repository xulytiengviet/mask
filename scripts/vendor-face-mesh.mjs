import { cpSync, existsSync, mkdirSync, readdirSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const root = dirname(dirname(fileURLToPath(import.meta.url)));
const source = join(root, "node_modules", "@mediapipe", "face_mesh");
const target = join(root, "web", "vendor", "face_mesh");

if (!existsSync(source)) {
  throw new Error("Chưa có @mediapipe/face_mesh. Hãy chạy npm ci trước.");
}

mkdirSync(target, { recursive: true });
const files = readdirSync(source).filter((name) => (
  name.startsWith("face_mesh") && /\.(js|wasm|data|binarypb)$/.test(name)
));
if (!files.some((name) => name.endsWith(".wasm")) || !files.some((name) => name.endsWith(".data"))) {
  throw new Error("Gói MediaPipe không chứa đủ WASM và packed assets.");
}
for (const name of files) cpSync(join(source, name), join(target, name));
console.log(`Đã đồng bộ ${files.length} tệp Face Mesh vào web/vendor/face_mesh.`);

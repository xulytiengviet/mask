/* Isolate legacy MediaPipe dynamic evaluation from the API key and main page. */
(() => {
  "use strict";
  const url = new URL("face-mesh-frame.html?v=0.1.2", document.currentScript.src);
  let frame, ready, id = 0;
  const pending = new Map();
  function initialize() {
    if (ready) return ready;
    ready = new Promise((resolve, reject) => {
      frame = document.createElement("iframe");
      frame.hidden = true;
      frame.setAttribute("sandbox","allow-scripts");
      frame.title = "Xử lý Face Mesh cục bộ";
      const timer = setTimeout(() => reject(new Error("Face Mesh tải quá thời gian.")), 15000);
      window.addEventListener("message", event => {
        if (event.source !== frame.contentWindow || event.origin !== "null") return;
        const message = event.data;
        if (!message || message.channel !== "mask-face") return;
        if (message.type === "ready") { clearTimeout(timer); resolve(); return; }
        if (message.type === "init-error") { clearTimeout(timer); reject(new Error(message.error)); return; }
        const request = pending.get(message.id);
        if (!request) return;
        clearTimeout(request.timer);
        pending.delete(message.id);
        if (message.type === "error") request.reject(new Error(message.error));
        else if (message.type === "result") request.resolve({multiFaceLandmarks: message.landmarks});
        else request.reject(new Error("Phản hồi Face Mesh không hợp lệ."));
      });
      frame.src = url.href;
      document.body.append(frame);
    });
    return ready;
  }
  class FaceMeshBridge {
    constructor() { this.options = {}; this.callback = () => {}; }
    setOptions(options) { this.options = {...options}; }
    onResults(callback) { this.callback = callback; }
    async send({image}) {
      await initialize();
      const bitmap = await createImageBitmap(image);
      const requestId = ++id;
      try {
        const result = await new Promise((resolve,reject) => {
          const timer = setTimeout(() => {pending.delete(requestId); reject(new Error("Face Mesh quá thời gian."));}, 18000);
          pending.set(requestId,{resolve,reject,timer});
          // The sandbox has an opaque origin; authenticate responses by source window and origin.
          frame.contentWindow.postMessage({channel:"mask-face", type:"detect", id:requestId, options:this.options, bitmap},"*",[bitmap]);
        });
        this.callback(result);
      } finally { try {bitmap.close();} catch {} }
    }
  }
  window.FaceMesh = FaceMeshBridge;
})();

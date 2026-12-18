/* MASK Web — OpenRouter SSE, personal key in tab memory only. */
(function (root) {
  "use strict";
  const session = typeof document !== "undefined" ? document.querySelector('meta[name="mask-desktop-session"]')?.content : "";
  const endpoint = session ? new URL("desktop/chat", location.href).href : "https://openrouter.ai/api/v1/chat/completions";
  const provider = session ? "DeepSeek" : "OpenRouter";
  async function stream({ key, model, messages, zdr, signal, onDelta, fetchImpl = fetch }) {
    if (!key || !model) throw new Error(`Thiếu khóa hoặc mô hình ${provider}.`);
    const ctl = new AbortController();
    const abort = () => ctl.abort(signal?.reason);
    if (signal?.aborted) abort();
    else signal?.addEventListener("abort", abort, {once: true});
    const timer = setTimeout(() => ctl.abort(new DOMException("API quá thời gian chờ.", "TimeoutError")), 90000);
    let reader;
    try {
      const body = {model, messages, stream:true, max_tokens: 700};
      if (session) body.thinking = {type:"disabled"};
      else if (zdr) body.provider = {zdr:true};
      const res = await fetchImpl(endpoint, {
        method:"POST", redirect:"error", credentials:"omit", cache:"no-store",
        referrerPolicy:"no-referrer", signal:ctl.signal,
        headers:{"Authorization":"Bearer " + key, "Content-Type":"application/json", "Accept":"text/event-stream", ...(session ? {"X-MASK-Session":session} : {})},
        body:JSON.stringify(body)
      });
      if (!res.ok) {
        const hints = {401:"Khóa API không hợp lệ",402:"Tài khoản hết tín dụng",429:"Đã đạt giới hạn yêu cầu",403:"API từ chối truy cập"};
        throw new Error(hints[res.status] || provider + " lỗi HTTP " + res.status);
      }
      if (!res.body || !res.headers.get("content-type")?.includes("text/event-stream")) throw new Error("API không cung cấp luồng SSE.");
      reader = res.body.getReader();
      const decoder = new TextDecoder();
      let buffer = "", doneEvent = false, finish = false, output = "";
      function line(raw) {
        if (!raw.startsWith("data:")) return;
        const data = raw.slice(5).trim();
        if (data === "[DONE]") {doneEvent = true; return;}
        if (!data) return;
        const event = JSON.parse(data);
        if (event.error || event.choices?.[0]?.finish_reason === "error") throw new Error("Mô hình trả về lỗi trong luồng.");
        const choice = event.choices?.[0];
        if (choice?.finish_reason) finish = true;
        const delta = choice?.delta?.content;
        if (typeof delta === "string") {output += delta; onDelta(delta);}
      }
      while (!doneEvent) {
        const {value, done} = await reader.read();
        buffer += decoder.decode(value || new Uint8Array(), {stream: !done});
        const lines = buffer.split(/\r?\n/); buffer = lines.pop() || "";
        for (const raw of lines) {line(raw); if (doneEvent) break;}
        if (done) {if (buffer.trim()) line(buffer); break;}
        if (buffer.length > 1048576) throw new Error("Luồng dữ liệu quá lớn.");
      }
      if (!doneEvent && !finish) throw new Error("Luồng bị ngắt trước khi hoàn thành.");
      if (!output.trim()) throw new Error("Mô hình không trả lời bằng văn bản.");
      return output;
    } catch (err) {
      if (ctl.signal.aborted) throw ctl.signal.reason || err;
      if (err instanceof TypeError) throw new Error(`Không kết nối được ${provider}. Kiểm tra mạng hoặc trình duyệt.`);
      throw err;
    } finally {
      clearTimeout(timer);
      signal?.removeEventListener("abort", abort);
      if (reader) {try {await reader.cancel();} catch {} reader.releaseLock();}
    }
  }
  root.MaskTransport = {stream};
})(globalThis);

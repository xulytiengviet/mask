(() => {
  "use strict";
  const origin = new URL(location.href).origin;
  const send = (data) => parent.postMessage({channel:"mask-face",...data},origin);
  if (!window.FaceMesh) {send({type:"init-error",error:"Không nạp được thư viện Face Mesh."});return;}
  let mesh, request, busy = false;
  const canvas = document.createElement("canvas");
  window.addEventListener("message", async event => {
    if (event.source !== parent || event.origin !== origin || event.data?.channel !== "mask-face" || event.data?.type !== "detect") return;
    const {bitmap,id,options} = event.data;
    if (busy) {bitmap?.close();send({type:"error",id,error:"Face Mesh đang xử lý."});return;}
    busy = true;
    request = id;
    try {
      if (!mesh) {
        // MediaPipe requires WebGL; fail early with a useful explanation on unsupported devices.
        const probe = document.createElement("canvas");
        const gl = probe.getContext("webgl2") || probe.getContext("webgl");
        if (!gl) throw new Error("Trình duyệt hiện không hỗ trợ WebGL cho Face Mesh.");
        gl.getExtension("WEBGL_lose_context")?.loseContext();
        const root = new URL("vendor/face_mesh/",location.href);
        mesh = new window.FaceMesh({locateFile: file => new URL(file,root).href});
        mesh.onResults(results => {
          send({type:"result",id:request,landmarks:results.multiFaceLandmarks || []});
        });
      }
      mesh.setOptions(options);
      const scale = Math.min(1, 1600 / Math.max(bitmap.width,bitmap.height));
      canvas.width = Math.max(1,Math.round(bitmap.width*scale));
      canvas.height = Math.max(1,Math.round(bitmap.height*scale));
      canvas.getContext("2d").drawImage(bitmap,0,0,canvas.width,canvas.height);
      bitmap.close();
      await mesh.send({image:canvas});
    } catch(error) {
      try {bitmap.close();} catch {}
      send({type:"error",id,error:String(error.message || error)});
    } finally {busy = false;}
  });
  send({type:"ready"});
})();

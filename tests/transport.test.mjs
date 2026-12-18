import test from "node:test";
import assert from "node:assert/strict";
import "../web/transport.js";
const stream = globalThis.MaskTransport.stream;
const args = {key:"test-key", model:"openrouter/free", messages:[{role:"user",content:"Xin chào"}], onDelta:()=>{}};
const enc = new TextEncoder();
const response = chunks => new Response(new ReadableStream({start(c){for(const chunk of chunks)c.enqueue(chunk);c.close();}}), {headers:{"content-type":"text/event-stream"}});
test("stream handles split UTF-8 and SSE frames, keeps fixed origin", async()=>{
 const bytes=enc.encode('data: {"choices":[{"delta":{"content":"Chào bạn!"}}]}\n\ndata: [DONE]\n\n');
 let actual="";
 const result=await stream({...args,zdr:true,onDelta:d=>actual+=d,fetchImpl:async(url,init)=>{
 assert.equal(url,"https://openrouter.ai/api/v1/chat/completions");
 assert.equal(init.redirect,"error");
 assert.equal(init.headers.Authorization,"Bearer test-key");
 assert.equal(JSON.parse(init.body).provider.zdr,true);
 return response(Array.from(bytes,b=>Uint8Array.of(b)));
 }});
 assert.equal(result,"Chào bạn!"); assert.equal(actual,result);
});
test("invalid credentials",async()=>assert.rejects(stream({...args,fetchImpl:async()=>new Response("",{status:401})}),/không hợp lệ/));
test("truncated stream",async()=>assert.rejects(stream({...args,fetchImpl:async()=>response([enc.encode('data: {"choices":[{"delta":{"content":"Chào"}}]}\n')])}),/bị ngắt/));
test("server error",async()=>assert.rejects(stream({...args,fetchImpl:async()=>response([enc.encode('data: {"error":{"message":"oops"}}\n')])}),/trả về lỗi/));
test("abort",async()=>{const c=new AbortController(); c.abort(); await assert.rejects(stream({...args,signal:c.signal,fetchImpl:async(u,o)=>{throw o.signal.reason;}}),{name:"AbortError"});});

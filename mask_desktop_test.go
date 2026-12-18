package main

import (
 "encoding/json"
 "io"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
)
func request(p *proxy,body,token,origin string)*httptest.ResponseRecorder{
 r:=httptest.NewRequest("POST","http://"+p.host+"/desktop/chat",strings.NewReader(body))
 r.Header.Set("Origin",origin);r.Header.Set("X-MASK-Session",token);r.Header.Set("Authorization","Bearer fake-test-token")
 w:=httptest.NewRecorder();p.ServeHTTP(w,r);return w
}
func TestDesktopHTML(t *testing.T){
 raw,e:=files.ReadFile("index.html");if e!=nil{t.Fatal(e)}
 h:=desktopHTML(string(raw),"test-session")
 for _,s:=range []string{"deepseek-flash","deepseek-v4-pro","https://api.deepseek.com","mask-desktop-session","desktopQuit","exportHistory","MASK Desktop v0.2.0"}{if !strings.Contains(h,s){t.Errorf("missing %q",s)}}
 if strings.Contains(h,"connect-src 'self' https://openrouter.ai"){t.Fatal("external browser connect allowed")}
}
func TestProxyStreamsVietnamese(t *testing.T){
 called:=false
 upstream:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  called=true
  if r.Header.Get("Authorization")!="Bearer fake-test-token" {t.Error("missing authorization")}
  var q chatRequest
  if e:=json.NewDecoder(r.Body).Decode(&q);e!=nil{t.Error(e)}
  if q.Model!="deepseek-flash" || !q.Stream || q.Thinking["type"]!="disabled" || q.MaxTokens>700{t.Error("invalid upstream body")}
  w.Header().Set("Content-Type","text/event-stream")
  io.WriteString(w,"data: {\"choices\":[{\"delta\":{\"content\":\"Xin chào\"}}]}\n\ndata: [DONE]\n\n")
 }));defer upstream.Close()
 p:=newProxy("127.0.0.1:1234","session",nil);p.upstream=upstream.URL
 w:=request(p,`{"model":"deepseek-flash","messages":[{"role":"user","content":"Chào bạn"}],"stream":true,"max_tokens":1000}`,"session","http://"+p.host)
 if !called || w.Code!=200||!strings.Contains(w.Body.String(),"Xin chào"){t.Fatalf("stream %d %s",w.Code,w.Body.String())}
}
func TestProxyRejectsWrongSessionAndOrigin(t *testing.T){
 p:=newProxy("127.0.0.1:1234","session",nil)
 for _,c:=range [][2]string{{"wrong","http://"+p.host},{"session","https://example.com"}}{
  if w:=request(p,"{}",c[0],c[1]);w.Code!=403{t.Fatalf("expected 403, got %d",w.Code)}
 }
}
func TestProxyRejectsUnsupportedModelAndTools(t *testing.T){
 p:=newProxy("127.0.0.1:1234","session",nil)
 for _,q:=range []string{`{"model":"other","messages":[{"role":"user","content":"x"}]}`,`{"model":"deepseek-flash","messages":[{"role":"user","content":"x"}],"tools":[]}`}{
  if w:=request(p,q,"session","http://"+p.host);w.Code!=400{t.Fatalf("expected 400, got %d",w.Code)}
 }
}
func TestProxyRejectsRedirect(t *testing.T){
 other:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){t.Error("redirect followed")}));defer other.Close()
 upstream:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){http.Redirect(w,r,other.URL,307)}));defer upstream.Close()
 p:=newProxy("127.0.0.1:1234","session",nil);p.upstream=upstream.URL
 w:=request(p,`{"model":"deepseek-flash","messages":[{"role":"user","content":"x"}]}`,"session","http://"+p.host)
 if w.Code!=502{t.Fatalf("expected 502 got %d",w.Code)}
}
func TestStaticAssets(t *testing.T){
 p:=newProxy("127.0.0.1:1234","session",nil)
 for _,path:=range []string{"/","/web/app.js","/web/transport.js","/web/assets/default-avatar.webp","/web/vendor/face_mesh/face_mesh.js"}{
  r:=httptest.NewRequest("GET","http://"+p.host+path,nil)
  w:=httptest.NewRecorder();p.ServeHTTP(w,r);if w.Code!=200 || w.Body.Len()==0 {t.Errorf("%s: %d",path,w.Code)}
 }
}

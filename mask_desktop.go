package main

import (
 "context"
 "crypto/rand"
 "crypto/subtle"
 "embed"
 "encoding/hex"
 "encoding/json"
 "errors"
 "flag"
 "fmt"
 "io"
 "io/fs"
 "mime"
 "net"
 "net/http"
 "os"
 "os/signal"
 "strings"
 "time"
)

//go:embed index.html web
var files embed.FS

const version = "0.2.0"
const endpoint = "https://api.deepseek.com/chat/completions"

type message struct {
 Role string `json:"role"`
 Content string `json:"content"`
}
type chatRequest struct {
 Model string `json:"model"`
 Messages []message `json:"messages"`
 Stream bool `json:"stream"`
 MaxTokens int `json:"max_tokens"`
 Thinking map[string]string `json:"thinking"`
}
type proxy struct {
 host string
 token string
 client *http.Client
 upstream string
 quit func()
}

func newProxy(host, token string, quit func()) *proxy {
 return &proxy{host:host,token:token,quit:quit,upstream:endpoint,client:&http.Client{
  Timeout:95*time.Second,
  CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse},
 }}
}
func desktopHTML(raw, token string) string {
 raw = strings.ReplaceAll(raw,"OpenRouter","DeepSeek")
 raw = strings.ReplaceAll(raw,"https://openrouter.ai/api/v1","https://api.deepseek.com")
 raw = strings.ReplaceAll(raw,"https://openrouter.ai/keys","https://platform.deepseek.com/api_keys")
 raw = strings.ReplaceAll(raw,"openrouter/free","deepseek-flash")
 raw = strings.Replace(raw,`id="apiModel" type="text"`,`id="apiModel" list="maskModels" type="text"`,1)
 raw = strings.Replace(raw,`<label class="field-label" for="apiKey">`,`<datalist id="maskModels"><option value="deepseek-flash"><option value="deepseek-v4-pro"></datalist><label class="field-label" for="apiKey">`,1)
 raw = strings.ReplaceAll(raw,"connect-src 'self' https://openrouter.ai","connect-src 'self'")
 raw = strings.ReplaceAll(raw,"MASK Web v0.2.0","MASK Desktop v"+version)
 raw = strings.ReplaceAll(raw,"WEB ONLINE","DESKTOP")
 raw = strings.ReplaceAll(raw,"Web online","Desktop")
 raw = strings.ReplaceAll(raw,"Trợ lý AI trực tuyến","Trợ lý AI trên PC")
 raw = strings.Replace(raw,"</head>",`<meta name="mask-desktop-session" content="`+token+`"></head>`,1)
 raw = strings.Replace(raw,`<span class="status-pill status-private">`,`<button id="desktopQuit" type="button" class="button secondary">Thoát MASK</button><span class="status-pill status-private">`,1)
 raw = strings.Replace(raw,`<button id="clearChatButton"`,`<button id="exportHistory" type="button" class="button secondary">Xuất hội thoại</button><button id="clearChatButton"`,1)
 return raw
}
func (p *proxy) ServeHTTP(w http.ResponseWriter,r *http.Request) {
 w.Header().Set("X-Content-Type-Options","nosniff")
 w.Header().Set("Referrer-Policy","no-referrer")
 if r.Host!=p.host { http.Error(w,"Host không hợp lệ",403); return }
 if r.URL.Path=="/desktop/chat" || r.URL.Path=="/desktop/quit" {
  if r.Method!="POST" {http.Error(w,"Method not allowed",405);return}
  if r.Header.Get("Origin")!="http://"+p.host || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-MASK-Session")),[]byte(p.token))!=1 {
   http.Error(w,"Phiên không hợp lệ",403);return
  }
  w.Header().Set("Cache-Control","no-store")
  if r.URL.Path=="/desktop/quit" {
   w.WriteHeader(204); if p.quit!=nil {go p.quit()};return
  }
  p.chat(w,r);return
 }
 if r.Method!="GET" && r.Method!="HEAD" {http.Error(w,"Method not allowed",405);return}
 if r.URL.Path=="/" {
  raw,err:=files.ReadFile("index.html")
  if err!=nil {http.Error(w,"Missing app",500);return}
  w.Header().Set("Cache-Control","no-store")
  w.Header().Set("Content-Type","text/html; charset=utf-8")
  if r.Method=="GET" {io.WriteString(w,desktopHTML(string(raw),p.token))}
  return
 }
 if strings.HasPrefix(r.URL.Path,"/web/") {
  // Only public static assets are CORS-enabled for the opaque Face Mesh sandbox.
  w.Header().Set("Access-Control-Allow-Origin","*")
  w.Header().Set("Cache-Control","no-cache")
  sub,_:=fs.Sub(files,"web")
  http.StripPrefix("/web/",http.FileServer(http.FS(sub))).ServeHTTP(w,r)
  return
 }
 http.NotFound(w,r)
}
func (p *proxy) chat(w http.ResponseWriter,r *http.Request) {
 key:=strings.TrimSpace(r.Header.Get("Authorization"))
 if !strings.HasPrefix(key,"Bearer ") || len(key)<=7 || len(key)>512 || strings.ContainsAny(key,"\r\n") {http.Error(w,"Thiếu khóa DeepSeek",401);return}
 r.Body=http.MaxBytesReader(w,r.Body,256<<10)
 var q chatRequest
 dec:=json.NewDecoder(r.Body);dec.DisallowUnknownFields()
 if err:=dec.Decode(&q);err!=nil {http.Error(w,"Yêu cầu không hợp lệ",400);return}
 if err:=dec.Decode(new(any));err!=io.EOF {http.Error(w,"Yêu cầu không hợp lệ",400);return}
 if q.Model!="deepseek-flash" && q.Model!="deepseek-v4-pro" {http.Error(w,"Mô hình không hỗ trợ",400);return}
 if len(q.Messages)<1 || len(q.Messages)>26 {http.Error(w,"Lịch sử quá dài",400);return}
 for _,m:=range q.Messages {
  if (m.Role!="system" && m.Role!="user" && m.Role!="assistant") || len(m.Content)>16000 || strings.TrimSpace(m.Content)=="" {http.Error(w,"Tin nhắn không hợp lệ",400);return}
 }
 q.Stream=true
 if q.MaxTokens<1 || q.MaxTokens>700 {q.MaxTokens=700}
 q.Thinking=map[string]string{"type":"disabled"}
 payload,err:=json.Marshal(q);if err!=nil {http.Error(w,"Serialization failed",500);return}
 req,err:=http.NewRequestWithContext(r.Context(),"POST",p.upstream,strings.NewReader(string(payload)));if err!=nil {http.Error(w,"Không thể kết nối DeepSeek",502);return}
 req.Header.Set("Authorization",key)
 req.Header.Set("Content-Type","application/json")
 req.Header.Set("Accept","text/event-stream")
 resp,err:=p.client.Do(req)
 if err!=nil {http.Error(w,"Không thể kết nối DeepSeek",502);return}
 defer resp.Body.Close()
 if resp.StatusCode<200 || resp.StatusCode>=300 {
  status:=resp.StatusCode
  if status<400 || status>599 {status=502}
  http.Error(w,"DeepSeek API error",status);return
 }
 if !strings.Contains(resp.Header.Get("Content-Type"),"text/event-stream") {http.Error(w,"DeepSeek không trả SSE",502);return}
 w.Header().Set("Content-Type","text/event-stream")
 w.Header().Set("X-Accel-Buffering","no")
 w.WriteHeader(200)
 flush,_:=w.(http.Flusher)
 buf:=make([]byte,8192)
 for {n,e:=resp.Body.Read(buf); if n>0 {if _,err:=w.Write(buf[:n]);err!=nil{return};if flush!=nil {flush.Flush()}};if e!=nil{return}}
}
func main(){
 self:=flag.Bool("self-test",false,"Kiểm tra tài nguyên nhúng")
 headless:=flag.Bool("headless",false,"Chạy server cục bộ, không mở trình duyệt")
 flag.Parse()
 if *self {if _,err:=files.ReadFile("web/assets/default-avatar.webp");err!=nil {os.Exit(1)};if _,err:=files.ReadFile("web/vendor/face_mesh/face_mesh.js");err!=nil {os.Exit(1)};return}
 if err:=run(*headless);err!=nil {showError(err.Error());os.Exit(1)}
}
func run(headless bool) error {
 _=mime.AddExtensionType(".wasm","application/wasm")
 l,err:=net.Listen("tcp4","127.0.0.1:0");if err!=nil{return err}
 defer l.Close()
 secret:=make([]byte,32);if _,err=rand.Read(secret);err!=nil{return err}
 ctx,cancel:=signal.NotifyContext(context.Background(),os.Interrupt);defer cancel()
 p:=newProxy(l.Addr().String(),hex.EncodeToString(secret),cancel)
 server:=&http.Server{Handler:p,ReadHeaderTimeout:5*time.Second,ReadTimeout:15*time.Second,IdleTimeout:45*time.Second,MaxHeaderBytes:32<<10}
 done:=make(chan error,1);go func(){done<-server.Serve(l)}()
 url:="http://"+l.Addr().String()+"/"
 var cleanup func()
 if headless {fmt.Println(url)} else {cleanup,err=openApp(url,cancel);if err!=nil {server.Close();return err};defer cleanup()}
 select{case <-ctx.Done():case err=<-done:if !errors.Is(err,http.ErrServerClosed){return err}}
 stop,c:=context.WithTimeout(context.Background(),3*time.Second);defer c()
 if e:=server.Shutdown(stop);e!=nil {server.Close()}
 return nil
}

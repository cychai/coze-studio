/*
 * Copyright 2025 coze-dev Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package coze

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"

	"github.com/coze-dev/coze-studio/backend/application/base/ctxutil"
	"github.com/coze-dev/coze-studio/backend/application/webapp"
)

// WebAppPage serves the anonymous Web App chat page.
func WebAppPage(_ context.Context, c *app.RequestContext) {
	slug := pathSlug(c, "/app/", "")
	if slug == "" {
		webapp.JSONError(c, http.StatusNotFound, "web app not found")
		return
	}

	slugJSON := fmt.Sprintf("%q", slug)
	c.Response.Header.Set("Content-Type", "text/html; charset=utf-8")
	c.SetStatusCode(http.StatusOK)
	c.WriteString(fmt.Sprintf(webAppHTML, slugJSON))
}

// WebAppPublish publishes a bot as an in-studio Web App.
func WebAppPublish(ctx context.Context, c *app.RequestContext) {
	if webapp.WebAppSVC == nil {
		webapp.JSONError(c, http.StatusServiceUnavailable, "web app service is not ready")
		return
	}
	var req webapp.PublishRequest
	if err := c.BindAndValidate(&req); err != nil {
		webapp.JSONError(c, http.StatusBadRequest, err.Error())
		return
	}
	uid := int64(0)
	if userID := ctxutil.GetUIDFromCtx(ctx); userID != nil {
		uid = *userID
	}
	cfg, err := webapp.WebAppSVC.Publish(ctx, &req, uid)
	if err != nil {
		webapp.JSONError(c, http.StatusBadRequest, err.Error())
		return
	}
	c.JSON(http.StatusOK, utils.H{"code": 0, "data": utils.H{"url": "/app/" + cfg.Slug, "config": cfg}})
}

// WebAppUnpublish takes a Web App offline while keeping its configuration.
func WebAppUnpublish(ctx context.Context, c *app.RequestContext) {
	if webapp.WebAppSVC == nil {
		webapp.JSONError(c, http.StatusServiceUnavailable, "web app service is not ready")
		return
	}
	slug := pathSlug(c, "/api/web-app/manage/", "/unpublish")
	uid := int64(0)
	if userID := ctxutil.GetUIDFromCtx(ctx); userID != nil {
		uid = *userID
	}
	cfg, err := webapp.WebAppSVC.Unpublish(ctx, slug, uid)
	if err != nil {
		writeWebAppError(c, err)
		return
	}
	c.JSON(http.StatusOK, utils.H{"code": 0, "data": cfg})
}

// WebAppPublicConfig returns public, non-sensitive Web App metadata.
func WebAppPublicConfig(ctx context.Context, c *app.RequestContext) {
	if webapp.WebAppSVC == nil {
		webapp.JSONError(c, http.StatusServiceUnavailable, "web app service is not ready")
		return
	}
	slug := pathSlug(c, "/api/web-app/public/", "/config")
	cfg, err := webapp.WebAppSVC.PublicConfig(ctx, slug)
	if err != nil {
		writeWebAppError(c, err)
		return
	}
	c.JSON(http.StatusOK, utils.H{"code": 0, "data": cfg})
}

// WebAppConversation creates or reuses an anonymous conversation for the browser visitor.
func WebAppConversation(ctx context.Context, c *app.RequestContext) {
	if webapp.WebAppSVC == nil {
		webapp.JSONError(c, http.StatusServiceUnavailable, "web app service is not ready")
		return
	}
	slug := pathSlug(c, "/api/web-app/public/", "/conversations")
	cfg, err := webapp.WebAppSVC.GetEnabled(ctx, slug)
	if err != nil {
		writeWebAppError(c, err)
		return
	}
	endUserID := webapp.WebAppSVC.ResolveEndUser(c)
	sess, err := webapp.WebAppSVC.EnsureConversation(ctx, cfg, endUserID, 0)
	if err != nil {
		internalServerErrorResponse(ctx, c, err)
		return
	}
	c.JSON(http.StatusOK, utils.H{"code": 0, "data": utils.H{"conversation_id": fmt.Sprintf("%d", sess.ConversationID)}})
}

// WebAppChat proxies an anonymous text message to the published bot and streams SSE back.
func WebAppChat(ctx context.Context, c *app.RequestContext) {
	if webapp.WebAppSVC == nil {
		webapp.JSONError(c, http.StatusServiceUnavailable, "web app service is not ready")
		return
	}
	slug := pathSlug(c, "/api/web-app/public/", "/chat")
	var req webapp.ChatRequest
	if err := c.BindAndValidate(&req); err != nil {
		webapp.JSONError(c, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(req.Content) == "" {
		webapp.JSONError(c, http.StatusBadRequest, "content is required")
		return
	}
	if err := webapp.WebAppSVC.RunChat(ctx, c, slug, &req); err != nil {
		writeWebAppError(c, err)
		return
	}
}

// WebAppCancel stops an in-flight Web App chat run.
func WebAppCancel(ctx context.Context, c *app.RequestContext) {
	if webapp.WebAppSVC == nil {
		webapp.JSONError(c, http.StatusServiceUnavailable, "web app service is not ready")
		return
	}
	slug := pathSlug(c, "/api/web-app/public/", "/chat/cancel")
	cfg, err := webapp.WebAppSVC.GetEnabled(ctx, slug)
	if err != nil {
		writeWebAppError(c, err)
		return
	}
	var req webapp.CancelRequest
	if err := c.BindAndValidate(&req); err != nil {
		webapp.JSONError(c, http.StatusBadRequest, err.Error())
		return
	}
	if req.ChatID == 0 || req.ConversationID == 0 {
		webapp.JSONError(c, http.StatusBadRequest, "chat_id and conversation_id are required")
		return
	}
	resp, err := webapp.WebAppSVC.Cancel(ctx, cfg, &req)
	if err != nil {
		internalServerErrorResponse(ctx, c, err)
		return
	}
	c.JSON(http.StatusOK, utils.H{"code": 0, "data": resp})
}

func writeWebAppError(c *app.RequestContext, err error) {
	switch {
	case errors.Is(err, webapp.ErrNotFound):
		webapp.JSONError(c, http.StatusNotFound, "web app not found")
	case errors.Is(err, webapp.ErrDisabled):
		webapp.JSONError(c, http.StatusGone, "web app is offline")
	case errors.Is(err, webapp.ErrRateLimited):
		webapp.JSONError(c, http.StatusTooManyRequests, "too many requests, please try again later")
	default:
		webapp.JSONError(c, http.StatusInternalServerError, err.Error())
	}
}

func pathSlug(c *app.RequestContext, prefix, suffix string) string {
	p := string(c.GetRequest().URI().Path())
	p = strings.TrimPrefix(p, prefix)
	if suffix != "" {
		p = strings.TrimSuffix(p, suffix)
	}
	p = strings.Trim(p, "/")
	if idx := strings.IndexByte(p, '/'); idx >= 0 {
		p = p[:idx]
	}
	return p
}

const webAppHTML = `<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width,initial-scale=1" />
  <title>Coze Web App</title>
  <style>
    :root{--primary:#4f46e5;--bg:#f6f7fb;--panel:#fff;--text:#1f2937;--muted:#64748b;--border:#e5e7eb}
    *{box-sizing:border-box} body{margin:0;background:var(--bg);color:var(--text);font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,"Helvetica Neue",Arial,"Noto Sans SC",sans-serif}
    .page{min-height:100vh;display:flex;justify-content:center;padding:24px 12px}.chat{width:min(920px,100%%);height:calc(100vh - 48px);display:flex;flex-direction:column;background:var(--panel);border:1px solid var(--border);border-radius:18px;box-shadow:0 18px 55px rgba(15,23,42,.08);overflow:hidden}
    header{padding:18px 22px;border-bottom:1px solid var(--border);display:flex;gap:14px;align-items:center}.avatar{width:42px;height:42px;border-radius:12px;background:var(--primary);display:grid;place-items:center;color:white;font-weight:700}.title{font-weight:700;font-size:18px}.desc{font-size:13px;color:var(--muted);margin-top:4px}.messages{flex:1;overflow:auto;padding:22px;background:linear-gradient(180deg,#fff,#fafafa)}
    .msg{display:flex;margin:0 0 16px}.msg.user{justify-content:flex-end}.bubble{max-width:min(720px,88%%);padding:12px 14px;border-radius:14px;line-height:1.7;white-space:pre-wrap;word-break:break-word;border:1px solid var(--border);background:#fff}.user .bubble{background:var(--primary);border-color:var(--primary);color:#fff}.assistant .bubble{background:#f8fafc}.status{font-size:12px;color:var(--muted);padding:0 22px 10px}
    form{border-top:1px solid var(--border);padding:14px;display:flex;gap:10px;background:#fff}textarea{flex:1;resize:none;min-height:48px;max-height:140px;border:1px solid var(--border);border-radius:12px;padding:12px;font:inherit;outline:none}textarea:focus{border-color:var(--primary);box-shadow:0 0 0 3px color-mix(in srgb,var(--primary),transparent 85%%)}button{border:0;border-radius:12px;padding:0 18px;font-weight:700;cursor:pointer;background:var(--primary);color:#fff}.stop{display:none;background:#ef4444}.running .send{display:none}.running .stop{display:block}@media(max-width:640px){.page{padding:0}.chat{height:100vh;border-radius:0;border:0}.bubble{max-width:94%%}}
  </style>
</head>
<body>
<div class="page"><section class="chat" id="chat"><header><div class="avatar" id="avatar">AI</div><div><div class="title" id="title">Coze Web App</div><div class="desc" id="desc">匿名文本聊天</div></div></header><main class="messages" id="messages"></main><div class="status" id="status"></div><form id="form"><textarea id="input" placeholder="请输入你的问题，Enter 发送，Shift+Enter 换行"></textarea><button type="submit" class="send">发送</button><button type="button" class="stop" id="stop">停止</button></form></section></div>
<script>
const slug = %s;
const chat = document.getElementById('chat');
const titleEl = document.getElementById('title');
const descEl = document.getElementById('desc');
const avatarEl = document.getElementById('avatar');
const messages = document.getElementById('messages');
const form = document.getElementById('form');
const input = document.getElementById('input');
const statusEl = document.getElementById('status');
const stopBtn = document.getElementById('stop');
let conversationId = localStorage.getItem('coze_web_app_conversation_' + slug) || '';
let currentChatId = '';
let aborter = null;
function setStatus(text){ statusEl.textContent = text || ''; }
function addMessage(role, text){ const row=document.createElement('div'); row.className='msg '+role; const b=document.createElement('div'); b.className='bubble'; b.textContent=text||''; row.appendChild(b); messages.appendChild(row); messages.scrollTop=messages.scrollHeight; return b; }
function append(b, text){ if(text){ b.textContent += text; messages.scrollTop=messages.scrollHeight; } }
async function loadConfig(){ try{ const r=await fetch('/api/web-app/public/'+encodeURIComponent(slug)+'/config'); const j=await r.json(); if(!r.ok||j.code){ throw new Error(j.msg||'加载失败'); } const c=j.data; document.title=c.title||'Coze Web App'; titleEl.textContent=c.title||'Coze Web App'; descEl.textContent=c.description||'匿名文本聊天'; avatarEl.textContent=(c.title||'AI').slice(0,2).toUpperCase(); if(c.primary_color){ document.documentElement.style.setProperty('--primary', c.primary_color); } if(c.welcome_text){ addMessage('assistant', c.welcome_text); } }catch(e){ addMessage('assistant','当前应用不可用：'+e.message); input.disabled=true; } }
function parseSSE(buffer, onEvent){ let idx; while((idx=buffer.indexOf('\n\n'))>=0){ const raw=buffer.slice(0,idx); buffer=buffer.slice(idx+2); let event='message', data=''; for(const line of raw.split('\n')){ if(line.startsWith('event:')) event=line.slice(6).trim(); else if(line.startsWith('data:')) data += line.slice(5).trimStart(); } if(data) onEvent(event,data); } return buffer; }
function readPayload(event, data, bubble){ if(data==='[DONE]'){ return; } let obj; try{ obj=JSON.parse(data); }catch{ append(bubble,data); return; } if(obj.conversation_id){ conversationId=String(obj.conversation_id); localStorage.setItem('coze_web_app_conversation_'+slug, conversationId); } if(event.includes('chat') && obj.id){ currentChatId=String(obj.id); } if(obj.chat_id){ currentChatId=String(obj.chat_id); } if(obj.content){ append(bubble,obj.content); } else if(obj.message && obj.message.content){ append(bubble,obj.message.content); } else if(obj.delta && obj.delta.content){ append(bubble,obj.delta.content); } else if(event.includes('error')){ append(bubble,'\n[错误] '+(obj.msg||obj.message||data)); } }
async function send(){ const text=input.value.trim(); if(!text || aborter) return; input.value=''; addMessage('user', text); const bubble=addMessage('assistant',''); aborter = new AbortController(); currentChatId=''; chat.classList.add('running'); setStatus('生成中...'); try{ const payload={content:text,request_id:crypto.randomUUID ? crypto.randomUUID() : String(Date.now())}; if(conversationId){ payload.conversation_id=conversationId; } const r=await fetch('/api/web-app/public/'+encodeURIComponent(slug)+'/chat',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(payload),signal:aborter.signal}); if(!r.ok || !r.body){ const msg=await r.text(); throw new Error(msg||('HTTP '+r.status)); } const reader=r.body.getReader(); const decoder=new TextDecoder(); let buf=''; while(true){ const {done,value}=await reader.read(); if(done) break; buf=parseSSE(buf+decoder.decode(value,{stream:true}),(ev,data)=>readPayload(ev,data,bubble)); } if(!bubble.textContent) bubble.textContent='（无回复）'; }catch(e){ if(e.name!=='AbortError') append(bubble,'\n[请求失败] '+e.message); }finally{ aborter=null; chat.classList.remove('running'); setStatus(''); input.focus(); } }
form.addEventListener('submit',e=>{e.preventDefault();send();});
input.addEventListener('keydown',e=>{ if(e.key==='Enter'&&!e.shiftKey){ e.preventDefault(); send(); }});
stopBtn.addEventListener('click',async()=>{ if(aborter){ aborter.abort(); } if(currentChatId && conversationId){ try{ await fetch('/api/web-app/public/'+encodeURIComponent(slug)+'/chat/cancel',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({chat_id:currentChatId,conversation_id:conversationId})}); }catch{} } });
loadConfig();
</script>
</body>
</html>`

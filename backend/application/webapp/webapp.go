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

package webapp

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol"
	"github.com/hertz-contrib/sse"
	"gorm.io/gorm"

	"github.com/coze-dev/coze-studio/backend/api/model/conversation/common"
	"github.com/coze-dev/coze-studio/backend/api/model/conversation/run"
	"github.com/coze-dev/coze-studio/backend/application/conversation"
	saEntity "github.com/coze-dev/coze-studio/backend/domain/agent/singleagent/entity"
	singleagent "github.com/coze-dev/coze-studio/backend/domain/agent/singleagent/service"
	convEntity "github.com/coze-dev/coze-studio/backend/domain/conversation/conversation/entity"
	authEntity "github.com/coze-dev/coze-studio/backend/domain/openauth/openapiauth/entity"
	"github.com/coze-dev/coze-studio/backend/infra/idgen"
	sseImpl "github.com/coze-dev/coze-studio/backend/infra/sse/impl/sse"
	"github.com/coze-dev/coze-studio/backend/pkg/ctxcache"
	"github.com/coze-dev/coze-studio/backend/pkg/kvstore"
	"github.com/coze-dev/coze-studio/backend/pkg/lang/ptr"
	"github.com/coze-dev/coze-studio/backend/types/consts"
	"github.com/coze-dev/coze-studio/backend/types/errno"
)

const (
	publishNamespace = "web_app_publish"
	sessionNamespace = "web_app_session"
	defaultTitle     = "Coze Web App"
	cookieName       = "coze_web_app_uid"
)

var (
	ErrNotFound    = errors.New("web app not found")
	ErrDisabled    = errors.New("web app is offline")
	ErrRateLimited = errors.New("rate limited")
)

type ServiceComponents struct {
	DB                   *gorm.DB
	IDGen                idgen.IDGenerator
	SingleAgentDomainSVC singleagent.SingleAgent
}

type Service struct {
	db           *gorm.DB
	configStore  *kvstore.KVStore[PublishConfig]
	sessionStore *kvstore.KVStore[Session]
	idgen        idgen.IDGenerator
	agents       singleagent.SingleAgent
	limiter      *memoryRateLimiter
	secret       []byte
}

var WebAppSVC *Service

type PublishConfig struct {
	ID                 int64  `json:"id"`
	Slug               string `json:"slug"`
	BotID              int64  `json:"bot_id"`
	BotVersion         string `json:"bot_version"`
	ConnectorID        int64  `json:"connector_id"`
	CreatorID          int64  `json:"creator_id"`
	SpaceID            int64  `json:"space_id"`
	Status             string `json:"status"`
	Title              string `json:"title"`
	Description        string `json:"description"`
	WelcomeText        string `json:"welcome_text"`
	AvatarURL          string `json:"avatar_url"`
	PrimaryColor       string `json:"primary_color"`
	RateLimitPerMinute int    `json:"rate_limit_per_minute"`
	CreatedAt          int64  `json:"created_at"`
	UpdatedAt          int64  `json:"updated_at"`
}

type Session struct {
	Slug           string `json:"slug"`
	EndUserID      string `json:"end_user_id"`
	ConversationID int64  `json:"conversation_id"`
	LastActiveAt   int64  `json:"last_active_at"`
	CreatedAt      int64  `json:"created_at"`
}

type PublishRequest struct {
	Slug               string `json:"slug"`
	BotID              int64  `json:"bot_id"`
	ConnectorID        int64  `json:"connector_id"`
	Title              string `json:"title"`
	Description        string `json:"description"`
	WelcomeText        string `json:"welcome_text"`
	PrimaryColor       string `json:"primary_color"`
	RateLimitPerMinute int    `json:"rate_limit_per_minute"`
}

type ChatRequest struct {
	Content        string `json:"content"`
	RequestID      string `json:"request_id"`
	ConversationID int64  `json:"conversation_id"`
}

type CancelRequest struct {
	ChatID         int64 `json:"chat_id"`
	ConversationID int64 `json:"conversation_id"`
}

type PublicConfig struct {
	Slug               string `json:"slug"`
	BotID              string `json:"bot_id"`
	Status             string `json:"status"`
	Title              string `json:"title"`
	Description        string `json:"description"`
	WelcomeText        string `json:"welcome_text"`
	AvatarURL          string `json:"avatar_url"`
	PrimaryColor       string `json:"primary_color"`
	RateLimitPerMinute int    `json:"rate_limit_per_minute"`
}

func (r *PublishRequest) UnmarshalJSON(data []byte) error {
	var raw struct {
		Slug               string          `json:"slug"`
		BotID              json.RawMessage `json:"bot_id"`
		ConnectorID        json.RawMessage `json:"connector_id"`
		Title              string          `json:"title"`
		Description        string          `json:"description"`
		WelcomeText        string          `json:"welcome_text"`
		PrimaryColor       string          `json:"primary_color"`
		RateLimitPerMinute json.RawMessage `json:"rate_limit_per_minute"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	botID, err := parseJSONInt64(raw.BotID)
	if err != nil {
		return fmt.Errorf("bot_id: %w", err)
	}
	connectorID, err := parseJSONInt64(raw.ConnectorID)
	if err != nil {
		return fmt.Errorf("connector_id: %w", err)
	}
	rateLimit, err := parseJSONInt64(raw.RateLimitPerMinute)
	if err != nil {
		return fmt.Errorf("rate_limit_per_minute: %w", err)
	}
	r.Slug = raw.Slug
	r.BotID = botID
	r.ConnectorID = connectorID
	r.Title = raw.Title
	r.Description = raw.Description
	r.WelcomeText = raw.WelcomeText
	r.PrimaryColor = raw.PrimaryColor
	r.RateLimitPerMinute = int(rateLimit)
	return nil
}

func (r *ChatRequest) UnmarshalJSON(data []byte) error {
	var raw struct {
		Content        string          `json:"content"`
		RequestID      string          `json:"request_id"`
		ConversationID json.RawMessage `json:"conversation_id"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	conversationID, err := parseJSONInt64(raw.ConversationID)
	if err != nil {
		return fmt.Errorf("conversation_id: %w", err)
	}
	r.Content = raw.Content
	r.RequestID = raw.RequestID
	r.ConversationID = conversationID
	return nil
}

func (r *CancelRequest) UnmarshalJSON(data []byte) error {
	var raw struct {
		ChatID         json.RawMessage `json:"chat_id"`
		ConversationID json.RawMessage `json:"conversation_id"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	chatID, err := parseJSONInt64(raw.ChatID)
	if err != nil {
		return fmt.Errorf("chat_id: %w", err)
	}
	conversationID, err := parseJSONInt64(raw.ConversationID)
	if err != nil {
		return fmt.Errorf("conversation_id: %w", err)
	}
	r.ChatID = chatID
	r.ConversationID = conversationID
	return nil
}

func parseJSONInt64(raw json.RawMessage) (int64, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, nil
	}

	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		s = strings.TrimSpace(s)
		if s == "" {
			return 0, nil
		}
		return strconv.ParseInt(s, 10, 64)
	}

	var n int64
	if err := json.Unmarshal(raw, &n); err == nil {
		return n, nil
	}

	return 0, fmt.Errorf("invalid int64 value %s", string(raw))
}

func InitService(c *ServiceComponents) *Service {
	secret := os.Getenv("WEB_APP_COOKIE_SECRET")
	if secret == "" {
		secret = "coze-studio-web-app-p0-dev-secret"
	}
	WebAppSVC = &Service{
		db:           c.DB,
		configStore:  kvstore.New[PublishConfig](c.DB),
		sessionStore: kvstore.New[Session](c.DB),
		idgen:        c.IDGen,
		agents:       c.SingleAgentDomainSVC,
		limiter:      newMemoryRateLimiter(),
		secret:       []byte(secret),
	}
	return WebAppSVC
}

func (s *Service) Publish(ctx context.Context, req *PublishRequest, creatorID int64) (*PublishConfig, error) {
	if req == nil || req.BotID == 0 {
		return nil, fmt.Errorf("bot_id is required")
	}
	connectorID := req.ConnectorID
	if connectorID == 0 {
		connectorID = consts.APIConnectorID
	}
	agent, err := s.agents.ObtainAgentByIdentity(ctx, &saEntity.AgentIdentity{AgentID: req.BotID, IsDraft: false, ConnectorID: connectorID})
	if err != nil {
		return nil, err
	}
	if agent == nil {
		return nil, fmt.Errorf("published agent not found")
	}
	if creatorID != 0 && agent.CreatorID != creatorID {
		return nil, fmt.Errorf("permission denied")
	}
	slug := normalizeSlug(req.Slug)
	if slug == "" {
		if existing, err := s.findByBotID(ctx, req.BotID); err == nil && existing != nil {
			slug = existing.Slug
		}
	}
	if slug == "" {
		slug = fmt.Sprintf("bot-%d", req.BotID)
	}
	cfg, _ := s.configStore.Get(ctx, publishNamespace, slug)
	if cfg == nil {
		id, err := s.idgen.GenID(ctx)
		if err != nil {
			return nil, err
		}
		now := time.Now().UnixMilli()
		cfg = &PublishConfig{ID: id, Slug: slug, CreatedAt: now}
	}
	cfg.BotID = req.BotID
	cfg.BotVersion = agent.Version
	cfg.ConnectorID = connectorID
	cfg.CreatorID = agent.CreatorID
	cfg.SpaceID = agent.SpaceID
	cfg.Status = "enabled"
	cfg.Title = firstNonEmpty(req.Title, agent.Name, defaultTitle)
	cfg.Description = firstNonEmpty(req.Description, agent.Desc)
	cfg.WelcomeText = firstNonEmpty(req.WelcomeText, "你好，请输入你的问题。")
	cfg.PrimaryColor = firstNonEmpty(req.PrimaryColor, "#4f46e5")
	cfg.RateLimitPerMinute = req.RateLimitPerMinute
	if cfg.RateLimitPerMinute <= 0 {
		cfg.RateLimitPerMinute = getEnvInt("WEB_APP_DEFAULT_RATE_LIMIT", 10)
	}
	cfg.UpdatedAt = time.Now().UnixMilli()
	if err := s.configStore.Save(ctx, publishNamespace, slug, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (s *Service) findByBotID(ctx context.Context, botID int64) (*PublishConfig, error) {
	if s.db == nil {
		return nil, nil
	}
	rows, err := s.db.WithContext(ctx).Raw(
		"SELECT `value_data` FROM `kv_entries` WHERE `namespace` = ?",
		publishNamespace,
	).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var value []byte
		if err := rows.Scan(&value); err != nil {
			return nil, err
		}
		var cfg PublishConfig
		if err := json.Unmarshal(value, &cfg); err != nil {
			continue
		}
		if cfg.BotID == botID && cfg.Slug != "" {
			return &cfg, nil
		}
	}
	return nil, rows.Err()
}

func (s *Service) Unpublish(ctx context.Context, slug string, uid int64) (*PublishConfig, error) {
	cfg, err := s.Get(ctx, slug)
	if err != nil {
		return nil, err
	}
	if uid != 0 && cfg.CreatorID != uid {
		return nil, fmt.Errorf("permission denied")
	}
	cfg.Status = "disabled"
	cfg.UpdatedAt = time.Now().UnixMilli()
	return cfg, s.configStore.Save(ctx, publishNamespace, cfg.Slug, cfg)
}

func (s *Service) Get(ctx context.Context, slug string) (*PublishConfig, error) {
	slug = normalizeSlug(slug)
	if slug == "" {
		return nil, ErrNotFound
	}
	cfg, err := s.configStore.Get(ctx, publishNamespace, slug)
	if err != nil {
		if errors.Is(err, kvstore.ErrKeyNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return cfg, nil
}

func (s *Service) PublicConfig(ctx context.Context, slug string) (*PublicConfig, error) {
	cfg, err := s.GetEnabled(ctx, slug)
	if err != nil {
		return nil, err
	}
	return &PublicConfig{
		Slug:               cfg.Slug,
		BotID:              strconv.FormatInt(cfg.BotID, 10),
		Status:             cfg.Status,
		Title:              cfg.Title,
		Description:        cfg.Description,
		WelcomeText:        cfg.WelcomeText,
		AvatarURL:          cfg.AvatarURL,
		PrimaryColor:       cfg.PrimaryColor,
		RateLimitPerMinute: cfg.RateLimitPerMinute,
	}, nil
}

func (s *Service) GetEnabled(ctx context.Context, slug string) (*PublishConfig, error) {
	cfg, err := s.Get(ctx, slug)
	if err != nil {
		return nil, err
	}
	if cfg.Status != "enabled" {
		return nil, ErrDisabled
	}
	return cfg, nil
}

func (s *Service) EnsureConversation(ctx context.Context, cfg *PublishConfig, endUserID string, requestedConversationID int64) (*Session, error) {
	key := cfg.Slug + ":" + endUserID
	if requestedConversationID > 0 {
		now := time.Now().UnixMilli()
		sess := &Session{Slug: cfg.Slug, EndUserID: endUserID, ConversationID: requestedConversationID, LastActiveAt: now, CreatedAt: now}
		_ = s.sessionStore.Save(ctx, sessionNamespace, key, sess)
		return sess, nil
	}
	if sess, err := s.sessionStore.Get(ctx, sessionNamespace, key); err == nil && sess != nil && sess.ConversationID > 0 {
		sess.LastActiveAt = time.Now().UnixMilli()
		_ = s.sessionStore.Save(ctx, sessionNamespace, key, sess)
		return sess, nil
	}
	conv, err := conversation.ConversationSVC.ConversationDomainSVC.Create(ctx, &convEntity.CreateMeta{
		AgentID:     cfg.BotID,
		CreatorID:   cfg.CreatorID,
		ConnectorID: cfg.ConnectorID,
		Scene:       common.Scene_SceneOpenApi,
		UserID:      ptr.Of(endUserID),
		Ext:         fmt.Sprintf(`{"source":"web_app","slug":"%s"}`, cfg.Slug),
	})
	if err != nil {
		return nil, err
	}
	now := time.Now().UnixMilli()
	sess := &Session{Slug: cfg.Slug, EndUserID: endUserID, ConversationID: conv.ID, LastActiveAt: now, CreatedAt: now}
	return sess, s.sessionStore.Save(ctx, sessionNamespace, key, sess)
}

func (s *Service) RunChat(ctx context.Context, c *app.RequestContext, slug string, req *ChatRequest) error {
	cfg, err := s.GetEnabled(ctx, slug)
	if err != nil {
		return err
	}
	endUserID := s.ResolveEndUser(c)
	if err := s.checkRate(c, cfg, endUserID); err != nil {
		return err
	}
	sess, err := s.EnsureConversation(ctx, cfg, endUserID, req.ConversationID)
	if err != nil {
		return err
	}
	stream := true
	ar := &run.ChatV3Request{
		BotID:          cfg.BotID,
		ConversationID: ptr.Of(sess.ConversationID),
		User:           endUserID,
		Stream:         &stream,
		AdditionalMessages: []*run.EnterMessage{{
			Role:        "user",
			Content:     req.Content,
			ContentType: run.ContentTypeText,
			MetaData:    map[string]string{"request_id": req.RequestID, "source": "web_app"},
		}},
		ConnectorID: ptr.Of(cfg.ConnectorID),
		Parameters:  ptr.Of(mustJSON(map[string]string{"source": "web_app", "slug": cfg.Slug, "request_id": req.RequestID})),
	}
	ctxcache.Store(ctx, consts.OpenapiAuthKeyInCtx, &authEntity.ApiKey{UserID: cfg.CreatorID, ConnectorID: cfg.ConnectorID})
	c.SetStatusCode(200)
	c.Response.Header.Set("Content-Type", "text/event-stream; charset=utf-8")
	c.Response.Header.Set("Cache-Control", "no-cache, no-transform")
	c.Response.Header.Set("Connection", "keep-alive")
	c.Response.Header.Set("X-Accel-Buffering", "no")
	sseSender := sseImpl.NewSSESender(sse.NewStream(c))
	if err := conversation.ConversationOpenAPISVC.OpenapiAgentRun(ctx, sseSender, ar); err != nil {
		ed, _ := json.Marshal(run.ErrorData{
			Code: errno.ErrConversationAgentRunError,
			Msg:  err.Error(),
		})
		_ = sseSender.Send(ctx, &sse.Event{
			Event: run.RunEventError,
			Data:  ed,
		})
	}
	return nil
}

func (s *Service) Cancel(ctx context.Context, cfg *PublishConfig, req *CancelRequest) (*run.CancelChatApiResponse, error) {
	ctxcache.Store(ctx, consts.OpenapiAuthKeyInCtx, &authEntity.ApiKey{UserID: cfg.CreatorID, ConnectorID: cfg.ConnectorID})
	return conversation.ConversationOpenAPISVC.CancelRun(ctx, &run.CancelChatApiRequest{ChatID: req.ChatID, ConversationID: req.ConversationID})
}

func (s *Service) ResolveEndUser(c *app.RequestContext) string {
	if raw := string(c.Cookie(cookieName)); raw != "" {
		if uid, ok := verifyCookie(raw, s.secret); ok {
			return uid
		}
	}
	uid := newEndUserID()
	c.SetCookie(cookieName, signCookie(uid, s.secret), 86400*30, "/", "", protocol.CookieSameSiteDefaultMode, false, true)
	return uid
}

func (s *Service) checkRate(c *app.RequestContext, cfg *PublishConfig, endUserID string) error {
	limit := cfg.RateLimitPerMinute
	if limit <= 0 {
		limit = 10
	}
	ip := clientIP(c)
	if !s.limiter.Allow("u:"+cfg.Slug+":"+endUserID, limit) || !s.limiter.Allow("ip:"+cfg.Slug+":"+ip, limit*3) {
		return ErrRateLimited
	}
	return nil
}

func normalizeSlug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "_", "-")
	re := regexp.MustCompile(`[^a-z0-9-]+`)
	s = re.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > 80 {
		s = s[:80]
	}
	return s
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func getEnvInt(k string, d int) int {
	v, err := strconv.Atoi(os.Getenv(k))
	if err != nil || v <= 0 {
		return d
	}
	return v
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func newEndUserID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return "anon_" + hex.EncodeToString(b)
}

func signCookie(uid string, secret []byte) string {
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(uid))
	sig := mac.Sum(nil)
	return base64.RawURLEncoding.EncodeToString([]byte(uid)) + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func verifyCookie(v string, secret []byte) (string, bool) {
	parts := strings.Split(v, ".")
	if len(parts) != 2 {
		return "", false
	}
	uidBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", false
	}
	expected := signCookie(string(uidBytes), secret)
	return string(uidBytes), hmac.Equal([]byte(expected), []byte(v))
}

func clientIP(c *app.RequestContext) string {
	if xff := string(c.Request.Header.Peek("X-Forwarded-For")); xff != "" {
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}
	addr := c.RemoteAddr().String()
	if host, _, err := net.SplitHostPort(addr); err == nil {
		return host
	}
	return addr
}

func JSONError(c *app.RequestContext, status int, msg string) {
	c.JSON(status, utils.H{"code": status, "msg": msg})
}

type memoryRateLimiter struct {
	mu      sync.Mutex
	windows map[string]rateWindow
}

type rateWindow struct {
	Start int64
	Count int
}

func newMemoryRateLimiter() *memoryRateLimiter {
	return &memoryRateLimiter{windows: make(map[string]rateWindow)}
}

func (l *memoryRateLimiter) Allow(key string, limit int) bool {
	now := time.Now().Unix()
	start := now - now%60
	l.mu.Lock()
	defer l.mu.Unlock()
	w := l.windows[key]
	if w.Start != start {
		w = rateWindow{Start: start}
	}
	if w.Count >= limit {
		l.windows[key] = w
		return false
	}
	w.Count++
	l.windows[key] = w
	if len(l.windows) > 10000 {
		for k, v := range l.windows {
			if v.Start < start {
				delete(l.windows, k)
			}
		}
	}
	return true
}

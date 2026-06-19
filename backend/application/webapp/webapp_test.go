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

import "testing"

func TestNormalizeSlug(t *testing.T) {
	got := normalizeSlug("  Formula_智能问答!!  ")
	if got != "formula" {
		t.Fatalf("normalizeSlug() = %q, want %q", got, "formula")
	}
}

func TestSignedCookie(t *testing.T) {
	secret := []byte("test-secret")
	raw := signCookie("anon_test", secret)
	uid, ok := verifyCookie(raw, secret)
	if !ok || uid != "anon_test" {
		t.Fatalf("verifyCookie() = (%q, %v), want (anon_test, true)", uid, ok)
	}
	if _, ok := verifyCookie(raw+"tampered", secret); ok {
		t.Fatal("verifyCookie() should reject tampered cookie")
	}
}

func TestMemoryRateLimiter(t *testing.T) {
	limiter := newMemoryRateLimiter()
	if !limiter.Allow("k", 2) || !limiter.Allow("k", 2) {
		t.Fatal("first two requests should be allowed")
	}
	if limiter.Allow("k", 2) {
		t.Fatal("third request should be rejected")
	}
}

func TestChatRequestUnmarshalEmptyConversationID(t *testing.T) {
	var req ChatRequest
	if err := req.UnmarshalJSON([]byte(`{"content":"hello","request_id":"r1","conversation_id":""}`)); err != nil {
		t.Fatalf("UnmarshalJSON() error = %v", err)
	}
	if req.ConversationID != 0 {
		t.Fatalf("ConversationID = %d, want 0", req.ConversationID)
	}
}

func TestChatRequestUnmarshalStringConversationID(t *testing.T) {
	var req ChatRequest
	if err := req.UnmarshalJSON([]byte(`{"content":"hello","conversation_id":"7652654115721314304"}`)); err != nil {
		t.Fatalf("UnmarshalJSON() error = %v", err)
	}
	if req.ConversationID != 7652654115721314304 {
		t.Fatalf("ConversationID = %d, want 7652654115721314304", req.ConversationID)
	}
}

func TestPublishRequestUnmarshalStringIDs(t *testing.T) {
	var req PublishRequest
	if err := req.UnmarshalJSON([]byte(`{"bot_id":"7652035899139555328","connector_id":"1024","rate_limit_per_minute":"10"}`)); err != nil {
		t.Fatalf("UnmarshalJSON() error = %v", err)
	}
	if req.BotID != 7652035899139555328 {
		t.Fatalf("BotID = %d, want 7652035899139555328", req.BotID)
	}
	if req.ConnectorID != 1024 {
		t.Fatalf("ConnectorID = %d, want 1024", req.ConnectorID)
	}
	if req.RateLimitPerMinute != 10 {
		t.Fatalf("RateLimitPerMinute = %d, want 10", req.RateLimitPerMinute)
	}
}

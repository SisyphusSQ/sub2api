//go:build unit

package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/securityaudit"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestLocalPatchEndpointsEnforceDeferredAccountModeration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name, platform, path, body string
	}{
		{"decisions", service.PlatformOpenAI, "/v1/decisions", `{"model":"gpt-6-luna","input":"risky-secret","questions":[{"type":"predicate","instructions":"check"}]}`},
		{"bailian", service.PlatformBailian, "/v1/audio/speech", `{"model":"qwen-audio-3.1-tts-flash","input":"risky-secret","voice":"Cherry"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			groupID := int64(7)
			repo := &grokCredentialHandlerRepo{accounts: []service.Account{{
				ID: 202, Platform: tc.platform, Type: service.AccountTypeAPIKey,
				Status: service.StatusActive, Schedulable: true, Concurrency: 1,
				GroupIDs: []int64{groupID}, Credentials: map[string]any{"api_key": "test-secret"},
			}}}
			cfg := &config.Config{RunMode: config.RunModeSimple}
			cfg.Default.RateMultiplier = 1
			billing := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
			t.Cleanup(billing.Stop)
			cache := &concurrencyCacheMock{
				acquireUserSlotFn:    func(context.Context, int64, int, string) (bool, error) { return true, nil },
				acquireAccountSlotFn: func(context.Context, int64, int, string) (bool, error) { return true, nil },
			}
			upstream := &decisionsHandlerUpstream{statuses: []int{http.StatusOK}, body: `{}`}
			gateway := service.NewOpenAIGatewayService(repo, nil, nil, nil, nil, nil, nil, cfg, nil, service.NewConcurrencyService(cache), service.NewBillingService(cfg, nil), nil, billing, upstream, &service.DeferredService{}, nil, nil, nil, nil, nil, nil, nil)
			moderation, coordinator := newDeferredModerationTestSuite(t, nil)
			h := NewOpenAIGatewayHandler(gateway, service.NewConcurrencyService(cache), billing, &service.APIKeyService{}, nil, nil, moderation, nil, cfg)
			h.securityAuditCoordinator = coordinator
			key := &service.APIKey{ID: 11, GroupID: &groupID, User: &service.User{ID: 99, Status: service.StatusActive}, Group: &service.Group{ID: groupID, Platform: tc.platform, RateMultiplier: 1, Status: service.StatusActive}}
			router := gin.New()
			router.Use(func(c *gin.Context) {
				c.Set(string(middleware.ContextKeyAPIKey), key)
				c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 99, Concurrency: 1})
			})
			if tc.platform == service.PlatformBailian {
				router.POST(tc.path, h.BailianSpeech)
			} else {
				router.POST(tc.path, h.Decisions)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body)))
			require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
			require.Empty(t, upstream.hits, "非排除账户的风险内容不得发送到业务上游")
		})
	}
}

func TestBailianRealtimeTextModerationUsesSelectedAccount(t *testing.T) {
	gin.SetMode(gin.TestMode)
	groupID := int64(7)
	key := &service.APIKey{GroupID: &groupID, Group: &service.Group{ID: groupID, Platform: service.PlatformBailian}}
	subject := middleware.AuthSubject{UserID: 99}
	for _, tc := range []struct {
		name      string
		accountID int64
		segments  []string
		blockLast bool
	}{
		{"first segment", 202, []string{"risky-secret"}, true},
		{"later segment", 202, []string{"sample ", "risky-secret"}, true},
		{"keyword spanning segments", 202, []string{"risky-", "secret"}, true},
		{"excluded account", 101, []string{"sample ", "risky-secret"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			moderation, coordinator := newDeferredModerationTestSuite(t, nil)
			h := &OpenAIGatewayHandler{contentModerationService: moderation, securityAuditCoordinator: coordinator}
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(http.MethodGet, "/api-ws/v1/inference", nil)
			setOpsSelectedAccount(c, tc.accountID, service.PlatformBailian)
			audit := h.bailianRealtimeTextAudit(c, nil, key, subject, "qwen-audio-3.1-tts-flash")
			for i, segment := range tc.segments {
				err := audit(segment)
				if tc.blockLast && i == len(tc.segments)-1 {
					require.Error(t, err)
				} else {
					require.NoError(t, err)
				}
			}
		})
	}
}

type bailianSemanticAuditRecorder struct {
	inputs []string
}

func (r *bailianSemanticAuditRecorder) Check(_ context.Context, req securityaudit.Request) (*securityaudit.LegacyDecision, error) {
	r.inputs = append(r.inputs, service.ExtractContentModerationText(req.Protocol, req.Body))
	return nil, nil
}

func TestBailianRealtimeModeratesNewTextAfterLongHistory(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := &bailianSemanticAuditRecorder{}
	h := &OpenAIGatewayHandler{securityAuditCoordinator: securityaudit.NewCoordinator(recorder, nil)}
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/api-ws/v1/inference", nil)
	setOpsSelectedAccount(c, 202, service.PlatformBailian)
	audit := h.bailianRealtimeTextAudit(c, nil, nil, middleware.AuthSubject{UserID: 99}, "qwen-audio-3.1-tts-flash")

	longText := strings.Repeat("晴", 15000) + "第一段结束"
	require.NoError(t, audit(longText))
	require.Contains(t, strings.Join(recorder.inputs, ""), "第一段结束")

	recorder.inputs = nil
	require.NoError(t, audit("第二段开始"))
	require.Len(t, recorder.inputs, 1)
	require.Contains(t, recorder.inputs[0], "第二段开始")
	require.NotContains(t, recorder.inputs[0], longText)

	require.ErrorContains(t, audit(strings.Repeat("a", 1<<20)), "exceeds limit")
	require.Len(t, recorder.inputs, 1)
}

//go:build unit

package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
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

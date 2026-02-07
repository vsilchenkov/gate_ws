package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"gate_ws/app/internal/app"
	"gate_ws/app/internal/config"
	clientWS "gate_ws/app/internal/controller/ws"
	"gate_ws/app/internal/lib/caching"
	"gate_ws/app/internal/lib/caching/memory"
	jwtLib "gate_ws/app/internal/lib/jwt"
	"gate_ws/app/internal/models"
	"gate_ws/app/internal/service"
	"gate_ws/app/internal/service/gate"
	"gate_ws/app/internal/service/hub"
	wsservice "gate_ws/app/internal/service/ws"
	"gate_ws/app/internal/service/ws/wsapi"
	"gate_ws/app/internal/testutil"

	"github.com/gin-gonic/gin"
)

func TestAuthorization_ResponseBody(t *testing.T) {
	c := &config.Config{}
	c.Authorization.JWT.Secret = "testsecret"
	c.Authorization.JWT.Expiration = 1
	c.Log.Debug = true
	c.Server.Port = "8090"

	logger := &testutil.TestLogger{}

	mem := memory.New()
	var caсher caching.Cacher
	caсher = caching.New(mem)

	// Create a test repository with successful close
	testRepo := testutil.NewRepositoryBuilder().
		WithCloseSuccess().
		Build()

	app := app.New(context.Background(), testRepo, caсher, c, logger, nil)
	hubSvc := hub.New(logger)
	go hubSvc.Run()
	gateSvc := gate.New(app, hubSvc)
	wsSvc := wsservice.New(app, hubSvc)
	wsApiSvc := wsapi.New(app)
	services := service.New(gateSvc, wsSvc, wsApiSvc)
	upgrader := clientWS.NewUpgrader()

	device := models.Device{
		Id:       "device-01",
		City:     models.City{Id: "city-01"},
		Branche:  models.Branche{Id: "branche-01"},
		Employee: models.Employee{Id: "employee-01"},
	}

	reqBody, _ := json.Marshal(device)
	req := httptest.NewRequest("POST", "/ws/conn/auth", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")

	// Use gin test context and call handler directly to avoid middleware interference
	rec := httptest.NewRecorder()
	gctx, _ := gin.CreateTestContext(rec)
	gctx.Request = req

	// call the authorization handler method directly
	hh := New(context.Background(), services, testRepo, upgrader, caсher, app.Config, app.Logger)
	hh.authorization(gctx)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", rec.Code)
	}

	if rec.Body.Len() == 0 {
		t.Fatalf("expected non-empty body, got empty")
	}
}

func init() {
	gin.SetMode(gin.TestMode)
}

func makeHandlerWithRepo(repo *testutil.TestRepository, cfg *config.Config) Handler {
	// ensure auth checks are enabled in tests unless explicitly overridden
	return Handler{
		ctx:    context.Background(),
		store:  repo,
		config: cfg,
		logger: &testutil.TestLogger{},
	}
}

func TestBasicAuthMW_MissingHeader(t *testing.T) {
	cfg := &config.Config{}
	repo := testutil.NewRepositoryBuilder().Build()
	h := makeHandlerWithRepo(repo, cfg)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	gctx, _ := gin.CreateTestContext(rec)
	gctx.Request = req

	h.basicAuthMW()(gctx)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d body=%q", rec.Code, rec.Body.String())
	}
}

func TestBasicAuthMW_VerifyUserSuccess(t *testing.T) {
	cfg := &config.Config{}
	repo := testutil.NewRepositoryBuilder().WithVerifyUserSuccess(42).Build()
	h := makeHandlerWithRepo(repo, cfg)

	router := gin.New()
	router.GET("/test", h.basicAuthMW(), func(c *gin.Context) {
		uid, _ := c.Get("userId")
		role, _ := c.Get("userRole")
		c.String(http.StatusOK, "%v:%v", uid, role)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.SetBasicAuth("user", "pass")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	if w.Body.String() == "" {
		t.Fatalf("expected non-empty body with userId and role")
	}
}

func TestBasicAuthMW_VerifyUserError(t *testing.T) {
	cfg := &config.Config{}
	repo := testutil.NewRepositoryBuilder().WithVerifyUserError(errors.New("bad")).Build()
	h := makeHandlerWithRepo(repo, cfg)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.SetBasicAuth("user", "pass")
	rec := httptest.NewRecorder()
	gctx, _ := gin.CreateTestContext(rec)
	gctx.Request = req

	h.basicAuthMW()(gctx)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d body=%q", rec.Code, rec.Body.String())
	}
}

func TestAuthMW_MissingHeader(t *testing.T) {
	cfg := &config.Config{}
	cfg.Authorization.JWT.Secret = "testsecret"
	repo := testutil.NewRepositoryBuilder().Build()
	h := makeHandlerWithRepo(repo, cfg)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	gctx, _ := gin.CreateTestContext(rec)
	gctx.Request = req

	h.authMW()(gctx)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d body=%q", rec.Code, rec.Body.String())
	}
}

func TestAuthMW_InvalidFormat(t *testing.T) {
	cfg := &config.Config{}
	cfg.Authorization.JWT.Secret = "testsecret"
	repo := testutil.NewRepositoryBuilder().Build()
	h := makeHandlerWithRepo(repo, cfg)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Token abc")
	rec := httptest.NewRecorder()
	gctx, _ := gin.CreateTestContext(rec)
	gctx.Request = req

	h.authMW()(gctx)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d body=%q", rec.Code, rec.Body.String())
	}
}

func TestAuthMW_InvalidToken(t *testing.T) {
	cfg := &config.Config{}
	cfg.Authorization.JWT.Secret = "testsecret"
	repo := testutil.NewRepositoryBuilder().Build()
	h := makeHandlerWithRepo(repo, cfg)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer invalid.token")
	rec := httptest.NewRecorder()
	gctx, _ := gin.CreateTestContext(rec)
	gctx.Request = req

	h.authMW()(gctx)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d body=%q", rec.Code, rec.Body.String())
	}
}

func TestAuthMW_ValidToken(t *testing.T) {
	cfg := &config.Config{}
	cfg.Authorization.JWT.Secret = "testsecret"
	repo := testutil.NewRepositoryBuilder().Build()
	h := makeHandlerWithRepo(repo, cfg)

	router := gin.New()
	router.GET("/test", h.authMW(), func(c *gin.Context) {
		d, _ := c.Get("deviceId")
		c.String(http.StatusOK, "%v", d)
	})

	token, err := jwtLib.New("device-123", cfg.Authorization.JWT.Secret, 1).GenerateToken()
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
	if w.Body.String() != "device-123" {
		t.Fatalf("expected deviceId 'device-123', got %q", w.Body.String())
	}
}

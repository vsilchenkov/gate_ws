package handler_test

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
	"gate_ws/app/internal/handler"
	"gate_ws/app/internal/lib/caching"
	"gate_ws/app/internal/lib/caching/memory"
	"gate_ws/app/internal/models"
	"gate_ws/app/internal/service"
	"gate_ws/app/internal/service/gate"
	"gate_ws/app/internal/service/hub"
	wsservice "gate_ws/app/internal/service/ws"
	"gate_ws/app/internal/service/ws/wsapi"
	"gate_ws/app/internal/testutil"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type mockUpgrader struct{}

func (m *mockUpgrader) Upgrade(w http.ResponseWriter, r *http.Request, responseHeader http.Header) (models.Conn, error) {
	return nil, errors.New("upgrade not supported in unit tests")
}

func TestHandler_SendMessage(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Создаем тестовые зависимости
	logger := &testutil.TestLogger{}
	mem := memory.New()
	cacher := caching.New(mem)

	// Мокаем репозиторий с успешной проверкой пользователя
	testRepo := testutil.NewRepositoryBuilder().
		WithVerifyUserSuccess(1). // Даем права пользователю
		WithCloseSuccess().
		Build()

	appCtx := context.Background()
	cfg := &config.Config{}

	// Создаем Hub
	h := hub.New(logger)
	go h.Run()

	// Создаем приложение
	appInstance := app.New(appCtx, testRepo, cacher, cfg, logger, func() {})

	// Создаем сервисы
	gateSvc := gate.New(appInstance, h)
	wsSvc := wsservice.New(appInstance, h)
	wsApiSvc := wsapi.New(appInstance)
	services := service.New(gateSvc, wsSvc, wsApiSvc)

	// Создаем handler
	upgrader := &mockUpgrader{}
	hand := handler.New(appCtx, services, testRepo, upgrader, cacher, cfg, logger)

	// Создаем gin engine с handler
	engine := hand.Init()

	t.Run("should return 200 when message sent successfully", func(t *testing.T) {
		// Подготовка данных
		msg := models.Msg{
			Message: "Test message",
			Recipients: models.RecipientsMsg{
				Citys: []models.City{
					{Id: "city1", Name: "City 1"},
				},
			},
		}

		jsonData, _ := json.Marshal(msg)
		req, _ := http.NewRequest(http.MethodPost, "/api/gate/sendMessage", bytes.NewBuffer(jsonData))

		// Добавляем Basic Auth (необходимо для доступа к этому эндпоинту)
		req.SetBasicAuth("testuser", "testpass")

		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)

		// Ожидаем успех, так как теперь у нас есть мок VerifyUser
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("should return 400 when invalid JSON provided", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodPost, "/api/gate/sendMessage", bytes.NewBufferString("{invalid json}"))
		req.SetBasicAuth("testuser", "testpass")

		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)

		// Ожидаем 400 ошибку из-за невалидного JSON
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestHandler_CreateUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	logger := &testutil.TestLogger{}
	mem := memory.New()
	cacher := caching.New(mem)

	// Создаем мок репозитория для успешного создания пользователя
	testRepo := testutil.NewRepositoryBuilder().
		WithCreateUserSuccess(1).
		WithVerifyUserAdminSuccess(1). // Для проверки прав администратора
		WithCloseSuccess().
		Build()

	appCtx := context.Background()
	cfg := &config.Config{}

	h := hub.New(logger)
	go h.Run()

	appInstance := app.New(appCtx, testRepo, cacher, cfg, logger, func() {})
	gateSvc := gate.New(appInstance, h)
	wsSvc := wsservice.New(appInstance, h)
	wsApiSvc := wsapi.New(appInstance)
	services := service.New(gateSvc, wsSvc, wsApiSvc)

	upgrader := &mockUpgrader{}
	hand := handler.New(appCtx, services, testRepo, upgrader, cacher, cfg, logger)
	engine := hand.Init()

	t.Run("should return 400 when invalid input provided", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodPost, "/api/users/createUser", bytes.NewBufferString("{}"))
		req.SetBasicAuth("admin", "adminpass")

		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)

		// Ожидаем 400 из-за невалидного JSON
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("should return 200 when valid input provided", func(t *testing.T) {
		input := handler.CreateUserInput{
			Username: "newuser",
			Password: "password",
			Role:     "user",
		}

		jsonData, _ := json.Marshal(input)
		req, _ := http.NewRequest(http.MethodPost, "/api/users/createUser", bytes.NewBuffer(jsonData))
		req.SetBasicAuth("admin", "adminpass")

		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)

		// Ожидаем 200, так как у нас есть мок VerifyUser с правами администратора
		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestHandler_ChangeUserPassword(t *testing.T) {
	gin.SetMode(gin.TestMode)

	logger := &testutil.TestLogger{}
	mem := memory.New()
	cacher := caching.New(mem)

	testRepo := testutil.NewRepositoryBuilder().
		WithChangeUserPasswordSuccess(1).
		WithVerifyUserAdminSuccess(1). // Для проверки прав администратора
		WithCloseSuccess().
		Build()

	appCtx := context.Background()
	cfg := &config.Config{}

	h := hub.New(logger)
	go h.Run()

	appInstance := app.New(appCtx, testRepo, cacher, cfg, logger, func() {})
	gateSvc := gate.New(appInstance, h)
	wsSvc := wsservice.New(appInstance, h)
	wsApiSvc := wsapi.New(appInstance)
	services := service.New(gateSvc, wsSvc, wsApiSvc)

	upgrader := &mockUpgrader{}
	hand := handler.New(appCtx, services, testRepo, upgrader, cacher, cfg, logger)
	engine := hand.Init()

	t.Run("should return 400 when invalid input provided", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodPost, "/api/users/changeUserPassword", bytes.NewBufferString("{}"))
		req.SetBasicAuth("admin", "adminpass")

		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)

		// Ожидаем 400 из-за невалидного JSON
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("should return 200 when valid input provided", func(t *testing.T) {
		input := handler.ChangePasswordInput{
			Username:    "user1",
			NewPassword: "newpassword",
		}

		jsonData, _ := json.Marshal(input)
		req, _ := http.NewRequest(http.MethodPost, "/api/users/changeUserPassword", bytes.NewBuffer(jsonData))
		req.SetBasicAuth("admin", "adminpass")

		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)

		// Ожидаем 200, так как у нас есть мок VerifyUser с правами администратора
		assert.Equal(t, http.StatusOK, w.Code)
	})
}

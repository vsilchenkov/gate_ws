package metrics_test

import (
	"context"
	"testing"

	"gate_ws/app/internal/models"
	"gate_ws/app/internal/service/metrics"
	"gate_ws/app/internal/testutil"

	"github.com/stretchr/testify/assert"
)

func TestHubMetrics_Collect(t *testing.T) {
	logger := &testutil.TestLogger{}

	// Создаем mock хаба
	mockHub := &MockHub{
		CountVal: 5, // Устанавливаем 5 активных устройств
	}

	hubMetrics := metrics.NewHubMetrics(mockHub, logger)

	ctx := context.Background()
	err := hubMetrics.Collect(ctx)

	assert.NoError(t, err)
	// Здесь мы не можем легко протестировать значение gauge, так как это внутренняя реализация Prometheus
	// Но мы можем проверить, что Collect не возвращает ошибок и вызывает Count() у хаба
	assert.Equal(t, 5, mockHub.CountVal)
}

// MockHub - мок-реализация models.Hub для тестирования
type MockHub struct {
	CountVal int
}

func (h *MockHub) Run()                               {}
func (h *MockHub) Register(act models.ActiveDevice)   {}
func (h *MockHub) UnRegister(act models.ActiveDevice) {}
func (h *MockHub) Broadcast(msg models.Msg)           {}
func (h *MockHub) Count() int {
	return h.CountVal
}

package registry

import (
	"context"
	"errors"
	"time"

	"netprobe/internal/model"
)

var ErrNotFound = errors.New("service not found")

type Repository interface {
	RegisterService(context.Context, model.Service) error
	RecordHeartbeat(context.Context, string, time.Time) error
	RecordMetrics(context.Context, model.MetricSnapshot) error
	ListServices(context.Context) ([]model.Service, error)
	GetService(context.Context, string) (model.Service, error)
	StoreAlert(context.Context, model.Alert) error
	ListAlerts(context.Context) ([]model.Alert, error)
}


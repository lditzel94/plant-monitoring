package alert

import (
	"context"

	"github.com/lditzel94/plant-monitoring/internal/domain/alert"
	"github.com/lditzel94/plant-monitoring/internal/infrastructure/observability"
)

// LogDispatcher dispatches alerts by logging them. Replace with a real
// implementation (MQTT, webhook, push) once the notification channel is decided.
type LogDispatcher struct {
	logger *observability.Logger
}

func NewLogDispatcher(logger *observability.Logger) *LogDispatcher {
	return &LogDispatcher{logger: logger}
}

func (d *LogDispatcher) Dispatch(ctx context.Context, a *alert.Alert) error {
	d.logger.Info("alert dispatched",
		observability.String("alert_id", a.ID),
		observability.String("plant_id", a.PlantID),
		observability.String("type", string(a.Type)),
		observability.String("severity", string(a.Severity)),
		observability.String("title", a.Title),
	)
	return nil
}

func (d *LogDispatcher) DispatchBatch(ctx context.Context, alerts []*alert.Alert) error {
	for _, a := range alerts {
		if err := d.Dispatch(ctx, a); err != nil {
			return err
		}
	}
	return nil
}

func (d *LogDispatcher) IsHealthy(ctx context.Context) bool {
	return true
}

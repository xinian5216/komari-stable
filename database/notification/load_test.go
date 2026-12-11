package notification

import (
	"testing"

	"github.com/komari-monitor/komari/cmd/flags"
	"github.com/komari-monitor/komari/database/dbcore"
	"github.com/komari-monitor/komari/database/models"
	"github.com/komari-monitor/komari/internal/scheduler"
)

func TestEditLoadNotificationTogglesDefaultOnToFalse(t *testing.T) {
	flags.DatabaseType = "sqlite"
	flags.DatabaseFile = "file:notification_load_default_on?mode=memory&cache=shared"

	db := dbcore.GetDBInstance()
	t.Cleanup(func() {
		scheduler.RemovePrefix("load-notification:")
	})

	id, err := AddLoadNotification(nil, true, "cpu80", "cpu", 80, 0.8, 15)
	if err != nil {
		t.Fatalf("AddLoadNotification: %v", err)
	}

	var created models.LoadNotification
	if err := db.First(&created, "id = ?", id).Error; err != nil {
		t.Fatalf("load created rule: %v", err)
	}
	if !created.DefaultOn {
		t.Fatalf("expected DefaultOn=true on created rule")
	}
	if len(created.Clients) != 0 {
		t.Fatalf("expected empty Clients slice, got %v", created.Clients)
	}

	err = EditLoadNotification([]*models.LoadNotification{
		{
			Id:        id,
			Name:      "cpu80",
			Clients:   models.StringArray{},
			DefaultOn: false,
			Metric:    "cpu",
			Threshold: 80,
			Ratio:     0.8,
			Interval:  15,
		},
	})
	if err != nil {
		t.Fatalf("EditLoadNotification: %v", err)
	}

	var updated models.LoadNotification
	if err := db.First(&updated, "id = ?", id).Error; err != nil {
		t.Fatalf("load updated rule: %v", err)
	}
	if updated.DefaultOn {
		t.Fatalf("expected DefaultOn=false after EditLoadNotification")
	}
}

package clients

import (
	"errors"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/komari-monitor/komari/cmd/flags"
	"github.com/komari-monitor/komari/database/dbcore"
	"github.com/komari-monitor/komari/database/models"
	"github.com/komari-monitor/komari/internal/config"
	"gorm.io/gorm"
)

func TestCreateClientAppliesDefaultOnLoadAndOfflineNotifications(t *testing.T) {
	flags.DatabaseType = "sqlite"
	flags.DatabaseFile = "file:clients_default_on_notifications?mode=memory&cache=shared"

	db := dbcore.GetDBInstance()

	ruleDefault := models.LoadNotification{
		Name:      "cpu80",
		Clients:   models.StringArray{"existing-1"},
		DefaultOn: true,
		Metric:    "cpu",
		Threshold: 80,
		Ratio:     0.8,
		Interval:  15,
	}
	if err := db.Create(&ruleDefault).Error; err != nil {
		t.Fatalf("create default-on load notification: %v", err)
	}

	ruleManual := models.LoadNotification{
		Name:      "disk90",
		Clients:   models.StringArray{"existing-1"},
		DefaultOn: false,
		Metric:    "disk",
		Threshold: 90,
		Ratio:     0.8,
		Interval:  15,
	}
	if err := db.Create(&ruleManual).Error; err != nil {
		t.Fatalf("create manual load notification: %v", err)
	}

	var reloadCalls atomic.Int32
	RegisterLoadNotificationReloadHook(func() error {
		reloadCalls.Add(1)
		return nil
	})
	t.Cleanup(func() {
		RegisterLoadNotificationReloadHook(nil)
	})

	if err := config.Set(config.OfflineNotificationDefaultOnKey, true); err != nil {
		t.Fatalf("set offline default_on=true: %v", err)
	}
	if err := config.Set(config.OfflineNotificationDefaultGracePeriodKey, 240); err != nil {
		t.Fatalf("set offline default grace period: %v", err)
	}

	uuid1, _, err := CreateClientWithName("new-node-1")
	if err != nil {
		t.Fatalf("CreateClientWithName(new-node-1): %v", err)
	}

	var gotDefault models.LoadNotification
	if err := db.First(&gotDefault, "id = ?", ruleDefault.Id).Error; err != nil {
		t.Fatalf("reload default-on load rule: %v", err)
	}
	if !slices.Contains(gotDefault.Clients, uuid1) {
		t.Fatalf("expected default-on load rule clients %v to include %q", gotDefault.Clients, uuid1)
	}

	var gotManual models.LoadNotification
	if err := db.First(&gotManual, "id = ?", ruleManual.Id).Error; err != nil {
		t.Fatalf("reload manual load rule: %v", err)
	}
	if slices.Contains(gotManual.Clients, uuid1) {
		t.Fatalf("did not expect manual load rule clients %v to include %q", gotManual.Clients, uuid1)
	}
	if reloadCalls.Load() != 1 {
		t.Fatalf("expected load reload hook to run once, got %d", reloadCalls.Load())
	}

	var off1 models.OfflineNotification
	if err := db.First(&off1, "client = ?", uuid1).Error; err != nil {
		t.Fatalf("load offline notification for %q: %v", uuid1, err)
	}
	if !off1.Enable || off1.GracePeriod != 240 {
		t.Fatalf("offline notification = %+v, want enable=true grace_period=240", off1)
	}

	if err := config.Set(config.OfflineNotificationDefaultOnKey, false); err != nil {
		t.Fatalf("set offline default_on=false: %v", err)
	}
	uuid2, _, err := CreateClientWithName("new-node-2")
	if err != nil {
		t.Fatalf("CreateClientWithName(new-node-2): %v", err)
	}

	if err := db.First(&gotDefault, "id = ?", ruleDefault.Id).Error; err != nil {
		t.Fatalf("reload default-on load rule after second client: %v", err)
	}
	if !slices.Contains(gotDefault.Clients, uuid2) {
		t.Fatalf("expected default-on load rule clients %v to include %q", gotDefault.Clients, uuid2)
	}

	var off2 models.OfflineNotification
	err = db.First(&off2, "client = ?", uuid2).Error
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected no offline notification for %q when default_on=false, got err=%v row=%+v", uuid2, err, off2)
	}
}

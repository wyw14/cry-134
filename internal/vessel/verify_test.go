package vessel

import (
	"context"
	"reflect"
	"testing"
)

type orderedValveDriver struct { calls []string }

func (d *orderedValveDriver) Close(_ context.Context, tank string) error { d.calls = append(d.calls, "close:"+tank); return nil }
func (d *orderedValveDriver) Open(_ context.Context, tank string) error { d.calls = append(d.calls, "open:"+tank); return nil }
func (d *orderedValveDriver) Flow(_ context.Context, tank string) (float64, error) { d.calls = append(d.calls, "flow:"+tank); return 0, nil }

func TestBallastTransferIsolatesSourceBeforeReceiver(t *testing.T) {
	driver := &orderedValveDriver{}
	coordinator := NewCoordinator(NewState(), driver)
	if err := coordinator.Transfer(context.Background(), "source", "receiver"); err != nil {
		t.Fatal(err)
	}
	expected := []string{"close:source", "flow:source", "open:receiver"}
	if !reflect.DeepEqual(driver.calls, expected) {
		t.Fatalf("unsafe valve order: got %v want %v", driver.calls, expected)
	}
}

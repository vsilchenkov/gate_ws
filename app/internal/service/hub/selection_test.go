package hub

import (
	"testing"

	"gate_ws/app/internal/models"
	"gate_ws/app/internal/testutil"
)

// testAct implements models.ActiveDevice for tests

func makeCh(slices ...[]models.ActiveDevice) <-chan []models.ActiveDevice {
	ch := make(chan []models.ActiveDevice)
	go func() {
		defer close(ch)
		for _, s := range slices {
			ch <- s
		}
	}()
	return ch
}

func TestDevicesByFilter_NoFilters(t *testing.T) {
	devices := map[string]models.ActiveDevice{
		"d1": &testutil.TestActiveDevice{Id: "device-1", City: models.City{Id: "city-1"}},
	}
	ch := devicesByFilter([]models.City{}, devices)
	_, ok := <-ch
	if ok {
		t.Fatal("expected closed channel, got value")
	}
}

func TestDevicesByFilter_ByCity(t *testing.T) {
	d1 := &testutil.TestActiveDevice{Id: "device-1", City: models.City{Id: "city-1"}}
	d2 := &testutil.TestActiveDevice{Id: "device-2", City: models.City{Id: "city-2"}}
	devices := map[string]models.ActiveDevice{"d1": d1, "d2": d2}
	ch := devicesByFilter([]models.City{{Id: "city-1"}}, devices)

	res, ok := <-ch
	if !ok {
		t.Fatal("expected value, got closed channel")
	}
	if len(res) != 1 || res[0].GetId() != "device-1" {
		t.Fatalf("expected single device-1, got %+v", res)
	}
	// channel should be closed after sending
	_, ok2 := <-ch
	if ok2 {
		t.Fatal("expected channel to be closed after sending")
	}
}

func TestDevicesByFilter_DuplicateFilters(t *testing.T) {
	d1 := &testutil.TestActiveDevice{Id: "device-1", City: models.City{Id: "city-1"}}
	devices := map[string]models.ActiveDevice{"d1": d1}
	ch := devicesByFilter([]models.City{{Id: "city-1"}, {Id: "city-1"}}, devices)

	res, ok := <-ch
	if !ok {
		t.Fatal("expected value, got closed channel")
	}
	if len(res) != 2 {
		t.Fatalf("expected 2 entries due to duplicate filters, got %d", len(res))
	}
	if res[0].GetId() != "device-1" || res[1].GetId() != "device-1" {
		t.Fatalf("expected both entries to be device-1, got %+v", res)
	}
}

func TestMergeDevices_NoChannels(t *testing.T) {
	ch := mergeDevices()
	_, ok := <-ch
	if ok {
		t.Fatal("expected closed channel, got value")
	}
}

func TestMergeDevices_MultipleChannels(t *testing.T) {
	d1 := &testutil.TestActiveDevice{Id: "d1"}
	d2 := &testutil.TestActiveDevice{Id: "d2"}
	d3 := &testutil.TestActiveDevice{Id: "d3"}

	s1 := []models.ActiveDevice{d1}
	s2 := []models.ActiveDevice{d2, d3}

	m := mergeDevices(makeCh(s1), makeCh(s2))

	seen := map[string]bool{}
	count := 0
	for v := range m {
		count++
		for _, d := range v {
			seen[d.GetId()] = true
		}
	}

	if count == 0 {
		t.Fatal("expected at least one chunk from merged channels")
	}
	if !seen["d1"] || !seen["d2"] || !seen["d3"] {
		t.Fatalf("merged output missing expected device ids, seen=%v", seen)
	}
}

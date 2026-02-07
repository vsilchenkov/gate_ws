package hub

import (
	"gate_ws/app/internal/models"
	"sync"
)

func devicesByFilter[T models.FilterDevices](filters []T, devices map[string]models.ActiveDevice) <-chan []models.ActiveDevice {

	out := make(chan []models.ActiveDevice)

	go func() {
		defer close(out)

		if len(filters) == 0 {
			return
		}

		res := make([]models.ActiveDevice, 0)

		for _, d := range devices {

			for _, f := range filters {

				if f.GetId() == f.GetDataFilterByDevice(d).GetId() {
					res = append(res, d)
				}
			}

		}

		out <- res

	}()

	return out
}

func mergeDevices(cs ...<-chan []models.ActiveDevice) <-chan []models.ActiveDevice {

	result := make(chan []models.ActiveDevice)
	var wg sync.WaitGroup

	wg.Add(len(cs))
	go func() {
		wg.Wait()
		close(result)
	}()

	for _, ch := range cs {
		go func(c <-chan []models.ActiveDevice) {
			defer wg.Done()
			for v := range c {
				result <- v
			}
		}(ch)
	}
	return result
}

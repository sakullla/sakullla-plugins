package doh

import "context"

// A flight belongs to one service generation and one cache key (including
// request flags and the ECS source). The wire response is immutable with its
// transaction ID cleared. Each waiting request applies its own ID to a copy.
type lookupFlight struct {
	done     chan struct{}
	cancel   context.CancelFunc
	waiters  int
	response []byte
	ttl      uint32
	err      error
}

func (service *Service) sharedLookup(ctx context.Context, slot *requestSlot, key string, lookup func(context.Context) ([]byte, uint32, error)) ([]byte, uint32, error) {
	service.flightMu.Lock()
	if err := service.ensureLive(ctx); err != nil {
		service.flightMu.Unlock()
		return nil, 0, err
	}
	flight := service.flights[key]
	if flight == nil {
		// Keep the work alive for other callers if the first one disconnects.
		// The service lease, request budget and last waiter can all stop it.
		root, releaseRequest, err := service.beginRequest(context.WithoutCancel(ctx))
		if err != nil {
			service.flightMu.Unlock()
			return nil, 0, err
		}
		shared, cancel := context.WithTimeout(root, requestTimeout(service.configuration))
		flight = &lookupFlight{done: make(chan struct{}), cancel: cancel}
		service.flights[key] = flight
		releaseSlot := slot.beginCall()
		go func() {
			defer releaseRequest()
			defer cancel()
			flight.response, flight.ttl, flight.err = lookup(shared)
			releaseSlot()
			service.flightMu.Lock()
			if service.flights[key] == flight {
				delete(service.flights, key)
			}
			close(flight.done)
			service.flightMu.Unlock()
		}()
	}
	flight.waiters++
	service.flightMu.Unlock()

	select {
	case <-flight.done:
		return flight.response, flight.ttl, flight.err
	case <-ctx.Done():
		service.flightMu.Lock()
		flight.waiters--
		if flight.waiters == 0 && service.flights[key] == flight {
			delete(service.flights, key)
			flight.cancel()
		}
		service.flightMu.Unlock()
		return nil, 0, ctx.Err()
	}
}

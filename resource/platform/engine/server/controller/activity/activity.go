package activity

import (
	"fmt"
	"foundation"
)

type EventType string

const (
	EventFirstTopUp EventType = "first_top_up"
)

type Event struct {
	Type    EventType
	Payload any
}

type EventHandler interface {
	EventType() EventType
	Handle(event Event) error
}

var eventHandlers = make(map[EventType][]EventHandler)

func init() {
	registerEventHandler(&FirstTopUpActivityHandler{})
}

func registerEventHandler(handler EventHandler) {
	eventType := handler.EventType()
	eventHandlers[eventType] = append(eventHandlers[eventType], handler)
}

func DispatchEvent(event Event) {
	handlers := eventHandlers[event.Type]
	for _, h := range handlers {
		go func(h EventHandler) {
			if err := h.Handle(event); err != nil {
				foundation.Error(fmt.Sprintf("[event:%s] handler error: %v", event.Type, err))
			}
		}(h)
	}
}

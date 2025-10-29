package events

import "time"

type EventType string

const (
	EventTaskStarted   EventType = "task.started"
	EventTaskCompleted EventType = "task.completed"
	EventTaskFailed    EventType = "task.failed"
	EventWorkflowStart EventType = "workflow.start"
	EventWorkflowEnd   EventType = "workflow.end"
	EventWorkflowError EventType = "workflow.error"
)

type Event struct {
	Type       EventType
	Timestamp  time.Time
	TaskID     string
	WorkflowID string
	Data       map[string]interface{}
}

type EventBus struct {
	subscribers []chan Event
	mu          chan struct{}
	closed      bool
}

func NewEventBus() *EventBus {
	return &EventBus{
		subscribers: make([]chan Event, 0),
		mu:          make(chan struct{}, 1),
	}
}

func (eb *EventBus) Subscribe() <-chan Event {
	ch := make(chan Event, 100)
	eb.mu <- struct{}{}
	eb.subscribers = append(eb.subscribers, ch)
	<-eb.mu
	return ch
}

func (eb *EventBus) Publish(event Event) {
	if eb.closed {
		return
	}
	event.Timestamp = time.Now()
	eb.mu <- struct{}{}
	subscribers := make([]chan Event, len(eb.subscribers))
	copy(subscribers, eb.subscribers)
	<-eb.mu

	for _, ch := range subscribers {
		select {
		case ch <- event:
		default:
		}
	}
}

func (eb *EventBus) Close() {
	eb.mu <- struct{}{}
	eb.closed = true
	for _, ch := range eb.subscribers {
		close(ch)
	}
	<-eb.mu
}

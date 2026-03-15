package events

type MoveEvent struct {
	X int `json:"x"`
	Y int `json:"y"`
	BaseEvent
}

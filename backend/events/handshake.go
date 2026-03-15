package events

type World struct {
	Height int `json:"height"`
	Width  int `json:"width"`
}

type HandshakeEvent struct {
	World `json:"world"`
	BaseEvent
}

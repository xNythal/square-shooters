package commands

type CommandType string

const (
	Move      CommandType = "move"
	Handshake CommandType = "handshake"
)

type BaseCommand struct {
	Type CommandType `json:"type"`
}

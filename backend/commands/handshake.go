package commands

type HandshakeCommand struct {
	Password string `json:"password"`
	Username string `json:"username"`
}

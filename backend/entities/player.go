package entities

var NextID = 1

type Player struct {
	X, Y, ID int
	Password string
	Username string
}

func NewPlayer(username, password string) *Player {
	NextID++
	return &Player{
		ID:       NextID - 1,
		Username: username,
		Password: password,
	}
}

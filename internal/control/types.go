package control

type Command string

const (
	CommandStart   Command = "start"
	CommandStop    Command = "stop"
	CommandStatus  Command = "status"
	CommandSetMode Command = "set-mode"
	CommandHealth  Command = "health"
)

type Request struct {
	Command Command           `json:"command"`
	Args    map[string]string `json:"args,omitempty"`
}

type Response struct {
	OK      bool              `json:"ok"`
	Message string            `json:"message,omitempty"`
	Data    map[string]string `json:"data,omitempty"`
}

package command

type Registry struct {
	commands map[string]Command
}

type Command struct {
	Name       string
	Arity      int
	KeyIndices []int
	Handler    func(args []string) (interface{}, error)
}

func NewRegistry() *Registry {
	return &Registry{commands: make(map[string]Command)}
}

func (r *Registry) Register(cmd Command) {
	r.commands[cmd.Name] = cmd
}

func (r *Registry) Get(name string) (Command, bool) {
	cmd, ok := r.commands[name]
	return cmd, ok
}

package cli

import (
	"errors"
)

type Command struct {
	Name string 
	Arguments []string
}

type Commands struct {
	Cmds map[string]func(s *State, cmd Command) error
}

func (c *Commands) Run(s *State, cmd Command) error {
/*
 This method runs a given command with the provided state if it exists.
*/
	val, exists := c.Cmds[cmd.Name]
	if !exists {
		return errors.New("command not found")
	}

	err := val(s, cmd)
	if err != nil {
		return err
	}
	return nil
}

func (c *Commands) Register(name string, f func(s *State, cmd Command) error) error {
// This method registers a new handler function for a command name.
	c.Cmds[name] = f 
	return nil
}
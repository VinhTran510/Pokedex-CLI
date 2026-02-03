package main

import (
	"bufio"
	"fmt"
	"os"
	"time"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	cfg := &config{
		pokeClient: NewClient(5*time.Second, 5*time.Second),
		pokedex:    Pokedex{Caught: map[string]Pokemon{}},
	}
	for {
		fmt.Print("Pokedex >")
		var text string
		success := scanner.Scan()
		if !success {
			break
		}

		text = scanner.Text()

		clean_list := cleanInput(text)

		commandName := clean_list[0]
		args := clean_list[1:]

		command, exist := getCommands(cfg)[commandName]
		if exist {
			command.callback(cfg, args...)
		} else {
			fmt.Print("Unknown command")
		}

	}
}

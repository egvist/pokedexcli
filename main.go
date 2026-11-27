package main


func main() {
	cfg := &config{
		commands: map[string]cliCommand{
			"help": {
				name: "help",
				description: "Displays a help message",
				callback: commandHelp,
			},
			"exit": {
				name: "exit",
				description: "Exit the Pokedex",
				callback: commandExit,
			},
			"map": {
				name: "map",
				description: "Displays the names of next 20 location areas in the Pokemon world",
				callback: commandMap,
			},
			"mapb": {
				name: "mapb",
				description: "Displays the names of previous 20 location areas in the Pokemon world",
				callback: commandMapb,
			},
			"explore": {
				name: "explore",
				description: "Display the names of all Pokémon found in that area.",
				callback: commandExplore,
			},
			"catch": {
				name: "catch",
				description: "Catching Pokemon",
				callback: commandCatch,
			},
			"inspect": {
				name: "inspect",
				description: "See details about a Pokemon if you have seen it before",
				callback: commandInspect,
			},
			"pokedex": {
				name: "pokedex",
				description: "Prints a list of all the names of the Pokemon the user has caught",
				callback: commandPokedex,
			},
		},
		Next: "https://pokeapi.co/api/v2/location-area?limit=20",
		Pokedex: make(map[string]Pokemon),
	}
	startRepl(cfg)
}
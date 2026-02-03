# Pokedex CLI

A command-line interface for exploring the Pokemon world and catching Pokemon. This is a learning project built with Go.

## Learning Goals

This project was created to practice and develop the following skills:

- **Learn how to parse JSON in Go** - Working with PokeAPI responses and unmarshaling JSON data into Go structs
- **Practice making HTTP requests in Go** - Fetching data from the PokeAPI using Go's `net/http` package
- **Learn how to build a CLI tool** - Creating an interactive REPL that makes interacting with a back-end server easier
- **Get hands-on practice with local Go development and tooling** - Building, running, and debugging Go applications locally
- **Learn about caching and how to use it to improve performance** - Implementing a custom cache to reduce redundant API calls

## Features

- Explore location areas in the Pokemon world
- Navigate through pages of locations with `map` and `mapb` commands
- Discover Pokemon in specific locations with the `explore` command
- Catch Pokemon and add them to your Pokedex
- Built-in caching system for improved performance

## Usage

Build and run the application:

```bash
go build
./pokedexcli
```

Available commands:
- `help` - Display available commands
- `map` - Display next 20 location areas
- `mapb` - Display previous 20 location areas
- `explore <location-name>` - List Pokemon in a given location
- `catch <pokemon-name>` - Attempt to catch a Pokemon
- `exit` - Close the Pokedex

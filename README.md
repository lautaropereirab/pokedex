# Pokedex CLI

A small interactive command-line Pokedex written in Go. It uses the public [PokeAPI](https://pokeapi.co/) to browse Pokemon location areas, explore encounters, catch Pokemon, and inspect the ones you have caught.

## Requirements

- Go 1.26.3 or compatible
- Internet access to query PokeAPI

## Run

```bash
go run .
```

Once the prompt starts, enter commands like:

```text
Pokedex > map
Pokedex > explore canalave-city-area
Pokedex > catch pikachu
Pokedex > inspect pikachu
```

## Commands

- `help` - Show available commands.
- `exit` - Close the Pokedex.
- `map` - Show the next 20 Pokemon location areas.
- `mapb` - Show the previous 20 location areas.
- `explore <area-name>` - List Pokemon found in a location area.
- `catch <pokemon-name>` - Try to catch a Pokemon.
- `inspect <pokemon-name>` - Show details for a caught Pokemon.
- `pokedex` - List all caught Pokemon.

## Tests

```bash
go test ./...
```

package main

import "polycommander/internal/game"


func main() {
	if err := game.Start(); err != nil {
		panic(err)
	}
}

package main

// GameState is the phase the game is currently in.
type GameState int

const (
	GS_MainMenu GameState = iota
	GS_Running
	GS_Quit
)

var CurrentGameState GameState

func GameState_Init() { CurrentGameState = GS_MainMenu }


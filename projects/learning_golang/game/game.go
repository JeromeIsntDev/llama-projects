package main

import "fmt"

// Decleration of New Type
type GameState int;

// GameState Enums
const (
	GS_MainMenu GameState = iota;
	GS_Running;
	GS_Quit;
)

var CurrentGameState GameState;

func GameState_Init(){
	fmt.Println("Game State Init");
	CurrentGameState = GS_MainMenu;
}

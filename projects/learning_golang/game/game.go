package main

import _"fmt"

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
	CurrentGameState = GS_MainMenu;
}

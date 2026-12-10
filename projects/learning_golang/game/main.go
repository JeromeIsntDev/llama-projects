package main

import (
	"fmt"
	"strings"
)

// Screen Variables
const screenWidth = 80;
const screenHeight = 140;

// Screen Buffers
var screenRows [screenHeight]string;


func init(){
	fmt.Println("Game Init");
}

func main(){
	GameState_Init();
	clearScreen();
	welcomeMessage();
	// gameLoop();
}

func gameLoop(){
	for CurrentGameState != GS_Quit {
		fmt.Println("Game Loop")
	}
}

func startupMessage(){
	
}

func welcomeMessage(){
	printTopBorder();
	fmt.Println(centerText("Welcome to {insert name}!"));
	fmt.Println(centerText("Play"));
}

func clearScreen(){
	fmt.Print("\033[H\033[2J");
}

func centerText(text string) string {
    padding := screenWidth - len(text)
    if padding <= 0 {
        return text
    }
    left := padding / 2
    right := padding - left
    return strings.Repeat(" ", left) + text + strings.Repeat(" ", right)
}

func printTopBorder(){
	fmt.Println(strings.Repeat("-", screenWidth));
}


func frameBuffer() string {
	return "";
}

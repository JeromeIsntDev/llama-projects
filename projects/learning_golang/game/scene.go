package main

var currentScene Scene;
var scenes map [string] Scene;

type Scene interface {
	Init();
	Enter();
	Update();
	Exit();
}

func changeScene(scn string) {
	clearScene();
	currentScene = scenes[scn];
	currentScene.Init();
}

func clearScene() {
	clear(buttons)
	for i := 0; i < len(screenRows); i++ {
		clearRow(i);
    }
}


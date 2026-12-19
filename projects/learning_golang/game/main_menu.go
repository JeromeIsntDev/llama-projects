package main

type MenuScene struct {
}

func (menu MenuScene) Init(){
	setRowText(0, "Welcome to {insert name}!", true, false);
	
	playBtn := createButton(12, true, "button_play", "Play");
	setngsBtn := createButton(13, true, "button_settings", "Settings");
	qtBtn := createButton(14, true, "button_quit", "Quit");

	playBtn.prev = qtBtn;
	playBtn.next = setngsBtn;
	playBtn.setOnClick(func() {
		changeScene("template");
	});

	setngsBtn.prev = playBtn;
	setngsBtn.next = qtBtn;

	qtBtn.prev = setngsBtn;
	qtBtn.next = playBtn;
	qtBtn.setOnClick(func(){
		CurrentGameState = GS_Quit;
	});

	currentButton = playBtn;
}

func (menu MenuScene) Enter(){}
func (menu MenuScene) Update(){}
func (menu MenuScene) Exit(){}

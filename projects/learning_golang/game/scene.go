package main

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

	currentButton = playBtn;
}

func (menu MenuScene) Enter(){}
func (menu MenuScene) Update(){}
func (menu MenuScene) Exit(){}

type TemplateScene struct {
}

func (tmpSn TemplateScene) Init() {
	setRowText(0, "This is a template scene", true, false);

	backBtn := createButton(13, true, "button_back", "Back");
	backBtn.setOnClick(func(){
		changeScene("mainmenu");
	});

	currentButton = backBtn;
}

func (tmpSn TemplateScene) Enter(){}
func (tmpSn TemplateScene) Update(){}
func (tmpSn TemplateScene) Exit(){}

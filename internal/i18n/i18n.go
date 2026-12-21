package i18n

type Lang string

const (
	EN Lang = "en"
	RU Lang = "ru"
)

type Key string

const (
	AppTitle       Key = "app_title"
	MenuHost       Key = "menu_host"
	MenuJoin       Key = "menu_join"
	MenuRules      Key = "menu_rules"
	MenuSettings   Key = "menu_settings"
	MenuQuit       Key = "menu_quit"
	Back           Key = "back"
	Select         Key = "select"
	Language       Key = "language"
	PlayerName     Key = "player_name"
	Port           Key = "port"
	SettingsTitle  Key = "settings_title"
	RulesTitle     Key = "rules_title"
	HostTitle      Key = "host_title"
	JoinTitle      Key = "join_title"
	LobbyTitle     Key = "lobby_title"
	EnterAddress   Key = "enter_address"
	EnterPort      Key = "enter_port"
	YourName       Key = "your_name"
	ChooseGame     Key = "choose_game"
	Players        Key = "players"
	StartGame      Key = "start_game"
	WaitingHost    Key = "waiting_host"
	Connecting     Key = "connecting"
	Connected      Key = "connected"
	Disconnected   Key = "disconnected"
	Error          Key = "error"
	InvalidMove    Key = "invalid_move"
	YourTurn       Key = "your_turn"
	WaitingTurn    Key = "waiting_turn"
	GameOver       Key = "game_over"
	Winner         Key = "winner"
	Draw           Key = "draw"
	PressEnter     Key = "press_enter"
	PressEsc       Key = "press_esc"
	HostStarted    Key = "host_started"
	JoinAddress    Key = "join_address"
	NamePrompt     Key = "name_prompt"
	PortPrompt     Key = "port_prompt"
	NeedPlayers    Key = "need_players"
	PlayerJoined   Key = "player_joined"
	PlayerLeft     Key = "player_left"
	YouAre         Key = "you_are"
	CurrentGame    Key = "current_game"
	NoGames        Key = "no_games"
	QuitConfirm    Key = "quit_confirm"
	Controls       Key = "controls"
	ControlsHelp   Key = "controls_help"
	LobbyHelpHost  Key = "lobby_help_host"
	LobbyHelpJoin  Key = "lobby_help_join"
	GameHelp       Key = "game_help"
	ReturnLobby    Key = "return_lobby"
	ModGames       Key = "mod_games"
	BuiltInGames   Key = "builtin_games"
	RulesFor       Key = "rules_for"
)

var en = map[Key]string{
	AppTitle:      "LanGame",
	MenuHost:      "Host game",
	MenuJoin:      "Join game",
	MenuRules:     "Rules",
	MenuSettings:  "Settings",
	MenuQuit:      "Quit",
	Back:          "Back",
	Select:        "Select",
	Language:      "Language",
	PlayerName:    "Player name",
	Port:          "Port",
	SettingsTitle: "Settings",
	RulesTitle:    "Rules",
	HostTitle:     "Host a game",
	JoinTitle:     "Join a game",
	LobbyTitle:    "Lobby",
	EnterAddress:  "Server address (IP:port)",
	EnterPort:     "Port",
	YourName:      "Your name",
	ChooseGame:    "Choose game",
	Players:       "Players",
	StartGame:     "Start game",
	WaitingHost:   "Waiting for host to start...",
	Connecting:    "Connecting...",
	Connected:     "Connected",
	Disconnected:  "Disconnected",
	Error:         "Error",
	InvalidMove:   "Invalid move",
	YourTurn:      "Your turn",
	WaitingTurn:   "Waiting for opponent...",
	GameOver:      "Game over",
	Winner:        "Winner",
	Draw:          "Draw",
	PressEnter:    "Press Enter",
	PressEsc:      "Esc to go back",
	HostStarted:   "Host started on",
	JoinAddress:   "Address",
	NamePrompt:    "Name",
	PortPrompt:    "Port",
	NeedPlayers:   "Not enough players for this game",
	PlayerJoined:  "joined",
	PlayerLeft:    "left",
	YouAre:        "You are",
	CurrentGame:   "Game",
	NoGames:       "No games available",
	QuitConfirm:   "Press q to quit",
	Controls:      "Controls",
	ControlsHelp:  "Arrows/jk: move  Enter: select  Esc: back  q: quit",
	LobbyHelpHost: "Left/Right: change game  Enter: start  Esc: back",
	LobbyHelpJoin: "Waiting for host...  Esc: back",
	GameHelp:      "Arrows/jk: move  Enter: play  Esc: leave game",
	ReturnLobby:   "Return to lobby",
	ModGames:      "Mod games",
	BuiltInGames:  "Built-in games",
	RulesFor:      "Rules for",
}

var ru = map[Key]string{
	AppTitle:      "LanGame",
	MenuHost:      "Создать игру",
	MenuJoin:      "Подключиться",
	MenuRules:     "Правила",
	MenuSettings:  "Настройки",
	MenuQuit:      "Выход",
	Back:          "Назад",
	Select:        "Выбрать",
	Language:      "Язык",
	PlayerName:    "Имя игрока",
	Port:          "Порт",
	SettingsTitle: "Настройки",
	RulesTitle:    "Правила",
	HostTitle:     "Создать игру",
	JoinTitle:     "Подключиться к игре",
	LobbyTitle:    "Лобби",
	EnterAddress:  "Адрес сервера (IP:порт)",
	EnterPort:     "Порт",
	YourName:      "Ваше имя",
	ChooseGame:    "Выберите игру",
	Players:       "Игроки",
	StartGame:     "Начать игру",
	WaitingHost:   "Ожидание старта от хоста...",
	Connecting:    "Подключение...",
	Connected:     "Подключено",
	Disconnected:  "Отключено",
	Error:         "Ошибка",
	InvalidMove:   "Недопустимый ход",
	YourTurn:      "Ваш ход",
	WaitingTurn:   "Ожидание хода...",
	GameOver:      "Игра окончена",
	Winner:        "Победитель",
	Draw:          "Ничья",
	PressEnter:    "Нажмите Enter",
	PressEsc:      "Esc — назад",
	HostStarted:   "Хост запущен на",
	JoinAddress:   "Адрес",
	NamePrompt:    "Имя",
	PortPrompt:    "Порт",
	NeedPlayers:   "Недостаточно игроков для этой игры",
	PlayerJoined:  "подключился",
	PlayerLeft:    "вышел",
	YouAre:        "Вы",
	CurrentGame:   "Игра",
	NoGames:       "Нет доступных игр",
	QuitConfirm:   "Нажмите q для выхода",
	Controls:      "Управление",
	ControlsHelp:  "Стрелки/jk: выбор  Enter: подтвердить  Esc: назад  q: выход",
	LobbyHelpHost: "Влево/Вправо: игра  Enter: старт  Esc: назад",
	LobbyHelpJoin: "Ожидание хоста...  Esc: назад",
	GameHelp:      "Стрелки/jk: выбор  Enter: ход  Esc: покинуть игру",
	ReturnLobby:   "Вернуться в лобби",
	ModGames:      "Моды",
	BuiltInGames:  "Встроенные игры",
	RulesFor:      "Правила:",
}

func T(lang Lang, key Key) string {
	dict := en
	if lang == RU {
		dict = ru
	}
	if v, ok := dict[key]; ok {
		return v
	}
	if v, ok := en[key]; ok {
		return v
	}
	return string(key)
}

func LangName(lang Lang) string {
	switch lang {
	case RU:
		return "Русский"
	default:
		return "English"
	}
}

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
	BuiltinTag     Key = "builtin_tag"
	EmptyHeap      Key = "empty_heap"
	HeapCount      Key = "heap_count"
	TurnPoints     Key = "turn_points"
	LastRoll       Key = "last_roll"
	RollHoldEN     Key = "roll_hold_en"
	RollHoldRU     Key = "roll_hold_ru"
	White          Key = "white"
	Black          Key = "black"
	Total15        Key = "total_15"
	P1             Key = "p1"
	P2             Key = "p2"
	Busted         Key = "busted"
	HeapLabel      Key = "heap_label"
	Actors         Key = "actors"
	ChooseDifficulty Key = "choose_difficulty"
	FlagHelp       Key = "flag_help"
	CellHelp       Key = "cell_help"
	Cooldown       Key = "cooldown"
	CooldownLeft   Key = "cooldown_left"
	MineHit        Key = "mine_hit"
	FlagSet        Key = "flag_set"
	FlagRemoved    Key = "flag_removed"
	Revealed       Key = "revealed"
	Field          Key = "field"

	ErrInvalidMessage      Key = "err_invalid_message"
	ErrInvalidHello        Key = "err_invalid_hello"
	ErrInvalidStart        Key = "err_invalid_start"
	ErrInvalidSetGame      Key = "err_invalid_set_game"
	ErrInvalidAction       Key = "err_invalid_action"
	ErrGameOver            Key = "err_game_over"
	ErrNotYourTurn         Key = "err_not_your_turn"
	ErrGameNotStarted      Key = "err_game_not_started"
	ErrHostOnlyStart       Key = "err_host_only_start"
	ErrHostOnlyChangeGame  Key = "err_host_only_change_game"
	ErrHostOnlyLobby       Key = "err_host_only_lobby"
	ErrUnknownGame         Key = "err_unknown_game"
	ErrAddressEmpty        Key = "err_address_empty"
	ErrModViewMissing      Key = "err_mod_view_missing"
	ErrModViewInvalid      Key = "err_mod_view_invalid"
	ErrUnoBadCard          Key = "err_uno_bad_card"
	ErrUnoBadColor         Key = "err_uno_bad_color"
	ErrUnoNoMatch          Key = "err_uno_no_match"
	ErrUnoCommands         Key = "err_uno_commands"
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
	RulesFor:        "Rules for",
	BuiltinTag:      "built-in",
	EmptyHeap:       "(empty)",
	HeapCount:       "heap count",
	TurnPoints:      "Turn points",
	LastRoll:        "Last roll",
	RollHoldEN:      "roll / hold",
	RollHoldRU:      "roll (бросок) / hold (пас)",
	White:           "White",
	Black:           "Black",
	Total15:         "Total",
	P1:              "P1",
	P2:              "P2",
	Busted:          "bust",
	HeapLabel:       "heap",
	Actors:          "Players",
	ChooseDifficulty: "Choose difficulty: easy / medium / hard",
	FlagHelp:        "ROW COL | F ROW COL",
	CellHelp:        "ROW COL",
	Cooldown:        "cooldown",
	CooldownLeft:    "cooldown %ds",
	MineHit:         "mine! cooldown %ds",
	FlagSet:         "flag at %d,%d",
	FlagRemoved:     "removed flag at %d,%d",
	Revealed:        "revealed %d,%d",
	Field:           "field",

	ErrInvalidMessage:     "invalid message",
	ErrInvalidHello:       "invalid hello",
	ErrInvalidStart:       "invalid start request",
	ErrInvalidSetGame:     "invalid game change request",
	ErrInvalidAction:      "invalid action",
	ErrGameOver:           "game is over",
	ErrNotYourTurn:        "not your turn",
	ErrGameNotStarted:     "game not started",
	ErrHostOnlyStart:      "only host can start the game",
	ErrHostOnlyChangeGame: "only host can change game",
	ErrHostOnlyLobby:      "only host can return to lobby",
	ErrUnknownGame:        "unknown game",
	ErrAddressEmpty:       "address is empty",
	ErrModViewMissing:     "mod error: view() missing",
	ErrModViewInvalid:     "mod error: view() must return table",
	ErrUnoBadCard:         "no such card (use card number or W)",
	ErrUnoBadColor:        "bad color (red/yellow/green/blue)",
	ErrUnoNoMatch:         "card doesn't match the top card",
	ErrUnoCommands:        "commands: play <n or W> [color], draw, pass",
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
	RulesFor:        "Правила:",
	BuiltinTag:      "встроенная",
	EmptyHeap:       "(пусто)",
	HeapCount:       "куча количество",
	TurnPoints:      "Очки хода",
	LastRoll:        "Последний бросок",
	RollHoldEN:      "roll / hold",
	RollHoldRU:      "roll (бросок) / hold (пас)",
	White:           "Белые",
	Black:           "Чёрные",
	Total15:         "Сумма",
	P1:              "Игрок 1",
	P2:              "Игрок 2",
	Busted:          "перегар",
	HeapLabel:       "куча",
	Actors:          "Игроки",
	ChooseDifficulty: "Выберите сложность: easy / medium / hard",
	FlagHelp:        "СТРОКА СТОЛБЕЦ | F СТРОКА СТОЛБЕЦ",
	CellHelp:        "СТРОКА СТОЛБЕЦ",
	Cooldown:        "кд",
	CooldownLeft:    "кд ещё %dс",
	MineHit:         "мина! кд %dс",
	FlagSet:         "флаг на %d,%d",
	FlagRemoved:     "флаг снят с %d,%d",
	Revealed:        "открыл %d,%d",
	Field:           "поле",

	ErrInvalidMessage:     "неверное сообщение",
	ErrInvalidHello:       "неверные данные подключения",
	ErrInvalidStart:       "неверный запрос на старт",
	ErrInvalidSetGame:     "неверный запрос смены игры",
	ErrInvalidAction:      "неверный ход",
	ErrGameOver:           "игра окончена",
	ErrNotYourTurn:        "не ваш ход",
	ErrGameNotStarted:     "игра не начата",
	ErrHostOnlyStart:      "только хост может начать игру",
	ErrHostOnlyChangeGame: "только хост может менять игру",
	ErrHostOnlyLobby:      "только хост может вернуться в лобби",
	ErrUnknownGame:        "неизвестная игра",
	ErrAddressEmpty:       "адрес не указан",
	ErrModViewMissing:     "ошибка мода: нет view()",
	ErrModViewInvalid:     "ошибка мода: view() должен вернуть таблицу",
	ErrUnoBadCard:         "нет такой карты (укажите номер или W)",
	ErrUnoBadColor:        "неверный цвет (красный/жёлтый/зелёный/синий)",
	ErrUnoNoMatch:         "карта не подходит к верхней карте",
	ErrUnoCommands:        "команды: play <номер или W> [цвет], взять, пасс",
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

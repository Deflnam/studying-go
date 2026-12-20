package main

import (
	"sort"
	"strings"
)

type Player struct {
	room      string
	inventory map[string]bool
	worn      map[string]bool
}

type Room struct {
	name       string
	baseDesc   string
	emptyDesc  string
	extraDesc  func() string
	transition map[string]*Room
	objects    map[string]string
}

type Door struct {
	open bool
}

var player Player
var rooms map[string]*Room
var door Door

func main() {
	initGame()
	_ = handleCommand("some command")
}

func initGame() {
	rooms = map[string]*Room{
		"кухня": {
			name:     "кухня",
			baseDesc: "ты находишься на кухне",
			extraDesc: func() string {
				if player.worn["рюкзак"] {
					return "надо идти в универ"
				}
				return "надо собрать рюкзак и идти в универ"
			},
			transition: map[string]*Room{},
			objects:    map[string]string{"чай": "столе"},
		},
		"коридор": {
			name:       "коридор",
			baseDesc:   "ничего интересного",
			transition: map[string]*Room{},
			objects:    map[string]string{},
		},
		"комната": {
			name:       "комната",
			baseDesc:   "ты в своей комнате",
			emptyDesc:  "пустая комната",
			transition: map[string]*Room{},
			objects:    map[string]string{"ключи": "столе", "конспекты": "столе", "рюкзак": "стуле"},
		},
		"улица": {
			name:       "улица",
			baseDesc:   "на улице весна",
			transition: map[string]*Room{},
			objects:    map[string]string{},
		},
	}

	rooms["коридор"].transition["кухня"] = rooms["кухня"]
	rooms["коридор"].transition["комната"] = rooms["комната"]
	rooms["коридор"].transition["улица"] = rooms["улица"]
	rooms["комната"].transition["коридор"] = rooms["коридор"]
	rooms["улица"].transition["домой"] = rooms["коридор"]
	rooms["кухня"].transition["коридор"] = rooms["коридор"]

	player = Player{room: "кухня", worn: make(map[string]bool), inventory: make(map[string]bool)}
	door = Door{open: false}
}

func handleCommand(command string) string {
	parts := strings.Split(command, " ")
	verb := parts[0]
	args := parts[1:]
	switch verb {
	case "осмотреться":
		return cmdLook()
	case "идти":
		return cmdGo(args)
	case "взять":
		return cmdTake(args)
	case "надеть":
		return cmdWear(args)
	case "применить":
		return cmdApply(args)
	default:
		return "неизвестная команда"
	}
}

func cmdLook() string {
	return rooms[player.room].Describe()
}

func (r *Room) Describe() string {
	parts := []string{r.baseDesc}

	if len(r.objects) > 0 {
		byPlace := make(map[string][]string)
		for item, place := range r.objects {
			byPlace[place] = append(byPlace[place], item)
		}
		places := make([]string, 0, len(byPlace))
		for place := range byPlace {
			places = append(places, place)
		}
		sort.Strings(places)
		for _, place := range places {
			items := byPlace[place]
			sort.Strings(items)
			parts = append(parts, "на "+place+": "+strings.Join(items, ", "))
		}
	} else if r.emptyDesc != "" {
		parts = append(parts, r.emptyDesc)
	}

	if r.extraDesc != nil {
		parts = append(parts, r.extraDesc())
	}

	if len(r.transition) > 0 {
		dirs := make([]string, 0, len(r.transition))
		for dir := range r.transition {
			dirs = append(dirs, dir)
		}
		sort.Strings(dirs)
		parts = append(parts, "можно пройти - "+strings.Join(dirs, ", "))
	}

	return strings.Join(parts, ". ")
}

func cmdGo(args []string) string {
	return ""
}
func cmdTake(args []string) string {
	return ""
}
func cmdWear(args []string) string {
	return ""
}
func cmdApply(args []string) string {
	return ""
}

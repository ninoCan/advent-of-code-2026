package main

import "github.com/ninoCan/advent-of-code-2026/utils/fn"

type Coords = [2]int
type Sprite rune

const (
	Wall     Sprite = '#'
	Floor    Sprite = '.'
	Entrance Sprite = 'S'
	Step     Sprite = 'O'
)

type RoomTemplate struct {
	name      rune
	recursive map[Coords]Sprite
	mundane   map[Coords]Sprite
	width     int
	height    int
}

func NewRoomTemplate(name string, recursiveLines []string, mundaneLines []string) *RoomTemplate {
	recursive, mundane := make(map[Coords]Sprite), make(map[Coords]Sprite)
	maxWidth, maxHeight := 0, 0
	for y, line := range recursiveLines {
		for x, char := range line {
			recursive[[2]int{x, y}] = Sprite(char)
			mundane[[2]int{x, y}] = Sprite(mundaneLines[y][x])
			maxWidth = x
		}
		maxHeight =y
	}
	return new(RoomTemplate{rune(name[0]), recursive, mundane, maxWidth, maxHeight})
}

type RoomDeployment struct {
	tiles          map[Coords]Sprite
	minimalLength  int
	size           Coords
	recursionDepth int
}

func (r RoomDeployment) ArrayString() []string {
	width, height := r.size[0], r.size[1]

	rep := make([]string, height)
	for y := 0; y < height; y++ {
		rep[y] = ""
		for x := 0; x < width; x++ {
			rep[y] += string(r.tiles[Coords{x, y}])
		}
	}
	return rep
}

func NewRoomDeployment(templates []*RoomTemplate, recursionDepth int) *RoomDeployment {
	templatesMap := make(map[rune]*RoomTemplate)	
	for _, template := range templates {
		templatesMap[template.name] = template
	}
	theTTemplate := fn.Filter(templates, func(r *RoomTemplate) bool { return r.name == 'T' })[0]
	templateWidth, templateLength := theTTemplate.width, theTTemplate.height
	size := [2]int{templateLength * recursionDepth, templateWidth * recursionDepth}
	tiles := make(map[Coords]Sprite)
	minimalLength := recursionDepth * templateLength
	for y := 0; y < size[1]; y++ {
		for x := 0; x < size[0]; x++ {
			coords := Coords{x, y}
			if coords[0]%templateLength == 0 || coords[1]%templateWidth == 0 {
			}
}

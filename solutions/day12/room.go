package main

type Coords [2]int
type Sprite rune

const (
	Wall     Sprite = '#'
	Floor    Sprite = '.'
	Entrance Sprite = 'S'
	Step     Sprite = 'O'
)

type RoomTemplate struct {
	name            rune
	recursive       map[Coords]Sprite
	mundane         map[Coords]Sprite
	recursiveLength int
}

type RoomDeployment struct {
	tiles         map[Coords]Sprite
	minimalLength int
	size          Coords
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

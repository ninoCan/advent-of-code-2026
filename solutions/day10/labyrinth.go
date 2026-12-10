package main

import (
	"regexp"
)

const NoGo = "you shouldn't end up here"

type Coords = [2]int
type Sprite = rune

type Direction int
const (
	Up Direction = iota
	Right
	Down
	Left
)
func (d Direction) String() string {
	switch d {
	case Up:
		return "U"
	case Right:
		return "R"
	case Down:
		return "D"
	case Left:
		return "L"
	}
	panic(NoGo)
}

	
const (
	Path    Sprite = '.'
	Crystal Sprite = '#'
	Robot   Sprite = '@'
	Shelter Sprite = 'S'
)

type Labyrinth struct {
	matrix              map[Coords]Sprite
	minimalInstructions []string
	robotPosition       Coords
}


func NewLabyrinth(lines []string) *Labyrinth {
	matrix := make(map[Coords]Sprite, len(lines) * len(lines[0]))
	for y, line := range lines {
		for x, char := range line {
			matrix[Coords{x, y}] = Sprite(rune(char))
		}
	}	
	matches := regexp.MustCompile(`@`).FindAllStringIndex(lines[1], -1)
	initalPositions := make([][2]int, len(matches))
	for i, match := range matches {
		initalPositions[i] = [2]int{match[0], 1}
	}
	minimalInstructions := make([]string, len(initalPositions))
	lab := new(Labyrinth{matrix: matrix, minimalInstructions: minimalInstructions})
	for i, robot := range initalPositions {
		lab.robotPosition = robot	
		visited := make(map[Coords]struct{})
		lab.minimalInstructions[i], _ = lab.FindMinalSolutionDFS(robot, visited, "")
	}
	return lab
}
	
func (l *Labyrinth) FindMinalSolutionDFS(current Coords, visited map[Coords]struct{}, path string) (string, bool) {
	if l.isShelter(current[0], current[1]) {
		return path, true
	}
	visited[current] = struct{}{}
	for _, d := range []Direction{Up, Right, Down, Left} {
		nx, ny := current[0] + [4]int{0, 1, 0, -1}[d%4], current[1]+ [4]int{1, 0, -1, 0}[d%4]
		if _, ok := visited[[2]int{nx, ny}]; ok {
			continue
		}
		if !l.isCrystal(nx, ny) {
			if next, found := l.FindMinalSolutionDFS([2]int{nx, ny}, visited, path+d.String()); found {
				return next, true
			}
		}
	}
	return path, false
}

func (l *Labyrinth) moveRobot(d Direction) bool {
	x, y := l.robotPosition[0], l.robotPosition[1]
	switch d {
	case Up:
		if l.isCrystal(x, y-1) {
			return false
		}
		l.robotPosition = [2]int{x, y - 1}
		return true
	case Right:
		if l.isCrystal(x+1, y) {
			return false
		}
		l.robotPosition = [2]int{x + 1, y}
		return true
	case Down:
		if l.isCrystal(x, y + 1) {
			return false
		}
		l.robotPosition = [2]int{x, y - 1}
		return true
	case Left:
		if l.isCrystal(x - 1, y) {
			return false
		}
		l.robotPosition = [2]int{x - 1, y}
		return true
	}
	panic(NoGo)
}

func (l *Labyrinth) isCrystal(x, y int) bool {
	return l.matrix[[2]int{x, y}] == Crystal
}

func (l *Labyrinth) isShelter(x, y int) bool {
	return l.matrix[[2]int{x, y}] == Crystal
}


package grid

import "fmt"

// Direction is one of the four cardinal directions, ordered clockwise.
type Direction int

const (
	Up Direction = iota
	Right
	Down
	Left
)

// Directions lists the cardinal directions clockwise starting from Up.
var Directions = [...]Direction{Up, Right, Down, Left}

var (
	deltas  = [...]Point{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	symbols = [...]byte{'^', '>', 'v', '<'}
)

func (d Direction) Delta() Point         { return deltas[d] }
func (d Direction) Symbol() byte         { return symbols[d] }
func (d Direction) String() string       { return string(symbols[d]) }
func (d Direction) TurnRight() Direction { return (d + 1) % 4 }
func (d Direction) TurnLeft() Direction  { return (d + 3) % 4 }
func (d Direction) Reverse() Direction   { return (d + 2) % 4 }

// ParseDirection accepts arrows (^>v<) and letters (U/R/D/L, N/E/S/W).
func ParseDirection(c byte) (Direction, error) {
	switch c {
	case '^', 'U', 'N':
		return Up, nil
	case '>', 'R', 'E':
		return Right, nil
	case 'v', 'D', 'S':
		return Down, nil
	case '<', 'L', 'W':
		return Left, nil
	}
	return 0, fmt.Errorf("invalid direction %q", c)
}

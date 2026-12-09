package main

import "fmt"

type Trace = rune

const (
	TOP_RIGHT_FACTOR       = 1
	TOP_LEFT_FACTOR        = 1000
	vertical         Trace = '|'
	horizontal       Trace = '-'
	topLeft          Trace = 'F'
	topRight         Trace = '7'
	bottomLeft       Trace = 'L'
	bottomRight      Trace = 'J'
	obstruction      Trace = '#'
	damaged          Trace = '.'
	NOT_IMPLEMENTED = "not yet implemented"
)

var PRINT_TIMES = map[Trace]int{
	vertical:    2,
	horizontal:  3,
	topLeft:     5,
	topRight:    7,
	bottomLeft:  11,
	bottomRight: 13,
	obstruction: 0,
	damaged:     0,
}

type Mainboard struct {
	deducedSchema [][]Trace
	printingTime  int
	maxX          int
	maxY          int
}

func (s *Solution) MustParseFromLines() {
	m := s.mainboard
	for x := 0; x < m.maxX; x++ {
		for y := 0; y < m.maxY; y++ {
			s.mainboard.deducedSchema[x][y] = s.deduce(x, y)
		}
	}
}

func (s *Solution) deduce(x, y int) Trace {
	m := s.mainboard
	input := s.matrix[[2]int{x, y}]
	switch {
	case input == obstruction:
		return obstruction
	case input != damaged:
		return input
	case x == 0:
		switch y {
		case 0:	
			return topLeft
		case m.maxY:
			return bottomLeft
		default:
			return s.leftWall(x, y)
		}
	case x == m.maxX:
		switch y {
		case 0:
			return topRight
		case m.maxY:
			return bottomRight
		default:
			panic("not implemented")
		}
	case y == 0:
		panic("not implemented")
	case y == m.maxY:
		panic("not implemented")
	default:
		panic("not implemented")
	}
}

func (s *Solution) leftWall(x int, y int) Trace {
	switch s.lookAbove(x, y) {
	case obstruction, bottomLeft:
		return topLeft
	case vertical, topLeft:
		return vertical
	case damaged:
		switch s.lookAhead(x, y) {
		case damaged, obstruction, bottomLeft, topLeft, vertical:
			return damaged
		case horizontal, bottomRight, topRight:
			switch s.lookAfoot(x, y) {
			case damaged, obstruction, topLeft:
				return damaged
			case vertical, bottomLeft:
				return topLeft
			}
		}
	}
	panic(fmt.Sprintf("reached unreachable case: (%d, %d) = %c", x, y, s.matrix[[2]int{x, y}]))
}

func (s *Solution) rightWall(x int, y int) Trace {
	panic(NOT_IMPLEMENTED)
}
func (s *Solution) topWall(x int, y int) Trace {
	panic(NOT_IMPLEMENTED)
}
func (s *Solution) bottomWall(x int, y int) Trace {
	panic(NOT_IMPLEMENTED)
}

func (s *Solution) obstructionAhead(above, below Trace) rune {
	switch above {
	case obstruction:
		return topLeft
	case vertical, topLeft, topRight:
		panic(NOT_IMPLEMENTED)
	case horizontal:
		panic(NOT_IMPLEMENTED)
	}
	panic(fmt.Sprintf("reached unreachable case: above = %c, below = %c", above, below))
}

func (s *Solution) obstructionAback(above, below Trace) rune {
	switch above {
	case obstruction:
		return topLeft
	case vertical, topLeft, topRight:
		panic(NOT_IMPLEMENTED)
	case horizontal:
		panic(NOT_IMPLEMENTED)
	}
	panic(fmt.Sprintf("reached unreachable case: above = %c, below = %c", above, below))
}

func (s *Solution) lookAback(x, y int) rune {
	return s.matrix[[2]int{x - 1, y}]
}

func (s *Solution) lookAbove(x, y int) rune {
	return s.matrix[[2]int{x, y - 1}]
}

func (s *Solution) lookAfoot(x, y int) rune {
	return s.matrix[[2]int{x, y + 1}]
}

func (s *Solution) lookAhead(x, y int) rune {
	return s.matrix[[2]int{x + 1, y}]
}

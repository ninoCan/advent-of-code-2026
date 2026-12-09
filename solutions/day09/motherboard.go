package main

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
	case x == 0 && y == 0:
		return topLeft
	case x == m.maxX && y == 0:
		return topRight
	case x == 0 && y == m.maxY:
		return bottomLeft
	case x == m.maxX && y == m.maxY:
		return bottomRight
	// damaged zone
	case s.lookAhead(x, y) == obstruction:
		if y == 0 {
			return topLeft
		} else if y == m.maxY {
			return bottomLeft
		}
		above, below := s.lookAbove(x, y), s.lookAfoot(x, y)
	case s.lookAback(x, y) == obstruction:
		return obstruction
	}
}

func (s *Solution) obstructionAhead(above, below Trace) rune {
	switch above {
	case obstruction:
		return topLeft
	case vertical, topLeft, topRight:
		switch below {
		}
	case horizontal:
		continue
	}
}

func (s *Solution) obstructionAback(above, below Trace) rune {
	switch above {
	case obstruction:
		return topLeft
	case vertical, topLeft, topRight:
		switch below {
		}
	case horizontal:
		continue
	}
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

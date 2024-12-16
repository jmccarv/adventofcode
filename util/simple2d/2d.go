package simple2d

import (
	"math"

	sm "github.com/jmccarv/adventofcode/util/math"
)

type Bounder interface {
	Bounds() Box
}

type Located interface {
	GetX() int
	GetY() int
}

type Point struct {
	X, Y int
}

type Direction struct {
	x, y int
}

func (p Point) GetX() int { return p.X }
func (p Point) GetY() int { return p.Y }

func (p Point) Direction() Direction { return NewDirection(p.X, p.Y) }

func (p Point) Add(q Located) Point {
	return Point{X: p.X + q.GetX(), Y: p.Y + q.GetY()}
}

func (p Point) Sub(q Located) Point {
	return Point{X: p.X - q.GetX(), Y: p.Y - q.GetY()}
}

func (p Point) Mul(q Point) Point {
	return Point{X: p.X * q.GetX(), Y: p.Y * q.GetY()}
}

func (p Point) Div(q Point) Point {
	return Point{X: p.X / q.GetX(), Y: p.Y / q.GetY()}
}

func (p Point) Mod(q Point) Point {
	return Point{X: p.X % q.GetX(), Y: p.Y % q.GetY()}
}

func (p Point) Scale(a int) Point {
	if a >= 0 {
		return Point{p.X * a, p.Y * a}
	} else {
		return Point{p.X / -a, p.Y / -a}
	}
}

func (p Point) Min(q Point) Point {
	return Point{X: sm.Min(p.X, q.X), Y: sm.Min(p.Y, q.Y)}
}

func (p Point) Max(q Point) Point {
	return Point{X: sm.Max(p.X, q.X), Y: sm.Max(p.Y, q.Y)}
}

func (p Point) Equals(q Point) bool {
	return p.X == q.X && p.Y == q.Y
}

// Mirror point p about point q
func (p Point) Mirror(q Point) Point {
	return q.Add(q.Sub(p))
}

func (p Point) DirectionTo(q Point) Direction {
	//return Point{X: sm.Cmp(q.X, p.X), Y: sm.Cmp(q.Y, p.Y)}
	return Direction{x: sm.Cmp(q.X, p.X), y: sm.Cmp(q.Y, p.Y)}
}

// Manhattan distance
func (p Point) MhDistance(q Point) int {
	return sm.Abs(p.X-q.X) + sm.Abs(p.Y-q.Y)
}

func (p Point) Bounds() Box {
	return Box{TL: p, BR: p}
}

// distance between two points, A & B:
// AB = √( (x2-x1)^2 + (y2-y1)^2 + (z2-z1)^2 )
func (p Point) Distance(q Point) float64 {
	return math.Sqrt(math.Pow(float64(q.X-p.X), 2) + math.Pow(float64(q.Y-q.Y), 2))
}

func NewDirection(x, y int) Direction {
	return Direction{sm.Cmp(x, 0), sm.Cmp(y, 0)}
}

func (d Direction) GetX() int { return d.x }
func (d Direction) GetY() int { return d.y }

func (d Direction) Equals(e Direction) bool {
	return d.x == e.x && d.y == e.y
}

// Rotate by deg, positive=clockwise nagative=counterclockwise
func (d Direction) Rotate(deg int) Direction {
	rot := map[Direction]Direction{
		{0, -1}: {1, 0},
		{1, 0}:  {0, 1},
		{0, 1}:  {-1, 0},
		{-1, 0}: {0, -1}}

	if deg%90 != 0 {
		return d
	}
	deg %= 360
	if deg < 0 {
		deg = 360 - deg
	}
	for ; deg > 0; deg -= 90 {
		d = rot[d]
	}
	return d
}

type Box struct {
	TL, BR Point
}

func BoxFromPoints(a, b Point) Box {
	return Box{TL: a.Min(b), BR: a.Max(b)}
}

func (b1 Box) Overlaps(b Bounder) bool {
	b2 := b.Bounds()
	if b1.BR.X < b2.TL.X || b1.TL.X > b2.BR.X {
		return false
	}
	if b1.BR.Y < b2.TL.Y || b1.TL.Y > b2.BR.Y {
		return false
	}
	return true
}

func (b1 Box) Equals(b Bounder) bool {
	b2 := b.Bounds()
	return b1.TL.Equals(b2.TL) && b1.BR.Equals(b2.BR)
}

func (b1 Box) Contains(b Bounder) bool {
	b2 := b.Bounds()
	return b1.TL.X <= b2.TL.X && b1.TL.Y <= b2.TL.Y && b1.BR.X >= b2.BR.X && b1.BR.Y >= b2.BR.Y
}

func (b Box) Area() int {
	return (b.BR.Y - b.TL.Y) * (b.BR.X - b.TL.X)
}

func (b Box) NrPoints() int {
	return (b.BR.Y - b.TL.Y + 1) * (b.BR.X - b.TL.X + 1)
}

func (b Box) Translate(by Point) Box {
	return Box{TL: b.TL.Add(by), BR: b.BR.Add(by)}
}

func (b Box) Bounds() Box {
	return b
}

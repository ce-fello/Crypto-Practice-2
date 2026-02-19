package ecc

import "fmt"

// Point represents a point on an elliptic curve over F_p.
type Point struct {
	X        int64
	Y        int64
	Infinity bool
}

// InfinityPoint returns the neutral element O.
func InfinityPoint() Point {
	return Point{Infinity: true}
}

func (p Point) String() string {
	if p.Infinity {
		return "O"
	}
	return fmt.Sprintf("(%d,%d)", p.X, p.Y)
}

func (p Point) Equal(other Point) bool {
	if p.Infinity || other.Infinity {
		return p.Infinity == other.Infinity
	}
	return p.X == other.X && p.Y == other.Y
}

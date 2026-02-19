package ecc

import (
	"errors"
	"fmt"
)

const (
	maxPracticalPrime = 2_000_000
)

var (
	errInvalidPrime    = errors.New("значение p должно быть простым числом больше 3")
	errSingularCurve   = errors.New("кривая вырождена: -4a^3 - 27b^2 ≡ 0 (mod p)")
	errPointNotOnCurve = errors.New("точка не принадлежит кривой")
)

// Curve represents y^2 = x^3 + ax + b (mod p).
type Curve struct {
	P int64
	A int64
	B int64
}

func NewCurve(p, a, b int64) (Curve, error) {
	if err := ValidatePrimeModulus(p); err != nil {
		return Curve{}, err
	}

	aNorm := mod(a, p)
	bNorm := mod(b, p)
	c := Curve{P: p, A: aNorm, B: bNorm}
	if !c.isNonSingular() {
		return Curve{}, errSingularCurve
	}
	return c, nil
}

// ValidatePrimeModulus checks p > 3, p is prime and within practical limits.
func ValidatePrimeModulus(p int64) error {
	if p <= 3 || !IsPrime(p) {
		return errInvalidPrime
	}
	if p > maxPracticalPrime {
		return fmt.Errorf("слишком большое p для текущего инструмента: %d > %d", p, maxPracticalPrime)
	}
	return nil
}

func (c Curve) isNonSingular() bool {
	a3 := mulMod(mulMod(c.A, c.A, c.P), c.A, c.P)
	b2 := mulMod(c.B, c.B, c.P)
	left := subMod(subMod(0, mulMod(4, a3, c.P), c.P), mulMod(27, b2, c.P), c.P)
	return left != 0
}

func (c Curve) rhs(x int64) int64 {
	x3 := mulMod(mulMod(x, x, c.P), x, c.P)
	ax := mulMod(c.A, x, c.P)
	return addMod(addMod(x3, ax, c.P), c.B, c.P)
}

func (c Curve) IsOnCurve(p Point) bool {
	if p.Infinity {
		return true
	}
	x := mod(p.X, c.P)
	y := mod(p.Y, c.P)
	left := mulMod(y, y, c.P)
	right := c.rhs(x)
	return left == right
}

func (c Curve) NormalizePoint(p Point) Point {
	if p.Infinity {
		return p
	}
	return Point{X: mod(p.X, c.P), Y: mod(p.Y, c.P)}
}

func (c Curve) Neg(p Point) Point {
	if p.Infinity {
		return p
	}
	p = c.NormalizePoint(p)
	return Point{X: p.X, Y: mod(-p.Y, c.P)}
}

func (c Curve) Add(p, q Point) (Point, error) {
	if p.Infinity {
		if q.Infinity {
			return InfinityPoint(), nil
		}
		q = c.NormalizePoint(q)
		if !c.IsOnCurve(q) {
			return Point{}, errPointNotOnCurve
		}
		return q, nil
	}
	if q.Infinity {
		p = c.NormalizePoint(p)
		if !c.IsOnCurve(p) {
			return Point{}, errPointNotOnCurve
		}
		return p, nil
	}

	p = c.NormalizePoint(p)
	q = c.NormalizePoint(q)
	if !c.IsOnCurve(p) || !c.IsOnCurve(q) {
		return Point{}, errPointNotOnCurve
	}

	if p.X == q.X && mod(p.Y+q.Y, c.P) == 0 {
		return InfinityPoint(), nil
	}

	var (
		numerator   int64
		denominator int64
	)

	if p.Equal(q) {
		if mod(2*p.Y, c.P) == 0 {
			return InfinityPoint(), nil
		}
		numerator = addMod(mulMod(3, mulMod(p.X, p.X, c.P), c.P), c.A, c.P)
		denominator = mod(2*p.Y, c.P)
	} else {
		numerator = subMod(q.Y, p.Y, c.P)
		denominator = subMod(q.X, p.X, c.P)
	}

	invDen, err := InvMod(denominator, c.P)
	if err != nil {
		return Point{}, err
	}
	lambda := mulMod(numerator, invDen, c.P)

	x3 := subMod(subMod(mulMod(lambda, lambda, c.P), p.X, c.P), q.X, c.P)
	y3 := subMod(mulMod(lambda, subMod(p.X, x3, c.P), c.P), p.Y, c.P)

	return Point{X: x3, Y: y3}, nil
}

func (c Curve) ScalarMul(k int64, p Point) (Point, error) {
	if k < 0 {
		return Point{}, errors.New("кратность k не может быть отрицательной")
	}
	if !c.IsOnCurve(p) {
		return Point{}, errPointNotOnCurve
	}

	result := InfinityPoint()
	addend := c.NormalizePoint(p)
	for k > 0 {
		if k&1 == 1 {
			next, err := c.Add(result, addend)
			if err != nil {
				return Point{}, err
			}
			result = next
		}

		nextAddend, err := c.Add(addend, addend)
		if err != nil {
			return Point{}, err
		}
		addend = nextAddend
		k >>= 1
	}

	return result, nil
}

// GroupOrder counts |E(F_p)| by Euler's criterion.
func (c Curve) GroupOrder() (int64, error) {
	count := int64(1) // point at infinity
	for x := int64(0); x < c.P; x++ {
		rhs := c.rhs(x)
		switch {
		case rhs == 0:
			count++
		default:
			legendre := PowMod(rhs, (c.P-1)/2, c.P)
			if legendre == 1 {
				count += 2
			}
		}
	}
	return count, nil
}

// EnumeratePoints returns finite points; Infinity point is not included.
func (c Curve) EnumeratePoints(limit int) ([]Point, bool, error) {
	points := make([]Point, 0)
	partial := false

	for x := int64(0); x < c.P; x++ {
		rhs := c.rhs(x)
		for y := int64(0); y < c.P; y++ {
			if mulMod(y, y, c.P) == rhs {
				points = append(points, Point{X: x, Y: y})
				if limit > 0 && len(points) >= limit {
					partial = true
					return points, partial, nil
				}
			}
		}
	}

	return points, partial, nil
}

func (c Curve) PointOrder(p Point) (int64, error) {
	if p.Infinity {
		return 1, nil
	}
	if !c.IsOnCurve(p) {
		return 0, errPointNotOnCurve
	}

	groupOrder, err := c.GroupOrder()
	if err != nil {
		return 0, err
	}

	acc := InfinityPoint()
	for n := int64(1); n <= groupOrder; n++ {
		acc, err = c.Add(acc, p)
		if err != nil {
			return 0, err
		}
		if acc.Infinity {
			return n, nil
		}
	}

	return 0, errors.New("не удалось вычислить порядок точки")
}

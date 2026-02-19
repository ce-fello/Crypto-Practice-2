package ecc

import (
	"errors"
	"math"
	"math/big"
)

var errNoInverse = errors.New("обратный элемент не существует")

func mod(v, p int64) int64 {
	if p == 0 {
		return v
	}
	v %= p
	if v < 0 {
		v += p
	}
	return v
}

func addMod(a, b, p int64) int64 {
	return mod(mod(a, p)+mod(b, p), p)
}

func subMod(a, b, p int64) int64 {
	return mod(mod(a, p)-mod(b, p), p)
}

func mulMod(a, b, p int64) int64 {
	if p == 1 {
		return 0
	}
	ab := new(big.Int).Mul(big.NewInt(a), big.NewInt(b))
	ab.Mod(ab, big.NewInt(p))
	return mod(ab.Int64(), p)
}

// PowMod performs fast modular exponentiation by repeated squaring.
func PowMod(base, exp, p int64) int64 {
	if p == 1 {
		return 0
	}
	result := int64(1)
	a := mod(base, p)
	e := exp
	for e > 0 {
		if e&1 == 1 {
			result = mulMod(result, a, p)
		}
		a = mulMod(a, a, p)
		e >>= 1
	}
	return result
}

// InvMod computes modular inverse using the extended Euclid algorithm.
func InvMod(a, p int64) (int64, error) {
	g, x, _ := extendedGCD(mod(a, p), p)
	if g != 1 {
		return 0, errNoInverse
	}
	return mod(x, p), nil
}

func extendedGCD(a, b int64) (int64, int64, int64) {
	oldR, r := a, b
	oldS, s := int64(1), int64(0)
	oldT, t := int64(0), int64(1)

	for r != 0 {
		q := oldR / r
		oldR, r = r, oldR-q*r
		oldS, s = s, oldS-q*s
		oldT, t = t, oldT-q*t
	}

	return oldR, oldS, oldT
}

// FermatPrimalityTest checks primality probabilistically using fixed bases.
func FermatPrimalityTest(n int64, rounds int) bool {
	if n < 2 {
		return false
	}
	if n == 2 || n == 3 {
		return true
	}
	if n%2 == 0 {
		return false
	}

	bases := []int64{2, 3, 5, 7, 11, 13, 17, 19, 23, 29}
	if rounds <= 0 || rounds > len(bases) {
		rounds = len(bases)
	}

	for i := 0; i < rounds; i++ {
		a := bases[i]
		if a >= n {
			a = mod(a, n-1) + 1
		}
		if a <= 1 || a >= n {
			continue
		}
		if PowMod(a, n-1, n) != 1 {
			return false
		}
	}
	return true
}

// IsPrime validates primality with deterministic trial division for small n,
// then applies Fermat rounds for larger values.
func IsPrime(n int64) bool {
	if n < 2 {
		return false
	}
	if n == 2 || n == 3 {
		return true
	}
	if n%2 == 0 {
		return false
	}

	if n <= 1_000_000 {
		limit := int64(math.Sqrt(float64(n)))
		for d := int64(3); d <= limit; d += 2 {
			if n%d == 0 {
				return false
			}
		}
		return true
	}

	smallPrimes := []int64{3, 5, 7, 11, 13, 17, 19, 23, 29, 31}
	for _, d := range smallPrimes {
		if n == d {
			return true
		}
		if n%d == 0 {
			return false
		}
	}

	return FermatPrimalityTest(n, 10)
}

func PrimeFactorsDistinct(n int64) []int64 {
	if n < 2 {
		return nil
	}

	factors := make([]int64, 0)
	if n%2 == 0 {
		factors = append(factors, 2)
		for n%2 == 0 {
			n /= 2
		}
	}
	for d := int64(3); d*d <= n; d += 2 {
		if n%d == 0 {
			factors = append(factors, d)
			for n%d == 0 {
				n /= d
			}
		}
	}
	if n > 1 {
		factors = append(factors, n)
	}

	return factors
}

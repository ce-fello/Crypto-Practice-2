package ecc

import "sort"

// PrimeSubgroup represents a prime-order subgroup and one of its generators.
type PrimeSubgroup struct {
	Order     int64
	Generator Point
}

func (c Curve) FindPrimeOrderSubgroups() (int64, []PrimeSubgroup, error) {
	groupOrder, err := c.GroupOrder()
	if err != nil {
		return 0, nil, err
	}

	factors := PrimeFactorsDistinct(groupOrder)
	points, _, err := c.EnumeratePoints(0)
	if err != nil {
		return 0, nil, err
	}

	subgroups := make([]PrimeSubgroup, 0)
	for _, q := range factors {
		if !IsPrime(q) {
			continue
		}

		var found Point
		ok := false
		for _, pt := range points {
			order, err := c.PointOrder(pt)
			if err != nil {
				continue
			}
			if order == q {
				found = pt
				ok = true
				break
			}
		}

		if ok {
			subgroups = append(subgroups, PrimeSubgroup{Order: q, Generator: found})
		}
	}

	sort.Slice(subgroups, func(i, j int) bool {
		return subgroups[i].Order < subgroups[j].Order
	})

	return groupOrder, subgroups, nil
}

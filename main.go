package main

import (
	"fmt"
	"math/big"
	"slices"
)

type DigitPower struct {
	base     *big.Int
	exponent int
	value    *big.Int
}

func digitSum(n *big.Int) int {
	var sum int

	for _, ch := range n.String() {
		sum += int(ch - '0')
	}

	return sum
}

func generateCandidates(maxBase int, maxExp int) []DigitPower {
	candidates := make([]DigitPower, 0, 100)

	for baseInt := 2; baseInt <= maxBase; baseInt++ {
		base := big.NewInt(int64(baseInt))

		power := new(big.Int).Mul(base, base)

		for exp := 2; exp <= maxExp; exp++ {

			if digitSum(power) == baseInt {
				candidates = append(candidates, DigitPower{base: base, exponent: exp, value: new(big.Int).Set(power)})
			}

			power.Mul(power, base)
		}
	}

	return candidates
}

func sortBigInts(nums []DigitPower) {
	slices.SortFunc(nums, func(a, b DigitPower) int {
		return a.value.Cmp(b.value)
	})
}

func dedupeSorted(nums []DigitPower) []DigitPower {
	if len(nums) == 0 {
		return nums
	}

	unique := make([]DigitPower, 0, len(nums))
	unique = append(unique, nums[0])

	for i := 1; i < len(nums); i++ {
		prev := unique[len(unique)-1]
		curr := nums[i]

		if curr.value.Cmp(prev.value) != 0 {
			unique = append(unique, curr)
		}
	}

	return unique
}

func printCheck(termNumber int, expected string, term DigitPower) {
	ok := expected == term.value.String()

	fmt.Printf("Check a_%d expected %s: %v\n", termNumber, expected, ok)
	fmt.Printf("base: %s, exponent: %d, value: %s\n\n", term.base, term.exponent, term.value)
}

func main() {
	maxBase := 200
	maxExponent := 50

	candidates := generateCandidates(maxBase, maxExponent)
	sortBigInts(candidates)
	results := dedupeSorted(candidates)

	for i, v := range results {
		fmt.Printf("a_%d = %s\n", i+1, v.value.String())
	}

	printCheck(2, "512", results[1])
	printCheck(10, "614656", results[9])
	printCheck(30, "248155780267521", results[29])
}

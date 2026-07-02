Problem: Project Euler 119 - Digit Sum
Language: Go
Packages: "math/big"
Model: GPT5.5
Reason: GPT5.5 > older models when it comes to performance on math benchmarks (e.g. FrontierMath) and difficult reasoning
---

# Solution walkthrough
## Brute force
I need to find the 30th term in the sequence where `n = digitSum(n)^k`. Given a2 = 512 and a10 = 614656, find a30.

The naive approach would be to brute-force it by checking from 10 to a very large number like so:

```
for n := 10; n < maxNum; n++ {
  s := digitSum(n)
  check whether n is a power of s
}

example:
1. n = 11, digitSum(11) = 2, is 2 a power of 11? no
2. n = 512, digitSum(512) = 8, is 512 a power 8? yes
3. repeat this process for every number...
```

We don't know how high `n` needs to go, this loop might run millions or billions of iterations.

### Optimised
Instead of checking every number, we can check `base ^ exponent = x` and if `digitSum(x) == base` then it's a valid sequence.

Given we cap our base number to 200 and exponent to 50 we would only be checking 200 * 50 = 10,000 possible numbers. Much better than 10...a very big number.

At a high-level, this is the solution skeleton:

1. generate candidates
2. sort them
3. deduplicate

### Generate candidates
With start off with base = 2 and exponent = 2.

```
func generateCandidates(maxBase int, maxExp int) []DigitSum {
	candidates := make([]DigitSum, 0, 100)

	for baseInt := 2; baseInt <= maxBase; baseInt++ {
		base := big.NewInt(int64(baseInt))

		// Start at base^2 because exponent must be greater than 1.
		power := new(big.Int).Mul(base, base)

		for exp := 2; exp <= maxExp; exp++ {
			if digitSum(power) == baseInt {
				// Copy the current value because big.Int is mutable.
				candidates = append(candidates, DigitSum{b: base, exp: exp, ds: new(big.Int).Set(power)})
			}

			// Move from base^exp to base^(exp+1).
			power.Mul(power, base)
		}
	}

	return candidates
}
```

This essentially checks

```
2^2, 2^3, 2^4, 2^5...
3^2, 3^3, 3^4, 3^5...
4^2, 4^3, ...
...
```

and for those numbers where the digit sum equals the base, we add them to our result set.

```
8^3 = 512
digitSum(512) = 8
```

### Sort and dedupe
The numbers we discover in our sequence is not guaranteed to be in order, we may find very large numbers before smaller numbers and vice versa hence we first need to sort and then remove duplicates.

## Proof
Our solution returns the following for the 30th sequence:
```
a[29] = 248,155,780,267,521
n = 248,155,780,267,521
digitSum(n) = 63
is n a power of 63?
yes, 63^8 = 248,155,780,267,521
```

## Running the solution
In the terminal run the binary
```
./project-euler-119
```

Note: this should work for apple silicon macs
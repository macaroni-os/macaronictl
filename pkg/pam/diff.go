/*
Copyright © 2026 Macaroni OS Linux
See AUTHORS and LICENSE for the license details and contributors.
*/
package pam

import (
	"strings"
)

func splitLines(data []byte) []string {
	s := strings.TrimSuffix(string(data), "\n")
	if s == "" {
		return []string{}
	}
	return strings.Split(s, "\n")
}

// Diff returns the lines of the diff between the old and the new
// content based on the longest common subsequence. The PAM files are
// small and the quadratic algorithm is enough.
func Diff(oldData, newData []byte) []DiffLine {
	a := splitLines(oldData)
	b := splitLines(newData)

	// lcs[i][j] is the length of the LCS of a[i:] and b[j:].
	lcs := make([][]int, len(a)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}

	ans := []DiffLine{}
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i] == b[j]:
			ans = append(ans, DiffLine{Op: ' ', Text: a[i]})
			i++
			j++
		case lcs[i+1][j] >= lcs[i][j+1]:
			ans = append(ans, DiffLine{Op: '-', Text: a[i]})
			i++
		default:
			ans = append(ans, DiffLine{Op: '+', Text: b[j]})
			j++
		}
	}
	for ; i < len(a); i++ {
		ans = append(ans, DiffLine{Op: '-', Text: a[i]})
	}
	for ; j < len(b); j++ {
		ans = append(ans, DiffLine{Op: '+', Text: b[j]})
	}

	return ans
}

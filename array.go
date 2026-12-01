package gohelp

import (
	"fmt"
	"slices"
	"strings"
)

// array length when map required
const mapThreshold = 96

// Index return index of item if exists. -1 if not
func Index[T comparable](value T, slice []T) int {
	for i, a := range slice {
		if a == value {
			return i
		}
	}
	return -1
}

// ExistsInArray Check if item exists in slice
func ExistsInArray[T comparable](value T, slice []T) bool {
	for _, a := range slice {
		if a == value {
			return true
		}
	}
	return false
}

// Implode join values via separator
func Implode[T comparable](values []T, sep string) string {
	var result strings.Builder
	if len(values) == 0 {
		return ""
	}
	result.Grow(len(values) * 8)
	for _, value := range values {
		result.WriteString(fmt.Sprintf("%v", value))
		result.WriteString(sep)
	}
	return result.String()[:result.Len()-len(sep)]
}

// ArrayIntersect shows duplicated elements in both slices
func ArrayIntersect[T comparable](target []T, destination []T) (intersect []T, removedTargets int32) {
	for _, tItem := range target {
		targetFound := false
		for _, dItem := range destination {
			if tItem == dItem {
				intersect = append(intersect, tItem)
				targetFound = true
				break
			}
		}
		if targetFound == false {
			removedTargets += 1
		}
	}
	return
}

// appendUniqueLinear — lazy slice grow when common capacity more the cap(slice)
func appendUniqueLinear[T comparable](slice []T, values []T) []T {
	var grown bool
	for i, v := range values {
		if slices.Contains(slice, v) {
			continue
		}
		if !grown {
			if need := len(values) - i; cap(slice)-len(slice) < need {
				slice = slices.Grow(slice, need)
			}
			grown = true
		}
		slice = append(slice, v)
	}
	return slice
}

// appendUniqueMap — lot of values: O(n+m) instead O(n*m).
func appendUniqueMap[T comparable](slice []T, values []T) []T {
	exists := make(map[T]struct{}, len(slice)+len(values))
	for _, s := range slice {
		exists[s] = struct{}{}
	}
	var grown bool
	for i, v := range values {
		if _, ok := exists[v]; ok {
			continue
		}
		exists[v] = struct{}{}
		if !grown {
			if need := len(values) - i; cap(slice)-len(slice) < need {
				slice = slices.Grow(slice, need)
			}
			grown = true
		}
		slice = append(slice, v)
	}
	return slice
}

// AppendUnique append unique value to array
func AppendUnique[T comparable](slice []T, values ...T) []T {
	switch len(values) {
	case 0:
		return slice
	case 1:
		if slices.Contains(slice, values[0]) {
			return slice
		}
		return append(slice, values[0])
	}
	if len(values) <= mapThreshold {
		return appendUniqueLinear(slice, values)
	}
	return appendUniqueMap(slice, values)
}

// Unique create unique slice between left and right slices
func Unique[T comparable](left []T, right []T) []T {
	return AppendUnique[T]([]T{}, append(left, right...)...)
}

// UniqueLeft create unique slice from left and right slices
func UniqueLeft[T comparable](left []T, right []T) []T {
	var rightUnique = make(map[T]struct{})
	var result = make([]T, 0, len(left))
	for _, r := range right {
		rightUnique[r] = struct{}{}
	}
	for _, l := range left {
		if _, ok := rightUnique[l]; !ok {
			rightUnique[l] = struct{}{}
			result = append(result, l)
		}
	}
	return result
}

// Filter argument source via callback
func Filter[S any](s []S, callback func(S) bool) []S {
	var j int
	var r = make([]S, len(s))
	for i := range s {
		if callback(s[i]) {
			r[j] = s[i]
			j++
		}
	}
	return r[:j]
}

// Map argument source and result destination
func Map[S, D any](s []S, callback func(S) D) []D {
	r := make([]D, len(s))
	for i, v := range s {
		r[i] = callback(v)
	}
	return r
}

// Reduce implementation
func Reduce[S, D any](init D, s []S, callback func(D, S) D) D {
	for _, v := range s {
		init = callback(init, v)
	}
	return init
}

// Each iterate thought []S and apply on each item collback
func Each[S any](s []S, callback func(S)) {
	for i := range s {
		callback(s[i])
	}
	return
}

// UniqueCompare Unique compare unique values between arrays
func UniqueCompare[S comparable](left []S, right []S) (common []S, removed []S, added []S) {
	if len(right) == 0 {
		return
	}
	var ll, lr = len(left), len(right)
	var result = make([]S, ll*2+lr)
	var ic, ir, id int
	ir = ll
	id = ll * 2
	for _, ia := range left {
		var found bool
		for _, ib := range right {
			if ia == ib {
				if !ExistsInArray[S](ia, result[:ic]) {
					result[ic] = ia
					ic++
				}
				found = true
				break
			}
		}
		if found {
			continue
		}
		if !ExistsInArray[S](ia, result[ll:ir]) {
			result[ir] = ia
			ir++
		}
	}
	for _, ib := range right {
		var found bool
		for _, ia := range left {
			if ib == ia {
				found = true
				break
			}
		}
		if !found && !ExistsInArray[S](ib, result[ll*2:id]) {
			result[id] = ib
			id++
		}
	}
	common = result[:ic]
	removed = result[ll:ir]
	added = result[ll*2 : id]
	return
}

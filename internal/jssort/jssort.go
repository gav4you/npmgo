// Copyright (c) 2001, 2002, 2003, 2004, 2005, 2006, 2007, 2008, 2009, 2010, 2011, 2012, 2013, 2014, 2015, 2016, 2017,
// 2018 Python Software Foundation; All Rights Reserved. Under the PSF License Agreement (see LICENSE, the license file
// of V8's third_party/v8/builtins, byte for byte).
// Translated to Go by the npmgo contributors from V8 14.1.146.11 (Node v25.9.0, deps/v8), third_party/v8/builtins/
// array-sort.tq (V8's TimSort, itself based on CPython's Objects/listobject.c): ArrayTimSort, which sorts fewer than 8
// elements by binary insertion alone, and ArrayTimSortImpl with what it calls. V8's own licence (Copyright 2014 the
// V8 project authors, BSD-style) is in LICENSE-V8.

// Package jssort is Array.prototype.sort as V8 runs it (Node v25.9.0): the same TimSort, so that a comparator a
// program gives is called with the same pairs, in the same order, as V8 calls it, and an inconsistent comparator leaves
// the same order as in V8. The ports call it where the original sorts with a comparator of the caller's
// (fast-json-stable-stringify) or with one of its own (pathe/utils).
//
// Only the sort of the elements themselves is translated: Array.prototype.sort first takes the elements that are
// neither holes nor undefined into a work array (undefined elements are moved to the end without being compared), and
// writes the result back; Sort is given that work array.
package jssort

import (
	"math"
)

const minGallopWins = 7

type state struct {
	work        []any
	compare     func(x, y any) float64
	minGallop   int
	runBase     []int
	runLength   []int
	tempStorage []any
}

// Compare is the comparator's answer for (x, y) as SortCompareUserFn takes it: ToNumber of the comparator's result
// (which the caller does), and 0 for NaN.
func (s *state) cmp(x, y any) float64 {
	v := s.compare(x, y)
	if math.IsNaN(v) {
		return 0
	}
	return v
}

// Sort sorts items in place as V8's TimSort does, with compare(x, y), which gives the comparator's result converted to
// a number (negative when x is to come first). items holds no hole and no undefined (see the package comment).
func Sort(items []any, compare func(x, y any) float64) {
	s := &state{work: items, compare: compare, minGallop: minGallopWins}
	if len(items) < 8 {
		// Faster for small arrays.
		s.binaryInsertionSort(0, 0, len(items))
	} else {
		s.timSort(len(items))
	}
}

func (s *state) temp(n int) []any {
	if len(s.tempStorage) < n {
		s.tempStorage = make([]any, n)
	}
	return s.tempStorage
}

func (s *state) binaryInsertionSort(low, startArg, high int) {
	work := s.work
	start := startArg
	if low == startArg {
		start = startArg + 1
	}
	for ; start < high; start++ {
		left := low
		right := start
		pivot := work[right]
		for left < right {
			mid := left + ((right - left) >> 1)
			order := s.cmp(pivot, work[mid])
			if order < 0 {
				right = mid
			} else {
				left = mid + 1
			}
		}
		for p := start; p > left; p-- {
			work[p] = work[p-1]
		}
		work[left] = pivot
	}
}

func (s *state) countAndMakeRun(lowArg, high int) int {
	work := s.work
	low := lowArg + 1
	if low == high {
		return 1
	}
	runLength := 2
	elementLow := work[low]
	elementLowPred := work[low-1]
	order := s.cmp(elementLow, elementLowPred)
	isDescending := order < 0
	previousElement := elementLow
	for idx := low + 1; idx < high; idx++ {
		currentElement := work[idx]
		order = s.cmp(currentElement, previousElement)
		if isDescending {
			if order >= 0 {
				break
			}
		} else {
			if order < 0 {
				break
			}
		}
		previousElement = currentElement
		runLength++
	}
	if isDescending {
		reverseRange(work, lowArg, lowArg+runLength)
	}
	return runLength
}

func reverseRange(array []any, from, to int) {
	low := from
	high := to - 1
	for low < high {
		array[low], array[high] = array[high], array[low]
		low++
		high--
	}
}

func (s *state) mergeAt(i int) {
	stackSize := len(s.runBase)
	work := s.work
	baseA, lengthA := s.runBase[i], s.runLength[i]
	baseB, lengthB := s.runBase[i+1], s.runLength[i+1]

	s.runLength[i] = lengthA + lengthB
	if i == stackSize-3 {
		s.runBase[i+1] = s.runBase[i+2]
		s.runLength[i+1] = s.runLength[i+2]
	}
	s.runBase = s.runBase[:stackSize-1]
	s.runLength = s.runLength[:stackSize-1]

	keyRight := work[baseB]
	k := s.gallopRight(work, keyRight, baseA, lengthA, 0)
	baseA += k
	lengthA -= k
	if lengthA == 0 {
		return
	}
	keyLeft := work[baseA+lengthA-1]
	lengthB = s.gallopLeft(work, keyLeft, baseB, lengthB, lengthB-1)
	if lengthB == 0 {
		return
	}
	if lengthA <= lengthB {
		s.mergeLow(baseA, lengthA, baseB, lengthB)
	} else {
		s.mergeHigh(baseA, lengthA, baseB, lengthB)
	}
}

func (s *state) gallopLeft(array []any, key any, base, length, hint int) int {
	lastOfs := 0
	offset := 1
	baseHintElement := array[base+hint]
	order := s.cmp(baseHintElement, key)
	if order < 0 {
		maxOfs := length - hint
		for offset < maxOfs {
			offsetElement := array[base+hint+offset]
			order = s.cmp(offsetElement, key)
			if order >= 0 {
				break
			}
			lastOfs = offset
			offset = (offset << 1) + 1
			if offset <= 0 {
				offset = maxOfs
			}
		}
		if offset > maxOfs {
			offset = maxOfs
		}
		lastOfs += hint
		offset += hint
	} else {
		maxOfs := hint + 1
		for offset < maxOfs {
			offsetElement := array[base+hint-offset]
			order = s.cmp(offsetElement, key)
			if order < 0 {
				break
			}
			lastOfs = offset
			offset = (offset << 1) + 1
			if offset <= 0 {
				offset = maxOfs
			}
		}
		if offset > maxOfs {
			offset = maxOfs
		}
		tmp := lastOfs
		lastOfs = hint - offset
		offset = hint - tmp
	}
	lastOfs++
	for lastOfs < offset {
		m := lastOfs + ((offset - lastOfs) >> 1)
		order = s.cmp(array[base+m], key)
		if order < 0 {
			lastOfs = m + 1
		} else {
			offset = m
		}
	}
	return offset
}

func (s *state) gallopRight(array []any, key any, base, length, hint int) int {
	lastOfs := 0
	offset := 1
	baseHintElement := array[base+hint]
	order := s.cmp(key, baseHintElement)
	if order < 0 {
		maxOfs := hint + 1
		for offset < maxOfs {
			offsetElement := array[base+hint-offset]
			order = s.cmp(key, offsetElement)
			if order >= 0 {
				break
			}
			lastOfs = offset
			offset = (offset << 1) + 1
			if offset <= 0 {
				offset = maxOfs
			}
		}
		if offset > maxOfs {
			offset = maxOfs
		}
		tmp := lastOfs
		lastOfs = hint - offset
		offset = hint - tmp
	} else {
		maxOfs := length - hint
		for offset < maxOfs {
			offsetElement := array[base+hint+offset]
			order = s.cmp(key, offsetElement)
			if order < 0 {
				break
			}
			lastOfs = offset
			offset = (offset << 1) + 1
			if offset <= 0 {
				offset = maxOfs
			}
		}
		if offset > maxOfs {
			offset = maxOfs
		}
		lastOfs += hint
		offset += hint
	}
	lastOfs++
	for lastOfs < offset {
		m := lastOfs + ((offset - lastOfs) >> 1)
		order = s.cmp(key, array[base+m])
		if order < 0 {
			offset = m
		} else {
			lastOfs = m + 1
		}
	}
	return offset
}

func (s *state) mergeLow(baseA, lengthA, baseB, lengthB int) {
	work := s.work
	tempArray := s.temp(lengthA)
	copy(tempArray[:lengthA], work[baseA:baseA+lengthA])
	dest := baseA
	cursorTemp := 0
	cursorB := baseB

	work[dest] = work[cursorB]
	dest++
	cursorB++

	succeed := func() {
		if lengthA > 0 {
			copy(work[dest:dest+lengthA], tempArray[cursorTemp:cursorTemp+lengthA])
		}
	}
	copyB := func() {
		copy(work[dest:dest+lengthB], work[cursorB:cursorB+lengthB])
		work[dest+lengthB] = tempArray[cursorTemp]
	}

	lengthB--
	if lengthB == 0 {
		succeed()
		return
	}
	if lengthA == 1 {
		copyB()
		return
	}
	minGallop := s.minGallop
	for {
		nofWinsA := 0
		nofWinsB := 0
		for {
			order := s.cmp(work[cursorB], tempArray[cursorTemp])
			if order < 0 {
				work[dest] = work[cursorB]
				dest++
				cursorB++
				nofWinsB++
				lengthB--
				nofWinsA = 0
				if lengthB == 0 {
					succeed()
					return
				}
				if nofWinsB >= minGallop {
					break
				}
			} else {
				work[dest] = tempArray[cursorTemp]
				dest++
				cursorTemp++
				nofWinsA++
				lengthA--
				nofWinsB = 0
				if lengthA == 1 {
					copyB()
					return
				}
				if nofWinsA >= minGallop {
					break
				}
			}
		}
		minGallop++
		firstIteration := true
		for nofWinsA >= minGallopWins || nofWinsB >= minGallopWins || firstIteration {
			firstIteration = false
			minGallop = max(1, minGallop-1)
			s.minGallop = minGallop

			nofWinsA = s.gallopRight(tempArray, work[cursorB], cursorTemp, lengthA, 0)
			if nofWinsA > 0 {
				copy(work[dest:dest+nofWinsA], tempArray[cursorTemp:cursorTemp+nofWinsA])
				dest += nofWinsA
				cursorTemp += nofWinsA
				lengthA -= nofWinsA
				if lengthA == 1 {
					copyB()
					return
				}
				if lengthA == 0 {
					succeed()
					return
				}
			}
			work[dest] = work[cursorB]
			dest++
			cursorB++
			lengthB--
			if lengthB == 0 {
				succeed()
				return
			}

			nofWinsB = s.gallopLeft(work, tempArray[cursorTemp], cursorB, lengthB, 0)
			if nofWinsB > 0 {
				copy(work[dest:dest+nofWinsB], work[cursorB:cursorB+nofWinsB])
				dest += nofWinsB
				cursorB += nofWinsB
				lengthB -= nofWinsB
				if lengthB == 0 {
					succeed()
					return
				}
			}
			work[dest] = tempArray[cursorTemp]
			dest++
			cursorTemp++
			lengthA--
			if lengthA == 1 {
				copyB()
				return
			}
		}
		minGallop++
		s.minGallop = minGallop
	}
}

func (s *state) mergeHigh(baseA, lengthA, baseB, lengthB int) {
	work := s.work
	tempArray := s.temp(lengthB)
	copy(tempArray[:lengthB], work[baseB:baseB+lengthB])

	dest := baseB + lengthB - 1
	cursorTemp := lengthB - 1
	cursorA := baseA + lengthA - 1

	work[dest] = work[cursorA]
	dest--
	cursorA--

	succeed := func() {
		if lengthB > 0 {
			copy(work[dest-(lengthB-1):dest+1], tempArray[:lengthB])
		}
	}
	copyA := func() {
		dest -= lengthA
		cursorA -= lengthA
		copy(work[dest+1:dest+1+lengthA], work[cursorA+1:cursorA+1+lengthA])
		work[dest] = tempArray[cursorTemp]
	}

	lengthA--
	if lengthA == 0 {
		succeed()
		return
	}
	if lengthB == 1 {
		copyA()
		return
	}
	minGallop := s.minGallop
	for {
		nofWinsA := 0
		nofWinsB := 0
		for {
			order := s.cmp(tempArray[cursorTemp], work[cursorA])
			if order < 0 {
				work[dest] = work[cursorA]
				dest--
				cursorA--
				nofWinsA++
				lengthA--
				nofWinsB = 0
				if lengthA == 0 {
					succeed()
					return
				}
				if nofWinsA >= minGallop {
					break
				}
			} else {
				work[dest] = tempArray[cursorTemp]
				dest--
				cursorTemp--
				nofWinsB++
				lengthB--
				nofWinsA = 0
				if lengthB == 1 {
					copyA()
					return
				}
				if nofWinsB >= minGallop {
					break
				}
			}
		}
		minGallop++
		firstIteration := true
		for nofWinsA >= minGallopWins || nofWinsB >= minGallopWins || firstIteration {
			firstIteration = false
			minGallop = max(1, minGallop-1)
			s.minGallop = minGallop

			k := s.gallopRight(work, tempArray[cursorTemp], baseA, lengthA, lengthA-1)
			nofWinsA = lengthA - k
			if nofWinsA > 0 {
				dest -= nofWinsA
				cursorA -= nofWinsA
				copy(work[dest+1:dest+1+nofWinsA], work[cursorA+1:cursorA+1+nofWinsA])
				lengthA -= nofWinsA
				if lengthA == 0 {
					succeed()
					return
				}
			}
			work[dest] = tempArray[cursorTemp]
			dest--
			cursorTemp--
			lengthB--
			if lengthB == 1 {
				copyA()
				return
			}

			k = s.gallopLeft(tempArray, work[cursorA], 0, lengthB, lengthB-1)
			nofWinsB = lengthB - k
			if nofWinsB > 0 {
				dest -= nofWinsB
				cursorTemp -= nofWinsB
				copy(work[dest+1:dest+1+nofWinsB], tempArray[cursorTemp+1:cursorTemp+1+nofWinsB])
				lengthB -= nofWinsB
				if lengthB == 1 {
					copyA()
					return
				}
				if lengthB == 0 {
					succeed()
					return
				}
			}
			work[dest] = work[cursorA]
			dest--
			cursorA--
			lengthA--
			if lengthA == 0 {
				succeed()
				return
			}
		}
		minGallop++
		s.minGallop = minGallop
	}
}

func computeMinRunLength(nArg int) int {
	n := nArg
	r := 0
	for n >= 64 {
		r |= n & 1
		n >>= 1
	}
	return n + r
}

func (s *state) runInvariantEstablished(n int) bool {
	if n < 2 {
		return true
	}
	return s.runLength[n-2] > s.runLength[n-1]+s.runLength[n]
}

func (s *state) mergeCollapse() {
	for len(s.runBase) > 1 {
		n := len(s.runBase) - 2
		if !s.runInvariantEstablished(n+1) || !s.runInvariantEstablished(n) {
			if s.runLength[n-1] < s.runLength[n+1] {
				n--
			}
			s.mergeAt(n)
		} else if s.runLength[n] <= s.runLength[n+1] {
			s.mergeAt(n)
		} else {
			break
		}
	}
}

func (s *state) mergeForceCollapse() {
	for len(s.runBase) > 1 {
		n := len(s.runBase) - 2
		if n > 0 && s.runLength[n-1] < s.runLength[n+1] {
			n--
		}
		s.mergeAt(n)
	}
}

func (s *state) timSort(length int) {
	if length < 2 {
		return
	}
	remaining := length
	low := 0
	minRunLength := computeMinRunLength(remaining)
	for remaining != 0 {
		currentRunLength := s.countAndMakeRun(low, low+remaining)
		if currentRunLength < minRunLength {
			forcedRunLength := min(minRunLength, remaining)
			s.binaryInsertionSort(low, low+currentRunLength, low+forcedRunLength)
			currentRunLength = forcedRunLength
		}
		s.runBase = append(s.runBase, low)
		s.runLength = append(s.runLength, currentRunLength)
		s.mergeCollapse()
		low += currentRunLength
		remaining -= currentRunLength
	}
	s.mergeForceCollapse()
}

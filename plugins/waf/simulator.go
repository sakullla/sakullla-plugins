package waf

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/bits"
	"net/netip"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

// ============================================================================
// Pure Go Thompson NFA Linear-Time Safe Regex (1:1 mirror of src/regex.rs)
// ============================================================================

const (
	maxRegexPatternBytes = 512
	maxRegexStates       = 256
	maxRegexClasses      = 32
	maxRegexRepetition   = 64
	maxRegexNestingDepth = 16

	maxPooledRegexes  = 512
	regexInstPoolCap  = 32768
	regexClassPoolCap = 512
	maxCIDRs          = 128

	pathScratchBytes    = 4096
	queryScratchBytes   = 4096
	headersScratchBytes = 16384
	bodyScratchBytes    = 65536
	maxMatchedRuleIDs   = 16
)

var (
	errRegexEmptyPattern          = errors.New("regex pattern is empty")
	errRegexPatternTooLong        = errors.New("regex pattern exceeds 512 bytes")
	errRegexUnsupportedBackref    = errors.New("regex backreferences are not supported")
	errRegexUnsupportedLookaround = errors.New("regex lookarounds are not supported")
	errRegexUnsupportedSyntax     = errors.New("regex syntax is not supported")
	errRegexUnbalancedGroup       = errors.New("regex has unbalanced group parentheses")
	errRegexUnbalancedClass       = errors.New("regex has unbalanced character class")
	errRegexInvalidEscape         = errors.New("regex has invalid escape sequence")
	errRegexInvalidQuantifier     = errors.New("regex has invalid quantifier")
	errRegexExcessiveRepetition   = errors.New("regex repetition exceeds maximum bound (64)")
	errRegexTooDeep               = errors.New("regex nesting depth exceeds maximum (16)")
	errRegexTooComplex            = errors.New("regex exceeds state or character-class complexity limit")
)

type regexOp uint8

const (
	opMatch regexOp = iota
	opByte
	opAny
	opClass
	opJump
	opSplit
	opAnchorStart
	opAnchorEnd
	opWordBoundary
	opNotWordBoundary
)

type regexInst struct {
	op regexOp
	a  uint8
	b  uint16
}

type regexCharClass struct {
	bits [4]uint64
}

func (c *regexCharClass) set(b byte) {
	c.bits[b>>6] |= 1 << (b & 63)
}

func (c regexCharClass) contains(b byte) bool {
	return ((c.bits[b>>6] >> (b & 63)) & 1) != 0
}

func (c *regexCharClass) invert() {
	for i := range c.bits {
		c.bits[i] = ^c.bits[i]
	}
}

func (c *regexCharClass) setByte(b byte, ci bool) {
	c.set(b)
	if ci {
		if b >= 'a' && b <= 'z' {
			c.set(b - 'a' + 'A')
		} else if b >= 'A' && b <= 'Z' {
			c.set(b - 'A' + 'a')
		}
	}
}

func (c *regexCharClass) addRange(start, end byte, ci bool) {
	for b := int(start); b <= int(end); b++ {
		c.setByte(byte(b), ci)
	}
}

func (c *regexCharClass) unionWith(other regexCharClass) {
	for i := range c.bits {
		c.bits[i] |= other.bits[i]
	}
}

func (c *regexCharClass) addShorthand(kind byte) bool {
	switch kind {
	case 'd':
		c.addRange('0', '9', false)
	case 'D':
		var tmp regexCharClass
		tmp.addRange('0', '9', false)
		tmp.invert()
		c.unionWith(tmp)
	case 'w':
		c.addRange('0', '9', false)
		c.addRange('A', 'Z', false)
		c.addRange('a', 'z', false)
		c.set('_')
	case 'W':
		var tmp regexCharClass
		tmp.addShorthand('w')
		tmp.invert()
		c.unionWith(tmp)
	case 's':
		for _, b := range []byte{' ', '\t', '\r', '\n', 0x0b, 0x0c} {
			c.set(b)
		}
	case 'S':
		var tmp regexCharClass
		tmp.addShorthand('s')
		tmp.invert()
		c.unionWith(tmp)
	default:
		return false
	}
	return true
}

type safeRegex struct {
	insts         []regexInst
	classes       []regexCharClass
	startAnchored bool
}

func compileSafeRegex(pattern []byte) (*safeRegex, error) {
	if len(pattern) == 0 {
		return nil, errRegexEmptyPattern
	}
	if len(pattern) > maxRegexPatternBytes {
		return nil, errRegexPatternTooLong
	}
	c := &regexCompiler{
		pattern: pattern,
		insts:   make([]regexInst, 0, 32),
		classes: make([]regexCharClass, 0, 4),
	}
	if err := c.parseAlternation(0); err != nil {
		return nil, err
	}
	if c.pos != len(pattern) {
		return nil, errRegexUnbalancedGroup
	}
	if _, err := c.emit(regexInst{op: opMatch}); err != nil {
		return nil, err
	}
	anchored := len(c.insts) > 0 && c.insts[0].op == opAnchorStart
	return &safeRegex{
		insts:         c.insts,
		classes:       c.classes,
		startAnchored: anchored,
	}, nil
}

type regexCompiler struct {
	pattern         []byte
	pos             int
	insts           []regexInst
	classes         []regexCharClass
	caseInsensitive bool
}

func (c *regexCompiler) peek() (byte, bool) {
	if c.pos >= len(c.pattern) {
		return 0, false
	}
	return c.pattern[c.pos], true
}

func (c *regexCompiler) take() (byte, bool) {
	if c.pos >= len(c.pattern) {
		return 0, false
	}
	b := c.pattern[c.pos]
	c.pos++
	return b, true
}

func (c *regexCompiler) emit(inst regexInst) (int, error) {
	if len(c.insts) >= maxRegexStates {
		return 0, errRegexTooComplex
	}
	idx := len(c.insts)
	c.insts = append(c.insts, inst)
	return idx, nil
}

func (c *regexCompiler) addClass(class regexCharClass) (uint8, error) {
	for i, existing := range c.classes {
		if existing == class {
			return uint8(i), nil
		}
	}
	if len(c.classes) >= maxRegexClasses {
		return 0, errRegexTooComplex
	}
	idx := len(c.classes)
	c.classes = append(c.classes, class)
	return uint8(idx), nil
}

func relocateInst(inst *regexInst, base, delta int) error {
	switch inst.op {
	case opJump:
		if int(inst.b) >= base {
			target := int(inst.b) + delta
			if target < 0 || target >= maxRegexStates {
				return errRegexTooComplex
			}
			inst.b = uint16(target)
		}
	case opSplit:
		if int(inst.a) >= base {
			target := int(inst.a) + delta
			if target < 0 || target >= maxRegexStates {
				return errRegexTooComplex
			}
			inst.a = uint8(target)
		}
		if int(inst.b) >= base {
			target := int(inst.b) + delta
			if target < 0 || target >= maxRegexStates {
				return errRegexTooComplex
			}
			inst.b = uint16(target)
		}
	}
	return nil
}

func (c *regexCompiler) shiftRight(start, shift int) error {
	if len(c.insts)+shift > maxRegexStates {
		return errRegexTooComplex
	}
	oldLen := len(c.insts)
	c.insts = append(c.insts, make([]regexInst, shift)...)
	for i := oldLen - 1; i >= start; i-- {
		inst := c.insts[i]
		if err := relocateInst(&inst, start, shift); err != nil {
			return err
		}
		c.insts[i+shift] = inst
	}
	return nil
}

func (c *regexCompiler) cloneRange(srcStart, srcEnd int) (int, error) {
	count := srcEnd - srcStart
	if count < 0 {
		count = 0
	}
	if len(c.insts)+count > maxRegexStates {
		return 0, errRegexTooComplex
	}
	dstStart := len(c.insts)
	delta := dstStart - srcStart
	for i := 0; i < count; i++ {
		inst := c.insts[srcStart+i]
		if err := relocateInst(&inst, srcStart, delta); err != nil {
			return 0, err
		}
		c.insts = append(c.insts, inst)
	}
	return dstStart, nil
}

func checkedStateU8(val int) (uint8, error) {
	if val < 0 || val >= maxRegexStates {
		return 0, errRegexTooComplex
	}
	return uint8(val), nil
}

func (c *regexCompiler) parseAlternation(depth int) error {
	if depth > maxRegexNestingDepth {
		return errRegexTooDeep
	}
	altStart := len(c.insts)
	if err := c.parseConcat(depth); err != nil {
		return err
	}
	var branchJumps [32]int
	jumpCount := 0
	for {
		b, ok := c.peek()
		if !ok || b != '|' {
			break
		}
		c.pos++
		if err := c.shiftRight(altStart, 1); err != nil {
			return err
		}
		for i := 0; i < jumpCount; i++ {
			branchJumps[i]++
		}
		jmpIdx, err := c.emit(regexInst{op: opJump})
		if err != nil {
			return err
		}
		if jumpCount >= len(branchJumps) {
			return errRegexTooComplex
		}
		branchJumps[jumpCount] = jmpIdx
		jumpCount++

		rhsStart := len(c.insts)
		aVal, err := checkedStateU8(altStart + 1)
		if err != nil {
			return err
		}
		c.insts[altStart] = regexInst{op: opSplit, a: aVal, b: uint16(rhsStart)}
		if err := c.parseConcat(depth); err != nil {
			return err
		}
	}
	end := len(c.insts)
	for i := 0; i < jumpCount; i++ {
		c.insts[branchJumps[i]].b = uint16(end)
	}
	return nil
}

func (c *regexCompiler) parseConcat(depth int) error {
	for {
		b, ok := c.peek()
		if !ok || b == ')' || b == '|' {
			break
		}
		if err := c.parseQuantified(depth); err != nil {
			return err
		}
	}
	return nil
}

func (c *regexCompiler) parseQuantified(depth int) error {
	atomStart := len(c.insts)
	quantifiable, err := c.parseAtom(depth)
	if err != nil {
		return err
	}
	atomEnd := len(c.insts)

	q, ok := c.peek()
	if !ok {
		return nil
	}
	if q != '*' && q != '+' && q != '?' && q != '{' {
		return nil
	}
	if !quantifiable {
		return errRegexInvalidQuantifier
	}

	switch q {
	case '*':
		c.pos++
		lazy := c.consumeLazy()
		if err := c.applyStar(atomStart, lazy); err != nil {
			return err
		}
	case '+':
		c.pos++
		lazy := c.consumeLazy()
		if err := c.applyPlus(atomStart, lazy); err != nil {
			return err
		}
	case '?':
		c.pos++
		lazy := c.consumeLazy()
		if err := c.applyQuestion(atomStart, lazy); err != nil {
			return err
		}
	case '{':
		minRep, maxRep, hasMax, err := c.parseRepetition()
		if err != nil {
			return err
		}
		lazy := c.consumeLazy()
		if err := c.applyRepetition(atomStart, atomEnd, minRep, maxRep, hasMax, lazy); err != nil {
			return err
		}
	}

	if nextQ, ok := c.peek(); ok && (nextQ == '*' || nextQ == '+' || nextQ == '?' || nextQ == '{') {
		return errRegexInvalidQuantifier
	}
	return nil
}

func (c *regexCompiler) consumeLazy() bool {
	if b, ok := c.peek(); ok && b == '?' {
		c.pos++
		return true
	}
	return false
}

func (c *regexCompiler) applyStar(atomStart int, lazy bool) error {
	if err := c.shiftRight(atomStart, 1); err != nil {
		return err
	}
	bodyStart := atomStart + 1
	jmpIdx, err := c.emit(regexInst{op: opJump, b: uint16(atomStart)})
	if err != nil {
		return err
	}
	after := jmpIdx + 1
	var aVal uint8
	var bVal uint16
	if lazy {
		aVal, err = checkedStateU8(after)
		bVal = uint16(bodyStart)
	} else {
		aVal, err = checkedStateU8(bodyStart)
		bVal = uint16(after)
	}
	if err != nil {
		return err
	}
	c.insts[atomStart] = regexInst{op: opSplit, a: aVal, b: bVal}
	return nil
}

func (c *regexCompiler) applyPlus(atomStart int, lazy bool) error {
	after := len(c.insts) + 1
	var aVal uint8
	var bVal uint16
	var err error
	if lazy {
		aVal, err = checkedStateU8(after)
		bVal = uint16(atomStart)
	} else {
		aVal, err = checkedStateU8(atomStart)
		bVal = uint16(after)
	}
	if err != nil {
		return err
	}
	_, err = c.emit(regexInst{op: opSplit, a: aVal, b: bVal})
	return err
}

func (c *regexCompiler) applyQuestion(atomStart int, lazy bool) error {
	if err := c.shiftRight(atomStart, 1); err != nil {
		return err
	}
	bodyStart := atomStart + 1
	after := len(c.insts)
	var aVal uint8
	var bVal uint16
	var err error
	if lazy {
		aVal, err = checkedStateU8(after)
		bVal = uint16(bodyStart)
	} else {
		aVal, err = checkedStateU8(bodyStart)
		bVal = uint16(after)
	}
	if err != nil {
		return err
	}
	c.insts[atomStart] = regexInst{op: opSplit, a: aVal, b: bVal}
	return nil
}

func (c *regexCompiler) parseRepetition() (int, int, bool, error) {
	c.pos++ // '{'
	minRep, err := c.parseUint()
	if err != nil {
		return 0, 0, false, err
	}
	if minRep > maxRegexRepetition {
		return 0, 0, false, errRegexExcessiveRepetition
	}
	b, ok := c.peek()
	if !ok {
		return 0, 0, false, errRegexInvalidQuantifier
	}
	if b == '}' {
		c.pos++
		return minRep, minRep, true, nil
	}
	if b == ',' {
		c.pos++
		if b2, ok := c.peek(); ok && b2 == '}' {
			c.pos++
			return minRep, 0, false, nil
		}
		maxRep, err := c.parseUint()
		if err != nil {
			return 0, 0, false, err
		}
		endB, ok := c.take()
		if !ok || endB != '}' {
			return 0, 0, false, errRegexInvalidQuantifier
		}
		if maxRep > maxRegexRepetition || maxRep < minRep {
			return 0, 0, false, errRegexExcessiveRepetition
		}
		return minRep, maxRep, true, nil
	}
	return 0, 0, false, errRegexInvalidQuantifier
}

func (c *regexCompiler) parseUint() (int, error) {
	start := c.pos
	val := 0
	for {
		b, ok := c.peek()
		if !ok || b < '0' || b > '9' {
			break
		}
		c.pos++
		val = val*10 + int(b-'0')
		if val > maxRegexRepetition+1 {
			return 0, errRegexExcessiveRepetition
		}
	}
	if c.pos == start {
		return 0, errRegexInvalidQuantifier
	}
	return val, nil
}

func (c *regexCompiler) applyRepetition(atomStart, atomEnd, minRep, maxRep int, hasMax, lazy bool) error {
	if hasMax && minRep == 0 && maxRep == 0 {
		c.insts = c.insts[:atomStart]
		return nil
	}
	if !hasMax && minRep == 0 {
		return c.applyStar(atomStart, lazy)
	}
	if !hasMax && minRep == 1 {
		return c.applyPlus(atomStart, lazy)
	}
	if hasMax && minRep == 0 && maxRep == 1 {
		return c.applyQuestion(atomStart, lazy)
	}
	if hasMax && minRep == 1 && maxRep == 1 {
		return nil
	}
	if hasMax && minRep == 0 {
		if err := c.applyQuestion(atomStart, lazy); err != nil {
			return err
		}
		optEnd := len(c.insts)
		for i := 1; i < maxRep; i++ {
			if _, err := c.cloneRange(atomStart, optEnd); err != nil {
				return err
			}
		}
		return nil
	}
	if !hasMax {
		lastStart := atomStart
		for i := 1; i < minRep; i++ {
			var err error
			lastStart, err = c.cloneRange(atomStart, atomEnd)
			if err != nil {
				return err
			}
		}
		return c.applyPlus(lastStart, lazy)
	}
	for i := 1; i < minRep; i++ {
		if _, err := c.cloneRange(atomStart, atomEnd); err != nil {
			return err
		}
	}
	optCount := maxRep - minRep
	if optCount > 0 {
		firstOpt, err := c.cloneRange(atomStart, atomEnd)
		if err != nil {
			return err
		}
		if err := c.applyQuestion(firstOpt, lazy); err != nil {
			return err
		}
		firstOptEnd := len(c.insts)
		for i := 1; i < optCount; i++ {
			if _, err := c.cloneRange(firstOpt, firstOptEnd); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *regexCompiler) parseAtom(depth int) (bool, error) {
	b, ok := c.take()
	if !ok {
		return false, errRegexUnsupportedSyntax
	}
	switch b {
	case '*', '+', '?', '{', '}':
		return false, errRegexInvalidQuantifier
	case ')':
		return false, errRegexUnbalancedGroup
	case ']':
		_, err := c.emit(regexInst{op: opByte, a: ']'})
		return true, err
	case '.':
		_, err := c.emit(regexInst{op: opAny})
		return true, err
	case '^':
		_, err := c.emit(regexInst{op: opAnchorStart})
		return false, err
	case '$':
		_, err := c.emit(regexInst{op: opAnchorEnd})
		return false, err
	case '(':
		return c.parseGroup(depth)
	case '[':
		if err := c.parseCharClass(); err != nil {
			return false, err
		}
		return true, nil
	case '\\':
		return c.parseEscape()
	default:
		ci := uint16(0)
		a := b
		if c.caseInsensitive && isASCIIAlpha(b) {
			ci = 1
			a = asciiLowerByte(b)
		}
		_, err := c.emit(regexInst{op: opByte, a: a, b: ci})
		return true, err
	}
}

func (c *regexCompiler) parseGroup(depth int) (bool, error) {
	if depth+1 > maxRegexNestingDepth {
		return false, errRegexTooDeep
	}
	savedCI := c.caseInsensitive
	if b, ok := c.peek(); ok && b == '?' {
		c.pos++
		next, ok := c.peek()
		if !ok {
			return false, errRegexUnsupportedSyntax
		}
		switch next {
		case ':':
			c.pos++
		case '=', '!', '<':
			return false, errRegexUnsupportedLookaround
		case 'i', '-':
			enable := true
			sawFlag := false
			done := false
			for !done {
				fb, ok := c.peek()
				if !ok {
					return false, errRegexUnsupportedSyntax
				}
				switch fb {
				case 'i':
					c.pos++
					c.caseInsensitive = enable
					sawFlag = true
				case '-':
					c.pos++
					enable = false
				case ')':
					if !sawFlag {
						return false, errRegexUnsupportedSyntax
					}
					c.pos++
					return false, nil
				case ':':
					if !sawFlag {
						return false, errRegexUnsupportedSyntax
					}
					c.pos++
					done = true
				default:
					return false, errRegexUnsupportedSyntax
				}
			}
		default:
			return false, errRegexUnsupportedSyntax
		}
	}
	startInst := len(c.insts)
	if err := c.parseAlternation(depth + 1); err != nil {
		return false, err
	}
	endB, ok := c.take()
	if !ok || endB != ')' {
		return false, errRegexUnbalancedGroup
	}
	c.caseInsensitive = savedCI
	return len(c.insts) > startInst, nil
}

func (c *regexCompiler) parseCharClass() error {
	var class regexCharClass
	negated := false
	if b, ok := c.peek(); ok && b == '^' {
		c.pos++
		negated = true
	}
	first := true
	hasPrev := false
	var prevLiteral byte
	for {
		b, ok := c.take()
		if !ok {
			return errRegexUnbalancedClass
		}
		if b == ']' && !first {
			if hasPrev {
				class.setByte(prevLiteral, c.caseInsensitive)
			}
			if negated {
				class.invert()
			}
			idx, err := c.addClass(class)
			if err != nil {
				return err
			}
			_, err = c.emit(regexInst{op: opClass, a: idx})
			return err
		}
		first = false

		if b == '-' && hasPrev {
			if nextB, ok := c.peek(); !ok || nextB != ']' {
				start := prevLiteral
				hasPrev = false
				end, err := c.parseClassAtomByte()
				if err != nil {
					return err
				}
				if end < start {
					return errRegexUnbalancedClass
				}
				class.addRange(start, end, c.caseInsensitive)
				continue
			}
		}

		if hasPrev {
			class.setByte(prevLiteral, c.caseInsensitive)
			hasPrev = false
		}

		if b == '\\' {
			esc, ok := c.take()
			if !ok {
				return errRegexInvalidEscape
			}
			if class.addShorthand(esc) {
				continue
			}
			decoded, err := c.decodeEscapeByte(esc)
			if err != nil {
				return err
			}
			prevLiteral = decoded
			hasPrev = true
		} else {
			prevLiteral = b
			hasPrev = true
		}
	}
}

func (c *regexCompiler) parseClassAtomByte() (byte, error) {
	b, ok := c.take()
	if !ok {
		return 0, errRegexUnbalancedClass
	}
	if b == '\\' {
		esc, ok := c.take()
		if !ok {
			return 0, errRegexInvalidEscape
		}
		return c.decodeEscapeByte(esc)
	}
	return b, nil
}

func (c *regexCompiler) parseEscape() (bool, error) {
	esc, ok := c.take()
	if !ok {
		return false, errRegexInvalidEscape
	}
	switch {
	case esc >= '1' && esc <= '9':
		return false, errRegexUnsupportedBackref
	case esc == 'b':
		_, err := c.emit(regexInst{op: opWordBoundary})
		return false, err
	case esc == 'B':
		_, err := c.emit(regexInst{op: opNotWordBoundary})
		return false, err
	case esc == 'd' || esc == 'D' || esc == 'w' || esc == 'W' || esc == 's' || esc == 'S':
		var class regexCharClass
		class.addShorthand(esc)
		idx, err := c.addClass(class)
		if err != nil {
			return false, err
		}
		_, err = c.emit(regexInst{op: opClass, a: idx})
		return true, err
	default:
		decoded, err := c.decodeEscapeByte(esc)
		if err != nil {
			return false, err
		}
		ci := uint16(0)
		a := decoded
		if c.caseInsensitive && isASCIIAlpha(decoded) {
			ci = 1
			a = asciiLowerByte(decoded)
		}
		_, err = c.emit(regexInst{op: opByte, a: a, b: ci})
		return true, err
	}
}

func (c *regexCompiler) decodeEscapeByte(esc byte) (byte, error) {
	switch esc {
	case 't':
		return '\t', nil
	case 'r':
		return '\r', nil
	case 'n':
		return '\n', nil
	case 'f':
		return 0x0c, nil
	case 'v':
		return 0x0b, nil
	case 'x':
		hiB, ok1 := c.take()
		loB, ok2 := c.take()
		if !ok1 || !ok2 {
			return 0, errRegexInvalidEscape
		}
		hi, okH := hexNibble(hiB)
		lo, okL := hexNibble(loB)
		if !okH || !okL {
			return 0, errRegexInvalidEscape
		}
		return (hi << 4) | lo, nil
	case '.', '\\', '+', '*', '?', '(', ')', '[', ']', '{', '}', '|',
		'^', '$', '/', '-', ':', ';', ',', '!', '=', '<', '>', '_',
		'"', '\'', '`', '@', '#', '%', '&', '~', ' ':
		return esc, nil
	default:
		return 0, errRegexInvalidEscape
	}
}

func (r *safeRegex) findFirst(haystack []byte) (int, int, bool) {
	insts := r.insts
	if len(insts) == 0 || len(insts) > maxRegexStates {
		return 0, 0, false
	}
	var curr [4]uint64
	var currStarts, nextStarts [maxRegexStates]uint32
	for i := range currStarts {
		currStarts[i] = ^uint32(0)
		nextStarts[i] = ^uint32(0)
	}
	var stack [maxRegexStates]uint8
	found := false
	bestStart, bestEnd := 0, 0

	for pos := 0; pos <= len(haystack); pos++ {
		allowNewStart := !found || pos <= bestStart
		if allowNewStart && (pos == 0 || !r.startAnchored) {
			addEpsilonClosureWithStart(insts, haystack, pos, 0, uint32(pos), &curr, &currStarts, &stack)
		}
		if (curr[0] | curr[1] | curr[2] | curr[3]) == 0 {
			if found || r.startAnchored {
				return bestStart, bestEnd, found
			}
		}
		for wordIdx, word := range curr {
			for w := word; w != 0; w &= w - 1 {
				bit := bits.TrailingZeros64(w)
				pc := (wordIdx << 6) | bit
				if pc < len(insts) && insts[pc].op == opMatch {
					s := int(currStarts[pc])
					if !found || s < bestStart || (s == bestStart && pos > bestEnd) {
						found = true
						bestStart = s
						bestEnd = pos
					}
				}
			}
		}
		if pos == len(haystack) {
			break
		}
		b := haystack[pos]
		var next [4]uint64
		anyNext := false
		for wordIdx, word := range curr {
			for w := word; w != 0; w &= w - 1 {
				bit := bits.TrailingZeros64(w)
				pc := (wordIdx << 6) | bit
				if pc >= len(insts) {
					continue
				}
				threadStart := currStarts[pc]
				if found && int(threadStart) > bestStart {
					continue
				}
				if instMatchesByte(insts[pc], r.classes, b) && pc+1 < len(insts) {
					addEpsilonClosureWithStart(insts, haystack, pos+1, uint8(pc+1), threadStart, &next, &nextStarts, &stack)
					anyNext = true
				}
			}
		}
		curr = next
		currStarts = nextStarts
		if !anyNext && found {
			return bestStart, bestEnd, true
		}
	}
	return bestStart, bestEnd, found
}

func instMatchesByte(inst regexInst, classes []regexCharClass, b byte) bool {
	switch inst.op {
	case opByte:
		if inst.b == 1 {
			return asciiLowerByte(b) == inst.a
		}
		return b == inst.a
	case opAny:
		return b != '\n'
	case opClass:
		if int(inst.a) < len(classes) {
			return classes[inst.a].contains(b)
		}
		return false
	default:
		return false
	}
}

func isWordByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

func atWordBoundary(haystack []byte, pos int) bool {
	left := pos > 0 && isWordByte(haystack[pos-1])
	right := pos < len(haystack) && isWordByte(haystack[pos])
	return left != right
}

func bitIsSet4(set *[4]uint64, pc int) bool {
	return ((set[pc>>6] >> (pc & 63)) & 1) != 0
}

func bitSet4(set *[4]uint64, pc int) {
	set[pc>>6] |= 1 << (pc & 63)
}

func addEpsilonClosureWithStart(
	insts []regexInst,
	haystack []byte,
	pos int,
	startPC uint8,
	threadStart uint32,
	out *[4]uint64,
	outStarts *[maxRegexStates]uint32,
	stack *[maxRegexStates]uint8,
) {
	startIdx := int(startPC)
	if startIdx >= len(insts) {
		return
	}
	var visited [4]uint64
	bitSet4(&visited, startIdx)
	stack[0] = startPC
	sp := 1
	for sp > 0 {
		sp--
		pc := int(stack[sp])
		if pc >= len(insts) {
			continue
		}
		inst := insts[pc]
		switch inst.op {
		case opJump:
			target := int(inst.b)
			if target < len(insts) && !bitIsSet4(&visited, target) {
				bitSet4(&visited, target)
				if sp < maxRegexStates {
					stack[sp] = uint8(target)
					sp++
				}
			}
		case opSplit:
			t2 := int(inst.b)
			t1 := int(inst.a)
			if t2 < len(insts) && !bitIsSet4(&visited, t2) {
				bitSet4(&visited, t2)
				if sp < maxRegexStates {
					stack[sp] = uint8(t2)
					sp++
				}
			}
			if t1 < len(insts) && !bitIsSet4(&visited, t1) {
				bitSet4(&visited, t1)
				if sp < maxRegexStates {
					stack[sp] = uint8(t1)
					sp++
				}
			}
		case opAnchorStart:
			nextPC := pc + 1
			if pos == 0 && nextPC < len(insts) && !bitIsSet4(&visited, nextPC) {
				bitSet4(&visited, nextPC)
				if sp < maxRegexStates {
					stack[sp] = uint8(nextPC)
					sp++
				}
			}
		case opAnchorEnd:
			nextPC := pc + 1
			if pos == len(haystack) && nextPC < len(insts) && !bitIsSet4(&visited, nextPC) {
				bitSet4(&visited, nextPC)
				if sp < maxRegexStates {
					stack[sp] = uint8(nextPC)
					sp++
				}
			}
		case opWordBoundary:
			nextPC := pc + 1
			if atWordBoundary(haystack, pos) && nextPC < len(insts) && !bitIsSet4(&visited, nextPC) {
				bitSet4(&visited, nextPC)
				if sp < maxRegexStates {
					stack[sp] = uint8(nextPC)
					sp++
				}
			}
		case opNotWordBoundary:
			nextPC := pc + 1
			if !atWordBoundary(haystack, pos) && nextPC < len(insts) && !bitIsSet4(&visited, nextPC) {
				bitSet4(&visited, nextPC)
				if sp < maxRegexStates {
					stack[sp] = uint8(nextPC)
					sp++
				}
			}
		case opByte, opAny, opClass, opMatch:
			if !bitIsSet4(out, pc) {
				bitSet4(out, pc)
				outStarts[pc] = threadStart
			} else if threadStart < outStarts[pc] {
				outStarts[pc] = threadStart
			}
		}
	}
}

// ValidateSafeRegex validates a regex string against the linear-time Thompson NFA rules.
func ValidateSafeRegex(pattern string) error {
	_, err := compileSafeRegex([]byte(pattern))
	return err
}

// ============================================================================
// Bounded Multi-Layer Request Normalizer (1:1 mirror of src/normalize.rs)
// ============================================================================

type normalizeOptions struct {
	maxURLPasses          int
	plusToSpace           bool
	decodeHTMLEntities    bool
	stripSQLComments      bool
	normalizeBackslashes  bool
	collapseWhitespace    bool
	preserveNewlines      bool
	collapsePathDots      bool
	resolveParentSegments bool
}

var (
	normOptQuery = normalizeOptions{
		maxURLPasses:       2,
		plusToSpace:        true,
		decodeHTMLEntities: true,
		stripSQLComments:   true,
		collapseWhitespace: true,
	}
	normOptBody    = normOptQuery
	normOptHeaders = normalizeOptions{
		maxURLPasses:       2,
		decodeHTMLEntities: true,
		collapseWhitespace: true,
		preserveNewlines:   true,
	}
	normOptHeaderValue = normalizeOptions{
		maxURLPasses:       2,
		decodeHTMLEntities: true,
		collapseWhitespace: true,
		preserveNewlines:   false,
	}
	normOptPathDecoded = normalizeOptions{
		maxURLPasses:         2,
		normalizeBackslashes: true,
		collapsePathDots:     true,
	}
	normOptPathCanonical = normalizeOptions{
		maxURLPasses:          2,
		normalizeBackslashes:  true,
		collapsePathDots:      true,
		resolveParentSegments: true,
	}
)

type normalizeResult struct {
	bytes           []byte
	truncated       bool
	urlDecodePasses int
	hadNullByte     bool
	hadTraversal    bool
}

func normalizeBytes(input []byte, maxCap int, opts normalizeOptions) normalizeResult {
	var res normalizeResult
	if len(input) == 0 || maxCap <= 0 {
		res.truncated = len(input) > 0
		return res
	}
	copyLen := len(input)
	if copyLen > maxCap {
		copyLen = maxCap
		res.truncated = true
	}
	buf := make([]byte, copyLen)
	copy(buf, input[:copyLen])

	maxPasses := opts.maxURLPasses
	if maxPasses > 2 {
		maxPasses = 2
	}
	for pass := 0; pass < maxPasses; pass++ {
		var changed bool
		buf, changed = urlDecodeInPlace(buf, opts.plusToSpace && pass == 0)
		if changed {
			res.urlDecodePasses++
		} else {
			break
		}
	}

	if opts.decodeHTMLEntities {
		var sawNull bool
		buf, sawNull = decodeHTMLEntitiesInPlace(buf)
		if sawNull {
			res.hadNullByte = true
		}
	}

	if opts.stripSQLComments {
		buf = stripSQLCommentsInPlace(buf)
	}

	var sawNull bool
	buf, sawNull = foldAndCleanInPlace(buf, opts.normalizeBackslashes, opts.collapseWhitespace, opts.preserveNewlines)
	if sawNull {
		res.hadNullByte = true
	}

	if opts.collapsePathDots || opts.resolveParentSegments {
		var hadTrav bool
		buf, hadTrav = normalizePathSegmentsInPlace(buf, opts.resolveParentSegments)
		res.hadTraversal = hadTrav
	}

	res.bytes = buf
	return res
}

func urlDecodeInPlace(buf []byte, plusToSpace bool) ([]byte, bool) {
	read, write := 0, 0
	changed := false
	for read < len(buf) {
		b := buf[read]
		if b == '%' && read+2 < len(buf) {
			hi, ok1 := hexNibble(buf[read+1])
			lo, ok2 := hexNibble(buf[read+2])
			if ok1 && ok2 {
				buf[write] = (hi << 4) | lo
				write++
				read += 3
				changed = true
				continue
			}
		} else if plusToSpace && b == '+' {
			buf[write] = ' '
			write++
			read++
			continue
		}
		buf[write] = b
		write++
		read++
	}
	return buf[:write], changed
}

func decodeHTMLEntitiesInPlace(buf []byte) ([]byte, bool) {
	if bytes.IndexByte(buf, '&') < 0 {
		return buf, false
	}
	read, write := 0, 0
	sawNull := false
	for read < len(buf) {
		b := buf[read]
		if b == '&' {
			if decoded, consumed, ok := parseHTMLEntity(buf[read:]); ok {
				if decoded == 0 {
					sawNull = true
				} else {
					var tmp [4]byte
					encLen := encodeCodepoint(decoded, &tmp)
					if write+encLen <= read+consumed {
						copy(buf[write:write+encLen], tmp[:encLen])
						write += encLen
					}
				}
				read += consumed
				continue
			}
		}
		buf[write] = b
		write++
		read++
	}
	return buf[:write], sawNull
}

func parseHTMLEntity(slice []byte) (uint32, int, bool) {
	if len(slice) < 4 || slice[0] != '&' {
		return 0, 0, false
	}
	scanEnd := len(slice)
	if scanEnd > 12 {
		scanEnd = 12
	}
	semi := -1
	for i := 1; i < scanEnd; i++ {
		b := slice[i]
		if b == ';' {
			semi = i
			break
		}
		if b == '&' || isASCIIWS(b) {
			return 0, 0, false
		}
	}
	if semi <= 1 {
		return 0, 0, false
	}
	body := slice[1:semi]
	consumed := semi + 1
	if body[0] == '#' {
		if len(body) < 2 {
			return 0, 0, false
		}
		if body[1] == 'x' || body[1] == 'X' {
			digits := body[2:]
			if len(digits) == 0 || len(digits) > 6 {
				return 0, 0, false
			}
			var val uint32
			for _, d := range digits {
				h, ok := hexNibble(d)
				if !ok {
					return 0, 0, false
				}
				val = (val << 4) | uint32(h)
			}
			if val > 0x10FFFF {
				return 0, 0, false
			}
			return val, consumed, true
		}
		digits := body[1:]
		if len(digits) == 0 || len(digits) > 7 {
			return 0, 0, false
		}
		var val uint32
		for _, d := range digits {
			if d < '0' || d > '9' {
				return 0, 0, false
			}
			val = val*10 + uint32(d-'0')
		}
		if val > 0x10FFFF {
			return 0, 0, false
		}
		return val, consumed, true
	}
	if ch, ok := matchNamedEntity(body); ok {
		return uint32(ch), consumed, true
	}
	return 0, 0, false
}

func matchNamedEntity(name []byte) (byte, bool) {
	if len(name) > 10 {
		return 0, false
	}
	var lower [10]byte
	for i, b := range name {
		lower[i] = asciiLowerByte(b)
	}
	switch string(lower[:len(name)]) {
	case "lt":
		return '<', true
	case "gt":
		return '>', true
	case "quot":
		return '"', true
	case "apos":
		return '\'', true
	case "amp":
		return '&', true
	case "sol":
		return '/', true
	case "bsol":
		return '\\', true
	case "colon":
		return ':', true
	case "semi":
		return ';', true
	case "lpar":
		return '(', true
	case "rpar":
		return ')', true
	case "nbsp", "tab", "newline":
		return ' ', true
	default:
		return 0, false
	}
}

func encodeCodepoint(cp uint32, out *[4]byte) int {
	switch {
	case cp <= 0x7F:
		out[0] = byte(cp)
		return 1
	case cp <= 0x7FF:
		out[0] = 0xC0 | byte(cp>>6)
		out[1] = 0x80 | byte(cp&0x3F)
		return 2
	case (cp >= 0xD800 && cp <= 0xDFFF) || cp > 0x10FFFF:
		out[0] = ' '
		return 1
	case cp <= 0xFFFF:
		out[0] = 0xE0 | byte(cp>>12)
		out[1] = 0x80 | byte((cp>>6)&0x3F)
		out[2] = 0x80 | byte(cp&0x3F)
		return 3
	default:
		out[0] = 0xF0 | byte(cp>>18)
		out[1] = 0x80 | byte((cp>>12)&0x3F)
		out[2] = 0x80 | byte((cp>>6)&0x3F)
		out[3] = 0x80 | byte(cp&0x3F)
		return 4
	}
}

func stripSQLCommentsInPlace(buf []byte) []byte {
	n := len(buf)
	if n < 4 {
		return buf
	}
	hasComment := false
	for i := 0; i+1 < n; i++ {
		if buf[i] == '/' && buf[i+1] == '*' {
			hasComment = true
			break
		}
	}
	if !hasComment {
		return buf
	}
	read, write := 0, 0
	for read < n {
		if read+1 < n && buf[read] == '/' && buf[read+1] == '*' {
			closePos := -1
			for j := read + 2; j+1 < n; j++ {
				if buf[j] == '*' && buf[j+1] == '/' {
					closePos = j
					break
				}
			}
			if closePos >= 0 {
				innerStart := read + 2
				if innerStart < closePos && buf[innerStart] == '!' {
					tokStart := innerStart + 1
					for tokStart < closePos && buf[tokStart] >= '0' && buf[tokStart] <= '9' {
						tokStart++
					}
					buf[write] = ' '
					write++
					for k := tokStart; k < closePos; k++ {
						buf[write] = buf[k]
						write++
					}
					buf[write] = ' '
					write++
				} else {
					buf[write] = ' '
					write++
				}
				read = closePos + 2
				continue
			}
			for read < n {
				buf[write] = buf[read]
				write++
				read++
			}
			break
		}
		buf[write] = buf[read]
		write++
		read++
	}
	return buf[:write]
}

func foldAndCleanInPlace(buf []byte, normBackslash, collapseWS, preserveNewlines bool) ([]byte, bool) {
	read, write := 0, 0
	sawNull := false
	prevSpace := false
	for read < len(buf) {
		b := buf[read]
		read++
		if b == 0 {
			sawNull = true
			continue
		}
		if normBackslash && b == '\\' {
			b = '/'
		} else {
			b = asciiLowerByte(b)
		}
		if collapseWS {
			if preserveNewlines && b == '\n' {
				buf[write] = '\n'
				write++
				prevSpace = false
				continue
			}
			if isASCIIWS(b) {
				if !prevSpace {
					buf[write] = ' '
					write++
					prevSpace = true
				}
				continue
			}
			prevSpace = false
		}
		buf[write] = b
		write++
	}
	return buf[:write], sawNull
}

func normalizePathSegmentsInPlace(buf []byte, resolveParent bool) ([]byte, bool) {
	n := len(buf)
	if n == 0 {
		return buf, false
	}
	leadingSlash := buf[0] == '/'
	trailingSlash := n > 1 && buf[n-1] == '/'
	rootLen := 0
	write := 0
	if leadingSlash {
		rootLen = 1
		buf[0] = '/'
		write = 1
	}
	hadTraversal := false
	read := rootLen
	for read < n {
		for read < n && buf[read] == '/' {
			read++
		}
		if read >= n {
			break
		}
		segStart := read
		for read < n && buf[read] != '/' {
			read++
		}
		segLen := read - segStart
		if segLen == 1 && buf[segStart] == '.' {
			continue
		}
		if segLen == 2 && buf[segStart] == '.' && buf[segStart+1] == '.' {
			hadTraversal = true
			if resolveParent {
				if write > rootLen {
					pos := write
					for pos > rootLen {
						pos--
						if buf[pos] == '/' {
							break
						}
					}
					write = pos
				}
				continue
			}
		}
		if write > rootLen {
			buf[write] = '/'
			write++
		}
		for k := 0; k < segLen; k++ {
			buf[write] = buf[segStart+k]
			write++
		}
	}
	if trailingSlash && write > 0 && buf[write-1] != '/' && write < n {
		buf[write] = '/'
		write++
	}
	if write == 0 && leadingSlash {
		buf[0] = '/'
		write = 1
	}
	return buf[:write], hadTraversal
}

// ============================================================================
// CIDR & Glob Helpers (1:1 mirror of src/index.rs)
// ============================================================================

func parseCIDRPrefix(raw string) (netip.Prefix, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return netip.Prefix{}, errors.New("empty CIDR")
	}
	if strings.Contains(trimmed, "%") {
		return netip.Prefix{}, errors.New("IPv6 zone IDs are not supported")
	}
	if strings.Contains(trimmed, "/") {
		p, err := netip.ParsePrefix(trimmed)
		if err != nil {
			return netip.Prefix{}, err
		}
		if p.Addr().Zone() != "" {
			return netip.Prefix{}, errors.New("IPv6 zone IDs are not supported")
		}
		return p.Masked(), nil
	}
	addr, err := netip.ParseAddr(trimmed)
	if err != nil {
		return netip.Prefix{}, err
	}
	if addr.Zone() != "" {
		return netip.Prefix{}, errors.New("IPv6 zone IDs are not supported")
	}
	return netip.PrefixFrom(addr, addr.BitLen()), nil
}

func matchCIDR(cidrStr, ipRaw string) bool {
	prefix, err := parseCIDRPrefix(cidrStr)
	if err != nil {
		return false
	}
	stripped := stripIPPort(strings.TrimSpace(ipRaw))
	if strings.Contains(stripped, "%") {
		return false
	}
	addr, err := netip.ParseAddr(stripped)
	if err != nil || addr.Zone() != "" {
		return false
	}
	if prefix.Addr().Is4() && addr.Is4In6() {
		addr = addr.Unmap()
	}
	return prefix.Contains(addr)
}

func stripIPPort(raw string) string {
	if strings.HasPrefix(raw, "[") {
		if idx := strings.IndexByte(raw, ']'); idx > 0 {
			return raw[1:idx]
		}
	}
	if strings.Count(raw, ":") == 1 {
		if idx := strings.LastIndexByte(raw, ':'); idx > 0 {
			return raw[:idx]
		}
	}
	return raw
}

func globMatchASCII(pattern, text []byte) bool {
	p, t := 0, 0
	starP, starT := -1, 0
	for t < len(text) {
		if p < len(pattern) && pattern[p] == '*' {
			starP = p
			starT = t
			p++
		} else if p < len(pattern) && (pattern[p] == '?' || asciiLowerByte(pattern[p]) == asciiLowerByte(text[t])) {
			p++
			t++
		} else if starP >= 0 {
			p = starP + 1
			starT++
			t = starT
		} else {
			return false
		}
	}
	for p < len(pattern) && pattern[p] == '*' {
		p++
	}
	return p == len(pattern)
}

// ============================================================================
// Sample Redaction (1:1 mirror of sanitize_sample in src/engine.rs)
// ============================================================================

func isSensitiveHeaderName(name []byte) bool {
	return bytes.EqualFold(name, []byte("authorization")) ||
		bytes.EqualFold(name, []byte("proxy-authorization")) ||
		bytes.EqualFold(name, []byte("cookie")) ||
		bytes.EqualFold(name, []byte("set-cookie")) ||
		bytes.EqualFold(name, []byte("x-api-key")) ||
		bytes.EqualFold(name, []byte("x-auth-token")) ||
		bytes.EqualFold(name, []byte("x-access-token")) ||
		bytes.EqualFold(name, []byte("x-csrf-token"))
}

func isWindowDelimiter(b byte) bool {
	switch b {
	case '&', ';', ',', '{', '}', '\n', '\r':
		return true
	default:
		return false
	}
}

func sanitizeSample(haystack []byte, matchStart, matchEnd int, isHeadersBlock bool) string {
	if len(haystack) == 0 {
		return ""
	}
	if matchStart < 0 {
		matchStart = 0
	}
	if matchStart > len(haystack) {
		matchStart = len(haystack)
	}
	if matchEnd < matchStart {
		matchEnd = matchStart
	}
	if matchEnd > len(haystack) {
		matchEnd = len(haystack)
	}
	var redacted []byte
	var targetOffset int
	if isHeadersBlock {
		redacted, targetOffset = extractSanitizedHeaderWindow(haystack, matchStart)
	} else {
		baseStart := max(0, matchStart-96)
		floorStart := max(0, matchStart-160)
		scanStart := baseStart
		for scanStart > floorStart {
			if isWindowDelimiter(haystack[scanStart-1]) {
				break
			}
			scanStart--
		}
		if scanStart > 0 && !isWindowDelimiter(haystack[scanStart-1]) {
			fwd := scanStart
			for fwd < matchStart {
				if isWindowDelimiter(haystack[fwd]) {
					scanStart = fwd + 1
					break
				}
				fwd++
			}
			if fwd >= matchStart {
				scanStart = matchStart
			}
		}
		baseEnd := min(len(haystack), max(matchEnd+96, scanStart+256))
		ceilEnd := min(len(haystack), scanStart+448)
		scanEnd := baseEnd
		for scanEnd < ceilEnd {
			if isWindowDelimiter(haystack[scanEnd]) {
				break
			}
			scanEnd++
		}
		rawWindow := haystack[scanStart:scanEnd]
		relMatch := max(0, matchStart-scanStart)
		redacted, targetOffset = redactSecrets(rawWindow, relMatch, 512)
	}

	finalSlice := redacted
	if len(redacted) > 160 {
		start := max(0, targetOffset-48)
		if start+160 > len(redacted) {
			start = max(0, len(redacted)-160)
		}
		for start < len(redacted) && (redacted[start]&0xC0) == 0x80 {
			start++
		}
		end := min(len(redacted), start+160)
		finalSlice = redacted[start:end]
	}

	out := make([]byte, len(finalSlice))
	for i, b := range finalSlice {
		if b < 0x20 || b == 0x7f {
			out[i] = ' '
		} else {
			out[i] = b
		}
	}
	for len(out) > 0 && !utf8.Valid(out) {
		out = out[:len(out)-1]
	}
	return string(out)
}

func redactNormalizedPreview(raw []byte, isHeaders bool) string {
	if len(raw) == 0 {
		return ""
	}
	const maxPreview = 4096
	if isHeaders {
		lines := bytes.Split(raw, []byte{'\n'})
		var b strings.Builder
		for i, line := range lines {
			if i > 0 {
				b.WriteByte('\n')
			}
			if colon := bytes.IndexByte(line, ':'); colon >= 0 {
				hname := trimHWSBytes(line[:colon])
				if isSensitiveHeaderName(hname) {
					b.Write(hname)
					b.WriteString(": [REDACTED]")
					continue
				}
			}
			redacted, _ := redactSecrets(line, 0, maxPreview)
			b.Write(redacted)
			if b.Len() >= maxPreview {
				break
			}
		}
		out := b.String()
		if len(out) > maxPreview {
			out = out[:maxPreview]
		}
		return out
	}
	redacted, _ := redactSecrets(raw, 0, maxPreview)
	return string(redacted)
}

func extractSanitizedHeaderWindow(headers []byte, matchOffset int) ([]byte, int) {
	clamped := min(max(0, matchOffset), len(headers))
	lineStart := clamped
	for lineStart > 0 && headers[lineStart-1] != '\n' {
		lineStart--
	}
	lineEnd := clamped
	for lineEnd < len(headers) && headers[lineEnd] != '\n' {
		lineEnd++
	}
	line := headers[lineStart:lineEnd]
	if len(line) > 0 && line[len(line)-1] == '\r' {
		line = line[:len(line)-1]
	}
	if colon := bytes.IndexByte(line, ':'); colon >= 0 {
		hname := trimHWSBytes(line[:colon])
		if isSensitiveHeaderName(hname) {
			out := make([]byte, 0, len(hname)+12)
			out = append(out, hname...)
			out = append(out, []byte(": [REDACTED]")...)
			if len(out) > 512 {
				out = out[:512]
			}
			return out, 0
		}
	}
	relMatch := max(0, clamped-lineStart)
	return redactSecrets(line, relMatch, 512)
}

func redactSecrets(input []byte, trackOffset, maxOut int) ([]byte, int) {
	out := make([]byte, 0, min(len(input)+32, maxOut))
	r := 0
	tracked := 0
	trackedSet := false

	appendBounded := func(src []byte) {
		rem := maxOut - len(out)
		if rem <= 0 {
			return
		}
		if len(src) > rem {
			src = src[:rem]
		}
		out = append(out, src...)
	}

	for r < len(input) && len(out) < maxOut {
		if !trackedSet && r >= trackOffset {
			tracked = len(out)
			trackedSet = true
		}
		rem := input[r:]

		if atTokenBoundary(input, r) {
			if prefixLen, ok := matchAuthSchemePrefix(rem); ok {
				appendBounded(rem[:prefixLen])
				r += prefixLen
				appendBounded([]byte("[REDACTED]"))
				for r < len(input) && !isUnquotedValueEnd(input[r]) {
					r++
				}
				continue
			}
		}

		if atTokenBoundary(input, r) {
			if jwtLen, ok := matchJWTSpan(rem); ok {
				appendBounded([]byte("[REDACTED]"))
				r += jwtLen
				continue
			}
		}

		if atKeyBoundary(input, r) {
			if sepEnd, ok := matchSecretKeyPrefix(rem); ok {
				appendBounded(rem[:sepEnd])
				r += sepEnd
				for r < len(input) && (input[r] == ' ' || input[r] == '\t') {
					appendBounded(input[r : r+1])
					r++
				}
				if r < len(input) && (input[r] == '"' || input[r] == '\'') {
					quote := input[r]
					appendBounded([]byte{quote})
					r++
					appendBounded([]byte("[REDACTED]"))
					for r < len(input) {
						c := input[r]
						if c == '\\' {
							r = min(len(input), r+2)
							continue
						}
						if c == quote {
							appendBounded([]byte{quote})
							r++
							break
						}
						r++
					}
				} else {
					appendBounded([]byte("[REDACTED]"))
					for r < len(input) && !isUnquotedValueEnd(input[r]) {
						r++
					}
				}
				continue
			}
		}

		appendBounded(input[r : r+1])
		r++
	}
	if !trackedSet {
		tracked = len(out)
	}
	return out, tracked
}

func atTokenBoundary(input []byte, pos int) bool {
	if pos == 0 {
		return true
	}
	b := input[pos-1]
	return !isWordByte(b)
}

func atKeyBoundary(input []byte, pos int) bool {
	if pos == 0 {
		return true
	}
	switch input[pos-1] {
	case '&', ';', ',', '{', '[', '(', '?', ' ', '\t', '\n', '\r', '"', '\'':
		return true
	default:
		return false
	}
}

func isUnquotedValueEnd(b byte) bool {
	switch b {
	case '&', ';', ',', '}', ']', ')', '"', '\'', ' ', '\t', '\n', '\r':
		return true
	default:
		return false
	}
}

func matchAuthSchemePrefix(rem []byte) (int, bool) {
	schemeLen := 0
	if len(rem) >= 6 && bytes.EqualFold(rem[:6], []byte("bearer")) {
		schemeLen = 6
	} else if len(rem) >= 5 && bytes.EqualFold(rem[:5], []byte("basic")) {
		schemeLen = 5
	} else {
		return 0, false
	}
	after := rem[schemeLen:]
	if len(after) >= 3 && (bytes.EqualFold(after[:3], []byte("%20")) || bytes.EqualFold(after[:3], []byte("%09"))) {
		end := schemeLen + 3
		for end+3 <= len(rem) && bytes.EqualFold(rem[end:end+3], []byte("%20")) {
			end += 3
		}
		if end < len(rem) && !isUnquotedValueEnd(rem[end]) {
			return end, true
		}
		return 0, false
	}
	if len(after) > 0 {
		switch after[0] {
		case ' ', '+', ':', '=', '\t':
			end := schemeLen + 1
			for end < len(rem) && (rem[end] == ' ' || rem[end] == '\t') {
				end++
			}
			if end < len(rem) && !isUnquotedValueEnd(rem[end]) {
				return end, true
			}
		}
	}
	return 0, false
}

func matchJWTSpan(rem []byte) (int, bool) {
	if len(rem) < 3 || !bytes.EqualFold(rem[:3], []byte("eyj")) {
		return 0, false
	}
	i := 3
	dots := 0
	for i < len(rem) {
		b := rem[i]
		if b == '.' {
			dots++
			i++
		} else if isWordByte(b) || b == '-' {
			i++
		} else {
			break
		}
	}
	if dots >= 1 && i >= 12 {
		return i, true
	}
	return 0, false
}

func matchSecretKeyPrefix(rem []byte) (int, bool) {
	pos := 0
	var openQuote byte
	if len(rem) > 0 && (rem[0] == '"' || rem[0] == '\'') {
		openQuote = rem[0]
		pos = 1
	}
	keyStart := pos
	keyEnd := pos
	for keyEnd < len(rem) && (keyEnd-keyStart) < 48 {
		b := rem[keyEnd]
		if isWordByte(b) || b == '-' || b == '.' {
			keyEnd++
		} else {
			break
		}
	}
	if keyEnd == keyStart {
		return 0, false
	}
	if !isSecretKeyName(rem[keyStart:keyEnd]) {
		return 0, false
	}
	pos = keyEnd
	if openQuote != 0 {
		if pos >= len(rem) || rem[pos] != openQuote {
			return 0, false
		}
		pos++
	} else if pos < len(rem) && (rem[pos] == '"' || rem[pos] == '\'') {
		pos++
	}
	for pos < len(rem) && (rem[pos] == ' ' || rem[pos] == '\t') {
		pos++
	}
	if pos < len(rem) && (rem[pos] == '=' || rem[pos] == ':') {
		return pos + 1, true
	}
	return 0, false
}

var substringSecrets = [][]byte{
	[]byte("password"),
	[]byte("passwd"),
	[]byte("passphrase"),
	[]byte("secret"),
	[]byte("token"),
	[]byte("apikey"),
	[]byte("privatekey"),
	[]byte("sessionid"),
	[]byte("sessid"),
	[]byte("authorization"),
	[]byte("cookie"),
	[]byte("credential"),
}

func isSecretKeyName(key []byte) bool {
	n := min(len(key), 48)
	var lower [48]byte
	for i := 0; i < n; i++ {
		lower[i] = asciiLowerByte(key[i])
	}
	lowerSlice := lower[:n]
	for _, kw := range substringSecrets {
		if bytes.Contains(lowerSlice, kw) {
			return true
		}
	}
	sawKey := false
	sawQual := false
	start := 0
	for start < len(key) {
		end := start
		for end < len(key) && key[end] != '_' && key[end] != '-' && key[end] != '.' {
			end++
		}
		seg := key[start:end]
		if len(seg) > 0 {
			if bytes.EqualFold(seg, []byte("pwd")) ||
				bytes.EqualFold(seg, []byte("sid")) ||
				bytes.EqualFold(seg, []byte("session")) ||
				bytes.EqualFold(seg, []byte("jwt")) ||
				bytes.EqualFold(seg, []byte("bearer")) ||
				bytes.EqualFold(seg, []byte("csrf")) ||
				bytes.EqualFold(seg, []byte("xsrf")) {
				return true
			}
			if bytes.EqualFold(seg, []byte("key")) {
				sawKey = true
			}
			if bytes.EqualFold(seg, []byte("api")) ||
				bytes.EqualFold(seg, []byte("auth")) ||
				bytes.EqualFold(seg, []byte("access")) ||
				bytes.EqualFold(seg, []byte("private")) ||
				bytes.EqualFold(seg, []byte("signing")) ||
				bytes.EqualFold(seg, []byte("client")) {
				sawQual = true
			}
		}
		if end < len(key) {
			start = end + 1
		} else {
			start = end
		}
	}
	return sawKey && sawQual
}

// ============================================================================
// Pure Go Dry-Run Request Simulator (1:1 mirror of src/engine.rs)
// ============================================================================

type SimulateHeaders string

func (h *SimulateHeaders) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*h = ""
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		*h = SimulateHeaders(s)
		return nil
	}
	if trimmed[0] == '{' {
		var m map[string]string
		if err := json.Unmarshal(trimmed, &m); err != nil {
			return err
		}
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var b strings.Builder
		for i, k := range keys {
			if i > 0 {
				b.WriteByte('\n')
			}
			b.WriteString(k)
			b.WriteString(": ")
			b.WriteString(m[k])
		}
		*h = SimulateHeaders(b.String())
		return nil
	}
	if trimmed[0] == '[' {
		var pairs []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		}
		if err := json.Unmarshal(trimmed, &pairs); err != nil {
			return err
		}
		var b strings.Builder
		for i, p := range pairs {
			if i > 0 {
				b.WriteByte('\n')
			}
			b.WriteString(p.Name)
			b.WriteString(": ")
			b.WriteString(p.Value)
		}
		*h = SimulateHeaders(b.String())
		return nil
	}
	return errors.New("headers must be a string, object, or name/value array")
}

type SimulateRequest struct {
	AgentID         string          `json:"agent_id,omitempty"`
	Method          string          `json:"method,omitempty"`
	Host            string          `json:"host,omitempty"`
	Path            string          `json:"path,omitempty"`
	Query           string          `json:"query,omitempty"`
	Headers         SimulateHeaders `json:"headers,omitempty"`
	Body            string          `json:"body,omitempty"`
	BodyTruncated   bool            `json:"body_truncated,omitempty"`
	BodyUnavailable bool            `json:"body_unavailable,omitempty"`
	SourceIP        string          `json:"source_ip,omitempty"`
	EntryID         string          `json:"entry_id,omitempty"`
	OverlayOverride *EntryOverlay   `json:"overlay_override,omitempty"`
}

type SimulatedRuleMatch struct {
	RuleID        string `json:"rule_id"`
	Source        string `json:"source"` // "managed" | "custom"
	Category      string `json:"category"`
	Target        string `json:"target"`
	Score         int    `json:"score"`
	Action        string `json:"action"`
	MatchedSample string `json:"matched_sample,omitempty"`
	Excluded      bool   `json:"excluded,omitempty"`
	Skipped       bool   `json:"skipped,omitempty"`
	ExcludedBy    string `json:"excluded_by,omitempty"`
}

type SimulatedExclusionHit struct {
	ExclusionID   string `json:"exclusion_id,omitempty"`
	Scope         string `json:"scope"` // "global" | "overlay" | "allow_skip"
	RuleID        string `json:"rule_id,omitempty"`
	RuleGroup     string `json:"rule_group,omitempty"`
	Path          string `json:"path,omitempty"`
	PathPrefix    string `json:"path_prefix,omitempty"`
	MatchedRuleID string `json:"matched_rule_id"`
}

type SimulatedNormalizedViews struct {
	PathDecoded   string `json:"path_decoded"`
	PathCanonical string `json:"path_canonical"`
	Query         string `json:"query"`
	Headers       string `json:"headers"`
	Body          string `json:"body"`
}

type SimulateResponse struct {
	Ready            bool                     `json:"ready"`
	Action           string                   `json:"action"`
	Disposition      string                   `json:"disposition"`
	EffectiveMode    string                   `json:"effective_mode"`
	EffectiveProfile string                   `json:"effective_profile"`
	StatusCode       int                      `json:"status_code"`
	RuleID           string                   `json:"rule_id,omitempty"`
	RuleIDs          []string                 `json:"rule_ids,omitempty"`
	Category         string                   `json:"category,omitempty"`
	Target           string                   `json:"target,omitempty"`
	Score            int                      `json:"score"`
	DenyScore        int                      `json:"deny_score"`
	AnomalyThreshold int                      `json:"anomaly_threshold"`
	MatchedSample    string                   `json:"matched_sample,omitempty"`
	Reason           string                   `json:"reason"`
	BlockMessage     string                   `json:"block_message,omitempty"`
	MatchedRules     []SimulatedRuleMatch     `json:"matched_rules"`
	ExcludedBy       []SimulatedExclusionHit  `json:"excluded_by"`
	Normalized       SimulatedNormalizedViews `json:"normalized"`
}

type compiledManagedRule struct {
	rule   ManagedRule
	lower  []byte
	tokens [][]byte
	regex  *safeRegex
}

var (
	compiledManagedOnce  sync.Once
	compiledManagedTable []compiledManagedRule
)

func getCompiledManagedRules() []compiledManagedRule {
	compiledManagedOnce.Do(func() {
		table := make([]compiledManagedRule, 0, len(cachedManagedRules))
		for _, r := range cachedManagedRules {
			cr := compiledManagedRule{rule: r}
			switch r.MatchKind {
			case "lit":
				cr.lower = []byte(strings.ToLower(r.Pattern))
			case "tokens":
				parts := strings.Split(r.Pattern, "&&")
				cr.tokens = make([][]byte, len(parts))
				for i, p := range parts {
					cr.tokens[i] = []byte(strings.ToLower(p))
				}
			case "regex":
				re, err := compileSafeRegex([]byte(r.Pattern))
				if err != nil {
					panic(fmt.Sprintf("plugins/waf: managed regex %q (%s) failed: %v", r.Pattern, r.ID, err))
				}
				cr.regex = re
			}
			table = append(table, cr)
		}
		compiledManagedTable = table
	})
	return compiledManagedTable
}

type simPolicy struct {
	mode               string
	profile            string
	threshold          int
	bodyInspectMax     int
	truncatedAction    string
	blockStatusCode    int
	blockMessage       string
	overlay            *EntryOverlay
	overlayDisabledGrp map[string]struct{}
	overlayRuleOv      map[string]RuleOverride
}

func resolveSimPolicy(cfg Configuration, overlay *EntryOverlay) simPolicy {
	mode := cfg.EffectiveDefaultMode()
	profile := cfg.EffectiveProfile()
	threshold := cfg.AnomalyThreshold
	bodyMax := cfg.EffectiveBodyInspectMaxBytes()
	truncAction := cfg.EffectiveTruncatedBodyAction()
	blockCode := 0
	blockMsg := ""
	if cfg.BlockResponse != nil {
		blockCode = cfg.BlockResponse.StatusCode
		blockMsg = cfg.BlockResponse.Message
	}

	var ovDisGrp map[string]struct{}
	var ovRuleOv map[string]RuleOverride
	if overlay != nil {
		if overlay.Mode != "" {
			mode = overlay.Mode
		}
		if overlay.Profile != "" {
			profile = overlay.Profile
		}
		if overlay.AnomalyThreshold > 0 {
			threshold = overlay.AnomalyThreshold
		}
		if overlay.BodyInspectMaxBytes > 0 {
			bodyMax = overlay.BodyInspectMaxBytes
		}
		if ta := overlay.EffectiveTruncatedBodyAction(); ta != "" {
			truncAction = ta
		}
		if overlay.BlockResponse != nil {
			if overlay.BlockResponse.StatusCode > 0 {
				blockCode = overlay.BlockResponse.StatusCode
			}
			if overlay.BlockResponse.Message != "" {
				blockMsg = overlay.BlockResponse.Message
			}
		}
		if len(overlay.DisabledGroups) > 0 {
			ovDisGrp = make(map[string]struct{}, len(overlay.DisabledGroups))
			for _, g := range overlay.DisabledGroups {
				if norm, ok := normalizeCategory(g); ok {
					ovDisGrp[norm] = struct{}{}
				}
			}
		}
		ovRuleOv = overlay.mergedRuleOverrides()
	}

	if threshold <= 0 {
		threshold = profileDefaultThreshold(profile)
	}
	if blockCode == 0 {
		blockCode = 403
	}

	return simPolicy{
		mode:               mode,
		profile:            profile,
		threshold:          threshold,
		bodyInspectMax:     bodyMax,
		truncatedAction:    truncAction,
		blockStatusCode:    blockCode,
		blockMessage:       blockMsg,
		overlay:            overlay,
		overlayDisabledGrp: ovDisGrp,
		overlayRuleOv:      ovRuleOv,
	}
}

type simViews struct {
	method             string
	host               string
	entryID            string
	clientIP           string
	pathRaw            []byte
	pathNorm           []byte
	pathCanon          []byte
	pathCanonTruncated bool
	queryRaw           []byte
	queryNorm          []byte
	headersRaw         []byte
	headersNorm        []byte
	bodyRaw            []byte
	bodyNorm           []byte
}

type simSkipFilter struct {
	groups  map[string]struct{}
	ruleIDs map[string]struct{}
}

func (s *simSkipFilter) add(groups []string, ruleID string) {
	if len(groups) > 0 {
		if s.groups == nil {
			s.groups = make(map[string]struct{})
		}
		for _, g := range groups {
			if norm, ok := normalizeCategory(g); ok {
				s.groups[norm] = struct{}{}
			}
		}
	}
	if ruleID != "" {
		if s.ruleIDs == nil {
			s.ruleIDs = make(map[string]struct{})
		}
		s.ruleIDs[ruleID] = struct{}{}
	}
}

func (s *simSkipFilter) isSkipped(ruleID, category string) bool {
	if s.groups != nil {
		if _, ok := s.groups[category]; ok {
			return true
		}
	}
	if s.ruleIDs != nil {
		if _, ok := s.ruleIDs[ruleID]; ok {
			return true
		}
	}
	return false
}

// SimulateEvaluation runs a pure in-memory, side-effect-free WAF evaluation mirroring
// the Rust WASM engine (`plugins/waf/src/engine.rs` + `normalize.rs` + `regex.rs`).
func SimulateEvaluation(cfg Configuration, req SimulateRequest) SimulateResponse {
	policy := resolveSimPolicy(cfg, req.OverlayOverride)
	resp := SimulateResponse{
		Ready:            true,
		EffectiveMode:    policy.mode,
		EffectiveProfile: policy.profile,
		AnomalyThreshold: policy.threshold,
		MatchedRules:     []SimulatedRuleMatch{},
		ExcludedBy:       []SimulatedExclusionHit{},
	}

	if policy.mode == ModeOff {
		resp.Action = "allow"
		resp.Disposition = "allow"
		resp.Reason = "off_bypass"
		return resp
	}

	rawMethod := strings.TrimSpace(req.Method)
	if rawMethod == "" {
		rawMethod = "GET"
	}
	rawPath := []byte(req.Path)
	rawQuery := []byte(req.Query)
	rawHeaders := []byte(req.Headers)
	effectiveBodyTruncated := req.BodyTruncated
	var inspectedBody []byte
	if !req.BodyUnavailable {
		bodyBytes := []byte(req.Body)
		if len(bodyBytes) > policy.bodyInspectMax {
			effectiveBodyTruncated = true
			bodyBytes = bodyBytes[:policy.bodyInspectMax]
		}
		inspectedBody = bodyBytes
	}

	pathNormRes := normalizeBytes(rawPath, pathScratchBytes, normOptPathDecoded)
	pathCanonRes := normalizeBytes(rawPath, pathScratchBytes, normOptPathCanonical)
	queryNormRes := normalizeBytes(rawQuery, queryScratchBytes, normOptQuery)
	headersNormRes := normalizeBytes(rawHeaders, headersScratchBytes, normOptHeaders)
	bodyNormRes := normalizeBytes(inspectedBody, bodyScratchBytes, normOptBody)

	resp.Normalized = SimulatedNormalizedViews{
		PathDecoded:   string(pathNormRes.bytes),
		PathCanonical: string(pathCanonRes.bytes),
		Query:         redactNormalizedPreview(queryNormRes.bytes, false),
		Headers:       redactNormalizedPreview(headersNormRes.bytes, true),
		Body:          redactNormalizedPreview(bodyNormRes.bytes, false),
	}

	effectiveHost := strings.TrimSpace(req.Host)
	if effectiveHost == "" {
		effectiveHost = string(extractHeaderValueBytes(rawHeaders, []byte("host")))
	}

	views := simViews{
		method:             rawMethod,
		host:               effectiveHost,
		entryID:            strings.TrimSpace(req.EntryID),
		clientIP:           strings.TrimSpace(req.SourceIP),
		pathRaw:            rawPath,
		pathNorm:           pathNormRes.bytes,
		pathCanon:          pathCanonRes.bytes,
		pathCanonTruncated: pathCanonRes.truncated,
		queryRaw:           rawQuery,
		queryNorm:          queryNormRes.bytes,
		headersRaw:         rawHeaders,
		headersNorm:        headersNormRes.bytes,
		bodyRaw:            inspectedBody,
		bodyNorm:           bodyNormRes.bytes,
	}

	var (
		totalScore      int
		denyScore       int
		hitCount        int
		anyDenyEligible bool
		primaryScore    int
		primaryRuleID   string
		primaryCat      string
		primaryTarget   string
		primarySample   string
		ruleIDs         []string

		customObsHit    bool
		customObsID     string
		customObsTarget string
		customObsSample string
	)

	recordHit := func(ruleID, category, target string, score int, denyEligible bool, sample string) {
		totalScore += score
		if denyEligible {
			anyDenyEligible = true
			denyScore += score
		}
		if hitCount < maxMatchedRuleIDs {
			ruleIDs = append(ruleIDs, ruleID)
		}
		hitCount++
		if primaryRuleID == "" || score > primaryScore {
			primaryScore = score
			primaryRuleID = ruleID
			primaryCat = category
			primaryTarget = target
			primarySample = sample
		}
	}

	var skips simSkipFilter

	// Phase 1: Custom rules sorted stably by (priority asc, original index asc).
	type indexedCustom struct {
		idx  int
		rule CustomRule
	}
	sortedCustom := make([]indexedCustom, 0, len(cfg.CustomRules))
	for i, r := range cfg.CustomRules {
		if r.IsEnabled() {
			sortedCustom = append(sortedCustom, indexedCustom{idx: i, rule: r})
		}
	}
	sort.SliceStable(sortedCustom, func(i, j int) bool {
		return sortedCustom[i].rule.Priority < sortedCustom[j].rule.Priority
	})

	for _, item := range sortedCustom {
		rule := item.rule
		if skips.isSkipped(rule.ID, "custom") {
			continue
		}
		matchedField, sample, matched := evalSimCustomRule(rule, &views)
		if !matched {
			continue
		}
		if hit, excluded := findMatchingExclusion(cfg, policy.overlay, rule.ID, "custom", &views); excluded {
			resp.ExcludedBy = append(resp.ExcludedBy, hit)
			resp.MatchedRules = append(resp.MatchedRules, SimulatedRuleMatch{
				RuleID:        rule.ID,
				Source:        "custom",
				Category:      "custom",
				Target:        matchedField,
				Score:         rule.Score,
				Action:        rule.EffectiveAction(),
				MatchedSample: sample,
				Excluded:      true,
				ExcludedBy:    hit.ExclusionID,
			})
			continue
		}

		action := rule.EffectiveAction()
		switch action {
		case "allow_skip":
			if len(rule.SkipGroups) == 0 && rule.SkipRuleID == "" {
				resp.MatchedRules = append(resp.MatchedRules, SimulatedRuleMatch{
					RuleID:        rule.ID,
					Source:        "custom",
					Category:      "custom",
					Target:        matchedField,
					Action:        "allow_skip",
					MatchedSample: sample,
				})
				resp.ExcludedBy = append(resp.ExcludedBy, SimulatedExclusionHit{
					ExclusionID:   rule.ID,
					Scope:         "allow_skip",
					RuleID:        "*",
					MatchedRuleID: "*",
				})
				resp.Action = "allow"
				resp.Disposition = "allow"
				resp.Score = totalScore
				resp.DenyScore = 0
				resp.Reason = "clean"
				return resp
			}
			skips.add(rule.SkipGroups, rule.SkipRuleID)
			for _, g := range rule.SkipGroups {
				if norm, ok := normalizeCategory(g); ok {
					resp.ExcludedBy = append(resp.ExcludedBy, SimulatedExclusionHit{
						ExclusionID: rule.ID,
						Scope:       "allow_skip",
						RuleGroup:   norm,
					})
				}
			}
			if rule.SkipRuleID != "" {
				resp.ExcludedBy = append(resp.ExcludedBy, SimulatedExclusionHit{
					ExclusionID:   rule.ID,
					Scope:         "allow_skip",
					RuleID:        rule.SkipRuleID,
					MatchedRuleID: rule.SkipRuleID,
				})
			}
			resp.MatchedRules = append(resp.MatchedRules, SimulatedRuleMatch{
				RuleID:        rule.ID,
				Source:        "custom",
				Category:      "custom",
				Target:        matchedField,
				Action:        "allow_skip",
				MatchedSample: sample,
			})
		case "deny":
			sc := rule.Score
			if sc <= 0 {
				sc = policy.threshold
			}
			recordHit(rule.ID, "custom", matchedField, sc, true, sample)
			resp.MatchedRules = append(resp.MatchedRules, SimulatedRuleMatch{
				RuleID:        rule.ID,
				Source:        "custom",
				Category:      "custom",
				Target:        matchedField,
				Score:         sc,
				Action:        "deny",
				MatchedSample: sample,
			})
			deny := policy.mode == ModeDeny
			if deny {
				resp.Action = ModeDeny
				resp.Disposition = ModeDeny
				resp.StatusCode = policy.blockStatusCode
				resp.BlockMessage = policy.blockMessage
			} else {
				resp.Action = ModeObserve
				resp.Disposition = ModeObserve
			}
			resp.Reason = "rule_matched"
			resp.RuleID = rule.ID
			resp.RuleIDs = ruleIDs
			resp.Category = "custom"
			resp.Target = matchedField
			resp.Score = totalScore
			resp.DenyScore = denyScore
			resp.MatchedSample = sample
			return resp
		case "observe":
			if !customObsHit {
				customObsHit = true
				customObsID = rule.ID
				customObsTarget = matchedField
				customObsSample = sample
			}
			if hitCount < maxMatchedRuleIDs {
				ruleIDs = append(ruleIDs, rule.ID)
				hitCount++
			}
			resp.MatchedRules = append(resp.MatchedRules, SimulatedRuleMatch{
				RuleID:        rule.ID,
				Source:        "custom",
				Category:      "custom",
				Target:        matchedField,
				Action:        "observe",
				MatchedSample: sample,
			})
		case "score":
			sc := rule.Score
			if sc <= 0 {
				sc = 5
			}
			recordHit(rule.ID, "custom", matchedField, sc, true, sample)
			resp.MatchedRules = append(resp.MatchedRules, SimulatedRuleMatch{
				RuleID:        rule.ID,
				Source:        "custom",
				Category:      "custom",
				Target:        matchedField,
				Score:         sc,
				Action:        "score",
				MatchedSample: sample,
			})
		}
	}

	// Phase 2: Managed rules in deterministic sorted ID order (1:1 with build.rs).
	managedTable := getCompiledManagedRules()
	for i := range managedTable {
		cr := &managedTable[i]
		effMode := managedRuleEffectiveMode(cfg, cr.rule, &policy)
		if effMode == overrideOff {
			continue
		}
		if skips.isSkipped(cr.rule.ID, cr.rule.Category) {
			continue
		}
		targetName, sample, matched := matchCompiledManagedRule(cr, &views)
		if !matched {
			continue
		}
		if hit, excluded := findMatchingExclusion(cfg, policy.overlay, cr.rule.ID, cr.rule.Category, &views); excluded {
			resp.ExcludedBy = append(resp.ExcludedBy, hit)
			resp.MatchedRules = append(resp.MatchedRules, SimulatedRuleMatch{
				RuleID:        cr.rule.ID,
				Source:        "managed",
				Category:      cr.rule.Category,
				Target:        targetName,
				Score:         managedRuleEffectiveScore(cfg, cr.rule, &policy),
				Action:        effMode,
				MatchedSample: sample,
				Excluded:      true,
				ExcludedBy:    hit.ExclusionID,
			})
			continue
		}

		sc := managedRuleEffectiveScore(cfg, cr.rule, &policy)
		denyEligible := effMode != overrideObserve
		recordHit(cr.rule.ID, cr.rule.Category, targetName, sc, denyEligible, sample)
		resp.MatchedRules = append(resp.MatchedRules, SimulatedRuleMatch{
			RuleID:        cr.rule.ID,
			Source:        "managed",
			Category:      cr.rule.Category,
			Target:        targetName,
			Score:         sc,
			Action:        effMode,
			MatchedSample: sample,
		})
		if totalScore >= policy.threshold && hitCount >= 8 {
			break
		}
	}

	// Phase 3: Final disposition & truncated body policy.
	resp.Score = totalScore
	resp.DenyScore = denyScore
	resp.RuleIDs = ruleIDs

	if totalScore >= policy.threshold {
		deny := policy.mode == ModeDeny && anyDenyEligible
		if deny {
			resp.Action = ModeDeny
			resp.Disposition = ModeDeny
			resp.StatusCode = policy.blockStatusCode
			resp.BlockMessage = policy.blockMessage
		} else {
			resp.Action = ModeObserve
			resp.Disposition = ModeObserve
		}
		resp.Reason = "rule_matched"
		resp.RuleID = primaryRuleID
		resp.Category = primaryCat
		resp.Target = primaryTarget
		resp.MatchedSample = primarySample
		return resp
	}

	if customObsHit {
		resp.Action = ModeObserve
		resp.Disposition = ModeObserve
		resp.Reason = "rule_matched"
		resp.RuleID = customObsID
		resp.Category = "custom"
		resp.Target = customObsTarget
		resp.MatchedSample = customObsSample
		return resp
	}

	if (effectiveBodyTruncated || req.BodyUnavailable) && simRequiresBody(cfg, &policy, &views) {
		switch policy.truncatedAction {
		case TruncatedBodyAllowSilent:
			resp.Action = "allow"
			resp.Disposition = "allow"
			resp.Reason = "clean"
			return resp
		case TruncatedBodyObserveSkip:
			resp.Action = ModeObserve
			resp.Disposition = ModeObserve
			resp.Reason = "body_window_skipped"
			resp.Target = "body"
			return resp
		case TruncatedBodyDeny:
			deny := policy.mode == ModeDeny
			if deny {
				resp.Action = ModeDeny
				resp.Disposition = ModeDeny
				resp.StatusCode = policy.blockStatusCode
				resp.BlockMessage = policy.blockMessage
			} else {
				resp.Action = ModeObserve
				resp.Disposition = ModeObserve
			}
			resp.Reason = "body_truncated_denied"
			resp.RuleID = "waf-body-truncated"
			resp.RuleIDs = []string{"waf-body-truncated"}
			resp.Category = "protocol_anomaly"
			resp.Target = "body"
			return resp
		}
	}

	resp.Action = "allow"
	resp.Disposition = "allow"
	resp.Reason = "clean"
	return resp
}

func simRequiresBody(cfg Configuration, policy *simPolicy, views *simViews) bool {
	for _, r := range cachedManagedRules {
		hasBody := false
		for _, t := range r.Targets {
			if t == "body" {
				hasBody = true
				break
			}
		}
		if !hasBody {
			continue
		}
		if managedRuleEffectiveMode(cfg, r, policy) == overrideOff {
			continue
		}
		if _, excluded := findMatchingExclusion(cfg, policy.overlay, r.ID, r.Category, views); !excluded {
			return true
		}
	}
	reqMethodBucket := methodBucketIndex(views.method)
	for _, r := range cfg.CustomRules {
		if !r.IsEnabled() {
			continue
		}
		usesBody := false
		methodAllowed := true
		if len(r.Conditions) == 0 {
			usesBody = normalizeCondField(r.Target) == "body"
		} else {
			logicAll := r.EffectiveLogic() == "all"
			for _, c := range r.Conditions {
				f := normalizeCondField(c.Field)
				if f == "body" {
					usesBody = true
				}
				if logicAll && f == "method" && normalizeCondOp(c.Operator) == "equals" && !c.Negate && c.Value != "" {
					if methodBucketIndex(c.Value) != reqMethodBucket {
						methodAllowed = false
					}
				}
			}
		}
		if !usesBody || !methodAllowed {
			continue
		}
		if _, excluded := findMatchingExclusion(cfg, policy.overlay, r.ID, "custom", views); !excluded {
			return true
		}
	}
	return false
}

func evalSimCustomRule(rule CustomRule, views *simViews) (string, string, bool) {
	conds := rule.EffectiveConditions()
	if len(conds) == 0 {
		return "", "", false
	}
	logicAll := rule.EffectiveLogic() == "all"
	firstMatched := false
	firstField := ""
	firstSample := ""
	for _, cond := range conds {
		sample, ok := evalSimCondition(cond, views)
		matched := ok
		if cond.Negate {
			matched = !ok
			sample = ""
		}
		if matched && !firstMatched {
			firstMatched = true
			firstField = normalizeCondField(cond.Field)
			firstSample = sample
		}
		if logicAll && !matched {
			return "", "", false
		}
		if !logicAll && matched {
			return firstField, firstSample, true
		}
	}
	if logicAll && firstMatched {
		return firstField, firstSample, true
	}
	return "", "", false
}

func evalSimCondition(cond RuleCondition, views *simViews) (string, bool) {
	field := normalizeCondField(cond.Field)
	op := normalizeCondOp(cond.Operator)

	if op == "cidr" {
		if field != "ip" || views.clientIP == "" {
			return "", false
		}
		if matchCIDR(cond.Value, views.clientIP) {
			return sanitizeSample([]byte(views.clientIP), 0, len(views.clientIP), false), true
		}
		return "", false
	}

	if field == "header" || field == "cookie" || field == "user_agent" {
		var targetHName []byte
		switch field {
		case "header":
			targetHName = []byte(strings.ToLower(cond.HeaderName))
		case "cookie":
			targetHName = []byte("cookie")
		case "user_agent":
			targetHName = []byte("user-agent")
		}
		sensitive := field == "cookie" || isSensitiveHeaderName(targetHName)
		rawHeaders := views.headersRaw
		foundAny := false
		start := 0
		for start < len(rawHeaders) {
			end := start
			for end < len(rawHeaders) && rawHeaders[end] != '\n' {
				end++
			}
			line := rawHeaders[start:end]
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
			if colon := bytes.IndexByte(line, ':'); colon >= 0 {
				hname := trimHWSBytes(line[:colon])
				if bytes.EqualFold(hname, targetHName) {
					foundAny = true
					rawVal := trimHWSBytes(line[colon+1:])
					var valSlice []byte
					if cond.Raw {
						valSlice = rawVal
					} else {
						valSlice = normalizeBytes(rawVal, 2048, normOptHeaderValue).bytes
					}
					if ms, me, ok := evalSimOp(op, cond.Value, valSlice, !cond.Raw); ok {
						if sensitive {
							return "[REDACTED]", true
						}
						return sanitizeSample(valSlice, ms, me, false), true
					}
				}
			}
			if end < len(rawHeaders) {
				start = end + 1
			} else {
				start = end
			}
		}
		if !foundAny {
			if ms, me, ok := evalSimOp(op, cond.Value, nil, true); ok {
				if sensitive {
					return "[REDACTED]", true
				}
				return sanitizeSample(nil, ms, me, false), true
			}
		}
		return "", false
	}

	var slice []byte
	lowered := false
	switch field {
	case "path":
		if cond.Raw {
			slice = views.pathRaw
		} else if op == "equals" || op == "prefix" {
			slice = views.pathCanon
			lowered = true
		} else {
			slice = views.pathNorm
			lowered = true
		}
	case "query":
		if cond.Raw {
			slice = views.queryRaw
		} else {
			slice = views.queryNorm
			lowered = true
		}
	case "uri":
		p := views.pathNorm
		q := views.queryNorm
		lowered = true
		if cond.Raw {
			p = views.pathRaw
			q = views.queryRaw
			lowered = false
		}
		slice = buildURIBytes(p, q, 4096)
	case "headers":
		if cond.Raw {
			slice = views.headersRaw
		} else {
			slice = views.headersNorm
			lowered = true
		}
	case "body":
		if cond.Raw {
			slice = views.bodyRaw
		} else {
			slice = views.bodyNorm
			lowered = true
		}
	case "method":
		slice = []byte(views.method)
	case "host":
		slice = []byte(views.host)
	case "ip":
		slice = []byte(views.clientIP)
	default:
		return "", false
	}

	ms, me, ok := evalSimOp(op, cond.Value, slice, lowered)
	if !ok {
		return "", false
	}
	return sanitizeSample(slice, ms, me, field == "headers"), true
}

func evalSimOp(op, value string, haystack []byte, lowered bool) (int, int, bool) {
	expected := asciiLowerBytes([]byte(value))
	switch op {
	case "contains":
		if len(expected) == 0 || len(expected) > len(haystack) {
			return 0, 0, false
		}
		pos := findBytesMatch(haystack, expected, lowered)
		if pos < 0 {
			return 0, 0, false
		}
		return pos, pos + len(expected), true
	case "equals":
		if len(haystack) == len(expected) && eqIgnoreASCIILower(haystack, expected) {
			return 0, len(haystack), true
		}
		return 0, 0, false
	case "prefix":
		if len(haystack) >= len(expected) && eqIgnoreASCIILower(haystack[:len(expected)], expected) {
			return 0, len(expected), true
		}
		return 0, 0, false
	case "suffix":
		if len(haystack) >= len(expected) {
			start := len(haystack) - len(expected)
			if eqIgnoreASCIILower(haystack[start:], expected) {
				return start, len(haystack), true
			}
		}
		return 0, 0, false
	case "glob":
		if globMatchASCII(expected, haystack) {
			return 0, min(len(haystack), 160), true
		}
		return 0, 0, false
	case "regex":
		re, err := compileSafeRegex([]byte(value))
		if err != nil {
			return 0, 0, false
		}
		return re.findFirst(haystack)
	case "gt", "lt":
		lhs, ok := parseNumericOrLen(haystack)
		if !ok {
			return 0, 0, false
		}
		rhs, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
		if err != nil {
			return 0, 0, false
		}
		if (op == "gt" && lhs > rhs) || (op == "lt" && lhs < rhs) {
			return 0, len(haystack), true
		}
		return 0, 0, false
	default:
		return 0, 0, false
	}
}

func matchCompiledManagedRule(cr *compiledManagedRule, views *simViews) (string, string, bool) {
	hasTarget := func(name string) bool {
		for _, t := range cr.rule.Targets {
			if t == name {
				return true
			}
		}
		return false
	}
	if hasTarget("path") {
		if view, s, e, ok := matchManagedOnTarget(cr, views.pathRaw, views.pathNorm, views.pathCanon, true); ok {
			return "path", sanitizeSample(view, s, e, false), true
		}
	}
	if hasTarget("query") {
		if view, s, e, ok := matchManagedOnTarget(cr, views.queryRaw, views.queryNorm, nil, false); ok {
			return "query", sanitizeSample(view, s, e, false), true
		}
	}
	if hasTarget("headers") {
		if view, s, e, ok := matchManagedOnTarget(cr, views.headersRaw, views.headersNorm, nil, false); ok {
			return "headers", sanitizeSample(view, s, e, true), true
		}
	}
	if hasTarget("body") {
		if view, s, e, ok := matchManagedOnTarget(cr, views.bodyRaw, views.bodyNorm, nil, false); ok {
			return "body", sanitizeSample(view, s, e, false), true
		}
	}
	if hasTarget("method") {
		mv := []byte(views.method)
		if s, e, ok := runCompiledManagedMatcher(cr, mv, false); ok {
			return "method", sanitizeSample(mv, s, e, false), true
		}
	}
	return "", "", false
}

func matchManagedOnTarget(cr *compiledManagedRule, raw, norm, canon []byte, hasCanon bool) ([]byte, int, int, bool) {
	switch cr.rule.View {
	case "raw":
		if s, e, ok := runCompiledManagedMatcher(cr, raw, false); ok {
			return raw, s, e, true
		}
	case "norm":
		if s, e, ok := runCompiledManagedMatcher(cr, norm, true); ok {
			return norm, s, e, true
		}
	case "canon":
		v := norm
		if hasCanon {
			v = canon
		}
		if s, e, ok := runCompiledManagedMatcher(cr, v, true); ok {
			return v, s, e, true
		}
	case "both":
		if s, e, ok := runCompiledManagedMatcher(cr, raw, false); ok {
			return raw, s, e, true
		}
		if s, e, ok := runCompiledManagedMatcher(cr, norm, true); ok {
			return norm, s, e, true
		}
		if hasCanon {
			if s, e, ok := runCompiledManagedMatcher(cr, canon, true); ok {
				return canon, s, e, true
			}
		}
	}
	return nil, 0, 0, false
}

func runCompiledManagedMatcher(cr *compiledManagedRule, view []byte, lowered bool) (int, int, bool) {
	if len(view) == 0 {
		return 0, 0, false
	}
	switch cr.rule.MatchKind {
	case "lit":
		pos := findBytesMatch(view, cr.lower, lowered)
		if pos < 0 {
			return 0, 0, false
		}
		return pos, pos + len(cr.lower), true
	case "tokens":
		searchFrom := 0
		firstStart := 0
		for i, tok := range cr.tokens {
			rel := findBytesMatch(view[searchFrom:], tok, lowered)
			if rel < 0 {
				return 0, 0, false
			}
			abs := searchFrom + rel
			if i == 0 {
				firstStart = abs
			}
			searchFrom = abs + len(tok)
		}
		return firstStart, searchFrom, true
	case "regex":
		if cr.regex == nil {
			return 0, 0, false
		}
		return cr.regex.findFirst(view)
	default:
		return 0, 0, false
	}
}

func managedRuleEffectiveMode(cfg Configuration, rule ManagedRule, policy *simPolicy) string {
	// 1. Entry overlay per-rule override.
	if policy != nil {
		if ro, ok := policy.overlayRuleOv[rule.ID]; ok {
			m := ro.EffectiveMode()
			if m != overrideInherit {
				return m
			}
		}
		if _, disabled := policy.overlayDisabledGrp[rule.Category]; disabled {
			return overrideOff
		}
	}
	// 2. Global per-rule override.
	if ro, ok := cfg.RuleOverrides[rule.ID]; ok {
		m := ro.EffectiveMode()
		if m != overrideInherit {
			return m
		}
	}
	// 3. Global group override.
	groupOv := overrideInherit
	for k, v := range cfg.RuleGroupOverrides {
		if norm, ok := normalizeCategory(k); ok && norm == rule.Category {
			groupOv = v.EffectiveMode()
			break
		}
	}
	if groupOv == overrideOff {
		return overrideOff
	}
	// 4. Profile gate (unless group explicitly forced active with Deny/Observe).
	activeProfile := cfg.EffectiveProfile()
	if policy != nil {
		activeProfile = policy.profile
	}
	if groupOv == overrideInherit && !profileAllowsRule(activeProfile, rule.MinProfile) {
		return overrideOff
	}
	return groupOv
}

func managedRuleEffectiveScore(cfg Configuration, rule ManagedRule, policy *simPolicy) int {
	if policy != nil {
		if ro, ok := policy.overlayRuleOv[rule.ID]; ok && ro.Score > 0 {
			return ro.Score
		}
	}
	if ro, ok := cfg.RuleOverrides[rule.ID]; ok && ro.Score > 0 {
		return ro.Score
	}
	return rule.Score
}

func findMatchingExclusion(cfg Configuration, overlay *EntryOverlay, ruleID, category string, views *simViews) (SimulatedExclusionHit, bool) {
	for _, excl := range cfg.Exclusions {
		if exclusionMatchesSim(excl, ruleID, category, views) {
			return SimulatedExclusionHit{
				ExclusionID:   excl.ID,
				Scope:         "global",
				RuleID:        excl.RuleID,
				RuleGroup:     excl.RuleGroup,
				Path:          excl.Path,
				PathPrefix:    excl.PathPrefix,
				MatchedRuleID: ruleID,
			}, true
		}
	}
	if overlay != nil {
		for _, excl := range overlay.EffectiveExclusions() {
			if exclusionMatchesSim(excl, ruleID, category, views) {
				return SimulatedExclusionHit{
					ExclusionID:   excl.ID,
					Scope:         "overlay",
					RuleID:        excl.RuleID,
					RuleGroup:     excl.RuleGroup,
					Path:          excl.Path,
					PathPrefix:    excl.PathPrefix,
					MatchedRuleID: ruleID,
				}, true
			}
		}
	}
	return SimulatedExclusionHit{}, false
}

func exclusionMatchesSim(excl Exclusion, ruleID, category string, views *simViews) bool {
	if !excl.IsEnabled() {
		return false
	}
	allRules := excl.RuleID == "*" || excl.RuleGroup == "*" || (excl.RuleID == "" && excl.RuleGroup == "")
	if !allRules {
		matchedRule := false
		if excl.RuleID != "" && excl.RuleID == ruleID {
			matchedRule = true
		}
		if excl.RuleGroup != "" {
			if norm, ok := normalizeCategory(excl.RuleGroup); ok && norm == category {
				matchedRule = true
			}
		}
		if !matchedRule {
			return false
		}
	}
	if excl.Method != "" && excl.Method != "*" {
		if methodBucketIndex(excl.Method) != methodBucketIndex(views.method) {
			return false
		}
	}
	rawExclPath := excl.Path
	exact := true
	if rawExclPath == "" {
		rawExclPath = excl.PathPrefix
		exact = false
	}
	if rawExclPath != "" {
		if views.pathCanonTruncated {
			return false
		}
		normExcl := normalizeBytes([]byte(rawExclPath), 256, normOptPathCanonical).bytes
		if exact {
			if !bytes.Equal(views.pathCanon, normExcl) {
				return false
			}
		} else {
			if !bytes.HasPrefix(views.pathCanon, normExcl) {
				return false
			}
		}
	}
	if excl.EntryID != "" && excl.EntryID != views.entryID {
		return false
	}
	if excl.Host != "" && !strings.EqualFold(excl.Host, views.host) {
		return false
	}
	return true
}

func methodBucketIndex(method string) int {
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case "", "GET":
		return 0
	case "POST":
		return 1
	case "PUT":
		return 2
	case "PATCH":
		return 3
	case "DELETE":
		return 4
	case "HEAD":
		return 5
	case "OPTIONS":
		return 6
	default:
		return 7
	}
}

// ============================================================================
// Low-level ASCII / Byte Helpers
// ============================================================================

func isASCIIAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func asciiLowerByte(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b - 'A' + 'a'
	}
	return b
}

func isASCIIWS(b byte) bool {
	return b == ' ' || b == '\t' || b == '\r' || b == '\n' || b == 0x0b || b == 0x0c
}

func hexNibble(b byte) (byte, bool) {
	switch {
	case b >= '0' && b <= '9':
		return b - '0', true
	case b >= 'a' && b <= 'f':
		return b - 'a' + 10, true
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10, true
	default:
		return 0, false
	}
}

func trimHWSBytes(b []byte) []byte {
	s, e := 0, len(b)
	for s < e && (b[s] == ' ' || b[s] == '\t' || b[s] == '\r' || b[s] == '\n') {
		s++
	}
	for e > s && (b[e-1] == ' ' || b[e-1] == '\t' || b[e-1] == '\r' || b[e-1] == '\n') {
		e--
	}
	return b[s:e]
}

func eqIgnoreASCIILower(a, lowerB []byte) bool {
	if len(a) != len(lowerB) {
		return false
	}
	for i := range a {
		if asciiLowerByte(a[i]) != asciiLowerByte(lowerB[i]) {
			return false
		}
	}
	return true
}

func findBytesMatch(haystack, lowerNeedle []byte, lowered bool) int {
	if len(lowerNeedle) == 0 || len(lowerNeedle) > len(haystack) {
		return -1
	}
	if lowered {
		return bytes.Index(haystack, lowerNeedle)
	}
	first := lowerNeedle[0]
	limit := len(haystack) - len(lowerNeedle)
	for i := 0; i <= limit; i++ {
		if asciiLowerByte(haystack[i]) != first {
			continue
		}
		match := true
		for j := 1; j < len(lowerNeedle); j++ {
			if asciiLowerByte(haystack[i+j]) != lowerNeedle[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

func buildURIBytes(path, query []byte, maxCap int) []byte {
	pLen := min(len(path), maxCap)
	out := make([]byte, 0, min(len(path)+len(query)+1, maxCap))
	out = append(out, path[:pLen]...)
	if len(query) > 0 && len(out)+1 < maxCap {
		out = append(out, '?')
		qLen := min(len(query), maxCap-len(out))
		out = append(out, query[:qLen]...)
	}
	return out
}

func extractHeaderValueBytes(headers, name []byte) []byte {
	if len(headers) == 0 || len(name) == 0 {
		return nil
	}
	start := 0
	for start < len(headers) {
		end := start
		for end < len(headers) && headers[end] != '\n' {
			end++
		}
		line := headers[start:end]
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}
		if colon := bytes.IndexByte(line, ':'); colon >= 0 {
			hname := trimHWSBytes(line[:colon])
			if bytes.EqualFold(hname, name) {
				return trimHWSBytes(line[colon+1:])
			}
		}
		if end < len(headers) {
			start = end + 1
		} else {
			start = end
		}
	}
	return nil
}

func asciiLowerBytes(src []byte) []byte {
	out := make([]byte, len(src))
	for i, b := range src {
		out[i] = asciiLowerByte(b)
	}
	return out
}

func parseI64ASCII(b []byte) (int64, bool) {
	if len(b) == 0 {
		return 0, false
	}
	neg := false
	digits := b
	if b[0] == '-' {
		neg = true
		digits = b[1:]
	}
	if len(digits) == 0 {
		return 0, false
	}
	const maxInt64 = int64(^uint64(0) >> 1)
	var acc int64
	for _, c := range digits {
		if c < '0' || c > '9' {
			return 0, false
		}
		d := int64(c - '0')
		if acc > (maxInt64-d)/10 {
			return 0, false
		}
		acc = acc*10 + d
	}
	if neg {
		return -acc, true
	}
	return acc, true
}

func parseNumericOrLen(b []byte) (int64, bool) {
	trimmed := trimHWSBytes(b)
	if len(trimmed) == 0 {
		return 0, false
	}
	if n, ok := parseI64ASCII(trimmed); ok {
		return n, true
	}
	return int64(len(trimmed)), true
}

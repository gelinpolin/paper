package htmlcss

import (
	"strconv"
	"strings"
)

// Selector is a parsed supported selector: a chain of compound selectors with
// descendant, child, adjacent-sibling or general-sibling combinators.
type Selector struct {
	parts []compound
	combs []combinator
	spec  specificity
}

type combinator uint8

const (
	combDescendant combinator = iota + 1
	combChild
	combAdjacent
	combSibling
)

type attrOp uint8

const (
	attrPresent attrOp = iota
	attrEquals
	attrIncludes
	attrDash
	attrPrefix
	attrSuffix
	attrSubstring
)

type attrSelector struct {
	name  string
	value string
	op    attrOp
	fold  bool
}

type pseudoKind uint8

const (
	pseudoFirstChild pseudoKind = iota + 1
	pseudoLastChild
	pseudoOnlyChild
	pseudoNthChild
	pseudoNot
)

type pseudoSelector struct {
	kind pseudoKind
	a, b int
	not  *compound
}

type compound struct {
	tag     string
	id      string
	classes []string
	attrs   []attrSelector
	pseudos []pseudoSelector
}

type specificity struct {
	ids, classes, tags int
}

func (a specificity) less(b specificity) bool {
	if a.ids != b.ids {
		return a.ids < b.ids
	}
	if a.classes != b.classes {
		return a.classes < b.classes
	}
	return a.tags < b.tags
}

func addCompoundSpecificity(sp *specificity, c compound) {
	if c.id != "" {
		sp.ids++
	}
	sp.classes += len(c.classes) + len(c.attrs)
	for _, p := range c.pseudos {
		if p.kind == pseudoNot {
			if p.not != nil {
				addCompoundSpecificity(sp, *p.not)
			}
			continue
		}
		sp.classes++
	}
	if c.tag != "" {
		sp.tags++
	}
}

func parseSelector(s string) (Selector, bool) {
	s = strings.TrimSpace(s)
	if s == "" || strings.ContainsRune(s, '\\') {
		return Selector{}, false
	}
	var sel Selector
	pending := combinator(0)
	sawSpace := false
	i := 0
	for i < len(s) {
		for i < len(s) && isSpace(s[i]) {
			i++
			sawSpace = true
		}
		if i >= len(s) {
			break
		}
		switch s[i] {
		case '>', '+', '~':
			if len(sel.parts) == 0 || pending != 0 {
				return Selector{}, false
			}
			switch s[i] {
			case '>':
				pending = combChild
			case '+':
				pending = combAdjacent
			case '~':
				pending = combSibling
			}
			i++
			sawSpace = false
			continue
		}
		if len(sel.parts) > 0 && pending == 0 {
			if !sawSpace {
				return Selector{}, false
			}
			pending = combDescendant
		}
		if len(sel.parts) == 0 && pending != 0 {
			return Selector{}, false
		}
		c, next, ok := parseCompoundAt(s, i)
		if !ok || next == i {
			return Selector{}, false
		}
		if next < len(s) && !isSelectorDelim(s[next]) {
			return Selector{}, false
		}
		if len(sel.parts) > 0 {
			sel.combs = append(sel.combs, pending)
		}
		sel.parts = append(sel.parts, c)
		addCompoundSpecificity(&sel.spec, c)
		pending = 0
		sawSpace = false
		i = next
	}
	if len(sel.parts) == 0 || pending != 0 {
		return Selector{}, false
	}
	return sel, true
}

func isSelectorDelim(c byte) bool {
	return isSpace(c) || c == '>' || c == '+' || c == '~'
}

func isNameStart(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_'
}

func isNameByte(c byte) bool {
	return isNameStart(c) || c >= '0' && c <= '9' || c == '-'
}

func parseCompoundAt(s string, start int) (compound, int, bool) {
	var c compound
	i := start
	if i < len(s) && isNameStart(s[i]) {
		j := i
		for j < len(s) && isNameByte(s[j]) {
			j++
		}
		c.tag = strings.ToLower(s[i:j])
		i = j
	}
	for i < len(s) && !isSelectorDelim(s[i]) {
		switch s[i] {
		case '.', '#':
			kind := s[i]
			i++
			j := i
			for j < len(s) && isNameByte(s[j]) {
				j++
			}
			if j == i {
				return compound{}, 0, false
			}
			name := s[i:j]
			if kind == '.' {
				c.classes = append(c.classes, name)
			} else {
				if c.id != "" {
					return compound{}, 0, false
				}
				c.id = name
			}
			i = j
		case '[':
			a, next, ok := parseAttrAt(s, i)
			if !ok {
				return compound{}, 0, false
			}
			c.attrs = append(c.attrs, a)
			i = next
		case ':':
			p, next, ok := parsePseudoAt(s, i)
			if !ok {
				return compound{}, 0, false
			}
			c.pseudos = append(c.pseudos, p)
			i = next
		default:
			return compound{}, 0, false
		}
	}
	if c.tag == "" && c.id == "" && len(c.classes) == 0 && len(c.attrs) == 0 && len(c.pseudos) == 0 {
		return compound{}, 0, false
	}
	return c, i, true
}

func parseAttrAt(s string, start int) (attrSelector, int, bool) {
	if start >= len(s) || s[start] != '[' {
		return attrSelector{}, 0, false
	}
	i := start + 1
	var quote byte
	begin := i
	for i < len(s) {
		c := s[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			i++
			continue
		}
		switch c {
		case '\'':
			quote = c
		case '"':
			quote = c
		case '[':
			return attrSelector{}, 0, false
		case ']':
			a, ok := parseAttrSelector(strings.TrimSpace(s[begin:i]))
			if !ok {
				return attrSelector{}, 0, false
			}
			return a, i + 1, true
		}
		i++
	}
	return attrSelector{}, 0, false
}

func parseAttrSelector(s string) (attrSelector, bool) {
	if s == "" || !isNameStart(s[0]) {
		return attrSelector{}, false
	}
	i := 0
	for i < len(s) && isNameByte(s[i]) {
		i++
	}
	a := attrSelector{name: strings.ToLower(s[:i])}
	for i < len(s) && isSpace(s[i]) {
		i++
	}
	if i >= len(s) {
		return a, true
	}
	switch s[i] {
	case '=':
		a.op = attrEquals
		i++
	case '~', '|', '^', '$', '*':
		if i+1 >= len(s) || s[i+1] != '=' {
			return attrSelector{}, false
		}
		switch s[i] {
		case '~':
			a.op = attrIncludes
		case '|':
			a.op = attrDash
		case '^':
			a.op = attrPrefix
		case '$':
			a.op = attrSuffix
		case '*':
			a.op = attrSubstring
		}
		i += 2
	default:
		return attrSelector{}, false
	}
	for i < len(s) && isSpace(s[i]) {
		i++
	}
	if i >= len(s) {
		return attrSelector{}, false
	}
	if s[i] == '\'' || s[i] == '"' {
		q := s[i]
		i++
		var b strings.Builder
		closed := false
		for i < len(s) {
			c := s[i]
			if c == '\\' {
				if i+1 >= len(s) {
					return attrSelector{}, false
				}
				b.WriteByte(s[i+1])
				i += 2
				continue
			}
			if c == q {
				closed = true
				i++
				break
			}
			b.WriteByte(c)
			i++
		}
		if !closed {
			return attrSelector{}, false
		}
		a.value = b.String()
	} else {
		start := i
		for i < len(s) && !isSpace(s[i]) {
			c := s[i]
			if c == '\'' || c == '"' || c == '[' || c == ']' || c == '\\' || c == '(' || c == ')' {
				return attrSelector{}, false
			}
			i++
		}
		if i == start {
			return attrSelector{}, false
		}
		a.value = s[start:i]
	}
	for i < len(s) && isSpace(s[i]) {
		i++
	}
	if i < len(s) {
		if strings.ToLower(s[i:]) != "i" {
			return attrSelector{}, false
		}
		a.fold = true
	}
	return a, true
}

func parsePseudoAt(s string, start int) (pseudoSelector, int, bool) {
	i := start + 1
	if i >= len(s) || s[i] == ':' {
		return pseudoSelector{}, 0, false
	}
	j := i
	for j < len(s) && isNameByte(s[j]) {
		j++
	}
	if j == i {
		return pseudoSelector{}, 0, false
	}
	name := strings.ToLower(s[i:j])
	i = j
	hasParen := i < len(s) && s[i] == '('
	switch name {
	case "first-child", "last-child", "only-child":
		if hasParen {
			return pseudoSelector{}, 0, false
		}
		switch name {
		case "first-child":
			return pseudoSelector{kind: pseudoFirstChild}, i, true
		case "last-child":
			return pseudoSelector{kind: pseudoLastChild}, i, true
		default:
			return pseudoSelector{kind: pseudoOnlyChild}, i, true
		}
	case "nth-child":
		if !hasParen {
			return pseudoSelector{}, 0, false
		}
		close := matchingParen(s, i)
		if close < 0 {
			return pseudoSelector{}, 0, false
		}
		arg := s[i+1 : close]
		if strings.ContainsAny(arg, "()") {
			return pseudoSelector{}, 0, false
		}
		a, b, ok := parseAnPlusB(arg)
		if !ok {
			return pseudoSelector{}, 0, false
		}
		return pseudoSelector{kind: pseudoNthChild, a: a, b: b}, close + 1, true
	case "not":
		if !hasParen {
			return pseudoSelector{}, 0, false
		}
		close := matchingParen(s, i)
		if close < 0 {
			return pseudoSelector{}, 0, false
		}
		inner := strings.TrimSpace(s[i+1 : close])
		if inner == "" {
			return pseudoSelector{}, 0, false
		}
		c, next, ok := parseCompoundAt(inner, 0)
		if !ok || next != len(inner) {
			return pseudoSelector{}, 0, false
		}
		return pseudoSelector{kind: pseudoNot, not: &c}, close + 1, true
	default:
		return pseudoSelector{}, 0, false
	}
}

func matchingParen(s string, open int) int {
	depth := 0
	var quote byte
	for i := open; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == '\\' && i+1 < len(s) {
				i++
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func parseAnPlusB(arg string) (int, int, bool) {
	arg = strings.ToLower(strings.TrimSpace(arg))
	if arg == "" {
		return 0, 0, false
	}
	var b strings.Builder
	for i := 0; i < len(arg); i++ {
		if !isSpace(arg[i]) {
			b.WriteByte(arg[i])
		}
	}
	s := b.String()
	if s == "odd" {
		return 2, 1, true
	}
	if s == "even" {
		return 2, 0, true
	}
	nIdx := strings.IndexByte(s, 'n')
	if nIdx < 0 {
		bv, ok := parseSignedInt(s)
		if !ok {
			return 0, 0, false
		}
		return 0, bv, true
	}
	aStr := s[:nIdx]
	var a int
	switch aStr {
	case "", "+":
		a = 1
	case "-":
		a = -1
	default:
		av, ok := parseSignedInt(aStr)
		if !ok {
			return 0, 0, false
		}
		a = av
	}
	bStr := s[nIdx+1:]
	var bv int
	if bStr != "" {
		if bStr[0] != '+' && bStr[0] != '-' {
			return 0, 0, false
		}
		v, ok := parseSignedInt(bStr)
		if !ok {
			return 0, 0, false
		}
		bv = v
	}
	return a, bv, true
}

func parseSignedInt(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	i := 0
	if s[0] == '+' || s[0] == '-' {
		i++
	}
	if i >= len(s) {
		return 0, false
	}
	for j := i; j < len(s); j++ {
		if s[j] < '0' || s[j] > '9' {
			return 0, false
		}
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return v, true
}

func asciiLower(s string) string {
	var b []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			if b == nil {
				b = []byte(s)
			}
			b[i] = c + ('a' - 'A')
		}
	}
	if b == nil {
		return s
	}
	return string(b)
}

func (a attrSelector) matches(n *Node) bool {
	if a.name == "" || n.Attrs == nil {
		return false
	}
	v, ok := n.Attrs[strings.ToLower(a.name)]
	if !ok {
		return false
	}
	if a.op == attrPresent {
		return true
	}
	cmp := a.value
	if a.fold {
		v = asciiLower(v)
		cmp = asciiLower(cmp)
	}
	switch a.op {
	case attrEquals:
		return v == cmp
	case attrIncludes:
		if cmp == "" {
			return false
		}
		for _, tok := range strings.Fields(v) {
			if tok == cmp {
				return true
			}
		}
		return false
	case attrDash:
		return v == cmp || strings.HasPrefix(v, cmp+"-")
	case attrPrefix:
		return cmp != "" && strings.HasPrefix(v, cmp)
	case attrSuffix:
		return cmp != "" && strings.HasSuffix(v, cmp)
	case attrSubstring:
		return cmp != "" && strings.Contains(v, cmp)
	}
	return false
}

func (p pseudoSelector) matches(n *Node) bool {
	switch p.kind {
	case pseudoFirstChild:
		idx, total := elementIndex(n)
		return total > 0 && idx == 0
	case pseudoLastChild:
		idx, total := elementIndex(n)
		return total > 0 && idx == total-1
	case pseudoOnlyChild:
		idx, total := elementIndex(n)
		return total == 1 && idx == 0
	case pseudoNthChild:
		idx, total := elementIndex(n)
		if total <= 0 || idx < 0 {
			return false
		}
		i := idx + 1
		if p.a == 0 {
			return i == p.b
		}
		diff := i - p.b
		if diff%p.a != 0 {
			return false
		}
		return diff/p.a >= 0
	case pseudoNot:
		return p.not != nil && !p.not.matches(n)
	}
	return false
}

// elementIndex returns n's 0-based position among its parent's element
// children and the number of those children. Text nodes are not siblings in
// the CSS sense. A node without a parent reports -1, 0.
func elementIndex(n *Node) (int, int) {
	if n == nil || n.IsText() || n.Parent == nil {
		return -1, 0
	}
	idx, total := -1, 0
	for _, c := range n.Parent.Children {
		if c == nil || c.IsText() {
			continue
		}
		if c == n {
			idx = total
		}
		total++
	}
	return idx, total
}

func prevElementSibling(n *Node) *Node {
	if n == nil || n.IsText() || n.Parent == nil {
		return nil
	}
	var prev *Node
	for _, c := range n.Parent.Children {
		if c == nil || c.IsText() {
			continue
		}
		if c == n {
			return prev
		}
		prev = c
	}
	return nil
}

func (c compound) matches(n *Node) bool {
	if n == nil || n.IsText() {
		return false
	}
	if c.tag != "" && !strings.EqualFold(c.tag, n.Tag) {
		return false
	}
	if c.id != "" && c.id != n.ID {
		return false
	}
	for _, want := range c.classes {
		if !n.HasClass(want) {
			return false
		}
	}
	for _, a := range c.attrs {
		if !a.matches(n) {
			return false
		}
	}
	for _, p := range c.pseudos {
		if !p.matches(n) {
			return false
		}
	}
	return true
}

// matches reports whether n matches the selector.
func (s Selector) matches(n *Node) bool {
	if len(s.parts) == 0 || n == nil || n.IsText() {
		return false
	}
	return matchSelectorAt(s.parts, s.combs, len(s.parts)-1, n)
}

func matchSelectorAt(parts []compound, combs []combinator, idx int, n *Node) bool {
	if n == nil || n.IsText() || !parts[idx].matches(n) {
		return false
	}
	if idx == 0 {
		return true
	}
	switch combs[idx-1] {
	case combChild:
		p := n.Parent
		if p == nil || p.Tag == "#root" {
			return false
		}
		return matchSelectorAt(parts, combs, idx-1, p)
	case combAdjacent:
		sib := prevElementSibling(n)
		if sib == nil {
			return false
		}
		return matchSelectorAt(parts, combs, idx-1, sib)
	case combSibling:
		for p := prevElementSibling(n); p != nil; p = prevElementSibling(p) {
			if matchSelectorAt(parts, combs, idx-1, p) {
				return true
			}
		}
		return false
	default:
		for p := n.Parent; p != nil && p.Tag != "#root"; p = p.Parent {
			if matchSelectorAt(parts, combs, idx-1, p) {
				return true
			}
		}
		return false
	}
}

package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
)

var max_itr int

type Regex interface {
	GenerateStrings(alphabet map[rune]bool) []string
}

type Epsilon struct{}

func (eps Epsilon) GenerateStrings(alphabet map[rune]bool) []string {
	return []string{""}
}

type Symbol struct {
	Char rune
}

func (s Symbol) GenerateStrings(alphabet map[rune]bool) []string {

	if alphabet[s.Char] {
		return []string{string(s.Char)}
	}

	return []string{}
}

type Union struct {
	Left, Right Regex
}

func (u Union) GenerateStrings(alphabet map[rune]bool) []string {

	leftStrings := u.Left.GenerateStrings(alphabet)
	rightStrings := u.Right.GenerateStrings(alphabet)

	allStrings := append(leftStrings, rightStrings...)
	return removeDuplicates(allStrings)
}

type Concat struct {
	Left, Right Regex
}

func (c Concat) GenerateStrings(alphabet map[rune]bool) []string {

	leftStrings := c.Left.GenerateStrings(alphabet)
	rightStrings := c.Right.GenerateStrings(alphabet)

	result := []string{}

	for _, leftStr := range leftStrings {
		for _, rightStr := range rightStrings {
			if leftStr == "" && rightStr == "" {
				if !contains(result, "") {
					result = append(result, "")
				}
			} else if leftStr == "" {
				if !contains(result, rightStr) {
					result = append(result, rightStr)
				}
			} else if rightStr == "" {
				if !contains(result, leftStr) {
					result = append(result, leftStr)
				}
			} else {
				newStr := leftStr + rightStr
				if !contains(result, newStr) {
					result = append(result, newStr)
				}
			}
		}
	}

	return result
}

type Star struct {
	Expr Regex
}

func (s Star) GenerateStrings(alphabet map[rune]bool) []string {

	resultSet := make(map[string]bool)
	resultSet[""] = true

	exprStrings := s.Expr.GenerateStrings(alphabet)

	var nonEmptyExprStrings []string
	seenExpr := make(map[string]bool)

	for _, str := range exprStrings {
		if str != "" && !seenExpr[str] {
			nonEmptyExprStrings = append(nonEmptyExprStrings, str)
			seenExpr[str] = true
		}
	}

	if len(nonEmptyExprStrings) == 0 {
		return []string{""}
	}

	previous := []string{""}

	for len(resultSet) <= max_itr {
		var newStrings []string

		for _, prevStr := range previous {
			for _, exprStr := range nonEmptyExprStrings {

				if len(resultSet) >= max_itr {
					break
				}

				newStr := prevStr + exprStr

				if !resultSet[newStr] {
					resultSet[newStr] = true
					newStrings = append(newStrings, newStr)
				}
			}
			if len(resultSet) >= max_itr {
				break
			}
		}

		if len(newStrings) == 0 {
			break
		}

		previous = newStrings
	}

	result := make([]string, 0, len(resultSet))
	for str := range resultSet {
		result = append(result, str)
	}

	return result
}

func removeDuplicates(strs []string) []string {

	seen := make(map[string]bool)
	result := []string{}

	for _, str := range strs {
		if !seen[str] {
			seen[str] = true
			result = append(result, str)
		}
	}
	return result
}

func sortLexicographical(strs []string, alphabetOrder []rune) {
	order := make(map[rune]int, len(alphabetOrder))
	for i, ch := range alphabetOrder {
		order[ch] = i
	}

	sort.Slice(strs, func(i, j int) bool {
		a := []rune(strs[i])
		b := []rune(strs[j])

		n := len(a)
		if len(b) < n {
			n = len(b)
		}

		for k := 0; k < n; k++ {
			if a[k] != b[k] {
				return order[a[k]] < order[b[k]]
			}
		}

		return len(a) < len(b)
	})
}

func GenerateNStrings(regex Regex, alphabet map[rune]bool, n int) []string {

	if regex == nil {
		return []string{}
	}

	allStrings := regex.GenerateStrings(alphabet)

	allStrings = removeDuplicates(allStrings)

	alphabetOrder := getOrderedAlphabet(alphabet)

	sortLexicographical(allStrings, alphabetOrder)

	if len(allStrings) > n {
		return allStrings[:n]
	}
	return allStrings
}

func getOrderedAlphabet(alphabet map[rune]bool) []rune {
	chars := make([]rune, 0, len(alphabet))
	for ch := range alphabet {
		chars = append(chars, ch)
	}
	slices.Sort(chars)
	return chars
}

func contains(strs []string, target string) bool {
	return slices.Contains(strs, target)
}

type Parser struct {
	input    string
	pos      int
	alphabet map[rune]bool
}

func NewParser(input string, alphabet map[rune]bool) *Parser {
	return &Parser{
		input:    strings.ReplaceAll(input, " ", ""),
		pos:      0,
		alphabet: alphabet,
	}
}

func (p *Parser) peek() rune {
	if p.pos >= len(p.input) {
		return 0
	}
	return rune(p.input[p.pos])
}

func (p *Parser) next() rune {
	if p.pos >= len(p.input) {
		return 0
	}
	ch := rune(p.input[p.pos])
	p.pos++
	return ch
}

func (p *Parser) parseExpr() Regex {
	term := p.parseTerm()
	if term == nil {
		return nil
	}

	if p.peek() == '+' {
		p.next()
		right := p.parseExpr()

		if right == nil {
			return nil
		}
		return Union{Left: term, Right: right}
	}
	return term
}

func (p *Parser) parseTerm() Regex {
	factor := p.parseFactor()
	if factor == nil {
		return nil
	}

	if p.peek() != 0 && p.peek() != '+' && p.peek() != ')' {
		term := p.parseTerm()
		if term == nil {
			return nil
		}
		return Concat{Left: factor, Right: term}
	}
	return factor
}

func (p *Parser) parseFactor() Regex {
	primary := p.parsePrimary()
	if primary == nil {
		return nil
	}

	if p.peek() == '*' {
		p.next()
		return Star{Expr: primary}
	}
	return primary
}

func (p *Parser) parsePrimary() Regex {
	if p.pos >= len(p.input) {
		return nil
	}

	ch := p.next()
	switch ch {

	case '(':

		expr := p.parseExpr()
		if expr == nil {
			return nil
		}
		if p.peek() != ')' {
			return nil
		}
		p.next()
		return expr
	case 'е', 'e':
		return Epsilon{}
	case 0:
		return nil
	default:
		if p.alphabet[ch] {
			return Symbol{Char: ch}
		}
		return nil
	}
}

func ParseRegex(input string, alphabet map[rune]bool) (Regex, error) {
	if input == "" {
		return nil, fmt.Errorf("регулярное выражение не может быть пустым")
	}

	parser := NewParser(input, alphabet)
	result := parser.parseExpr()
	if result == nil {
		return nil, fmt.Errorf("ошибка парсинга регулярного выражения")
	}

	if parser.peek() != 0 {
		return nil, fmt.Errorf("неожиданный символ в позиции %d: '%c'", parser.pos, parser.peek())
	}

	return result, nil
}

func readInput(prompt string) string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print(prompt)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func validateAlphabet(input string) (map[rune]bool, error) {
	if input == "" {
		return nil, fmt.Errorf("алфавит не может быть пустым")
	}

	alphabet := make(map[rune]bool)
	for _, ch := range input {
		if ch == ' ' {
			return nil, fmt.Errorf("алфавит не должен содержать пробелы")
		}
		if strings.ContainsRune("+*()e", ch) {
			return nil, fmt.Errorf("символ '%c' зарезервирован для операций", ch)
		}
		if alphabet[ch] {
			return nil, fmt.Errorf("символ '%c' повторяется", ch)
		}
		alphabet[ch] = true
	}
	return alphabet, nil
}

func validateCount(input string) (int, error) {

	if input == "" {
		return 0, fmt.Errorf("количество строк не может быть пустым")
	}
	count, err := strconv.Atoi(input)
	if err != nil || count < 1 {
		return 0, fmt.Errorf("введите положительное целое число")
	}
	if count > 1000 {
		return 0, fmt.Errorf("количество строк не может превышать 1000")
	}
	return count, nil
}

func main() {
	fmt.Println("=== Генератор строк по регулярному выражению ===")
	var alphabet map[rune]bool
	for {
		alphabetInput := readInput("Введите алфавит (символы без пробелов и служебных ( +*e()) ) : ")
		var err error
		alphabet, err = validateAlphabet(alphabetInput)
		if err != nil {
			fmt.Printf("Ошибка: %s\n", err)
			continue
		}
		break
	}

	var regex Regex
	var regexInput string

	for {
		regexInput = readInput("Введите регулярное выражение: ")
		var err error
		regex, err = ParseRegex(regexInput, alphabet)
		if err != nil {
			fmt.Printf("Ошибка парсинга: %s\n", err)
			continue
		}
		break
	}
	if strings.Contains(regexInput, "*") {
		for {
			countInput := readInput("Введите количество итераций для *: ")
			var err error
			max_itr, err = validateCount(countInput)
			max_itr += 1

			if err != nil {
				fmt.Printf("Ошибка: %s\n", err)
				continue
			}
			break
		}
	}

	var count int
	for {
		countInput := readInput("Введите количество строк для вывода: ")
		var err error
		count, err = validateCount(countInput)
		if err != nil {
			fmt.Printf("Ошибка: %s\n", err)
			continue
		}
		break
	}

	fmt.Println("\nОбработка...")
	strings := GenerateNStrings(regex, alphabet, count)

	fmt.Printf("\nРезультат:\n")
	fmt.Printf("Алфавит: {%s}\n", string(getOrderedAlphabet(alphabet)))
	fmt.Printf("Регулярное выражение: %s\n", regexInput)
	fmt.Printf("Сгенерировано строк: %d\n", len(strings))

	if len(strings) > 0 {
		fmt.Printf("\nСтроки в лексикографическом порядке:\n")
		for i, str := range strings {
			if str == "" {
				fmt.Printf("%3d: ε\n", i+1)
			} else {
				fmt.Printf("%3d: %s\n", i+1, str)
			}
		}
	} else {
		fmt.Println("\nНет строк, соответствующих регулярному выражению")
	}
}

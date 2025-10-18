package grep

import (
	"bufio"
	"errors"
	"io"
	"regexp"
	"strings"
)

// Options описывает параметры фильтрации и форматирования вывода, аналогичные флагам grep.
type Options struct {
	// Before — сколько строк контекста печатать ДО совпавшей строки.
	Before int
	// After — сколько строк контекста печатать ПОСЛЕ совпавшей строки.
	After int
	// CountOnly — печатать только количество совпавших строк (без самих строк и контекста).
	CountOnly bool
	// IgnoreCase — игнорировать регистр (регистронезависимый поиск).
	IgnoreCase bool
	// Invert — инвертировать условие (выбирать строки, не совпадающие с шаблоном).
	Invert bool
	// Fixed — воспринимать шаблон как фиксированную подстроку (не регулярное выражение).
	Fixed bool
	// LineNumber — печатать номер строки перед каждой выведенной строкой.
	LineNumber bool
}

// OutputLine представляет собой строку, выбранную для вывода, с признаком, является ли она совпадением или контекстом.
type OutputLine struct {
	// Index — индекс строки (с нуля) во входном массиве.
	Index int
	// Text — содержимое строки без завершающего перевода строки.
	Text string
	// IsMatch — признак того, что эта строка непосредственно соответствует шаблону (до инверсии), а не просто попала в контекст.
	IsMatch bool
}

// CompileMatcher строит предикат для строки по заданному шаблону и режимам сопоставления.
// Возвращаемая функция отвечает на вопрос: «совпадает ли строка с шаблоном?».
func CompileMatcher(pattern string, fixed bool, ignoreCase bool) (func(string) bool, error) {
	if fixed {
		if ignoreCase {
			patternLower := strings.ToLower(pattern)
			return func(line string) bool {
				return strings.Contains(strings.ToLower(line), patternLower)
			}, nil
		}
		return func(line string) bool {
			return strings.Contains(line, pattern)
		}, nil
	}

	if ignoreCase {
		pattern = "(?i)" + pattern
	}

	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	return func(line string) bool {
		return re.MatchString(line)
	}, nil
}

// ReadLines считывает все строки из io.Reader с помощью bufio.Scanner.
// Возвращает срез строк без завершающих символов новой строки.
func ReadLines(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	// Увеличиваем буфер, чтобы корректно обрабатывать длинные строки.
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)
	lines := make([]string, 0, 256)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return lines, nil
}

// Grep выполняет отбор строк по предикату и параметрам, возвращая набор строк для печати
// и количество «первичных» совпадений (без учета строк контекста).
// Если включён режим CountOnly, возвращаемый список строк пуст, а число совпадений содержит искомый счётчик.
func Grep(lines []string, matcher func(string) bool, opts Options) ([]OutputLine, int, error) {
	if matcher == nil {
		return nil, 0, errors.New("nil matcher")
	}
	lineCount := len(lines)
	if lineCount == 0 {
		return nil, 0, nil
	}

	// primary[i] — признак, что i‑я строка соответствует условию (с учётом инверсии).
	primary := make([]bool, lineCount)
	matchCount := 0
	for i := 0; i < lineCount; i++ {
		m := matcher(lines[i])
		if opts.Invert {
			m = !m
		}
		primary[i] = m
		if m {
			matchCount++
		}
	}

	if opts.CountOnly {
		return nil, matchCount, nil
	}

	// toPrint[j] — необходимо ли выводить j‑ю строку (совпадение или попала в контекст).
	toPrint := make([]bool, lineCount)
	for i := 0; i < lineCount; i++ {
		if !primary[i] {
			continue
		}
		// Диапазон контекста для совпадения на i‑й строке.
		start := i - opts.Before
		if start < 0 {
			start = 0
		}
		end := i + opts.After
		if end >= lineCount {
			end = lineCount - 1
		}
		for j := start; j <= end; j++ {
			toPrint[j] = true
		}
	}

	result := make([]OutputLine, 0)
	for i := 0; i < lineCount; i++ {
		if !toPrint[i] {
			continue
		}
		result = append(result, OutputLine{Index: i, Text: lines[i], IsMatch: primary[i]})
	}
	return result, matchCount, nil
}

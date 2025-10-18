package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	engine "github.com/K1la/gogrep/internal/grep"
)

// intFlag — вспомогательный тип для целочисленных флагов (-A, -B, -C),
// позволяющий отличить «флаг не задан» от «флаг задан значением 0».
type intFlag struct {
	value   int
	setFlag bool
}

// Set парсит значение флага из строки и помечает флаг как заданный.
func (i *intFlag) Set(s string) error {
	var v int
	_, err := fmt.Sscan(s, &v)
	if err != nil {
		return err
	}
	i.value = v
	i.setFlag = true
	return nil
}

// String возвращает строковое представление значения флага.
func (i *intFlag) String() string { return fmt.Sprintf("%d", i.value) }

// usage печатает краткую справку по использованию.
func usage() {
	_, err := fmt.Fprintln(flag.CommandLine.Output(), "Usage: grep [OPTIONS] PATTERN [FILE]")
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}

// openInput открывает файл или возвращает stdin, если файл не указан или задан как "-".
func openInput(filename string) (io.ReadCloser, error) {
	if filename == "" || filename == "-" {
		return os.Stdin, nil
	}
	return os.Open(filename)
}

func main() {
	// Объявление поддерживаемых флагов.
	var (
		aFlag      intFlag
		bFlag      intFlag
		cFlag      intFlag
		countOnly  bool
		ignoreCase bool
		invert     bool
		fixed      bool
		lineNumber bool
	)

	flag.Var(&aFlag, "A", "")
	flag.Var(&bFlag, "B", "")
	flag.Var(&cFlag, "C", "")
	flag.BoolVar(&countOnly, "c", false, "")
	flag.BoolVar(&ignoreCase, "i", false, "")
	flag.BoolVar(&invert, "v", false, "")
	flag.BoolVar(&fixed, "F", false, "")
	flag.BoolVar(&lineNumber, "n", false, "")
	flag.Usage = usage
	flag.Parse()

	// Обязателен хотя бы один позиционный аргумент — шаблон поиска.
	if flag.NArg() < 1 {
		usage()
		os.Exit(2)
	}

	pattern := flag.Arg(0)
	filename := ""
	if flag.NArg() >= 2 {
		filename = flag.Arg(1)
	}
	// Поддерживаем один файл или stdin. Несколько файлов не обрабатываем.
	if flag.NArg() > 2 {
		_, _ = fmt.Fprintln(os.Stderr, "error: multiple files are not supported; provide a single FILE or use stdin")
		os.Exit(2)
	}

	before := 0
	after := 0
	// -C задаёт симметричный контекст (и до, и после). Если указан, перекрывает значения по умолчанию.
	if cFlag.setFlag {
		if cFlag.value < 0 {
			_, _ = fmt.Fprintln(os.Stderr, "error: -C expects a non-negative integer")
			os.Exit(2)
		}
		before = cFlag.value
		after = cFlag.value
	}
	// -A и -B при наличии переопределяют соответствующие стороны контекста.
	if aFlag.setFlag {
		if aFlag.value < 0 {
			_, _ = fmt.Fprintln(os.Stderr, "error: -A expects a non-negative integer")
			os.Exit(2)
		}
		after = aFlag.value
	}
	if bFlag.setFlag {
		if bFlag.value < 0 {
			_, _ = fmt.Fprintln(os.Stderr, "error: -B expects a non-negative integer")
			os.Exit(2)
		}
		before = bFlag.value
	}

	r, err := openInput(filename)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	// Закрываем файл только если это не stdin.
	var closer io.Closer
	if f, ok := r.(*os.File); ok && f.Fd() != os.Stdin.Fd() {
		closer = f
	}
	if closer != nil {
		defer func() {
			err := closer.Close()
			if err != nil {
				_, _ = fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
		}()
	}

	// Читаем все строки входа.
	lines, err := engine.ReadLines(r)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	// Строим предикат поиска по шаблону и флагам (-F, -i).
	matcher, err := engine.CompileMatcher(pattern, fixed, ignoreCase)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	// Настройки выбора строк и форматирования вывода.
	opts := engine.Options{
		Before:     before,
		After:      after,
		CountOnly:  countOnly,
		IgnoreCase: ignoreCase,
		Invert:     invert,
		Fixed:      fixed,
		LineNumber: lineNumber,
	}

	// Выполняем поиск. Возвращаются строки для печати и количество совпадений.
	output, matchCount, err := engine.Grep(lines, matcher, opts)
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	// Режим подсчёта (-c): печатаем только число совпавших строк и корректный код возврата.
	if countOnly {
		fmt.Printf("%d\n", matchCount)
		if matchCount > 0 {
			os.Exit(0)
		}
		os.Exit(1)
	}

	prevIndex := -2
	withContext := before > 0 || after > 0
	for _, line := range output {
		// Между разрывами контекстных блоков печатаем разделитель "--",
		// если запрошен контекст (-A/-B/-C).
		if withContext && prevIndex >= 0 && line.Index-prevIndex > 1 {
			fmt.Println("--")
		}
		// В режиме -n печатаем номера строк. Для контекста используем разделитель '-' (как в GNU grep).
		if lineNumber {
			sep := ":"
			if !line.IsMatch {
				sep = "-"
			}
			fmt.Printf("%d%s%s\n", line.Index+1, sep, line.Text)
		} else {
			fmt.Println(line.Text)
		}
		prevIndex = line.Index
	}

	// Коды возврата совместимы с grep: 0 — найдены совпадения, 1 — не найдено, 2 — ошибка.
	if matchCount > 0 {
		os.Exit(0)
	}
	os.Exit(1)
}

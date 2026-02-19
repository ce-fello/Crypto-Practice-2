package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math/big"
	"sort"
	"strings"

	"Crypto_Practice_2/internal/ecc"
)

var (
	errBack = errors.New("back")
	errMenu = errors.New("menu")
	errExit = errors.New("exit")
)

const maxScanTokenSize = 1 << 20

// App provides interactive CLI flows.
type App struct {
	scanner *bufio.Scanner
	out     io.Writer
}

func NewApp(in io.Reader, out io.Writer) *App {
	s := bufio.NewScanner(in)
	s.Buffer(make([]byte, 0, 1024), maxScanTokenSize)
	return &App{scanner: s, out: out}
}

func (a *App) Run() error {
	for {
		a.printMenu()
		line, err := a.readLine("Выберите действие: ")
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}

		norm := normalize(line)
		switch norm {
		case "0", "exit", "quit":
			return nil
		case "1":
			if err := a.runBuildFlow(); err != nil {
				if errors.Is(err, errExit) || errors.Is(err, io.EOF) {
					return nil
				}
				return err
			}
		case "2":
			if err := a.runMultiplyFlow(); err != nil {
				if errors.Is(err, errExit) || errors.Is(err, io.EOF) {
					return nil
				}
				return err
			}
		case "3":
			if err := a.runSubgroupFlow(); err != nil {
				if errors.Is(err, errExit) || errors.Is(err, io.EOF) {
					return nil
				}
				return err
			}
		case "menu", "back":
			continue
		case "":
			a.printError("пустой ввод пункта меню")
			continue
		default:
			a.printError("некорректный пункт меню")
		}
	}
}

func (a *App) printMenu() {
	fmt.Fprintln(a.out)
	fmt.Fprintln(a.out, "========== ECC CLI ==========")
	fmt.Fprintln(a.out, "1) Построить и исследовать кривую")
	fmt.Fprintln(a.out, "2) Вычислить кратную точку kP")
	fmt.Fprintln(a.out, "3) Найти подгруппы простого порядка")
	fmt.Fprintln(a.out, "0) Выход")
	fmt.Fprintln(a.out, "Команды: back, menu, exit")
}

func (a *App) runBuildFlow() error {
	fmt.Fprintln(a.out)
	fmt.Fprintln(a.out, "--- Построение и исследование кривой ---")

	for {
		curve, err := a.promptCurve()
		if err != nil {
			if errors.Is(err, errBack) || errors.Is(err, errMenu) {
				return nil
			}
			return err
		}

		order, err := curve.GroupOrder()
		if err != nil {
			a.printError(err.Error())
			continue
		}

		mode, err := a.promptDisplayMode()
		if err != nil {
			if errors.Is(err, errBack) || errors.Is(err, errMenu) {
				return nil
			}
			return err
		}

		fmt.Fprintf(a.out, "Кривая: y^2 = x^3 + %dx + %d (mod %d)\n", curve.A, curve.B, curve.P)
		fmt.Fprintf(a.out, "Порядок группы |E| = %d\n", order)

		switch mode {
		case "full":
			points, _, err := curve.EnumeratePoints(0)
			if err != nil {
				a.printError(err.Error())
				continue
			}
			a.printPoints(points, false)
		case "partial":
			points, partial, err := curve.EnumeratePoints(20)
			if err != nil {
				a.printError(err.Error())
				continue
			}
			a.printPoints(points, partial)
		}

		return a.awaitPostActionCommand()
	}
}

func (a *App) runMultiplyFlow() error {
	fmt.Fprintln(a.out)
	fmt.Fprintln(a.out, "--- Вычисление кратной точки kP ---")

	for {
		curve, err := a.promptCurve()
		if err != nil {
			if errors.Is(err, errBack) || errors.Is(err, errMenu) {
				return nil
			}
			return err
		}

		pt, err := a.promptPoint(curve)
		if err != nil {
			if errors.Is(err, errBack) || errors.Is(err, errMenu) {
				return nil
			}
			return err
		}

		k, err := a.promptInt("Введите k (k >= 0): ", false)
		if err != nil {
			if errors.Is(err, errBack) || errors.Is(err, errMenu) {
				return nil
			}
			return err
		}

		res, err := curve.ScalarMul(k, pt)
		if err != nil {
			a.printError(err.Error())
			continue
		}

		if res.Infinity {
			fmt.Fprintln(a.out, "Результат: бесконечно удаленная точка O")
		} else {
			fmt.Fprintf(a.out, "Результат: (%d,%d)\n", res.X, res.Y)
		}

		return a.awaitPostActionCommand()
	}
}

func (a *App) runSubgroupFlow() error {
	fmt.Fprintln(a.out)
	fmt.Fprintln(a.out, "--- Поиск подгрупп простого порядка ---")

	for {
		curve, err := a.promptCurve()
		if err != nil {
			if errors.Is(err, errBack) || errors.Is(err, errMenu) {
				return nil
			}
			return err
		}

		order, subgroups, err := curve.FindPrimeOrderSubgroups()
		if err != nil {
			a.printError(err.Error())
			continue
		}

		fmt.Fprintf(a.out, "Порядок группы |E| = %d\n", order)
		if len(subgroups) == 0 {
			fmt.Fprintln(a.out, "Подгруппы простого порядка не найдены")
		} else {
			fmt.Fprintln(a.out, "Найденные подгруппы:")
			for _, sg := range subgroups {
				fmt.Fprintf(a.out, "- порядок %d, генератор %s\n", sg.Order, sg.Generator.String())
			}
		}

		return a.awaitPostActionCommand()
	}
}

func (a *App) promptCurve() (ecc.Curve, error) {
	for {
		p, err := a.promptInt("Введите p: ", false)
		if err != nil {
			return ecc.Curve{}, err
		}
		if err := ecc.ValidatePrimeModulus(p); err != nil {
			a.printError(err.Error())
			continue
		}
		aVal, err := a.promptInt("Введите a: ", true)
		if err != nil {
			return ecc.Curve{}, err
		}
		bVal, err := a.promptInt("Введите b: ", true)
		if err != nil {
			return ecc.Curve{}, err
		}

		curve, err := ecc.NewCurve(p, aVal, bVal)
		if err != nil {
			a.printError(err.Error())
			continue
		}

		return curve, nil
	}
}

func (a *App) promptPoint(curve ecc.Curve) (ecc.Point, error) {
	for {
		x, err := a.promptInt("Введите x точки P: ", true)
		if err != nil {
			return ecc.Point{}, err
		}
		y, err := a.promptInt("Введите y точки P: ", true)
		if err != nil {
			return ecc.Point{}, err
		}

		pt := curve.NormalizePoint(ecc.Point{X: x, Y: y})
		if !curve.IsOnCurve(pt) {
			a.printError("точка не принадлежит кривой")
			continue
		}
		return pt, nil
	}
}

func (a *App) promptDisplayMode() (string, error) {
	for {
		line, err := a.readLine("Режим отображения группы (full/partial): ")
		if err != nil {
			return "", err
		}
		if cmdErr := parseControlCommand(line); cmdErr != nil {
			return "", cmdErr
		}

		norm := normalize(line)
		switch norm {
		case "full", "полностью", "полный":
			return "full", nil
		case "partial", "частично", "часть":
			return "partial", nil
		default:
			a.printError("неверный режим, используйте full или partial")
		}
	}
}

func (a *App) promptInt(prompt string, allowNegative bool) (int64, error) {
	for {
		line, err := a.readLine(prompt)
		if err != nil {
			return 0, err
		}
		if cmdErr := parseControlCommand(line); cmdErr != nil {
			return 0, cmdErr
		}

		token := strings.TrimSpace(line)
		if token == "" {
			a.printError("пустой ввод")
			continue
		}

		v, ok := new(big.Int).SetString(token, 10)
		if !ok {
			a.printError("некорректный ввод числа")
			continue
		}
		if !allowNegative && v.Sign() < 0 {
			a.printError("число должно быть неотрицательным")
			continue
		}
		if !v.IsInt64() {
			a.printError("слишком большое число")
			continue
		}

		return v.Int64(), nil
	}
}

func (a *App) awaitPostActionCommand() error {
	for {
		line, err := a.readLine("Введите menu для возврата в меню или exit для выхода: ")
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}

		norm := normalize(line)
		switch norm {
		case "", "menu", "back":
			return nil
		case "exit", "quit", "0":
			return errExit
		default:
			a.printError("ожидается menu, back или exit")
		}
	}
}

func (a *App) printPoints(points []ecc.Point, partial bool) {
	fmt.Fprintf(a.out, "Конечные точки (%d):\n", len(points))
	if len(points) > 0 {
		sorted := make([]ecc.Point, len(points))
		copy(sorted, points)
		sort.Slice(sorted, func(i, j int) bool {
			if sorted[i].X == sorted[j].X {
				return sorted[i].Y < sorted[j].Y
			}
			return sorted[i].X < sorted[j].X
		})
		for _, pt := range sorted {
			fmt.Fprintf(a.out, "%s ", pt.String())
		}
		fmt.Fprintln(a.out)
	}
	if partial {
		fmt.Fprintln(a.out, "Показана частичная выборка точек")
	}
	fmt.Fprintln(a.out, "Точка бесконечности: O")
}

func (a *App) readLine(prompt string) (string, error) {
	fmt.Fprint(a.out, prompt)
	if !a.scanner.Scan() {
		if err := a.scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return a.scanner.Text(), nil
}

func (a *App) printError(message string) {
	fmt.Fprintf(a.out, "Ошибка: %s\n", message)
}

func parseControlCommand(raw string) error {
	switch normalize(raw) {
	case "back":
		return errBack
	case "menu":
		return errMenu
	case "exit", "quit":
		return errExit
	default:
		return nil
	}
}

func normalize(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

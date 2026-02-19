package main_test

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	menuBuildAction    = "1"
	menuMultiplyAction = "2"
	menuSubgroupAction = "3"
	menuExitAction     = "0"

	cmdBack = "back"
	cmdMenu = "menu"
	cmdExit = "exit"
)

var panicPattern = regexp.MustCompile(`(?i)panic:|fatal error:`)

type cliRunResult struct {
	Output   string
	Err      error
	ExitCode int
	TimedOut bool
}

func TestCLIDefinitionOfDone(t *testing.T) {
	bin := mustBuildCLIBinary(t)

	t.Run("menu_navigation", func(t *testing.T) {
		t.Run("shows_menu_and_exits_with_zero", func(t *testing.T) {
			res := runCLISession(t, bin, lines(menuExitAction))
			assertGracefulSession(t, res)
			assertMenuIsVisible(t, res.Output)
		})

		t.Run("shows_menu_and_exits_with_exit_keyword", func(t *testing.T) {
			res := runCLISession(t, bin, lines(cmdExit))
			assertGracefulSession(t, res)
			assertMenuIsVisible(t, res.Output)
		})

		t.Run("handles_non_numeric_menu_choice", func(t *testing.T) {
			res := runCLISession(t, bin, lines("not-a-number", menuExitAction))
			assertGracefulSession(t, res)
			assertHasErrorMessage(t, res.Output)
		})

		t.Run("handles_out_of_range_menu_choice", func(t *testing.T) {
			res := runCLISession(t, bin, lines("999", menuExitAction))
			assertGracefulSession(t, res)
			assertHasErrorMessage(t, res.Output)
		})

		t.Run("handles_empty_menu_choice", func(t *testing.T) {
			res := runCLISession(t, bin, lines("", menuExitAction))
			assertGracefulSession(t, res)
			assertHasErrorMessage(t, res.Output)
		})

		t.Run("handles_eof_without_hang_or_panic", func(t *testing.T) {
			res := runCLISessionRaw(t, bin, []byte(""), 4*time.Second)
			assertNoHangNoPanic(t, res)
		})
	})

	t.Run("curve_build_and_research", func(t *testing.T) {
		t.Run("builds_valid_curve_and_calculates_order", func(t *testing.T) {
			res := runCLISession(t, bin, lines(
				menuBuildAction,
				"17",
				"2",
				"2",
				"full",
				cmdMenu,
				menuExitAction,
			))
			assertGracefulSession(t, res)
			assertOrderMentioned(t, res.Output, 19)
		})

		t.Run("accepts_a_and_b_outside_field_with_mod_normalization", func(t *testing.T) {
			res := runCLISession(t, bin, lines(
				menuBuildAction,
				"17",
				"19",
				"36",
				"full",
				cmdMenu,
				menuExitAction,
			))
			assertGracefulSession(t, res)
			assertOrderMentioned(t, res.Output, 19)
		})

		t.Run("rejects_composite_p", func(t *testing.T) {
			res := runCLISession(t, bin, lines(
				menuBuildAction,
				"15",
				"17",
				"2",
				"2",
				"full",
				cmdMenu,
				menuExitAction,
			))
			assertGracefulSession(t, res)
			assertHasErrorMessage(t, res.Output)
			assertOrderMentioned(t, res.Output, 19)
		})

		t.Run("rejects_p_less_or_equal_3", func(t *testing.T) {
			res := runCLISession(t, bin, lines(
				menuBuildAction,
				"3",
				"17",
				"2",
				"2",
				"full",
				cmdMenu,
				menuExitAction,
			))
			assertGracefulSession(t, res)
			assertHasErrorMessage(t, res.Output)
			assertOrderMentioned(t, res.Output, 19)
		})

		t.Run("rejects_non_numeric_p", func(t *testing.T) {
			res := runCLISession(t, bin, lines(
				menuBuildAction,
				"abc",
				"17",
				"2",
				"2",
				"full",
				cmdMenu,
				menuExitAction,
			))
			assertGracefulSession(t, res)
			assertHasErrorMessage(t, res.Output)
			assertOrderMentioned(t, res.Output, 19)
		})

		t.Run("rejects_non_numeric_a", func(t *testing.T) {
			res := runCLISession(t, bin, lines(
				menuBuildAction,
				"17",
				"abc",
				"2",
				"2",
				"full",
				cmdMenu,
				menuExitAction,
			))
			assertGracefulSession(t, res)
			assertHasErrorMessage(t, res.Output)
			assertOrderMentioned(t, res.Output, 19)
		})

		t.Run("rejects_non_numeric_b", func(t *testing.T) {
			res := runCLISession(t, bin, lines(
				menuBuildAction,
				"17",
				"2",
				"xyz",
				"2",
				"full",
				cmdMenu,
				menuExitAction,
			))
			assertGracefulSession(t, res)
			assertHasErrorMessage(t, res.Output)
			assertOrderMentioned(t, res.Output, 19)
		})

		t.Run("rejects_singular_curve", func(t *testing.T) {
			res := runCLISession(t, bin, lines(
				menuBuildAction,
				"5",
				"0",
				"0",
				cmdMenu,
				menuExitAction,
			))
			assertGracefulSession(t, res)
			assertHasErrorMessage(t, res.Output)
		})

		t.Run("supports_back_from_p_prompt", func(t *testing.T) {
			res := runCLISession(t, bin, lines(menuBuildAction, cmdBack, menuExitAction))
			assertGracefulSession(t, res)
			assertMenuAppearsAtLeast(t, res.Output, 2)
		})

		t.Run("supports_back_from_a_prompt", func(t *testing.T) {
			res := runCLISession(t, bin, lines(menuBuildAction, "17", cmdBack, cmdBack, menuExitAction))
			assertGracefulSession(t, res)
			assertMenuAppearsAtLeast(t, res.Output, 2)
		})

		t.Run("supports_back_from_b_prompt", func(t *testing.T) {
			res := runCLISession(t, bin, lines(menuBuildAction, "17", "2", cmdBack, cmdBack, cmdBack, menuExitAction))
			assertGracefulSession(t, res)
			assertMenuAppearsAtLeast(t, res.Output, 2)
		})

		t.Run("handles_extremely_long_numeric_input_without_crash", func(t *testing.T) {
			res := runCLISession(t, bin, lines(menuBuildAction, strings.Repeat("9", 20000), cmdBack, menuExitAction))
			assertNoHangNoPanic(t, res)
			assertHasErrorMessage(t, res.Output)
		})
	})

	t.Run("point_multiplication", func(t *testing.T) {
		t.Run("computes_known_multiple", func(t *testing.T) {
			res := runCLISession(t, bin, lines(
				menuMultiplyAction,
				"17", "2", "2",
				"5", "1",
				"2",
				cmdMenu,
				menuExitAction,
			))
			assertGracefulSession(t, res)
			assertPointMentioned(t, res.Output, 6, 3)
		})

		t.Run("k_zero_returns_point_at_infinity", func(t *testing.T) {
			res := runCLISession(t, bin, lines(
				menuMultiplyAction,
				"17", "2", "2",
				"5", "1",
				"0",
				cmdMenu,
				menuExitAction,
			))
			assertGracefulSession(t, res)
			assertInfinityMentioned(t, res.Output)
		})

		t.Run("k_equals_order_returns_point_at_infinity", func(t *testing.T) {
			res := runCLISession(t, bin, lines(
				menuMultiplyAction,
				"17", "2", "2",
				"5", "1",
				"19",
				cmdMenu,
				menuExitAction,
			))
			assertGracefulSession(t, res)
			assertInfinityMentioned(t, res.Output)
		})

		t.Run("k_greater_than_order_wraps_correctly", func(t *testing.T) {
			res := runCLISession(t, bin, lines(
				menuMultiplyAction,
				"17", "2", "2",
				"5", "1",
				"19007",
				cmdMenu,
				menuExitAction,
			))
			assertGracefulSession(t, res)
			assertPointMentioned(t, res.Output, 0, 6)
		})

		t.Run("doubling_point_with_y_zero_returns_point_at_infinity", func(t *testing.T) {
			res := runCLISession(t, bin, lines(
				menuMultiplyAction,
				"97", "2", "3",
				"30", "0",
				"2",
				cmdMenu,
				menuExitAction,
			))
			assertGracefulSession(t, res)
			assertInfinityMentioned(t, res.Output)
		})

		t.Run("rejects_point_not_on_curve", func(t *testing.T) {
			res := runCLISession(t, bin, lines(
				menuMultiplyAction,
				"17", "2", "2",
				"1", "1",
				"2",
				cmdMenu,
				menuExitAction,
			))
			assertGracefulSession(t, res)
			assertHasErrorMessage(t, res.Output)
		})

		t.Run("rejects_negative_k", func(t *testing.T) {
			res := runCLISession(t, bin, lines(
				menuMultiplyAction,
				"17", "2", "2",
				"5", "1",
				"-3",
				cmdMenu,
				menuExitAction,
			))
			assertGracefulSession(t, res)
			assertHasErrorMessage(t, res.Output)
		})

		t.Run("rejects_non_numeric_k", func(t *testing.T) {
			res := runCLISession(t, bin, lines(
				menuMultiplyAction,
				"17", "2", "2",
				"5", "1",
				"abc",
				"2",
				cmdMenu,
				menuExitAction,
			))
			assertGracefulSession(t, res)
			assertHasErrorMessage(t, res.Output)
			assertPointMentioned(t, res.Output, 6, 3)
		})

		t.Run("supports_back_navigation", func(t *testing.T) {
			res := runCLISession(t, bin, lines(
				menuMultiplyAction,
				"17",
				cmdBack,
				menuExitAction,
			))
			assertGracefulSession(t, res)
			assertMenuAppearsAtLeast(t, res.Output, 2)
		})

		t.Run("handles_eof_mid_flow_without_panic", func(t *testing.T) {
			res := runCLISessionRaw(t, bin, []byte(lines(menuMultiplyAction, "17", "2", "2", "5", "1")), 4*time.Second)
			assertNoHangNoPanic(t, res)
		})
	})

	t.Run("prime_order_subgroups", func(t *testing.T) {
		t.Run("finds_prime_subgroup_for_prime_order_group", func(t *testing.T) {
			res := runCLISession(t, bin, lines(menuSubgroupAction, "17", "2", "2", cmdMenu, menuExitAction))
			assertGracefulSession(t, res)
			assertOrderMentioned(t, res.Output, 19)
			assertSubgroupOrderMentioned(t, res.Output, 19)
		})

		t.Run("finds_prime_subgroups_for_group_order_100", func(t *testing.T) {
			res := runCLISession(t, bin, lines(menuSubgroupAction, "97", "2", "3", cmdMenu, menuExitAction))
			assertGracefulSession(t, res)
			assertOrderMentioned(t, res.Output, 100)
			assertSubgroupOrderMentioned(t, res.Output, 2)
			assertSubgroupOrderMentioned(t, res.Output, 5)
		})

		t.Run("finds_prime_subgroups_for_group_order_34", func(t *testing.T) {
			res := runCLISession(t, bin, lines(menuSubgroupAction, "43", "1", "1", cmdMenu, menuExitAction))
			assertGracefulSession(t, res)
			assertOrderMentioned(t, res.Output, 34)
			assertSubgroupOrderMentioned(t, res.Output, 2)
			assertSubgroupOrderMentioned(t, res.Output, 17)
		})

		t.Run("rejects_invalid_curve_in_subgroup_flow", func(t *testing.T) {
			res := runCLISession(t, bin, lines(menuSubgroupAction, "17", "0", "0", cmdMenu, menuExitAction))
			assertGracefulSession(t, res)
			assertHasErrorMessage(t, res.Output)
		})

		t.Run("supports_back_navigation", func(t *testing.T) {
			res := runCLISession(t, bin, lines(menuSubgroupAction, cmdBack, menuExitAction))
			assertGracefulSession(t, res)
			assertMenuAppearsAtLeast(t, res.Output, 2)
		})
	})

	t.Run("resilience_and_stability", func(t *testing.T) {
		t.Run("handles_binary_garbage_input_without_panic", func(t *testing.T) {
			input := []byte{0xff, 0xfe, 0xfd, '\n', '0', '\n'}
			res := runCLISessionRaw(t, bin, input, 4*time.Second)
			assertNoHangNoPanic(t, res)
		})

		t.Run("handles_very_long_text_without_hang", func(t *testing.T) {
			res := runCLISessionRaw(t, bin, []byte(strings.Repeat("x", 250000)+"\n0\n"), 4*time.Second)
			assertNoHangNoPanic(t, res)
		})

		t.Run("recovers_after_multiple_invalid_entries", func(t *testing.T) {
			res := runCLISession(t, bin, lines(
				"foo",
				"-1",
				"999",
				menuBuildAction,
				"17", "2", "2",
				"full",
				cmdMenu,
				menuExitAction,
			))
			assertGracefulSession(t, res)
			assertHasErrorMessage(t, res.Output)
			assertOrderMentioned(t, res.Output, 19)
		})

		t.Run("handles_repeated_back_and_menu_commands_without_state_corruption", func(t *testing.T) {
			res := runCLISession(t, bin, lines(
				cmdBack,
				cmdMenu,
				cmdBack,
				cmdMenu,
				menuBuildAction,
				"17", "2", "2",
				"full",
				cmdMenu,
				menuExitAction,
			))
			assertGracefulSession(t, res)
			assertOrderMentioned(t, res.Output, 19)
		})

		t.Run("deterministic_for_same_input", func(t *testing.T) {
			script := lines(menuMultiplyAction, "17", "2", "2", "5", "1", "2", cmdMenu, menuExitAction)
			res1 := runCLISession(t, bin, script)
			res2 := runCLISession(t, bin, script)
			assertGracefulSession(t, res1)
			assertGracefulSession(t, res2)
			assertPointMentioned(t, res1.Output, 6, 3)
			assertPointMentioned(t, res2.Output, 6, 3)
		})

		t.Run("works_in_multiple_parallel_processes", func(t *testing.T) {
			const workers = 4
			script := lines(menuMultiplyAction, "17", "2", "2", "5", "1", "2", cmdMenu, menuExitAction)

			var wg sync.WaitGroup
			wg.Add(workers)

			errCh := make(chan error, workers)
			for i := 0; i < workers; i++ {
				go func() {
					defer wg.Done()
					res := runCLISessionWithTimeout(bin, []byte(script), 6*time.Second)
					if res.TimedOut {
						errCh <- fmt.Errorf("session timed out")
						return
					}
					if panicPattern.MatchString(res.Output) {
						errCh <- fmt.Errorf("panic detected in output")
						return
					}
					if res.Err != nil {
						errCh <- fmt.Errorf("unexpected process error: %w", res.Err)
						return
					}
					if !regexp.MustCompile(`\(\s*6\s*[,;]\s*3\s*\)`).MatchString(res.Output) &&
						!regexp.MustCompile(`(?is)x\s*=\s*6[^0-9-]+y\s*=\s*3`).MatchString(res.Output) {
						errCh <- fmt.Errorf("expected point (6,3) not found")
						return
					}
				}()
			}

			wg.Wait()
			close(errCh)

			for err := range errCh {
				t.Fatalf("parallel run failed: %v", err)
			}
		})
	})
}

func mustBuildCLIBinary(t *testing.T) string {
	t.Helper()

	bin := filepath.Join(t.TempDir(), "ecc-cli-test")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/ecc-cli")
	cmd.Dir = "."
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to build CLI binary from ./cmd/ecc-cli: %v\n%s", err, string(out))
	}
	return bin
}

func runCLISession(t *testing.T, bin string, input string) cliRunResult {
	t.Helper()
	return runCLISessionWithTimeout(bin, []byte(input), 6*time.Second)
}

func runCLISessionRaw(t *testing.T, bin string, input []byte, timeout time.Duration) cliRunResult {
	t.Helper()
	return runCLISessionWithTimeout(bin, input, timeout)
}

func runCLISessionWithTimeout(bin string, input []byte, timeout time.Duration) cliRunResult {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, bin)
	cmd.Dir = "."
	cmd.Stdin = bytes.NewReader(input)

	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf

	err := cmd.Run()
	out := normalizeOutput(buf.String())

	res := cliRunResult{
		Output: out,
		Err:    err,
	}

	if ctx.Err() == context.DeadlineExceeded {
		res.TimedOut = true
	}

	switch {
	case err == nil:
		res.ExitCode = 0
	case isExitErr(err):
		res.ExitCode = err.(*exec.ExitError).ExitCode()
	default:
		res.ExitCode = -1
	}

	return res
}

func isExitErr(err error) bool {
	_, ok := err.(*exec.ExitError)
	return ok
}

func lines(parts ...string) string {
	return strings.Join(parts, "\n") + "\n"
}

func normalizeOutput(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return s
}

func assertGracefulSession(t *testing.T, res cliRunResult) {
	t.Helper()
	assertNoHangNoPanic(t, res)
	if res.Err != nil {
		t.Fatalf("expected graceful exit with code 0, got code=%d, err=%v\nOutput:\n%s", res.ExitCode, res.Err, res.Output)
	}
}

func assertNoHangNoPanic(t *testing.T, res cliRunResult) {
	t.Helper()
	if res.TimedOut {
		t.Fatalf("CLI hung (timeout exceeded). Output so far:\n%s", res.Output)
	}
	if panicPattern.MatchString(res.Output) {
		t.Fatalf("CLI panicked. Output:\n%s", res.Output)
	}
}

func assertMenuIsVisible(t *testing.T, out string) {
	t.Helper()
	assertContainsAnyCI(t, out, "постро", "build")
	assertContainsAnyCI(t, out, "крив", "curve")
	assertContainsAnyCI(t, out, "кратн", "multiply", "scalar")
	assertContainsAnyCI(t, out, "подгруп", "subgroup")
	assertContainsAnyCI(t, out, "выход", "exit", "quit")
}

func assertMenuAppearsAtLeast(t *testing.T, out string, minCount int) {
	t.Helper()
	count := countAnyCI(out, "постро", "build")
	if count < minCount {
		t.Fatalf("expected menu to appear at least %d times, got %d\nOutput:\n%s", minCount, count, out)
	}
}

func assertHasErrorMessage(t *testing.T, out string) {
	t.Helper()
	assertContainsAnyCI(t, out,
		"ошиб",
		"некорр",
		"невер",
		"invalid",
		"error",
	)
}

func assertOrderMentioned(t *testing.T, out string, expected int) {
	t.Helper()
	pattern := regexp.MustCompile(fmt.Sprintf(`(?is)(поряд|order|\|E\|)[^0-9\n]{0,20}%d\b`, expected))
	if !pattern.MatchString(out) {
		t.Fatalf("expected order %d to be mentioned\nOutput:\n%s", expected, out)
	}
}

func assertSubgroupOrderMentioned(t *testing.T, out string, expected int) {
	t.Helper()
	orderLines := extractOrderLines(out)
	for _, line := range orderLines {
		if lineHasStandaloneNumber(line, expected) {
			return
		}
	}
	t.Fatalf("expected subgroup order %d in output order lines\nOrder lines:\n%s\n\nFull output:\n%s", expected, strings.Join(orderLines, "\n"), out)
}

func extractOrderLines(out string) []string {
	lines := strings.Split(out, "\n")
	result := make([]string, 0, len(lines))
	for _, line := range lines {
		if containsAnyCI(line, "поряд", "order") {
			result = append(result, line)
		}
	}
	return result
}

func assertPointMentioned(t *testing.T, out string, x, y int) {
	t.Helper()
	patternA := regexp.MustCompile(fmt.Sprintf(`\(\s*%d\s*[,;]\s*%d\s*\)`, x, y))
	patternB := regexp.MustCompile(fmt.Sprintf(`(?is)x\s*=\s*%d[^0-9-]+y\s*=\s*%d`, x, y))
	if patternA.MatchString(out) || patternB.MatchString(out) {
		return
	}
	t.Fatalf("expected point (%d,%d) in output\nOutput:\n%s", x, y, out)
}

func assertInfinityMentioned(t *testing.T, out string) {
	t.Helper()
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`(?is)бесконеч`),
		regexp.MustCompile(`(?is)infinity`),
		regexp.MustCompile(`∞`),
		regexp.MustCompile(`(?is)\bO\b`),
	}
	for _, p := range patterns {
		if p.MatchString(out) {
			return
		}
	}
	t.Fatalf("expected point at infinity marker in output\nOutput:\n%s", out)
}

func assertContainsAnyCI(t *testing.T, haystack string, needles ...string) {
	t.Helper()
	if !containsAnyCI(haystack, needles...) {
		t.Fatalf("expected output to contain one of %v\nOutput:\n%s", needles, haystack)
	}
}

func containsAnyCI(haystack string, needles ...string) bool {
	lower := strings.ToLower(haystack)
	for _, needle := range needles {
		if strings.Contains(lower, strings.ToLower(needle)) {
			return true
		}
	}
	return false
}

func countAnyCI(haystack string, needles ...string) int {
	lower := strings.ToLower(haystack)
	count := 0
	for _, needle := range needles {
		count += strings.Count(lower, strings.ToLower(needle))
	}
	return count
}

func lineHasStandaloneNumber(line string, expected int) bool {
	nums := regexp.MustCompile(`\b\d+\b`).FindAllString(line, -1)
	for _, n := range nums {
		v, err := strconv.Atoi(n)
		if err == nil && v == expected {
			return true
		}
	}
	return false
}

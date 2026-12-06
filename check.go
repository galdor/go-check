package check

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	gcmp "github.com/google/go-cmp/cmp"
	"go.n16f.net/pp"
)

type Check struct {
	T            testing.TB
	AbortOnError bool
}

func New(t testing.TB) *Check {
	return &Check{T: t}
}

func (c *Check) True(value bool, userMsg ...any) bool {
	c.T.Helper()

	if !value {
		c.ReportFailure("value is not true",
			FormatMessageAndArgs(userMsg...), nil)
		return false
	}

	return true
}

func (c *Check) False(value bool, userMsg ...any) bool {
	c.T.Helper()

	if value {
		c.ReportFailure("value is not false",
			FormatMessageAndArgs(userMsg...), nil)
		return false
	}

	return true
}

func (c *Check) Error(value error, userMsg ...any) bool {
	c.T.Helper()

	if value == nil {
		c.ReportFailure("value is not an error",
			FormatMessageAndArgs(userMsg...), nil)
		return false
	}

	return true
}

func (c *Check) ErrorIs(value, expectedErr error, userMsg ...any) bool {
	c.T.Helper()

	if c.Error(value, userMsg...) {
		if !errors.Is(value, expectedErr) {
			c.ReportFailure(fmt.Sprintf("value is not %q", expectedErr.Error()),
				FormatMessageAndArgs(userMsg...),
				[]string{
					FormatFailureLine("value:   ", prettyPrint(value)),
					FormatFailureLine("error:   ", value.Error()),
					FormatFailureLine("expected:", prettyPrint(expectedErr)),
				})
			return false
		}
	}

	return true
}

func (c *Check) ErrorAs(value error, expectedErr any, userMsg ...any) bool {
	c.T.Helper()

	if c.Error(value, userMsg...) {
		if !errors.As(value, expectedErr) {
			c.ReportFailure(fmt.Sprintf("value is not of type %T", expectedErr),
				FormatMessageAndArgs(userMsg...),
				[]string{
					FormatFailureLine("value:", prettyPrint(value)),
					FormatFailureLine("error:", value.Error()),
				})
			return false
		}
	}

	return true
}

func (c *Check) NotError(value error, userMsg ...any) bool {
	c.T.Helper()

	if value != nil {
		c.ReportFailure("value is an error", FormatMessageAndArgs(userMsg...),
			[]string{
				FormatFailureLine("value:", prettyPrint(value)),
				FormatFailureLine("error:", value.Error()),
			})
		return false
	}

	return true
}

func (c *Check) Nil(value any, userMsg ...any) bool {
	c.T.Helper()

	if !isNil(value) {
		c.ReportFailure("value is not nil", FormatMessageAndArgs(userMsg...),
			[]string{
				FormatFailureLine("value:", prettyPrint(value)),
			})
		return false
	}

	return true
}

func (c *Check) NotNil(value any, userMsg ...any) bool {
	c.T.Helper()

	if isNil(value) {
		c.ReportFailure("value is nil", FormatMessageAndArgs(userMsg...), nil)
		return false
	}

	return true
}

func (c *Check) Equal(value1, value2 any, userMsg ...any) bool {
	c.T.Helper()

	if !gcmp.Equal(value1, value2, IntegerEqualityFilter) {
		c.ReportFailure("values are not equal",
			FormatMessageAndArgs(userMsg...),
			[]string{
				FormatFailureLine("value:   ", prettyPrint(value1)),
				FormatFailureLine("expected:", prettyPrint(value2)),
			})

		return false
	}

	return true
}

func (c *Check) NotEqual(value1, value2 any, userMsg ...any) bool {
	c.T.Helper()

	if gcmp.Equal(value1, value2, IntegerEqualityFilter) {
		c.ReportFailure("values are equal", FormatMessageAndArgs(userMsg...),
			[]string{
				FormatFailureLine("values:", prettyPrint(value1)),
			})

		return false
	}

	return true
}

func (c *Check) Lesser[T cmp.Ordered](value1, value2 T, userMsg ...any) bool {
	c.T.Helper()

	if cmp.Compare(value1, value2) >= 0 {
		c.ReportFailure("value 1 is not lesser than value 2",
			FormatMessageAndArgs(userMsg...),
			[]string{
				FormatFailureLine("value 1:", prettyPrint(value1)),
				FormatFailureLine("value 2:", prettyPrint(value2)),
			})

		return false
	}

	return true
}

func (c *Check) LesserOrEqual[T cmp.Ordered](
	value1, value2 T, userMsg ...any,
) bool {
	c.T.Helper()

	if cmp.Compare(value1, value2) > 0 {
		c.ReportFailure("value 1 is not lesser or equal to value 2",
			FormatMessageAndArgs(userMsg...),
			[]string{
				FormatFailureLine("value 1:", prettyPrint(value1)),
				FormatFailureLine("value 2:", prettyPrint(value2)),
			})

		return false
	}

	return true
}

func (c *Check) Greater[T cmp.Ordered](value1, value2 T, userMsg ...any) bool {
	c.T.Helper()

	if cmp.Compare(value1, value2) <= 0 {
		c.ReportFailure("value 1 is not greater than value 2",
			FormatMessageAndArgs(userMsg...),
			[]string{
				FormatFailureLine("value 1:", prettyPrint(value1)),
				FormatFailureLine("value 2:", prettyPrint(value2)),
			})

		return false
	}

	return true
}

func (c *Check) GreaterOrEqual[T cmp.Ordered](
	value1, value2 T, userMsg ...any,
) bool {
	c.T.Helper()

	if cmp.Compare(value1, value2) < 0 {
		c.ReportFailure("value 1 is not greater or equal to value 2",
			FormatMessageAndArgs(userMsg...),
			[]string{
				FormatFailureLine("value 1:", prettyPrint(value1)),
				FormatFailureLine("value 2:", prettyPrint(value2)),
			})

		return false
	}

	return true
}

func (c *Check) Fail(format string, args ...any) {
	c.T.Helper()

	c.ReportFailure(fmt.Sprintf(format, args...), "", nil)
}

func (c *Check) ReportFailure(failureMsg, userMsg string, extraMsgs []string) {
	c.T.Helper()

	output := c.T.Output()

	c.T.Error(failureMsg)

	if stack := CurrentStacktrace(); len(stack) > 1 {
		c.printFailureLine(FormatFailureLine("stacktrace:",
			FormatStacktrace(stack)))
	}

	if userMsg != "" {
		c.printFailureLine(userMsg)
	}

	for _, msg := range extraMsgs {
		c.printFailureLine(msg)
	}

	// Keep multiple failures in the same test readable by adding an extra
	// newline character.
	fmt.Fprintln(output)

	if c.AbortOnError {
		c.T.FailNow()
	} else {
		c.T.Fail()
	}
}

func FormatFailureLine(prefix, value string) string {
	if strings.Contains(value, "\n") {
		return prefix + "\n" + indent(value, 1)
	} else {
		return prefix + " " + value
	}
}

func (c *Check) FormatFailureLine(prefix, value string) string {
	return FormatFailureLine(prefix, value)
}

func (c *Check) printFailureLine(line string) {
	// The "testing" package indents each testing.T.Errorf line with 4 spaces,
	// so we continue with the same indentation.

	fmt.Fprintln(c.T.Output(), indent(line, 1))

}

func FormatMessageAndArgs(msgAndArgs ...any) string {
	var msg string

	switch len(msgAndArgs) {
	case 0:
		msg = ""
	case 1:
		msg = msgAndArgs[0].(string)
	default:
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...)
	}

	return msg
}

func (c *Check) FormatMessageAndArgs(msgAndArgs ...any) string {
	return FormatMessageAndArgs(msgAndArgs...)
}

func prettyPrint(value any) string {
	var buf bytes.Buffer

	if err := pp.PrintTo(&buf, value); err != nil {
		panic(fmt.Sprintf("cannot pretty print value %#v: %v", value, err))
	}

	s := buf.String()
	return strings.TrimRight(s, "\n")
}

func indent(s string, level int) string {
	padding := strings.Repeat(" ", level*4)
	return padding + strings.Replace(s, "\n", "\n"+padding, -1)
}

func isNil(value any) bool {
	if value == nil {
		return true
	}

	rValue := reflect.ValueOf(value)

	switch rValue.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map,
		reflect.Pointer, reflect.Slice, reflect.UnsafePointer:
		return rValue.IsNil()
	}

	return false
}

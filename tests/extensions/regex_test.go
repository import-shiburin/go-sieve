package extensions

import (
	"path/filepath"
	"testing"

	"github.com/foxcpp/go-sieve/tests"
)

func TestRegexBasic(t *testing.T) {
	tests.RunDovecotTest(t, filepath.Join("..", "pigeonhole", "tests", "extensions", "regex", "basic.svtest"))
}

func TestRegexMatchValues(t *testing.T) {
	tests.RunDovecotTest(t, filepath.Join("..", "pigeonhole", "tests", "extensions", "regex", "match-values.svtest"))
}

func TestRegexErrors(t *testing.T) {
	tests.RunDovecotTest(t, filepath.Join("..", "pigeonhole", "tests", "extensions", "regex", "errors.svtest"))
}

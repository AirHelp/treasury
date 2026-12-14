package client

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func Test_validPrefix(t *testing.T) {
	type args struct {
		input string
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			name: "correct prefix",
			args: args{
				input: "test/key/",
			},
			want: true,
		},
		{
			name: "correct key",
			args: args{
				input: "test/key/key",
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validPrefix(tt.args.input); got != tt.want {
				t.Errorf("prefixCheck() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_shellExportLine_injection(t *testing.T) {
	values := []string{
		"plain",
		"",
		"$(id)",
		"`id`",
		"foo';id;'bar",
		"'",
		"''",
		"line1\nline2",
		"x';touch /tmp/treasury-pwned;'",
		`back\slash "dq" $HOME ${HOME} !bang *glob ; | & > <`,
	}
	for _, value := range values {
		line, err := shellExportLine("TREASURY_TEST_VAR", value)
		if err != nil {
			t.Fatalf("unexpected error for %q: %v", value, err)
		}
		// Evaluate the generated line in a real POSIX shell and check that
		// the variable holds exactly the original value and nothing else ran.
		script := line + `printf '%s' "$TREASURY_TEST_VAR"`
		out, err := exec.Command("sh", "-c", script).Output()
		if err != nil {
			t.Fatalf("sh failed for %q: %v (line: %q)", value, err, line)
		}
		if string(out) != value {
			t.Errorf("value %q round-tripped as %q (line: %q)", value, string(out), line)
		}
	}
}

func Test_shellExportLine_invalidName(t *testing.T) {
	for _, name := range []string{"", "1ABC", "a-b", "a;id", "$(id)", "a b", "a\nb", "a'b"} {
		if _, err := shellExportLine(name, "v"); err == nil {
			t.Errorf("expected error for key name %q", name)
		}
	}
	for _, name := range []string{"A", "_a", "DATABASE_URL", "cockpit_api_pass", "a1"} {
		if _, err := shellExportLine(name, "v"); err != nil {
			t.Errorf("unexpected error for key name %q: %v", name, err)
		}
	}
}

// Test_shellExportLine_evalCommandSubstitution covers the documented usage
// `eval "$(treasury export ...)"`, with a hostile file name in the working
// directory to make sure glob expansion cannot inject commands.
func Test_shellExportLine_evalCommandSubstitution(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "';printf TREASURY_EXECUTED;#"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	values := []string{" * ", "*", "a  b", "foo';id;'bar", "line1\nline2", "$(id)"}
	for _, value := range values {
		line, err := shellExportLine("TREASURY_TEST_VAR", value)
		if err != nil {
			t.Fatalf("unexpected error for %q: %v", value, err)
		}
		cmd := exec.Command("sh", "-c", `eval "$(cat)"; printf '%s' "$TREASURY_TEST_VAR"`)
		cmd.Dir = dir
		cmd.Stdin = strings.NewReader(line)
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("sh failed for %q: %v (line: %q)", value, err, line)
		}
		if string(out) != value {
			t.Errorf("value %q round-tripped as %q (line: %q)", value, string(out), line)
		}
	}
}

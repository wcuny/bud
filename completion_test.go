package main

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestBashCompletionWithSpaces(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not installed")
	}
	var script strings.Builder
	if err := genScript(&cobra.Command{Use: "bud"}, "bash", &script); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, mode, prefix, want string
		candidates               []string
	}{
		{"shared prefix", "9", "three", "three\\ word\\ test\nthree\\ word\\ guest\n", []string{"three word test", "three word guest", "plain"}},
		{"after tab", "9", "three\\ word\\ g", "three\\ word\\ guest\n", []string{"three word test", "three word guest"}},
		{"single with tip", "9", "three word g", "three\\ word\\ guest\n", []string{"three word guest\tguest tip"}},
		{"tips", "9", "two", "two\\ cats  (first tip)\ntwo\\ dogs  (next tip)\n", []string{"two cats\tfirst tip", "two dogs\tnext tip"}},
		{"menu", "37", "three", "three\\ word\\ test\n", []string{"three word test\ttest tip"}},
		{"no spaces", "9", "pl", "plain\n", []string{"plain", "other"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := []string{"--noprofile", "--norc", "-s", "--", tc.mode, tc.prefix}
			cmd := exec.Command(bash, append(args, tc.candidates...)...)
			cmd.Stdin = strings.NewReader(script.String() + `
COLUMNS=100
COMP_TYPE=$1
cur=$2
shift 2
completions=("$@")
COMPREPLY=()
__bud_handle_completion_types
printf '%s\n' "${COMPREPLY[@]}"
`)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("bash: %v: %s", err, out)
			}
			if string(out) != tc.want {
				t.Errorf("got %q, want %q", out, tc.want)
			}
		})
	}
}

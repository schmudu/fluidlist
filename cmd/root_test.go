package cmd

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// runFl runs the fl command tree with args and returns the error Execute would turn
// into exit status 1. Flag values persist between runs in one process, so they are
// reset to their defaults first.
func runFl(t *testing.T, args ...string) error {
	t.Helper()
	resetFlags(rootCmd)
	rootCmd.SetArgs(args)
	return rootCmd.Execute()
}

func resetFlags(command *cobra.Command) {
	reset := func(flag *pflag.Flag) {
		flag.Value.Set(flag.DefValue)
		flag.Changed = false
	}
	command.Flags().VisitAll(reset)
	command.PersistentFlags().VisitAll(reset)
	for _, child := range command.Commands() {
		resetFlags(child)
	}
}

func TestCommandsReturnErrorsOnFailure(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if err := runFl(t, "init"); err != nil {
		t.Fatalf("fl init returned error: %v", err)
	}

	tests := []struct {
		args    []string
		wantErr bool
	}{
		{[]string{"add", "-s", "task", "-k", "todo"}, false},
		{[]string{"ls", "-k"}, false},
		{[]string{"list"}, false},
		{[]string{"list", "add", "work"}, false},
		{[]string{"init"}, false},

		{[]string{"add"}, true},
		{[]string{"add", "-s", "task", "-k", "blocked"}, true},
		{[]string{"ls", "-s", "-a"}, true},
		{[]string{"ls", "--no-such-flag"}, true},
		{[]string{"edit"}, true},
		{[]string{"edit", "ffffffffff", "-k", "done"}, true},
		{[]string{"rm"}, true},
		{[]string{"rm", "ffffffffff"}, true},
		{[]string{"list", "add", "work"}, true},
		{[]string{"list", "add", "bad/name"}, true},
		{[]string{"list", "use", "missing"}, true},
		{[]string{"list", "delete", "default"}, true},
		{[]string{"list", "rename", "missing", "other"}, true},
	}

	for _, tt := range tests {
		err := runFl(t, tt.args...)
		if (err != nil) != tt.wantErr {
			t.Errorf("fl %v: error = %v, wantErr %v", tt.args, err, tt.wantErr)
		}
	}
}

func TestCommandsFailWithoutWorkspace(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	commands := [][]string{{"add", "-s", "task"}, {"ls"}, {"list"}, {"rm", "abcd"}, {"edit", "abcd", "-k", "done"}}
	for _, args := range commands {
		err := runFl(t, args...)
		if err == nil {
			t.Errorf("fl %v without a workspace returned no error", args)
		} else if !strings.Contains(err.Error(), "fl init") {
			t.Errorf("fl %v without a workspace: error %q does not mention 'fl init'", args, err)
		}
	}
}

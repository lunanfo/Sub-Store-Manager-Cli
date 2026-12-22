package cmd

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestResolveUpdateNetwork(t *testing.T) {
	cases := []struct {
		name        string
		oldNetwork  string
		networkFlag string
		changed     bool
		want        string
	}{
		{"preserves custom network when omitted", "substore-net", "", false, "substore-net"},
		{"preserves default bridge when omitted", "", "", false, ""},
		{"overrides with custom network", "", "my-net", true, "my-net"},
		{"switches custom network", "old-net", "new-net", true, "new-net"},
		{"resets to default bridge with bridge", "old-net", "bridge", true, ""},
		{"resets to default bridge with default", "old-net", "default", true, ""},
		{"resets to default bridge with empty string", "old-net", "", true, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveUpdateNetwork(tc.oldNetwork, tc.networkFlag, tc.changed); got != tc.want {
				t.Fatalf("resolveUpdateNetwork(%q, %q, %v) = %q, want %q",
					tc.oldNetwork, tc.networkFlag, tc.changed, got, tc.want)
			}
		})
	}
}

func TestUpdateNetworkFlagRegistered(t *testing.T) {
	flag := updateCmd.Flags().Lookup("network")
	if flag == nil {
		t.Fatal("--network flag is not registered on the update command")
	}
}

func TestDockerClientInitOnlyOnDockerSubcommands(t *testing.T) {
	if versionCmd.PreRun != nil {
		t.Fatal("versionCmd should not require Docker client initialization")
	}

	for _, c := range []*cobra.Command{lsCmd, newCmd, stopCmd, startCmd, deleteCmd, updateCmd} {
		if c.PreRun == nil {
			t.Errorf("%s command should initialize Docker client in PreRun", c.Use)
		}
	}
}

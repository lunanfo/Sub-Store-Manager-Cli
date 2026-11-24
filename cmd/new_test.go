package cmd

import (
	"testing"

	"sub-store-manager-cli/vars"
)

// TestResolvePrivate 锁定默认策略：后端私有（数据不能裸奔），前端公开（UI 就是要被访问）；
// 显式传 --private / --private=false 时以用户为准。
func TestResolvePrivate(t *testing.T) {
	cases := []struct {
		name          string
		containerType string
		privateFlag   bool
		changed       bool
		want          bool
	}{
		{"backend default", vars.ContainerTypeBE, false, false, true},
		{"frontend default", vars.ContainerTypeFE, false, false, false},
		{"backend forced public", vars.ContainerTypeBE, false, true, false},
		{"frontend forced private", vars.ContainerTypeFE, true, true, true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := resolvePrivate(c.containerType, c.privateFlag, c.changed); got != c.want {
				t.Fatalf("resolvePrivate(%q, %v, %v) = %v, want %v",
					c.containerType, c.privateFlag, c.changed, got, c.want)
			}
		})
	}
}

func TestPrivateFlagRegistered(t *testing.T) {
	flag := newCmd.Flags().Lookup("private")
	if flag == nil {
		t.Fatal("--private flag is not registered on the new command")
	}
	if flag.Shorthand != "" {
		t.Fatalf("--private should not have a shorthand (it would collide with -p), got %q", flag.Shorthand)
	}
}

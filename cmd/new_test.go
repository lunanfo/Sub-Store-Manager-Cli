package cmd

import "testing"

// TestPrivateFlagIsPrivateByDefault 保证 ssm new 默认绑 127.0.0.1。
// 历史上默认值是 false（绑 0.0.0.0），会把无鉴权的后端直接暴露到公网。
func TestPrivateFlagIsPrivateByDefault(t *testing.T) {
	flag := newCmd.Flags().Lookup("private")
	if flag == nil {
		t.Fatal("--private flag is not registered on the new command")
	}
	if flag.DefValue != "true" {
		t.Fatalf("--private default = %q, want \"true\" (bind 127.0.0.1)", flag.DefValue)
	}
}

func TestPrivateFlagParsing(t *testing.T) {
	got := newCmd.Flags().Lookup("private")
	if got == nil {
		t.Fatal("--private flag is not registered on the new command")
	}
	def := got.DefValue == "true"

	cases := []struct {
		name string
		args []string
		want bool
	}{
		{"omitted", nil, true},
		{"bare flag", []string{"--private"}, true},
		{"explicit false", []string{"--private=false"}, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			inputPrivate = def // 恢复默认值后重新解析
			if err := newCmd.Flags().Parse(c.args); err != nil {
				t.Fatalf("parse %v: %v", c.args, err)
			}
			if inputPrivate != c.want {
				t.Fatalf("inputPrivate = %v, want %v", inputPrivate, c.want)
			}
		})
	}
}

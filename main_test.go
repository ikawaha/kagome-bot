package main

import "testing"

func TestResolveTokens(t *testing.T) {
	envMap := func(m map[string]string) func(string) string {
		return func(k string) string { return m[k] }
	}

	tests := []struct {
		name    string
		args    []string
		env     map[string]string
		wantApp string
		wantBot string
		wantErr bool
	}{
		{
			name:    "positional args without env",
			args:    []string{"xapp-arg", "xoxb-arg"},
			wantApp: "xapp-arg",
			wantBot: "xoxb-arg",
		},
		{
			name: "positional args take precedence over env",
			args: []string{"xapp-arg", "xoxb-arg"},
			env: map[string]string{
				envSlackAppToken: "xapp-env",
				envSlackBotToken: "xoxb-env",
			},
			wantApp: "xapp-arg",
			wantBot: "xoxb-arg",
		},
		{
			name: "env vars when args omitted",
			env: map[string]string{
				envSlackAppToken: "xapp-env",
				envSlackBotToken: "xoxb-env",
			},
			wantApp: "xapp-env",
			wantBot: "xoxb-env",
		},
		{
			name:    "neither args nor env",
			wantErr: true,
		},
		{
			name: "missing bot token env",
			env: map[string]string{
				envSlackAppToken: "xapp-env",
			},
			wantErr: true,
		},
		{
			name: "missing app token env",
			env: map[string]string{
				envSlackBotToken: "xoxb-env",
			},
			wantErr: true,
		},
		{
			name:    "empty positional arg",
			args:    []string{"", "xoxb-arg"},
			wantErr: true,
		},
		{
			name:    "single positional arg rejected",
			args:    []string{"xapp-arg"},
			wantErr: true,
		},
		{
			name:    "too many positional args rejected",
			args:    []string{"a", "b", "c"},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app, bot, err := resolveTokens(tc.args, envMap(tc.env))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (app=%q, bot=%q)", app, bot)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if app != tc.wantApp || bot != tc.wantBot {
				t.Fatalf("got (%q, %q), want (%q, %q)", app, bot, tc.wantApp, tc.wantBot)
			}
		})
	}
}

func TestResolveDebug(t *testing.T) {
	tests := []struct {
		value   string
		want    bool
		wantErr bool
	}{
		{value: "", want: false},
		{value: "1", want: true},
		{value: "true", want: true},
		{value: "0", want: false},
		{value: "false", want: false},
		{value: "yes", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.value, func(t *testing.T) {
			got, err := resolveDebug(func(k string) string {
				if k != envDebug {
					t.Fatalf("unexpected env key: %q", k)
				}
				return tc.value
			})
			if (err != nil) != tc.wantErr {
				t.Fatalf("got error %v, wantErr %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

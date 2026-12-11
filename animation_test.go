package main

import (
	"os"
	"testing"

	"github.com/julez-dev/chatuino/kittyimg"
	"github.com/julez-dev/chatuino/save"
	"github.com/stretchr/testify/require"
)

// not parallel: tests modify the environment

// clearTerminalEnv makes the terminal detection independent of the terminal
// running the tests.
func clearTerminalEnv(t *testing.T) {
	t.Helper()
	t.Setenv("KITTY_WINDOW_ID", "")
	require.NoError(t, os.Unsetenv("KITTY_WINDOW_ID")) // restored by t.Setenv cleanup
	t.Setenv("TERM_PROGRAM", "")
	t.Setenv("TERM_PROGRAM_VERSION", "")
}

func TestEmoteAnimationMode_Explicit(t *testing.T) {
	t.Setenv("KITTY_WINDOW_ID", "1")

	require.Equal(t, kittyimg.AnimationNative, emoteAnimationMode(save.EmoteAnimationNative))
	require.Equal(t, kittyimg.AnimationClient, emoteAnimationMode(save.EmoteAnimationClient))
	require.Equal(t, kittyimg.AnimationOff, emoteAnimationMode(save.EmoteAnimationOff))
}

func TestEmoteAnimationMode_Auto(t *testing.T) {
	clearTerminalEnv(t)
	t.Setenv("KITTY_WINDOW_ID", "1")
	require.Equal(t, kittyimg.AnimationNative, emoteAnimationMode(""))
	require.Equal(t, kittyimg.AnimationNative, emoteAnimationMode(save.EmoteAnimationAuto))

	require.NoError(t, os.Unsetenv("KITTY_WINDOW_ID")) // restored by t.Setenv cleanup
	require.Equal(t, kittyimg.AnimationClient, emoteAnimationMode(""))
	require.Equal(t, kittyimg.AnimationClient, emoteAnimationMode(save.EmoteAnimationAuto))
}

func TestEmoteAnimationMode_AutoGhostty(t *testing.T) {
	tests := []struct {
		program, version string
		want             kittyimg.AnimationMode
	}{
		{"ghostty", "1.4.0", kittyimg.AnimationNative},
		{"ghostty", "1.4.1", kittyimg.AnimationNative},
		{"ghostty", "1.5.0-dev+abc", kittyimg.AnimationNative},
		{"ghostty", "2.0.0", kittyimg.AnimationNative},
		{"ghostty", "1.3.1", kittyimg.AnimationClient},
		{"ghostty", "1.4.0-dev+abc", kittyimg.AnimationClient}, // pre-release of 1.4.0
		{"ghostty", "", kittyimg.AnimationClient},
		{"ghostty", "tip", kittyimg.AnimationClient},
		{"tmux", "3.5a", kittyimg.AnimationClient}, // Ghostty's variables do not reach tmux panes
		{"iTerm.app", "3.6.7", kittyimg.AnimationClient},
	}

	for _, tt := range tests {
		clearTerminalEnv(t)
		t.Setenv("TERM_PROGRAM", tt.program)
		t.Setenv("TERM_PROGRAM_VERSION", tt.version)

		require.Equal(t, tt.want, emoteAnimationMode(save.EmoteAnimationAuto), "%s %s", tt.program, tt.version)
		require.Equal(t, kittyimg.AnimationClient, emoteAnimationMode(save.EmoteAnimationClient), "explicit setting wins")
	}
}

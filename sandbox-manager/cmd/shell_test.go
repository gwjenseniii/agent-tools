package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseShellArgs_DefaultOffline(t *testing.T) {
	online, args, err := parseShellArgs([]string{"codex"})
	require.NoError(t, err)
	assert.False(t, online)
	assert.Equal(t, []string{"codex"}, args)
}

func TestParseShellArgs_OnlineCommand(t *testing.T) {
	online, args, err := parseShellArgs([]string{"--online", "--", "codex", "--help"})
	require.NoError(t, err)
	assert.True(t, online)
	assert.Equal(t, []string{"codex", "--help"}, args)
}

func TestParseShellArgs_OfflineOverride(t *testing.T) {
	online, args, err := parseShellArgs([]string{"--online", "--offline", "codex"})
	require.NoError(t, err)
	assert.False(t, online)
	assert.Equal(t, []string{"codex"}, args)
}

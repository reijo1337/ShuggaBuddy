//go:build e2e

package e2e

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdvisorFlow_ShowAnalysis(t *testing.T) {
	env := newTestEnv(t, true)

	env.sendCallback("menu:advisor")

	msg := env.bot.lastMessageText()
	require.NotEmpty(t, msg)
}

// spec: ADV-010
func TestAdvisorFlow_SetInterval(t *testing.T) {
	env := newTestEnv(t, true)

	env.sendCallback("profile:advisor_interval")
	env.sendCallback("profile:advisor_interval:7")

	days := env.queryInt(
		`SELECT advisor_interval_days FROM users WHERE id = $1`,
		env.userID,
	)
	assert.Equal(t, int64(7), days)
}

// spec: ADV-012
func TestAdvisorFlow_TurnOff(t *testing.T) {
	env := newTestEnv(t, true)

	env.sendCallback("profile:advisor_interval")
	env.sendCallback("profile:advisor_interval:7")

	env.sendCallback("profile:advisor_interval")
	env.sendCallback("profile:advisor_interval:off")

	days := env.queryInt(
		`SELECT advisor_interval_days FROM users WHERE id = $1`,
		env.userID,
	)
	assert.Equal(t, int64(0), days)
}

// spec: ADV-011
func TestAdvisorFlow_CustomInterval(t *testing.T) {
	env := newTestEnv(t, true)
	env.sendCallback("profile:advisor_interval:7")
	env.sendCallback("profile:advisor_interval:custom")

	const query = "SELECT advisor_interval_days FROM users WHERE id = $1"
	for _, value := range []string{"0", "91", "abc"} {
		env.sendText(value)
		assert.Contains(t, env.bot.lastMessageText(), "1 до 90")
		assert.Equal(t, int64(7), env.queryInt(query, env.userID))
	}

	env.sendText("90")
	assert.Equal(t, int64(90), env.queryInt(query, env.userID))
}

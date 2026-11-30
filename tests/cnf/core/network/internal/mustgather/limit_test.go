//go:build unit_test

package mustgather

import (
	"testing"

	"github.com/rh-ecosystem-edge/eco-gotests/tests/cnf/core/network/internal/netconfig"
	. "github.com/rh-ecosystem-edge/eco-gotests/tests/cnf/core/network/internal/netinittools"
	"github.com/stretchr/testify/assert"
)

func withMustGatherMaxPerSuiteEnv(t *testing.T, value string) {
	t.Helper()
	t.Setenv(envMustGatherMaxPerSuite, value)
}

func withNetConfigMustGatherLimit(t *testing.T, limit int) {
	t.Helper()

	previous := NetConfig

	t.Cleanup(func() {
		NetConfig = previous
	})

	stub := &netconfig.NetworkConfig{MustGatherMaxPerSuite: limit}
	NetConfig = stub
}

func TestMaxGatherRunsPerSuiteDefaultFromNetConfig(t *testing.T) {
	withMustGatherMaxPerSuiteEnv(t, "")
	withNetConfigMustGatherLimit(t, defaultMaxGatherPerSuite)

	assert.Equal(t, defaultMaxGatherPerSuite, maxGatherRunsPerSuite())
}

func TestMaxGatherRunsPerSuiteUnlimited(t *testing.T) {
	withMustGatherMaxPerSuiteEnv(t, "0")

	assert.Equal(t, unlimitedGatherPerSuite, maxGatherRunsPerSuite())
}

func TestMaxGatherRunsPerSuiteCustom(t *testing.T) {
	withMustGatherMaxPerSuiteEnv(t, "5")

	assert.Equal(t, 5, maxGatherRunsPerSuite())
}

func TestMaxGatherRunsPerSuiteInvalidFallsBackToNetConfig(t *testing.T) {
	withMustGatherMaxPerSuiteEnv(t, "not-a-number")
	withNetConfigMustGatherLimit(t, 7)

	assert.Equal(t, 7, maxGatherRunsPerSuite())
}

func TestGatherAllowedDefaultCap(t *testing.T) {
	withMustGatherMaxPerSuiteEnv(t, "")
	withNetConfigMustGatherLimit(t, defaultMaxGatherPerSuite)
	resetGatherRunCountsForTest()

	const feature = "sriov"

	for range defaultMaxGatherPerSuite {
		assert.True(t, gatherAllowed(feature))
		recordGatherSuccess(feature)
	}

	assert.False(t, gatherAllowed(feature))
}

func TestGatherAllowedDoesNotConsumeFailedAttempt(t *testing.T) {
	withMustGatherMaxPerSuiteEnv(t, "1")
	resetGatherRunCountsForTest()

	assert.True(t, gatherAllowed("sriov"))
	assert.True(t, gatherAllowed("sriov"))

	recordGatherSuccess("sriov")
	assert.False(t, gatherAllowed("sriov"))
}

func TestClaimGatherRunUnlimited(t *testing.T) {
	withMustGatherMaxPerSuiteEnv(t, "0")
	resetGatherRunCountsForTest()

	const feature = "metallb"

	for range 5 {
		assert.True(t, gatherAllowed(feature))
	}
}

func TestClaimGatherRunSeparateFeatures(t *testing.T) {
	withMustGatherMaxPerSuiteEnv(t, "1")
	resetGatherRunCountsForTest()

	assert.True(t, gatherAllowed("sriov"))
	recordGatherSuccess("sriov")
	assert.False(t, gatherAllowed("sriov"))
	assert.True(t, gatherAllowed("metallb"))
}

func TestMaxGatherRunsPerSuiteNetConfigWhenEnvUnset(t *testing.T) {
	withMustGatherMaxPerSuiteEnv(t, "")
	withNetConfigMustGatherLimit(t, 7)

	assert.Equal(t, 7, maxGatherRunsPerSuite())
}

//go:build unit_test

package mustgather

import (
	"crypto/rand"
	"crypto/rsa"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rh-ecosystem-edge/eco-gotests/tests/cnf/core/network/internal/netconfig"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

func TestSwitchSSHClientConfigRequiresHostKeyConfig(t *testing.T) {
	t.Parallel()

	_, err := switchSSHClientConfig("user", "pass", &netconfig.NetworkConfig{})
	assert.Error(t, err)
}

func TestSwitchSSHClientConfigPinnedKey(t *testing.T) {
	t.Parallel()

	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	publicKey, err := ssh.NewPublicKey(&rsaKey.PublicKey)
	require.NoError(t, err)

	pinned := string(ssh.MarshalAuthorizedKey(publicKey))
	cfg := &netconfig.NetworkConfig{SwitchSSHHostKey: pinned}

	sshCfg, err := switchSSHClientConfig("user", "pass", cfg)
	require.NoError(t, err)

	addr := &net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 830}

	require.NoError(t, sshCfg.HostKeyCallback("switch", addr, publicKey))

	otherKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	otherPublic, err := ssh.NewPublicKey(&otherKey.PublicKey)
	require.NoError(t, err)
	assert.Error(t, sshCfg.HostKeyCallback("switch", addr, otherPublic))
}

func TestSwitchSSHClientConfigKnownHosts(t *testing.T) {
	t.Parallel()

	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	publicKey, err := ssh.NewPublicKey(&rsaKey.PublicKey)
	require.NoError(t, err)

	knownHosts := filepath.Join(t.TempDir(), "known_hosts")
	line := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(publicKey)))
	entry := "[10.0.0.2]:830 " + line + "\n"
	require.NoError(t, os.WriteFile(knownHosts, []byte(entry), 0o600))

	cfg := &netconfig.NetworkConfig{SwitchKnownHosts: knownHosts}
	sshCfg, err := switchSSHClientConfig("user", "pass", cfg)
	require.NoError(t, err)

	trustedAddr := &net.TCPAddr{IP: net.ParseIP("10.0.0.2"), Port: 830}
	require.NoError(t, sshCfg.HostKeyCallback("10.0.0.2:830", trustedAddr, publicKey))

	untrustedAddr := &net.TCPAddr{IP: net.ParseIP("10.0.0.3"), Port: 830}
	err = sshCfg.HostKeyCallback("10.0.0.3:830", untrustedAddr, publicKey)
	require.Error(t, err)

	var keyErr *knownhosts.KeyError
	require.ErrorAs(t, err, &keyErr)
	assert.Empty(t, keyErr.Want)
}

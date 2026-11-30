//go:build unit_test

package mustgather

import (
	"archive/tar"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	k8serrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

func TestMustGatherTarPathsStayDistinct(t *testing.T) {
	t.Parallel()

	dir := filepath.Join("dump", "spec_text")
	first := mustGatherTarPath(dir, "sriov", 1)
	second := mustGatherTarPath(dir, "sriov", 2)

	assert.Equal(t, filepath.Join(dir, "sriov-must-gather-1.tar"), first)
	assert.NotEqual(t, first, second)
	assert.Equal(t, filepath.Join(dir, "sriov-must-gather-1.partial.tar"), partialMustGatherTarPath(first))
	assert.NotEqual(t, first, partialMustGatherTarPath(first))
}

func TestIsMustGatherResourceNotFound(t *testing.T) {
	t.Parallel()

	groupResource := schema.GroupResource{Group: "", Resource: "namespaces"}

	assert.False(t, isMustGatherResourceNotFound(nil))
	assert.True(t, isMustGatherResourceNotFound(k8serrors.NewNotFound(groupResource, "ns")))
	assert.True(t, isMustGatherResourceNotFound(fmt.Errorf("clusterrolebinding object foo does not exist")))
	assert.False(t, isMustGatherResourceNotFound(fmt.Errorf("failed to pull builder: %w",
		k8serrors.NewForbidden(groupResource, "ns", fmt.Errorf("denied")))))
}

func TestValidateTar(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	empty := filepath.Join(dir, "empty.tar")
	require.NoError(t, os.WriteFile(empty, nil, 0o644))
	assert.Error(t, validateTar(empty))

	var buf bytes.Buffer

	writer := tar.NewWriter(&buf)
	body := []byte("hello")
	require.NoError(t, writer.WriteHeader(&tar.Header{
		Name: "must-gather/a.txt",
		Mode: 0o644,
		Size: int64(len(body)),
	}))
	_, err := writer.Write(body)
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	full := buf.Bytes()

	truncated := filepath.Join(dir, "truncated.tar")
	require.NoError(t, os.WriteFile(truncated, full[:len(full)-1024], 0o644))
	assert.Error(t, validateTar(truncated))

	okPath := filepath.Join(dir, "ok.tar")
	require.NoError(t, os.WriteFile(okPath, full, 0o644))
	assert.NoError(t, validateTar(okPath))
}

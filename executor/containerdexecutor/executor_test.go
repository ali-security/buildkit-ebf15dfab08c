package containerdexecutor

import (
	"context"
	"testing"

	ctd "github.com/containerd/containerd/v2/client"
	"github.com/moby/buildkit/executor"
	gatewayapi "github.com/moby/buildkit/frontend/gateway/pb"
	"github.com/stretchr/testify/require"
)

func TestContainerdUnknownExitStatus(t *testing.T) {
	// There are assumptions in the containerd executor that the UnknownExitStatus
	// used in errdefs.ExitError matches the variable in the containerd package.
	if ctd.UnknownExitStatus != gatewayapi.UnknownExitStatus {
		t.Fatalf("containerd.UnknownExitStatus != errdefs.UnknownExitStatus")
	}
}

func TestContainerdRunInvalidContainerID(t *testing.T) {
	t.Parallel()

	w := &containerdExecutor{running: make(map[string]*containerState)}
	for _, id := range []string{"../escape", "../../../tmp/escape", "a/b", "a\\b", ".."} {
		_, err := w.Run(context.TODO(), id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
		require.ErrorContains(t, err, "invalid container id", "id %q", id)
		require.Empty(t, w.running)
	}
}

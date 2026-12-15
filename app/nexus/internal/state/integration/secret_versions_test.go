//    \\ SPIKE: Secure your secrets with SPIFFE. — https://spike.ist/
//  \\\\\ Copyright 2024-present SPIKE contributors.
// \\\\\\\ SPDX-License-Identifier: Apache-2.0

package integration

import (
	"slices"
	"testing"

	sdkErrors "github.com/spiffe/spike-sdk-go/errors"

	state "github.com/spiffe/spike/app/nexus/internal/state/base"
)

// writeTwoVersions writes two distinct values to the same path, which
// creates versions 1 and 2 of the secret.
//
// Parameters:
//   - t: The test, failed when either write fails.
//   - path: The secret path to write to.
//
// Returns:
//   - string: The password stored in version 1.
//   - string: The password stored in version 2.
func writeTwoVersions(t *testing.T, path string) (string, string) {
	t.Helper()

	const v1, v2 = "versions-v1", "versions-v2"
	for _, password := range []string{v1, v2} {
		if upsertErr := state.UpsertSecret(path, map[string]string{
			"username": "spike",
			"password": password,
		}); upsertErr != nil {
			t.Fatalf("failed to write %q to %s: %v", password, path, upsertErr)
		}
	}
	return v1, v2
}

// requirePassword reads the given version of a secret and fails the test
// unless it holds the expected password.
//
// Parameters:
//   - t: The test, failed when the read fails or the value differs.
//   - path: The secret path to read.
//   - version: The version to read; 0 means the current version.
//   - want: The expected password.
func requirePassword(t *testing.T, path string, version int, want string) {
	t.Helper()

	got, getErr := state.GetSecret(path, version)
	if getErr != nil {
		t.Fatalf("failed to read version %d of %s: %v", version, path, getErr)
		return
	}
	if got["password"] != want {
		t.Fatalf("version %d of %s: got password %q, want %q",
			version, path, got["password"], want)
	}
}

// TestSecretVersionsReadBack writes the same path twice and proves that
// each version keeps its own value, and that the current version is the
// latest write.
func TestSecretVersionsReadBack(t *testing.T) {
	initializeState(t)

	path := uniqueSecretPath("integration/versions/read")
	v1, v2 := writeTwoVersions(t, path)

	requirePassword(t, path, 1, v1)
	requirePassword(t, path, 2, v2)
	requirePassword(t, path, 0, v2)
}

// TestSecretVersionDeleteUndelete deletes version 1 of a two-version
// secret and proves that only version 1 becomes unreadable. It then
// undeletes version 1 and proves both versions read back again.
func TestSecretVersionDeleteUndelete(t *testing.T) {
	initializeState(t)

	path := uniqueSecretPath("integration/versions/delete-undelete")
	v1, v2 := writeTwoVersions(t, path)

	if delErr := state.DeleteSecret(path, []int{1}); delErr != nil {
		t.Fatalf("failed to delete version 1: %v", delErr)
		return
	}

	_, deletedErr := state.GetSecret(path, 1)
	if deletedErr == nil {
		t.Fatal("expected an error reading the deleted version 1")
		return
	}
	if !deletedErr.Is(sdkErrors.ErrEntityNotFound) {
		t.Errorf("expected ErrEntityNotFound for the deleted version 1, "+
			"got: %v", deletedErr)
	}

	// Deleting version 1 must leave version 2, the current one, intact.
	requirePassword(t, path, 2, v2)
	requirePassword(t, path, 0, v2)

	if undelErr := state.UndeleteSecret(path, []int{1}); undelErr != nil {
		t.Fatalf("failed to undelete version 1: %v", undelErr)
		return
	}

	requirePassword(t, path, 1, v1)
	requirePassword(t, path, 2, v2)
}

// TestSecretListIncludesEveryPath writes two secrets at different paths
// and proves that the key listing contains both.
func TestSecretListIncludesEveryPath(t *testing.T) {
	initializeState(t)

	prefix := uniqueSecretPath("integration/list")
	paths := []string{prefix + "/first", prefix + "/second"}

	for _, path := range paths {
		if upsertErr := state.UpsertSecret(path, map[string]string{
			"username": "spike",
		}); upsertErr != nil {
			t.Fatalf("failed to write %s: %v", path, upsertErr)
			return
		}
	}

	keys := state.ListKeys()
	for _, path := range paths {
		if !slices.Contains(keys, path) {
			t.Errorf("%s is missing from the key listing: %v", path, keys)
		}
	}
}

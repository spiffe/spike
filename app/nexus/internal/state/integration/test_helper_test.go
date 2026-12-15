//    \\ SPIKE: Secure your secrets with SPIFFE. — https://spike.ist/
//  \\\\ Copyright 2024-present SPIKE contributors.
// \\\\\ SPDX-License-Identifier: Apache-2.0

package integration

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/spiffe/spike-sdk-go/crypto"
	"github.com/spiffe/spike-sdk-go/log"

	state "github.com/spiffe/spike/app/nexus/internal/state/base"
)

// testRootKey returns the deterministic root key every test in this
// package initializes the state with.
//
// The package shares one sqlite database per run, and ListKeys decrypts
// every stored secret. A test that initialized the state with a different
// key would make the secrets written by the other tests unreadable, so all
// of them must agree on this single key.
//
// Returns:
//   - *[crypto.AES256KeySize]byte: A fresh copy of the shared root key.
func testRootKey() *[crypto.AES256KeySize]byte {
	rootKey := &[crypto.AES256KeySize]byte{}
	for i := range rootKey {
		rootKey[i] = byte(i + 1)
	}
	return rootKey
}

// initializeState initializes the state with the shared root key, so that
// a test does not depend on another test having run first. A repeated
// initialization with the same key keeps the stored data readable (see
// TestStateLifecycle, stage 3).
//
// Parameters:
//   - t: The test, failed when the root key is not cached afterward.
func initializeState(t *testing.T) {
	t.Helper()
	state.Initialize(testRootKey())
	if state.RootKeyZero() {
		t.Fatal("root key is not cached after Initialize")
	}
}

// uniqueSecretPath appends a per-invocation suffix to the given prefix, so
// that every test writes to a path of its own, even when the suite is run
// more than once against the same database (for example, with -count=2).
//
// Parameters:
//   - prefix: The namespace the path starts with, such as
//     "integration/versions".
//
// Returns:
//   - string: The prefix followed by a slash and a unique suffix.
func uniqueSecretPath(prefix string) string {
	return fmt.Sprintf("%s/%d", prefix, time.Now().UnixNano())
}

// removeTempDir deletes the per-run data directory.
//
// A failure here does not change the test verdict, but it must not pass
// silently either, so it is logged as a warning.
//
// Parameters:
//   - dir: The temporary data directory to remove.
func removeTempDir(dir string) {
	if rmErr := os.RemoveAll(dir); rmErr != nil {
		log.Warn("failed to remove the temporary data directory",
			"dir", dir, "err", rmErr)
	}
}

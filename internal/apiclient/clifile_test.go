// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package apiclient

import (
	"internal/clilog"
	"os"
	"path"
	"runtime"
	"testing"
)

func TestMain(m *testing.M) {
	clilog.Init(false, false, true, true)
	os.Exit(m.Run())
}

func checkPerm(t *testing.T, name string, want os.FileMode) {
	t.Helper()
	info, err := os.Stat(name)
	if err != nil {
		t.Fatalf("stat %s: %v", name, err)
	}
	if runtime.GOOS == "windows" {
		return // Windows does not support POSIX permission bits.
	}
	if got := info.Mode().Perm(); got != want {
		t.Errorf("%s permissions = %o, want %o", name, got, want)
	}
}

func checkContent(t *testing.T, name, want string) {
	t.Helper()
	got, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	if string(got) != want {
		t.Errorf("%s content = %q, want %q", name, got, want)
	}
}

func TestWritePreferencesFileAtCreatesPrivateFile(t *testing.T) {
	dir := path.Join(t.TempDir(), integrationcliPath)
	file := path.Join(dir, integrationcliFile)

	if err := writePreferencesFileAt(dir, []byte(`{"token":"secret"}`)); err != nil {
		t.Fatalf("writePreferencesFileAt() error = %v", err)
	}

	checkPerm(t, dir, integrationcliDirPerm)
	checkPerm(t, file, integrationcliFilePerm)
	checkContent(t, file, `{"token":"secret"}`)
}

func TestWritePreferencesFileAtTightensExistingPermissions(t *testing.T) {
	dir := path.Join(t.TempDir(), integrationcliPath)
	file := path.Join(dir, integrationcliFile)

	// Simulate a folder and file written by an older integrationcli version.
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(`{"token":"old-token","defaultProject":"p"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(file, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := writePreferencesFileAt(dir, []byte(`{"token":"new"}`)); err != nil {
		t.Fatalf("writePreferencesFileAt() error = %v", err)
	}

	checkPerm(t, dir, integrationcliDirPerm)
	checkPerm(t, file, integrationcliFilePerm)
	// The shorter payload must fully replace the old content.
	checkContent(t, file, `{"token":"new"}`)
}

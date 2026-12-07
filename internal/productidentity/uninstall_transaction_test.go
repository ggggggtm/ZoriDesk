package productidentity

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The signature verifier and service unregistration hook are deliberately fixtures.
// File transactions, identities, traps, locks and recovery below are the exact library
// used by the real installer.
const uninstallFixtureRunner = `set -eu
. "$1"
destination="$2/Applications/ZoriDesk.app"
source_app="$2/source/ZoriDesk.app"
operation=$3
fault=${4:-}
marker="$2/unregister-calls"
validate_bundle() {
  [ -d "$1" ] && [ ! -L "$1" ] && [ -f "$1/fixture-version" ] || return 1
  [ -z "$(find "$1" -type l -print -quit)" ] || return 1
}
unregister_service() {
  printf '1\n' >> "$marker"
  case "$fault" in
    unregister_failure) return 1 ;;
    kill_uninstall) kill -KILL "$$" ;;
    block_restore)
      printf unrelated > "$destination"
      chmod 600 "$destination"
      return 1
      ;;
  esac
}
desktop_configure
case "$operation" in
  install) desktop_install ;;
  uninstall) desktop_uninstall ;;
  committed_uninstall_crash) desktop_uninstall; kill -KILL "$$" ;;
  recover) desktop_recover ;;
  *) exit 2 ;;
esac
`

func (f installFixture) uninstallCommand(operation, fault string) *exec.Cmd {
	command := exec.Command("/bin/sh", "-c", uninstallFixtureRunner, "fixture", f.library, f.root, operation, fault)
	command.Env = append(os.Environ(), "LOOM_APP_INSTALL_TEST_FAIL_STEP=", "LOOM_APP_INSTALL_TEST_SIGNAL_STEP=")
	return command
}

func (f installFixture) runUninstall(t *testing.T, operation, fault string, success bool) string {
	t.Helper()
	output, err := f.uninstallCommand(operation, fault).CombinedOutput()
	if (err == nil) != success {
		t.Fatalf("%s/%s success=%v error=%v output=%q", operation, fault, success, err, output)
	}
	return string(output)
}

func TestInstallerTransactionUninstallRemovesCurrentAndPreviousPreservingUserData(t *testing.T) {
	t.Run("current_only", func(t *testing.T) {
		f := newInstallFixture(t, false)
		f.run(t, "install", "", true)
		assertInstallVersion(t, f.destination, "v3")

		f.runUninstall(t, "uninstall", "", true)
		if _, err := os.Lstat(f.destination); !os.IsNotExist(err) {
			t.Fatal("uninstall left current app behind")
		}
		if _, err := os.Lstat(f.previous); !os.IsNotExist(err) {
			t.Fatal("uninstall created unexpected previous app")
		}
		if _, err := os.Lstat(f.transaction); !os.IsNotExist(err) {
			t.Fatal("uninstall left transaction directory behind")
		}
		calls, err := os.ReadFile(filepath.Join(f.root, "unregister-calls"))
		if err != nil || string(calls) != "1\n" {
			t.Fatalf("expected exactly one service unregister call, got %q err=%v", calls, err)
		}
		f.assertUntouched(t)

		after := installTreeSnapshot(t, f.root)
		f.runUninstall(t, "uninstall", "", false)
		if !reflect.DeepEqual(after, installTreeSnapshot(t, f.root)) {
			t.Fatal("repeated uninstall mutated filesystem")
		}
	})

	t.Run("current_and_previous", func(t *testing.T) {
		f := newInstallFixture(t, true)
		f.runUninstall(t, "uninstall", "", true)
		for _, target := range []string{f.destination, f.previous, f.transaction} {
			if _, err := os.Lstat(target); !os.IsNotExist(err) {
				t.Fatalf("uninstall left target behind: %s", target)
			}
		}
		calls, err := os.ReadFile(filepath.Join(f.root, "unregister-calls"))
		if err != nil || string(calls) != "1\n" {
			t.Fatalf("expected exactly one service unregister call, got %q err=%v", calls, err)
		}
		f.assertUntouched(t)
	})
}

func TestInstallerTransactionUninstallFailuresRestoreExactOriginals(t *testing.T) {
	for _, fault := range []string{"after_uninstall_stage", "signal_after_uninstall_stage", "unregister_failure"} {
		t.Run(fault, func(t *testing.T) {
			f := newInstallFixture(t, true)
			before := installTreeSnapshot(t, f.root)
			command := f.uninstallCommand("uninstall", fault)
			if fault == "after_uninstall_stage" {
				command.Env = append(command.Env, "LOOM_APP_INSTALL_TEST_FAIL_STEP=after_uninstall_stage")
			}
			if fault == "signal_after_uninstall_stage" {
				command.Env = append(command.Env, "LOOM_APP_INSTALL_TEST_SIGNAL_STEP=after_uninstall_stage")
			}
			if output, err := command.CombinedOutput(); err == nil {
				t.Fatalf("injected uninstall failure succeeded: %q", output)
			}
			if fault == "unregister_failure" {
				_ = os.Remove(filepath.Join(f.root, "unregister-calls"))
			}
			if !reflect.DeepEqual(before, installTreeSnapshot(t, f.root)) {
				t.Fatal("failed uninstall did not restore exact bytes and modes")
			}
			f.assertUntouched(t)
		})
	}
}

func TestInstallerTransactionUninstallKilledOwnerCanBeExplicitlyRecovered(t *testing.T) {
	t.Run("pre_commit_crash", func(t *testing.T) {
		f := newInstallFixture(t, true)
		before := installTreeSnapshot(t, f.root)
		f.runUninstall(t, "uninstall", "kill_uninstall", false)
		receiptPath := filepath.Join(f.transaction, "receipt")
		info, err := os.Stat(receiptPath)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatal("missing private uninstall recovery receipt")
		}
		receiptBody, err := os.ReadFile(receiptPath)
		if err != nil || !strings.HasPrefix(string(receiptBody), "zoridesk-app-transaction-v1 uninstall ") ||
			!strings.HasSuffix(strings.TrimSpace(string(receiptBody)), " active") {
			t.Fatalf("unexpected pre-commit uninstall receipt: %q err=%v", receiptBody, err)
		}
		crashed := installTreeSnapshot(t, f.root)
		f.run(t, "install", "", false)
		f.runUninstall(t, "uninstall", "", false)
		if !reflect.DeepEqual(crashed, installTreeSnapshot(t, f.root)) {
			t.Fatal("competing operation mutated incomplete uninstall transaction")
		}
		f.runUninstall(t, "recover", "", true)
		_ = os.Remove(filepath.Join(f.root, "unregister-calls"))
		if !reflect.DeepEqual(before, installTreeSnapshot(t, f.root)) {
			t.Fatal("uninstall recovery did not restore exact originals")
		}
		f.assertUntouched(t)
		f.runUninstall(t, "recover", "", false)
	})

	t.Run("post_commit_crash", func(t *testing.T) {
		f := newInstallFixture(t, true)
		f.runUninstall(t, "committed_uninstall_crash", "", false)
		receiptPath := filepath.Join(f.transaction, "receipt")
		receiptBody, err := os.ReadFile(receiptPath)
		if err != nil || !strings.HasPrefix(string(receiptBody), "zoridesk-app-transaction-v1 uninstall ") ||
			!strings.HasSuffix(strings.TrimSpace(string(receiptBody)), " committed") {
			t.Fatalf("unexpected committed uninstall receipt: %q err=%v", receiptBody, err)
		}
		f.runUninstall(t, "recover", "", true)
		for _, target := range []string{f.destination, f.previous, f.transaction} {
			if _, err := os.Lstat(target); !os.IsNotExist(err) {
				t.Fatalf("committed uninstall recovery left target behind: %s", target)
			}
		}
		f.assertUntouched(t)
		f.runUninstall(t, "recover", "", false)
	})
}

func TestInstallerTransactionUninstallBlockedRestoreCanBeRetried(t *testing.T) {
	f := newInstallFixture(t, true)
	before := installTreeSnapshot(t, f.root)
	output := f.runUninstall(t, "uninstall", "block_restore", false)
	if strings.Contains(output, f.root) {
		t.Fatal("blocked uninstall error disclosed fixture paths")
	}
	assertInstallVersion(t, filepath.Join(f.transaction, "current"), "v1")
	assertInstallVersion(t, filepath.Join(f.transaction, "previous"), "v0")
	blocked := installTreeSnapshot(t, f.root)
	f.runUninstall(t, "recover", "", false)
	if !reflect.DeepEqual(blocked, installTreeSnapshot(t, f.root)) {
		t.Fatal("blocked uninstall recovery overwrote unrelated file or discarded backups")
	}
	if err := os.Remove(f.destination); err != nil {
		t.Fatal(err)
	}
	f.runUninstall(t, "recover", "", true)
	_ = os.Remove(filepath.Join(f.root, "unregister-calls"))
	if !reflect.DeepEqual(before, installTreeSnapshot(t, f.root)) {
		t.Fatal("retry recovery did not restore original bundles")
	}
	f.assertUntouched(t)
}

func TestInstallerTransactionUninstallRejectsInvalidTargetsAndReceipts(t *testing.T) {
	t.Run("previous_without_current", func(t *testing.T) {
		f := newInstallFixture(t, true)
		if err := os.RemoveAll(f.destination); err != nil {
			t.Fatal(err)
		}
		before := installTreeSnapshot(t, f.root)
		f.runUninstall(t, "uninstall", "", false)
		if !reflect.DeepEqual(before, installTreeSnapshot(t, f.root)) {
			t.Fatal("uninstall mutated orphaned previous bundle")
		}
		f.assertUntouched(t)
	})

	t.Run("foreign_bundle", func(t *testing.T) {
		f := newInstallFixture(t, false)
		writeInstallFixture(t, f.destination, "unrelated", "keep-foreign")
		before := installTreeSnapshot(t, f.root)
		f.runUninstall(t, "uninstall", "", false)
		if !reflect.DeepEqual(before, installTreeSnapshot(t, f.root)) {
			t.Fatal("uninstall modified foreign bundle")
		}
		f.assertUntouched(t)
	})

	t.Run("destination_symlink", func(t *testing.T) {
		f := newInstallFixture(t, false)
		if err := os.Symlink(filepath.Join(f.root, "Applications/Loom.app"), f.destination); err != nil {
			t.Fatal(err)
		}
		before := installTreeSnapshot(t, f.root)
		f.runUninstall(t, "uninstall", "", false)
		if !reflect.DeepEqual(before, installTreeSnapshot(t, f.root)) {
			t.Fatal("uninstall followed symlinked destination")
		}
		f.assertUntouched(t)
	})

	t.Run("invalid_uninstall_phase", func(t *testing.T) {
		f := newInstallFixture(t, true)
		f.runUninstall(t, "uninstall", "kill_uninstall", false)
		receiptPath := filepath.Join(f.transaction, "receipt")
		body, err := os.ReadFile(receiptPath)
		if err != nil {
			t.Fatal(err)
		}
		fields := strings.Fields(string(body))
		fields[6] = "prepared"
		if err := os.WriteFile(receiptPath, []byte(strings.Join(fields, " ")+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		before := installTreeSnapshot(t, f.root)
		f.runUninstall(t, "recover", "", false)
		if !reflect.DeepEqual(before, installTreeSnapshot(t, f.root)) {
			t.Fatal("invalid uninstall receipt phase caused writes")
		}
		f.assertUntouched(t)
	})

	t.Run("real_installer_dry_run_rejects_foreign_and_invalid_flags", func(t *testing.T) {
		installer, err := filepath.Abs("../../scripts/install-loom-local-app.sh")
		if err != nil {
			t.Fatal(err)
		}
		f := newInstallFixture(t, false)
		writeInstallFixture(t, f.destination, "unrelated", "keep-foreign")
		before := installTreeSnapshot(t, f.root)

		cmd := exec.Command("/bin/sh", installer, "--dry-run", "--uninstall", "--destination", f.destination)
		output, err := cmd.CombinedOutput()
		if err == nil {
			t.Fatalf("dry-run uninstall unexpectedly accepted foreign bundle: %q", output)
		}
		if strings.Contains(string(output), f.root) {
			t.Fatalf("installer error disclosed fixture path: %q", output)
		}
		if !reflect.DeepEqual(before, installTreeSnapshot(t, f.root)) {
			t.Fatal("dry-run uninstall mutated foreign bundle")
		}

		badFlags := exec.Command("/bin/sh", installer, "--uninstall", "--rollback", "--destination", f.destination)
		if out, err := badFlags.CombinedOutput(); err == nil {
			t.Fatalf("mutually exclusive flags unexpectedly succeeded: %q", out)
		}
		f.assertUntouched(t)
	})
}

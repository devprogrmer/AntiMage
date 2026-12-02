#!/usr/bin/env python3
"""Run the actual update dispatcher on private files, with no system services."""
import os
import pathlib
import re
import subprocess
import tempfile
import unittest

SOURCE = pathlib.Path(__file__).resolve().parents[1] / "antimage/antimage-node.sh"


class NodeUpdateRollbackTest(unittest.TestCase):
    source = SOURCE

    def update(self, mode):
        body = re.search(r"^update_command\(\) \{\n.*?^\}", self.source.read_text(encoding="utf-8"), re.M | re.S)
        self.assertIsNotNone(body)
        with tempfile.TemporaryDirectory(prefix="antimage-update-test-") as directory:
            script = '''
set -e
export TMPDIR="$FIXTURE"
BINARY_NODE="$FIXTURE/node.exe"
BINARY_METADATA_FILE="$FIXTURE/metadata.json"
NODE_VERSION_SET=0
printf old > "$BINARY_NODE"
chmod 755 "$BINARY_NODE"
printf old-metadata > "$BINARY_METADATA_FILE"
: > "$FIXTURE/events"
check_running_as_root() { :; }
is_antimage_node_installed() { return 0; }
is_binary_install() { return 0; }
update_antimage_node_script() { :; }
reexec_updated_node_script() { :; }
colorized_echo() { :; }
update_antimage_node() {
  printf new > "$BINARY_NODE"
  printf new-metadata > "$BINARY_METADATA_FILE"
}
refresh_xray_installer_script() { [ "$MODE" != refresh-failure ]; }
down_antimage_node() {
  printf 'down\n' >> "$FIXTURE/events"
  if [ "$MODE" = stop-failure ]; then return 1; fi
}
up_antimage_node() {
  printf 'up-%s\n' "$(cat "$BINARY_NODE")" >> "$FIXTURE/events"
  if [ "$MODE" = start-failure ] && [ "$(cat "$BINARY_NODE")" = new ]; then return 1; fi
}
is_antimage_node_up() { [ "$MODE" != inactive ] && [ "$MODE" != restore-failure ]; }
install() {
  if [ "$MODE" = restore-failure ] && [[ "$*" == *antimage-node.rollback* ]]; then return 1; fi
  command install "$@"
}
'''
            result = subprocess.run(
                [os.environ.get("ANTIMAGE_TEST_BASH", "bash"), "-c", script + body.group() + "\nupdate_command\n"],
                env={**os.environ, "FIXTURE": pathlib.Path(directory).as_posix(), "MODE": mode},
                capture_output=True, text=True, timeout=10,
            )
            root = pathlib.Path(directory)
            self.retained_backups = [path.read_text() for path in root.rglob("antimage-node.rollback")]
            return result, (root / "node.exe").read_text(), (root / "metadata.json").read_text(), (root / "events").read_text()

    def test_success_keeps_new_files(self):
        result, binary, metadata, events = self.update("success")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual((binary, metadata), ("new", "new-metadata"))
        self.assertEqual(events, "down\nup-new\n")

    def test_inactive_service_restores_previous_binary_and_metadata(self):
        result, binary, metadata, events = self.update("inactive")
        self.assertEqual(result.returncode, 1, result.stderr)
        self.assertEqual((binary, metadata), ("old", "old-metadata"))
        self.assertEqual(events, "down\nup-new\nup-old\n")

    def test_start_command_failure_also_restores_previous_files(self):
        result, binary, metadata, events = self.update("start-failure")
        self.assertEqual(result.returncode, 1, result.stderr)
        self.assertEqual((binary, metadata), ("old", "old-metadata"))
        self.assertEqual(events, "down\nup-new\nup-old\n")

    def test_stop_command_failure_restores_without_starting_new_binary(self):
        result, binary, metadata, events = self.update("stop-failure")
        self.assertEqual(result.returncode, 1, result.stderr)
        self.assertEqual((binary, metadata), ("old", "old-metadata"))
        self.assertEqual(events, "down\nup-old\n")

    def test_refresh_failure_preserves_old_files_without_service_operations(self):
        result, binary, metadata, events = self.update("refresh-failure")
        self.assertEqual(result.returncode, 1, result.stderr)
        self.assertEqual((binary, metadata), ("old", "old-metadata"))
        self.assertEqual(events, "")

    def test_failed_restore_preserves_recovery_copy_without_starting_new_release(self):
        result, binary, metadata, events = self.update("restore-failure")
        self.assertEqual(result.returncode, 1, result.stderr)
        self.assertEqual(binary, "new")  # The injected write refusal is real.
        self.assertEqual(metadata, "old-metadata")
        self.assertEqual(self.retained_backups, ["old"])
        self.assertEqual(events, "down\nup-new\n")


class BinaryNodeUpdateRollbackTest(NodeUpdateRollbackTest):
    source = SOURCE.with_name("antimage-node-binary.sh")


if __name__ == "__main__":
    unittest.main()

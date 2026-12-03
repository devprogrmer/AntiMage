#!/usr/bin/env python3
"""Exercise bounded registry retries with shell tools, without network access."""
import os
import pathlib
import subprocess
import unittest

SCRIPT = pathlib.Path(__file__).with_name("pull-pinned-image.sh").as_posix()
IMAGE = "ghcr.io/xtls/xray-core@sha256:" + "a" * 64


class PinnedPullTest(unittest.TestCase):
    def pull(self, failures, image=IMAGE):
        source = '''
calls=0
docker() {
  calls=$((calls + 1))
  printf 'CALL %s %s %s %s %s\n' "$calls" "$1" "$2" "$3" "$4"
  (( calls > FAILURES ))
}
sleep() { printf 'WAIT %s\n' "$1"; }
source "$1" "$2" linux/amd64
'''
        return subprocess.run(
            [os.environ.get("ANTIMAGE_TEST_BASH", "bash"), "-c", source, "test", SCRIPT, image],
            env={**os.environ, "FAILURES": str(failures)},
            capture_output=True, text=True, timeout=10,
        )

    def test_success_is_not_retried(self):
        result = self.pull(0)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, f"CALL 1 pull --platform linux/amd64 {IMAGE}\n")

    def test_transport_failure_retries_identical_digest(self):
        result = self.pull(2)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout.splitlines(), [
            f"CALL 1 pull --platform linux/amd64 {IMAGE}", "WAIT 2",
            f"CALL 2 pull --platform linux/amd64 {IMAGE}", "WAIT 4",
            f"CALL 3 pull --platform linux/amd64 {IMAGE}",
        ])

    def test_persistent_failure_stays_failed(self):
        result = self.pull(10)
        self.assertEqual(result.returncode, 1)
        self.assertEqual(result.stdout.count("CALL "), 3)
        self.assertIn("failed after three attempts", result.stderr)

    def test_mutable_or_malformed_image_is_refused_before_pull(self):
        for image in ["ghcr.io/xtls/xray-core:latest", IMAGE[:-1], IMAGE + " extra"]:
            with self.subTest(image=image):
                result = self.pull(0, image)
                self.assertEqual(result.returncode, 2)
                self.assertNotIn("CALL", result.stdout)


if __name__ == "__main__":
    unittest.main()

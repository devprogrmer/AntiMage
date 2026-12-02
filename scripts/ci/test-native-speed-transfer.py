#!/usr/bin/env python3
"""Real loopback validation of the fixture producer, without VPN/kernel changes."""
import os
import pathlib
import socket
import subprocess
import sys
import threading
import time
import unittest

SCRIPT = pathlib.Path(__file__).with_name("native-speed-transfer.py")


class NativeTransferTest(unittest.TestCase):
    def transfer(self, size, rate):
        received = []
        errors = []
        with socket.socket() as listener:
            listener.bind(("127.0.0.1", 0))
            listener.listen(1)
            listener.settimeout(5)

            def receive():
                try:
                    conn, _ = listener.accept()
                    with conn:
                        conn.settimeout(5)
                        count = 0
                        while True:
                            block = conn.recv(65536)
                            if not block:
                                break
                            if block != b"s" * len(block):
                                raise AssertionError("unexpected fixture body")
                            count += len(block)
                        received.append(count)
                except Exception as error:
                    errors.append(error)

            worker = threading.Thread(target=receive, daemon=True)
            worker.start()
            env = dict(os.environ, ANTIMAGE_NATIVE_SPEED_TEST_BYTES=str(size), ANTIMAGE_NATIVE_SEND_MBPS=str(rate))
            started = time.monotonic()
            result = subprocess.run([sys.executable, str(SCRIPT), "send", "127.0.0.1", str(listener.getsockname()[1])], env=env, capture_output=True, timeout=10)
            elapsed = time.monotonic() - started
            worker.join(5)
            self.assertFalse(worker.is_alive(), "fixture receiver leaked")
        self.assertEqual(result.returncode, 0, result.stderr.decode())
        self.assertEqual(errors, [])
        self.assertEqual(received, [size])
        return elapsed

    def test_paced_sender_delivers_exact_bytes(self):
        size = 256 * 1024
        elapsed = self.transfer(size, 8)
        self.assertGreaterEqual(elapsed, size * 8 / 8_000_000)

    def test_default_unpaced_sender_preserves_exact_transfer(self):
        self.transfer(65536, 0)

    def test_invalid_rate_fails_before_network_access(self):
        for rate in ("nan", "inf", "-1"):
            env = dict(os.environ, ANTIMAGE_NATIVE_SEND_MBPS=rate)
            result = subprocess.run([sys.executable, str(SCRIPT), "send", "127.0.0.1", "1"], env=env, capture_output=True, timeout=5)
            self.assertNotEqual(result.returncode, 0)
            self.assertIn(b"invalid fixture send rate", result.stderr)


if __name__ == "__main__":
    unittest.main()

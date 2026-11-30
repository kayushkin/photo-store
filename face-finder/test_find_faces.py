"""Tests of find_faces.py's requests. Run with the face finder's own virtual
environment, which has its imports:

    <venv>/bin/python -m unittest discover -s face-finder
"""

import http.server
import os
import threading
import unittest
from unittest import mock

import find_faces


class RecordingHandler(http.server.BaseHTTPRequestHandler):
    """Answers every GET with an empty JSON object and keeps its headers."""

    seen = []

    def do_GET(self):
        RecordingHandler.seen.append(dict(self.headers))
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(b"{}")

    def log_message(self, *arguments):
        pass


class CallTest(unittest.TestCase):
    def setUp(self):
        RecordingHandler.seen = []
        self.server = http.server.HTTPServer(("127.0.0.1", 0), RecordingHandler)
        threading.Thread(target=self.server.serve_forever, daemon=True).start()
        self.url = f"http://127.0.0.1:{self.server.server_port}"

    def tearDown(self):
        self.server.shutdown()
        self.server.server_close()

    def test_no_credential_without_the_bridge_token(self):
        environment = {key: value for key, value in os.environ.items() if key != find_faces.BRIDGE_TOKEN_VARIABLE}
        with mock.patch.dict(os.environ, environment, clear=True):
            status, _ = find_faces.call(self.url, "GET", "/face-scans/pending")
        self.assertEqual(status, 200)
        self.assertNotIn("Authorization", RecordingHandler.seen[0])

    def test_the_bridge_token_is_sent_as_a_bearer(self):
        with mock.patch.dict(os.environ, {find_faces.BRIDGE_TOKEN_VARIABLE: "a-made-up-token"}):
            find_faces.call(self.url, "GET", "/face-scans/pending")
        self.assertEqual(RecordingHandler.seen[0]["Authorization"], "Bearer a-made-up-token")

    def test_an_empty_bridge_token_sends_no_credential(self):
        with mock.patch.dict(os.environ, {find_faces.BRIDGE_TOKEN_VARIABLE: ""}):
            find_faces.call(self.url, "GET", "/face-scans/pending")
        self.assertNotIn("Authorization", RecordingHandler.seen[0])


if __name__ == "__main__":
    unittest.main()

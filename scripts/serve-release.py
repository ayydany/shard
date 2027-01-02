"""Stands in for GitHub's latest release, to try `shard update` with a download.

Usage: serve-release.py <version> <file> [port]
It serves the file as that version until it is stopped, and prints what to run.
"""

import hashlib
import json
import pathlib
import sys
from http.server import BaseHTTPRequestHandler, HTTPServer

version, file = sys.argv[1], pathlib.Path(sys.argv[2])
port = int(sys.argv[3]) if len(sys.argv) > 3 else 0
data = file.read_bytes()

class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        body = json.dumps(release).encode() if self.path == "/latest" else data
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


server = HTTPServer(("127.0.0.1", port), Handler)
release = {
    "tag_name": version,
    "assets": [{
        "name": file.name,
        "digest": "sha256:" + hashlib.sha256(data).hexdigest(),
        "browser_download_url": f"http://127.0.0.1:{server.server_port}/{file.name}",
    }],
}
print(f"SHARD_RELEASE_URL=http://127.0.0.1:{server.server_port}/latest shard update", flush=True)
server.serve_forever()

"""ZCode 4.0.0 对话请求抓包转发器。

监听 127.0.0.1:8688，把收到的请求原样转发到 https://zcode.z.ai，
完整记录 method/path/headers/body 与响应状态/类型/头部/前段内容，
写入 data/reqdump/zcode-capture.json（多次请求追加）。
用法: python capture.py
"""
import http.server
import json
import os
import threading
import time
import urllib.request
import urllib.error

LISTEN_PORT = 8688
UPSTREAM = "https://zcode.z.ai"
DUMP = os.path.join(os.path.dirname(__file__), "..", "..", "data", "reqdump", "zcode-capture.json")
LOCK = threading.Lock()

HOP_HEADERS = {"host", "content-length", "connection", "accept-encoding"}


def record(entry):
    os.makedirs(os.path.dirname(DUMP), exist_ok=True)
    with LOCK:
        data = []
        if os.path.exists(DUMP):
            try:
                data = json.load(open(DUMP, encoding="utf-8"))
            except Exception:
                data = []
        data.append(entry)
        json.dump(data, open(DUMP, "w", encoding="utf-8"), ensure_ascii=False, indent=1)


class Handler(http.server.BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def _forward(self):
        n = int(self.headers.get("Content-Length") or 0)
        body = self.rfile.read(n) if n else b""
        headers = {}
        for k, v in self.headers.items():
            if k.lower() not in HOP_HEADERS:
                headers[k] = v
        url = UPSTREAM + self.path
        entry = {
            "ts": time.strftime("%Y-%m-%d %H:%M:%S"),
            "method": self.command,
            "path": self.path,
            "headers": headers,
            "body_head": body[:6000].decode("utf-8", "replace"),
            "body_len": len(body),
        }
        # 完整请求体落盘（messages 端点），供离线分析网关校验点
        if "/v1/messages" in self.path and body:
            full = os.path.join(os.path.dirname(DUMP), "zcode-chat-body-%s.json" % time.strftime("%H%M%S"))
            open(full, "wb").write(body)
            entry["body_saved_to"] = os.path.basename(full)
        req = urllib.request.Request(url, data=body if body else None,
                                     headers=headers, method=self.command)
        try:
            resp = urllib.request.urlopen(req, timeout=300)
        except urllib.error.HTTPError as e:
            resp = e
        except Exception as e:
            entry["upstream_error"] = str(e)
            record(entry)
            self.send_error(502, str(e))
            return
        rheaders = {k: v for k, v in resp.headers.items()
                    if k.lower() not in {"transfer-encoding", "connection", "content-encoding"}}
        entry["resp_status"] = getattr(resp, "code", getattr(resp, "status", 0))
        entry["resp_headers"] = rheaders
        self.send_response(entry["resp_status"])
        for k, v in rheaders.items():
            if k.lower() == "content-length":
                continue
            self.send_header(k, v)
        if "content-length" not in " ".join(rheaders.keys()).lower():
            self.send_header("Transfer-Encoding", "chunked")
        self.end_headers()
        total = bytearray()
        try:
            while True:
                chunk = resp.read(4096)
                if not chunk:
                    break
                if len(total) < 8000:
                    total.extend(chunk[:8000 - len(total)])
                self.wfile.write(("%x\r\n" % len(chunk)).encode() + chunk + b"\r\n")
                self.wfile.flush()
            self.wfile.write(b"0\r\n\r\n")
        except Exception:
            pass
        entry["resp_head"] = bytes(total[:8000]).decode("utf-8", "replace")
        record(entry)

    do_POST = _forward
    do_GET = _forward

    def log_message(self, *a):
        pass


if __name__ == "__main__":
    srv = http.server.ThreadingHTTPServer(("127.0.0.1", LISTEN_PORT), Handler)
    print("capturing on", LISTEN_PORT, flush=True)
    srv.serve_forever()

from http.server import BaseHTTPRequestHandler, HTTPServer
from threading import Thread

class MyHandler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == "/health":
            self.send_response(200)
            self.end_headers()
            self.wfile.write(b"OK")
        else:
            self.send_response(200)
            self.end_headers()
            self.wfile.write(
                f"Hello from backend {self.server.server_port}!".encode()
            )

def start_server(port):
    server = HTTPServer(("127.0.0.1", port), MyHandler)
    print(f"✅ Backend started on port {port}")
    server.serve_forever()

if __name__ == "__main__":
    for port in range(9001, 9011):  # 10 backends
        Thread(target=start_server, args=(port,), daemon=True).start()

    print("\n🎯 All 10 backends running.")
    print("Press Ctrl+C to stop.\n")
    try:
        while True:
            pass
    except KeyboardInterrupt:
        print("\nStopping all servers...")

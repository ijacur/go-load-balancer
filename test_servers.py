import http.server
import socketserver
import sys
import threading

class Handler(http.server.SimpleHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.send_header('Content-type', 'text/plain')
        self.end_headers()
        self.wfile.write(f"Hello from backend running on port {self.server.server_address[1]}\n".encode())

def start_server(port):
    handler = Handler
    httpd = socketserver.TCPServer(("", port), handler)
    print(f"Backend serving at port {port}")
    httpd.serve_forever()

if __name__ == '__main__':
    ports = [8081, 8082, 8083]
    threads = []
    
    print("Starting 3 dummy backend servers on ports 8081, 8082, 8083...")
    for port in ports:
        t = threading.Thread(target=start_server, args=(port,))
        t.daemon = True
        t.start()
        threads.append(t)
    
    try:
        for t in threads:
            t.join()
    except KeyboardInterrupt:
        print("\nShutting down backends.")
        sys.exit(0)

# Test-only TCP relay: refuses TLS connections whose ClientHello offers ALPN "h2",
# relays everything else byte for byte. TLS is not terminated.
# usage: python3 -I alpnfilter.py <listen port> <upstream port>   (127.0.0.1 only)
import socket, sys, threading, time, struct
LP, UP = int(sys.argv[1]), int(sys.argv[2])
def log(*a):
    print(time.strftime("%H:%M:%S", time.gmtime()) + "Z", *a, flush=True)
def recvn(s, n):
    b = b""
    while len(b) < n:
        c = s.recv(n - len(b))
        if not c: return None
        b += c
    return b
def alpn(rec):
    try:
        p = 5
        assert rec[0] == 22 and rec[p] == 1
        p += 4 + 2 + 32
        p += 1 + rec[p]
        p += 2 + struct.unpack(">H", rec[p:p+2])[0]
        p += 1 + rec[p]
        end = p + 2 + struct.unpack(">H", rec[p:p+2])[0]; p += 2
        while p < end:
            t, l = struct.unpack(">HH", rec[p:p+4]); p += 4
            if t == 16:
                q, out = p + 2, []
                while q < p + l:
                    n = rec[q]; out.append(rec[q+1:q+1+n].decode()); q += 1 + n
                return out
            p += l
        return []
    except Exception as e:
        return ["<unparsed: %s>" % type(e).__name__]
def pipe(a, b):
    try:
        while True:
            d = a.recv(65536)
            if not d: break
            b.sendall(d)
    except OSError: pass
    finally:
        for s in (a, b):
            try: s.shutdown(socket.SHUT_RDWR)
            except OSError: pass
def handle(c):
    h = recvn(c, 5)
    if h is None: c.close(); return
    body = recvn(c, struct.unpack(">H", h[3:5])[0]) or b""
    rec = h + body
    protos = alpn(rec)
    if "h2" in protos:
        log("DROP  ALPN", protos); c.close(); return
    log("RELAY ALPN", protos)
    u = socket.create_connection(("127.0.0.1", UP))
    u.sendall(rec)
    threading.Thread(target=pipe, args=(c, u), daemon=True).start()
    threading.Thread(target=pipe, args=(u, c), daemon=True).start()
srv = socket.socket(); srv.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
srv.bind(("127.0.0.1", LP)); srv.listen(16)
log("listening 127.0.0.1:%d -> 127.0.0.1:%d" % (LP, UP))
while True:
    c, _ = srv.accept()
    threading.Thread(target=handle, args=(c,), daemon=True).start()

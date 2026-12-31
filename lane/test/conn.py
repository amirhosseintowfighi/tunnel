"""Connections that stay open, for the tests that change the tunnel under them.
  conn.py serve                          TCP on 7000 and UDP on 7002
  conn.py KIND HOST PORT FROM FILE       writes the time of the last right answer to FILE
KIND: push = the server sends numbers and the client never says a word; echo = both; udp.
It ends when the connection does, or when something is missing in between.
"""
import socket,sys,threading,time
def one(c):
    try:
        if c.recv(4)==b'push':
            n=0
            while True: c.sendall(b'%09d\n'%n); n+=1; time.sleep(.05)
        while True:
            b=c.recv(65536)
            if not b: return
            c.sendall(b)
    except OSError: pass
def udp():
    u=socket.socket(socket.AF_INET,socket.SOCK_DGRAM); u.bind(('',7002))
    while True:
        b,a=u.recvfrom(2000); u.sendto(b,a)
def serve():
    threading.Thread(target=udp,daemon=True).start()
    s=socket.socket(); s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1); s.bind(('',7000)); s.listen(50)
    while True: threading.Thread(target=one,args=(s.accept()[0],),daemon=True).start()
if sys.argv[1]=='serve': serve()
kind,host,port,src,out=sys.argv[1:]; n=0
def note(): open(out,'w').write('%.1f'%time.time())
if kind=='udp':
    s=socket.socket(socket.AF_INET,socket.SOCK_DGRAM); s.bind((src,0)); s.connect((host,int(port))); s.settimeout(.2)
    while True:
        try: s.send(b'x'); s.recv(10); note()
        except OSError: pass
        time.sleep(.05)
s=socket.create_connection((host,int(port)),10,(src,0)); s.settimeout(None)
if kind=='push':
    s.sendall(b'push'); f=s.makefile('rb')
    for l in f:
        if int(l)!=n: open(out,'w').write('lost'); sys.exit(1)
        n+=1; note()
else:
    s.sendall(b'echo')
    while True:
        m=b'%09d'%n+b'.'*3000; s.sendall(m); b=b''
        while len(b)<len(m):
            r=s.recv(65536)
            if not r: sys.exit(1)
            b+=r
        if b!=m: open(out,'w').write('lost'); sys.exit(1)
        n+=1; note(); time.sleep(.05)

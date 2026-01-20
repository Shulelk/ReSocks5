## Simple Reverse SOCKS5 Proxy Implementation

Server Side:
```
./rev_socks5 -mode server  -listen-reverse :9001 -listen-socks 0.0.0.0:10800 -password rootsocks5
```

Client Side:
```
.\rev_socks5.exe -mode client  -connect 172.31.132.226:9001 -password  rootsocks5
```
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"

	"github.com/armon/go-socks5"
	"github.com/hashicorp/yamux"
)

var (
	mode          string
	listenReverse string
	listenSocks   string
	connectAddr   string
	password      string
)

func main() {
	flag.StringVar(&mode, "mode", "", "server | client")
	flag.StringVar(&listenReverse, "listen-reverse", ":9001", "server reverse listen addr")
	flag.StringVar(&listenSocks, "listen-socks", "127.0.0.1:1080", "server socks listen addr")
	flag.StringVar(&connectAddr, "connect", "", "client connect addr")
	flag.StringVar(&password, "password", "123456", "auth password")
	flag.Parse()

	if mode == "" {
		fmt.Println("use -mode server|client")
		os.Exit(1)
	}

	if mode == "server" {
		runServer()
	} else if mode == "client" {
		runClient()
	} else {
		log.Fatal("unknown mode")
	}
}

//
// ================= SERVER =================
//

func runServer() {
	session := waitReverseConnection()
	log.Println("[+] reverse client connected")

	ln, err := net.Listen("tcp", listenSocks)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("[*] socks5 entry listening on", listenSocks)

	for {
		c, err := ln.Accept()
		if err != nil {
			continue
		}
		go handleSocksConn(session, c)
	}
}

func waitReverseConnection() *yamux.Session {
	ln, err := net.Listen("tcp", listenReverse)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("[*] waiting reverse connection on", listenReverse)

	conn, err := ln.Accept()
	if err != nil {
		log.Fatal(err)
	}

	buf := make([]byte, 64)
	n, err := conn.Read(buf)
	if err != nil || string(buf[:n]) != password {
		log.Fatal("auth failed")
	}

	session, err := yamux.Client(conn, nil)
	if err != nil {
		log.Fatal(err)
	}
	return session
}

func handleSocksConn(session *yamux.Session, local net.Conn) {
	defer local.Close()

	stream, err := session.Open()
	if err != nil {
		log.Println("open stream failed:", err)
		return
	}
	defer stream.Close()

	go io.Copy(stream, local)
	io.Copy(local, stream)
}

//
// ================= CLIENT =================
//

func runClient() {
	server, err := socks5.New(&socks5.Config{})
	if err != nil {
		log.Fatal(err)
	}

	conn, err := net.Dial("tcp", connectAddr)
	if err != nil {
		log.Fatal(err)
	}

	_, err = conn.Write([]byte(password))
	if err != nil {
		log.Fatal(err)
	}

	session, err := yamux.Server(conn, nil)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("[+] connected to server, serving socks5")

	for {
		stream, err := session.Accept()
		if err != nil {
			log.Fatal(err)
		}
		go func() {
			_ = server.ServeConn(stream)
		}()
	}
}

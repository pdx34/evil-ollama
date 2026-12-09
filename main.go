package main

import (
	"evil-ollama/http_server"
	"flag"
	"log"
	"net"
	"strconv"
)

func main() {

	ip := flag.String("ip", "0.0.0.0", "绑定ip")
	port := flag.Int("port", 11434, "绑定端口")
	flag.Parse()
	addr := net.JoinHostPort(*ip, strconv.Itoa(*port))
	log.Printf("监听地址 %s", addr)

	http_server.StartServer(addr)
}

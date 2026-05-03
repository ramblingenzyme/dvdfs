package main

import (
	"flag"
	"log"
	"net"

	"github.com/hugelgupf/p9/p9"
)

var (
	addr         = flag.String("addr", "localhost:8001", "listen address")
	qidGenerator = p9.QIDGenerator{}
)

func main() {
	flag.Parse()

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}

	root := NewRoot()
	log.Printf("serving 9p on %s", *addr)

	if err := p9.NewServer(root).Serve(ln); err != nil {
		log.Fatal(err)
	}

}

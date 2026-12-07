// weblane: Sepand-style TLS/TCP lane. Usage:
//
//	weblane server -listen :443 -secret S -tun wl0      (prints the cert pin)
//	weblane client -server HOST:443 -sni www.example.com -pin HEX -secret S -tun wl0
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"

	"lane/internal/tun"
	"lane/internal/web"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: weblane server|client")
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	listen := fs.String("listen", ":443", "")
	srv := fs.String("server", "", "")
	sni := fs.String("sni", "www.example.com", "")
	pin := fs.String("pin", "", "")
	secret := fs.String("secret", "", "")
	tname := fs.String("tun", "wl0", "")
	fs.Parse(os.Args[2:])
	dev, err := tun.Open(*tname)
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	switch os.Args[1] {
	case "server":
		cert, p, err := web.NewCert(*sni)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("pin", p)
		l, err := net.Listen("tcp", *listen)
		if err != nil {
			log.Fatal(err)
		}
		log.Println(web.Serve(ctx, l, cert, []byte(*secret), dev, log.Printf))
	case "client":
		log.Println(web.Dial(ctx, *srv, *sni, *pin, []byte(*secret), dev))
	}
}

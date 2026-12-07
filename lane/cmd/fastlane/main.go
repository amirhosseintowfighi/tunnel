// fastlane: Rakhsh-style L3 UDP tunnel (TUN <-> facade-shaped datagrams,
// Noise IK). Usage:
//
//	fastlane genkey
//	fastlane server -listen :5353 -key HEX -allow CLIENTPUB[,..] -facade dns,udp -tun fl0
//	fastlane client -server HOST:5353 -key HEX -server-pub HEX -facade dns,udp -tun fl0
package main

import (
	"context"
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"

	"crypto/tls"
	"github.com/flynn/noise"

	"lane/internal/facade"
	"lane/internal/link"
	"lane/internal/rakhsh"
	"lane/internal/secure"
	"lane/internal/tun"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: fastlane genkey|server|client")
	}
	if os.Args[1] == "gencert" { // fastlane gencert PREFIX  -> PREFIX.crt/.key, prints pin
		if len(os.Args) < 3 {
			log.Fatal("usage: fastlane gencert PREFIX")
		}
		pin, err := rakhsh.GenCert(os.Args[2])
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("pin", pin)
		return
	}
	if os.Args[1] == "genkey" {
		k, _ := secure.GenerateKey()
		fmt.Printf("private %x\npublic  %x\n", k.Private, k.Public)
		return
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	listen := fs.String("listen", ":5353", "server listen addr")
	remote := fs.String("server", "", "server host:port (client)")
	key := fs.String("key", "", "own private key hex")
	spub := fs.String("server-pub", "", "server public key hex (client)")
	allow := fs.String("allow", "", "comma separated client public keys (server)")
	fac := fs.String("facade", "dns,udp", "facades in preference order: dns,udp")
	tname := fs.String("tun", "fl0", "tun device name")
	pad := fs.Int("pad", 32, "max random padding")
	proto := fs.String("proto", "rakhsh", "rakhsh (UDP+DTLS+KCP+FEC+TUN) | facade (Noise + DNS/UDP facades)")
	certp := fs.String("cert", "", "rakhsh: path prefix of PREFIX.crt/.key")
	peerPin := fs.String("peer-pin", "", "rakhsh: peer cert pin(s), comma separated")
	fs.Parse(os.Args[2:])
	if *proto == "rakhsh" {
		runRakhsh(os.Args[1], *listen, *remote, *certp, *peerPin, *tname)
		return
	}

	if *key == "" && *proto != "facade" {
		log.Fatal("unknown -proto")
	}
	priv, err := hex.DecodeString(*key)
	if err != nil || len(priv) != 32 {
		log.Fatal("bad -key")
	}
	pub, err := secure.PublicFromPrivate(priv)
	if err != nil {
		log.Fatal(err)
	}
	cfg := link.Config{Static: noise.DHKey{Private: priv, Public: pub}, MaxPad: *pad}
	for _, n := range strings.Split(*fac, ",") {
		switch n {
		case "dns":
			cfg.Facades = append(cfg.Facades, &facade.DNS{})
		case "udp":
			cfg.Facades = append(cfg.Facades, facade.Raw{})
		default:
			log.Fatalf("unknown facade %q", n)
		}
	}
	dev, err := tun.Open(*tname)
	if err != nil {
		log.Fatal("tun: ", err)
	}
	cfg.Dev = dev
	switch os.Args[1] {
	case "server":
		cfg.Server = true
		for _, a := range strings.Split(*allow, ",") {
			b, err := hex.DecodeString(a)
			if err != nil || len(b) != 32 {
				log.Fatalf("bad allow key %q", a)
			}
			cfg.Allowed = append(cfg.Allowed, b)
		}
		cfg.Conn, err = net.ListenPacket("udp", *listen)
	case "client":
		cfg.PeerPub, err = hex.DecodeString(*spub)
		if err != nil || len(cfg.PeerPub) != 32 {
			log.Fatal("bad -server-pub")
		}
		cfg.Remote, err = net.ResolveUDPAddr("udp", *remote)
		if err == nil {
			cfg.Conn, err = net.ListenPacket("udp", ":0")
		}
	default:
		log.Fatal("unknown mode")
	}
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	log.Println(link.New(cfg).Run(ctx))
}

func runRakhsh(mode, listen, remote, certp, peerPin, tname string) {
	cert, err := tls.LoadX509KeyPair(certp+".crt", certp+".key")
	if err != nil {
		log.Fatal("cert: ", err)
	}
	dev, err := tun.Open(tname)
	if err != nil {
		log.Fatal("tun: ", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	switch mode {
	case "server":
		la, err := net.ResolveUDPAddr("udp", listen)
		if err != nil {
			log.Fatal(err)
		}
		log.Println(rakhsh.RunServer(ctx, la, cert, strings.Split(peerPin, ","), dev, log.Printf))
	case "client":
		ra, err := net.ResolveUDPAddr("udp", remote)
		if err != nil {
			log.Fatal(err)
		}
		log.Println(rakhsh.RunClient(ctx, ra, cert, peerPin, dev, log.Printf))
	default:
		log.Fatal("unknown mode")
	}
}

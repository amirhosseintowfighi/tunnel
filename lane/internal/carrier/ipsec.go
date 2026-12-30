package carrier

import (
	"context"
	"encoding/hex"
	"errors"
	"net/netip"

	"lane/internal/config"
	"lane/internal/ipsec"
)

func ipsecConfig(c config.Carrier, mine, dev, cidr string, lg Logf) (ipsec.Config, error) {
	psk, err := hex.DecodeString(c.Secret)
	if err != nil || len(psk) != 32 {
		return ipsec.Config{}, errors.New("ipsec: bad shared key")
	}
	return ipsec.Config{Dev: dev, Addr: cidr, Subnet: c.Subnet, Wire: c.Wire, Port: c.Port, PSK: psk, MTU: MTU, Logf: lg,
		Local: func(remote netip.Addr) (string, error) {
			l, _, err := v4Ends(mine, remote.String())
			return l, err
		}}, nil
}

func ipsecClient(ctx context.Context, e config.Exit, c config.Carrier, dev, cidr string, lg Logf) error {
	cfg, err := ipsecConfig(c, e.ID.PublicIP, dev, cidr, lg)
	if err != nil {
		return err
	}
	host, err := endpointHost(e.Host)
	if err != nil {
		return err
	}
	if cfg.Exit, err = netip.ParseAddr(host); err != nil {
		return err
	}
	run, err := ipsec.Entry(ctx, cfg)
	if err == nil {
		spawn(ctx, run)
	}
	return err
}

func ipsecServer(ctx context.Context, c config.Carrier, host, bind, dev, cidr string, lg Logf) error {
	cfg, err := ipsecConfig(c, host, dev, cidr, lg)
	if err != nil {
		return err
	}
	cfg.Bind = bind
	run, err := ipsec.Exit(ctx, cfg)
	if err == nil {
		spawn(ctx, run)
	}
	return err
}

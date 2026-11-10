package utils

import (
	"errors"
	"flag"
	"fmt"
	"os"
)

type ConfServer struct {
	Host string
	Port int
	CBW  int
}

func Load() (*ConfServer, error) {
	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	host := fs.String("host", "localhost", "server host")
	port := fs.Int("port", 8000, "server port")
	CBW := fs.Int("CBW", 1, "number of background workers for batch insert")

	if err := fs.Parse(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			os.Exit(0)
		}
		return nil, fmt.Errorf("parse flags: %w", err)
	}

	if *port < 1 || *port > 65535 {
		return nil, fmt.Errorf("port must be 1..65535, got %d", *port)
	}

	conf := &ConfServer{Host: *host, Port: *port, CBW: *CBW}

	return conf, nil
}

func (c *ConfServer) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

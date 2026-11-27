package main
import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"github.com/web-elite/lord-dns-core/internal/dnsserver"
	"github.com/web-elite/lord-dns-core/internal/relay"
)
func main() {
	command := "dns"
	if len(os.Args)>1 { command=os.Args[1] }
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var err error
	switch command {
	case "dns": err=dnsserver.Run(ctx)
	case "relay": err=relay.Run(ctx, env("LORD_RELAY_CONFIG","/etc/lord-dns/relay.json"))
	case "version","--version": fmt.Println("lord-dns-core 0.1.0"); return
	default: fmt.Fprintln(os.Stderr,"usage: lord-dns [dns|relay|version]"); os.Exit(2)
	}
	if err!=nil { log.Fatal(err) }
}
func env(k,d string) string { if v:=os.Getenv(k); v!="" { return v }; return d }

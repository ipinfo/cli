package main

import (
	"fmt"
	"net"

	"github.com/ipinfo/cli/lib/complete"
	"github.com/ipinfo/cli/lib/complete/predict"
	"github.com/ipinfo/cli/lib/iputil"
	"github.com/pkg/browser"
	"github.com/spf13/pflag"
)

var completionsMap = &complete.Command{
	Flags: map[string]complete.Predictor{
		"-h":           predict.Nothing,
		"--help":       predict.Nothing,
		"--no-browser": predict.Nothing,
	},
}

func printHelpMap() {
	fmt.Printf(
		`Usage: %s map [<opts>] <ip | ip-range | cidr | filepath>

Description:
  Accepts IPs, IP ranges, CIDRs and file paths.

Examples:
  # Map all IPs from stdin ('-' can be implied).
  $ %[1]s prips 8.8.8.0/24 | %[1]s map
  $ %[1]s prips 8.8.8.0/24 | %[1]s map -

  # Map all IPs in 2 files.
  $ %[1]s map /path/to/iplist1.txt /path/to/iplist2.txt

  # Map all IPs from CIDR.
  $ %[1]s map 8.8.8.0/24

  # Map all IPs from multiple CIDRs.
  $ %[1]s map 8.8.8.0/24 8.8.2.0/24 8.8.1.0/24

  # Map all IPs in an IP range.
  $ %[1]s map 8.8.8.0-8.8.8.255

  # Map all IPs from multiple sources simultaneously.
  $ %[1]s map 8.8.8.0-8.8.8.255 1.1.1.0/30 123.123.123.123 ips.txt

Options:
  General:
    --help, -h
      show help.
    --no-browser
      don't open the map link in the browser.
      default: false.
`, progBase)
}

func cmdMap() (err error) {
	var ips []net.IP
	var fNoBrowser bool

	pflag.BoolVarP(&fHelp, "help", "h", false, "show help.")
	pflag.BoolVar(&fNoBrowser, "no-browser", false, "disable browser opening.")
	pflag.Parse()

	if fHelp {
		printHelpMap()
		return nil
	}

	ips, err = iputil.IPListFromAllSrcs(pflag.Args()[1:])
	if err != nil {
		return err
	}
	if len(ips) == 0 {
		fmt.Println("no input ips")
		return nil
	}

	ii, err = prepareIpinfoClient("")
	if err != nil {
		return err
	}

	d, err := ii.GetIPMap(ips)
	if err != nil {
		return err
	}

	if !fNoBrowser && gConfig.OpenBrowser {
		browser.OpenURL(d.ReportURL)
	}
	fmt.Println(d.ReportURL)

	return nil
}

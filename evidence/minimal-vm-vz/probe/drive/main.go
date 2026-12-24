//go:build unix

// drive runs vzrun as the conformance harness would, a child of an ordinary
// Go program, and prints one RESULT line for each fact minimal-vm-vz's
// design needs.
//
//	drive -vzrun PROGRAM -image DIR -net nat    a lease from VZ's NAT, and this
//	                                            program's own TCP connection to
//	                                            the claim port over it
//	drive -vzrun PROGRAM -image DIR -net pair   both NICs as datagram sockets:
//	                                            the relay starts, and its kernel
//	                                            answers ARP on the upstream one
package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

const (
	buildMAC = "52:54:00:62:77:01"
	upMAC    = "52:54:00:62:77:02"
	buffer   = 4 << 20 // the harness's frameBuffer
	limit    = 40 * time.Second
)

var (
	lease = regexp.MustCompile(`init: nat-if=eth1 ([0-9.]+) \(dhcp\)`)
	ready = regexp.MustCompile(`relay .* started: mode vm, `)
)

func check(err error) {
	if err != nil {
		fmt.Println("RESULT error:", err)
		os.Exit(1)
	}
}

func pair() (vm, ours *os.File) {
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_DGRAM, 0)
	check(err)
	for _, fd := range fds {
		syscall.CloseOnExec(fd)
		check(syscall.SetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_SNDBUF, buffer))
		check(syscall.SetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_RCVBUF, buffer))
	}
	return os.NewFile(uintptr(fds[0]), "vm"), os.NewFile(uintptr(fds[1]), "ours")
}

func main() {
	vzrun := flag.String("vzrun", "", "")
	image := flag.String("image", "", "")
	mode := flag.String("net", "", "nat or pair")
	flag.Parse()

	buildVM, build := pair()
	defer build.Close()
	files := []*os.File{buildVM}
	line := "console=hvc0 quiet panic=-1 warden.claim_token=probe "
	nic := "nat:" + upMAC
	var up net.Conn
	switch *mode {
	case "nat":
		line += "warden.net=dhcp"
	case "pair":
		vm, ours := pair()
		files = append(files, vm)
		var err error
		up, err = net.FileConn(ours)
		check(err)
		nic = "fd:4:" + upMAC
		line += "warden.net=static warden.nat_ip=100.64.0.1 warden.nat_prefix=30 warden.nat_gw=100.64.0.2"
	default:
		check(fmt.Errorf("-net is nat or pair"))
	}
	cmd := exec.Command(*vzrun,
		"--kernel", filepath.Join(*image, "vmlinuz"), "--initrd", filepath.Join(*image, "initramfs"),
		"--append", line, "--nic", "fd:3:"+buildMAC, "--nic", nic)
	cmd.ExtraFiles = files
	r, w := io.Pipe()
	cmd.Stdout, cmd.Stderr = w, w
	start := time.Now()
	check(cmd.Start())
	exited := make(chan struct{})
	go func() {
		err := cmd.Wait()
		fmt.Printf("%7.2f vzrun ended: %v\n", time.Since(start).Seconds(), err)
		_ = w.Close()
		close(exited)
	}()
	leased, started := make(chan string, 1), make(chan struct{}, 1)
	go func() {
		s := bufio.NewScanner(r)
		for s.Scan() {
			l := strings.TrimRight(s.Text(), "\r")
			fmt.Printf("%7.2f console: %s\n", time.Since(start).Seconds(), l)
			if m := lease.FindStringSubmatch(l); m != nil {
				leased <- m[1]
			}
			if ready.MatchString(l) {
				started <- struct{}{}
			}
		}
	}()

	address, late := "", time.After(limit)
	if *mode == "nat" {
		select {
		case address = <-leased:
			fmt.Println("RESULT lease: yes", address)
		case <-exited:
			fmt.Println("RESULT lease: no, the VM stopped")
			return
		case <-late:
			fmt.Println("RESULT lease: no, not within", limit)
		}
	}
	select {
	case <-started:
		fmt.Println("RESULT relay started: yes")
	case <-exited:
		fmt.Println("RESULT relay started: no, the VM stopped")
		return
	case <-late:
		fmt.Println("RESULT relay started: no, not within", limit)
	}
	if address != "" {
		claim(address + ":8301")
	}
	if up != nil {
		arp(up)
	}

	_ = cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-exited:
	case <-time.After(10 * time.Second):
		fmt.Println("RESULT stop: vzrun is still there 10 s after SIGTERM")
		_ = cmd.Process.Kill()
		<-exited
	}
}

// claim connects to the claim port from this process, as the harness does,
// and asks it for something it has not: a 404 is the relay's own answer.
func claim(address string) {
	began, last := time.Now(), ""
	for time.Since(began) < limit {
		c, err := net.DialTimeout("tcp", address, 5*time.Second)
		if err != nil {
			if err.Error() != last {
				last = err.Error()
				fmt.Printf("  dial after %.2f s: %s\n", time.Since(began).Seconds(), last)
			}
			time.Sleep(500 * time.Millisecond)
			continue
		}
		_ = c.SetDeadline(time.Now().Add(10 * time.Second))
		_, _ = fmt.Fprintf(c, "GET / HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n\r\n", address)
		status, err := bufio.NewReader(c).ReadString('\n')
		_ = c.Close()
		fmt.Printf("RESULT claim port: connected after %.2f s, answer %q, error %v\n",
			time.Since(began).Seconds(), strings.TrimSpace(status), err)
		return
	}
	fmt.Println("RESULT claim port: never connected; last error:", last)
}

// arp asks for 100.64.0.1 on the upstream socket until the VM answers.
func arp(up net.Conn) {
	us := []byte{0x02, 0x62, 0x77, 0, 0, 1}
	q := bytes.Join([][]byte{
		bytes.Repeat([]byte{0xff}, 6), us, {0x08, 0x06}, {0, 1, 8, 0, 6, 4, 0, 1},
		us, {100, 64, 0, 2}, make([]byte, 6), {100, 64, 0, 1}, make([]byte, 18),
	}, nil)
	buf := make([]byte, 65536)
	for i := 0; i < 10; i++ {
		_, err := up.Write(q)
		check(err)
		_ = up.SetReadDeadline(time.Now().Add(time.Second))
		for {
			n, err := up.Read(buf)
			if err != nil {
				break
			}
			if n >= 42 && buf[12] == 8 && buf[13] == 6 && buf[21] == 2 {
				fmt.Println("RESULT upstream socket: ARP answered by", net.HardwareAddr(buf[22:28]))
				return
			}
		}
	}
	fmt.Println("RESULT upstream socket: no ARP answer in 10 s")
}

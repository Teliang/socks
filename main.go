package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
)

func main() {
	l, err := net.Listen("tcp", ":1080")
	if err != nil {
		log.Fatal(err)
	}

	defer l.Close()

	for {
		// Wait for a connection.
		conn, err := l.Accept()
		if err != nil {
			log.Fatal(err)
		}
		go handle_conn(conn)
	}
}

func handle_conn(c net.Conn) {
	fmt.Printf("new connection!\n")
	defer c.Close()

	buf := make([]byte, 257)
	read_len, err := io.ReadAtLeast(c, buf, 3)
	if err != nil {
		log.Println("ReadAtLeast err", err)
		return
	}

	fmt.Printf("read_len: %d\n", read_len)
	switch buf[0] {
	case 0x04:
		handle_socks4(c, buf, read_len)
	case 0x05:
		fmt.Printf("Socks5\n")
		//TODO
	default:
		fmt.Printf("unsupported\n")
		return
	}
}

/*
+----+----------+----------+
|VER | NMETHODS | METHODS  |
+----+----------+----------+
| 1  |    1     | 1 to 255 |
+----+----------+----------+
*/
func handle_socks4(c net.Conn, buf []byte, read_len int) {
	fmt.Printf("VER: %x\n", buf[0])
	fmt.Printf("CMD: %x\n", buf[1])

	dest_port := uint16(buf[2])<<8 | uint16(buf[3])
	fmt.Printf("dest port: %d\n", dest_port)

	dest_ip := buf[4:8]
	for _, x := range dest_ip {
		fmt.Printf("%x", x)
	}
	fmt.Println()

	if buf[1] != 0x01 {
		fmt.Println("CMD is not CONNECT!")
		return
	}

	var host string
	if bytes.Equal(dest_ip[:3], []byte{0, 0, 0}) {
		fmt.Println("sock4a")
		if read_len > 10 {
			id := buf[9 : read_len-1]
			fmt.Println(string(id))
			host = string(id)
		}
	} else {
		fmt.Println("sock4")
		host = net.IP(dest_ip).String()
		if read_len > 10 {
			id := buf[9 : read_len-1]
			fmt.Println(string(id))
		}
	}

	addr := net.JoinHostPort(host, strconv.FormatUint(uint64(dest_port), 10))
	fmt.Println(addr)
	tcpAddr, err := net.ResolveTCPAddr("tcp", addr)

	if err != nil {
		log.Println("ResolveTCPAddr failed:", err.Error())
		return
	}

	remote_conn, err := net.DialTCP("tcp", nil, tcpAddr)
	if err != nil {
		log.Println("remote_conn err", err)
		return
	}
	defer remote_conn.Close()

	/*
						+----+----+----+----+----+----+----+----+
						| VN | CD | DSTPORT |      DSTIP        |
						+----+----+----+----+----+----+----+----+
		# of bytes:	   1    1      2              4

	*/
	vn_rep := []byte{0x00, 0x5a}
	c.Write(vn_rep)
	// DSTPORT
	c.Write(buf[2:4])
	//DSTIP
	c.Write(buf[4:8])

	fmt.Println("response finished")

	// Echo all incoming data.
	go io.Copy(c, remote_conn)
	io.Copy(remote_conn, c)
	fmt.Println("socks end")
}

//go:build linux

package server

import (
	"log"
	"net"
	"syscall"
   "time"
	"github.com/AtharvGupta360/RedStone/config"
	"github.com/AtharvGupta360/RedStone/core"
)

// tracks how many clients are currently connected
var con_clients int = 0
var cronFreq time.Duration = 1 * time.Second ;
var lastCronExecTime time.Time = time.Now()

func RunAsyncTcpServer() error {

	log.Println("Starting an Async Tcp server at ", config.Host, ":", config.Port)

	max_clients := 20000

	// this slice will hold the events (readable sockets) that epoll reports back to us each iteration
	var events []syscall.EpollEvent = make([]syscall.EpollEvent, max_clients)

	// create a raw TCP socket — AF_INET means IPv4, SOCK_STREAM means TCP
	// O_NONBLOCK makes it non-blocking so we don't get stuck waiting on a single client
	serverFD, err := syscall.Socket(syscall.AF_INET, syscall.O_NONBLOCK|syscall.SOCK_STREAM, 0)
	if err != nil {
		return err
	}
	defer syscall.Close(serverFD)

	// explicitly mark the socket non-blocking (belt-and-suspenders alongside the flag above)
	if err = syscall.SetNonblock(serverFD, true); err != nil {
		return err
	}

	// parse the host string into a 4-byte IPv4 address so we can pass it to Bind
	ipv4 := net.ParseIP(config.Host).To4()

	// bind the socket to our IP + port — this reserves the address so the OS knows to route traffic here
	if err = syscall.Bind(serverFD, &syscall.SockaddrInet4{
		Port: config.Port,
		Addr: [4]byte{ipv4[0], ipv4[1], ipv4[2], ipv4[3]},
	}); err != nil {
		return err
	}

	// start listening — max_clients is the backlog size (pending connections the OS will queue up)
	if err = syscall.Listen(serverFD, max_clients); err != nil {
		return err
	}

	// create an epoll instance — this is the core of our async I/O, the kernel will notify us
	// when any of the watched file descriptors are ready instead of us polling them ourselves
	epollFD, err := syscall.EpollCreate1(0)
	if err != nil {
		log.Fatal(err)
	}
	defer syscall.Close(epollFD)

	// register the server socket with epoll — EPOLLIN means "wake me up when there's data to read"
	// for the server socket, that means a new client is trying to connect
	var socketServerEvent = syscall.EpollEvent{
		Events: syscall.EPOLLIN,
		Fd:     int32(serverFD),
	}

	// EPOLL_CTL_ADD tells epoll to start watching this file descriptor
	if err = syscall.EpollCtl(epollFD, syscall.EPOLL_CTL_ADD, serverFD, &socketServerEvent); err != nil {
		log.Fatal(err)
	}

	for {

		if time.Now().After(lastCronExecTime.Add(cronFreq)){
			core.DeleteExpiredKeys()
			lastCronExecTime = time.Now()
		}

		// wait for events
		nevents, err := syscall.EpollWait(epollFD, events[:], -1)
		if err != nil {
			continue
		}

		for i := 0; i < nevents; i++ {

			if int(events[i].Fd) == serverFD {
				fd, _, err := syscall.Accept(serverFD)
				if err != nil {
					log.Println("Accept Error : ", err)
					continue
				}
				con_clients++
				syscall.SetNonblock(fd, true)
				var socketClientEvent syscall.EpollEvent = syscall.EpollEvent{
					Events: syscall.EPOLLIN,
					Fd:     int32(fd),
				}
				if err := syscall.EpollCtl(epollFD, syscall.EPOLL_CTL_ADD, fd, &socketClientEvent); err != nil {
					log.Fatal("Epoll Ctl Error : ", err)
				}

				//log.Println("Client connected with address", conn.RemoteAddr(),"Concurrent Clients : ",con_clients)

			} else {
				// handle client events

				comm := core.FDComm{
					Fd: int(events[i].Fd),
					//Mux : sync.Mutex{},

				}
				cmd, err := readCommand(&comm)
				if err != nil {
					syscall.Close(int(events[i].Fd))
					con_clients--
					continue
				}
				respond(cmd, comm)

			}
		}
	}
}

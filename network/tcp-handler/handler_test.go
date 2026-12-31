package tcphandler

import (
	"errors"
	"net"
	"sync"
	"testing"
	"time"
)

func TestTcpHandlerHello(t *testing.T) {
	bufferSize := 100
	serverConn, clientConn := net.Pipe()
	var message string
	buffer := make([]byte, bufferSize)

	go func() {
		HandleConnection(serverConn)
	}()

	message = "hello\n"
	clientConn.Write([]byte(message))
	byteCount, _ := clientConn.Read(buffer)
	response := string(buffer[:byteCount])

	if response != "HELLO\n" {
		t.Errorf("Expected HELLO, but got %s", response)
	}

	clientConn.Close()
}

func TestTcpHandlerBye(t *testing.T) {
	bufferSize := 100
	serverConn, clientConn := net.Pipe()
	var message string
	buffer := make([]byte, bufferSize)

	go func() {
		HandleConnection(serverConn)
	}()

	message = "quit\n"
	clientConn.Write([]byte(message))
	byteCount, _ := clientConn.Read(buffer)
	response := string(buffer[:byteCount])

	if response != "BYE\n" {
		t.Errorf("Expected BYE, but got %s", response)
	}

	message = "HELLO\n"
	count, err := clientConn.Write([]byte(message))

	if count != 0 || err == nil {
		t.Error("Connection is not closed")
	}
}

func TestTcpHandlerHelloPartially(t *testing.T) {
	bufferSize := 100
	serverConn, clientConn := net.Pipe()
	var message string
	buffer := make([]byte, bufferSize)

	go func() {
		HandleConnection(serverConn)
	}()

	message = "hel"
	clientConn.Write([]byte(message))
	message = "lo\n"
	clientConn.Write([]byte(message))

	byteCount, _ := clientConn.Read(buffer)
	response := string(buffer[:byteCount])

	if response != "HELLO\n" {
		t.Errorf("Expected HELLO, but got %s", response)
	}

	clientConn.Close()
}

func TestTcpHandlerCloseConnection(t *testing.T) {
	serverConn, clientConn := net.Pipe()
	var wg sync.WaitGroup

	wg.Go(func() {
		err := HandleConnection(serverConn)

		if err != nil {
			t.Error("Connection is not closed")
		}
	})

	clientConn.Close()

	wg.Wait()
}

func TestTcpHandlerFewCommands(t *testing.T) {
	bufferSize := 100
	serverConn, clientConn := net.Pipe()
	var message string
	buffer := make([]byte, bufferSize)

	go func() {
		HandleConnection(serverConn)
	}()

	message = "hello\nbye\n"
	clientConn.Write([]byte(message))

	byteCount, _ := clientConn.Read(buffer)
	response := string(buffer[:byteCount])

	if response != "HELLO\n" {
		t.Errorf("Expected HELLO, but got %s", response)
	}

	byteCount2, _ := clientConn.Read(buffer)
	response2 := string(buffer[:byteCount2])

	if response2 != "BYE\n" {
		t.Errorf("Expected BYE, but got %s", response2)
	}

	clientConn.Close()
}

func TestWithTimeout(t *testing.T) {
	var netErr net.Error
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()
	ch := make(chan error, 1)

	go func() {
		err := HandleConnectionWithTimeout(serverConn, 25*time.Millisecond)
		ch <- err
	}()

	select {
	case msg := <-ch:
		if !errors.As(msg, &netErr) || !netErr.Timeout() {
			t.Error("Expected timeout")
		}
	case <-time.After(5 * time.Second):
		t.Error("Wait timeout")
	}
}

func TestResponseBeforeTimeout(t *testing.T) {
	bufferSize := 100
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()

	var message string
	buffer := make([]byte, bufferSize)

	ch := make(chan error, 1)

	go func() {
		err := HandleConnectionWithTimeout(serverConn, 1*time.Second)
		ch <- err
	}()

	message = "hello\n"
	count, err := clientConn.Write([]byte(message))

	byteCount, _ := clientConn.Read(buffer)
	response := string(buffer[:byteCount])

	if count == 0 || err != nil {
		t.Error("Connection was closed")
	}

	if response != "HELLO\n" {
		t.Errorf("Expected HELLO, but got %s", response)
	}
	clientConn.Close()

	select {
	case msg := <-ch:
		if msg != nil {
			t.Error("Expected nil")
		}
	case <-time.After(10 * time.Second):
		t.Error("Timeout")
	}
}

func TestQuitBeforeTimeout(t *testing.T) {
	bufferSize := 100
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()

	var message string
	buffer := make([]byte, bufferSize)

	ch := make(chan error, 1)

	go func() {
		err := HandleConnectionWithTimeout(serverConn, 1*time.Second)
		ch <- err
	}()

	message = "quit\n"
	count, err := clientConn.Write([]byte(message))

	byteCount, _ := clientConn.Read(buffer)
	response := string(buffer[:byteCount])

	if count == 0 || err != nil {
		t.Error("Connection was closed")
	}

	if response != "BYE\n" {
		t.Errorf("Expected BYE, but got %s", response)
	}

	select {
	case msg := <-ch:
		if msg != nil {
			t.Error("Expected nil")
		}
	case <-time.After(10 * time.Second):
		t.Error("Timeout")
	}
}

func TestIdleTimeoutIsExtended(t *testing.T) {
	bufferSize := 100
	serverConn, clientConn := net.Pipe()

	var message string
	buffer := make([]byte, bufferSize)
	ch := make(chan error, 1)

	go func() {
		err := HandleConnectionWithTimeout(serverConn, 1*time.Second)
		ch <- err
	}()

	message = "hello\n"

	time.Sleep(600 * time.Millisecond)
	writeCount1, writeError1 := clientConn.Write([]byte(message))

	if writeCount1 == 0 || writeError1 != nil {
		t.Errorf("Unexpected write error")
	}

	readCount1, readError1 := clientConn.Read(buffer)

	if readCount1 == 0 || readError1 != nil {
		t.Errorf("Unexpected read error")
	}

	response1 := string(buffer[:readCount1])

	if response1 != "HELLO\n" {
		t.Errorf("Expected HELLO, but got %s", response1)
	}

	message = "quit\n"

	time.Sleep(600 * time.Millisecond)
	writeCount2, writeError2 := clientConn.Write([]byte(message))

	if writeCount2 == 0 || writeError2 != nil {
		t.Errorf("Unexpected write error")
	}

	readCount2, readError2 := clientConn.Read(buffer)

	if readCount2 == 0 || readError2 != nil {
		t.Errorf("Unexpected read error")
	}

	response2 := string(buffer[:readCount2])

	if response2 != "BYE\n" {
		t.Errorf("Expected BYE, but got %s", response2)
	}
}

func TestZeroTimeoutClearsExistingDeadline(t *testing.T) {
	bufferSize := 100
	serverConn, clientConn := net.Pipe()
	if serverConn.SetReadDeadline(time.Now().Add(-time.Second)) != nil {
		t.Error("Error for set deadline")
	}
	defer clientConn.Close()

	var message string
	buffer := make([]byte, bufferSize)

	ch := make(chan error, 1)

	go func() {
		err := HandleConnectionWithTimeout(serverConn, 0*time.Second)
		ch <- err
	}()

	message = "quit\n"
	count, err := clientConn.Write([]byte(message))

	byteCount, _ := clientConn.Read(buffer)
	response := string(buffer[:byteCount])

	if count == 0 || err != nil {
		t.Error("Connection was closed")
	}

	if response != "BYE\n" {
		t.Errorf("Expected BYE, but got %s", response)
	}

	select {
	case msg := <-ch:
		if msg != nil {
			t.Error("Expected nil")
		}
	case <-time.After(10 * time.Second):
		t.Error("Timeout")
	}
}

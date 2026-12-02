package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	clientCert, err := tls.LoadX509KeyPair("certs/client.crt", "certs/client.key")
	if err != nil {
		log.Fatalf("Помилка завантаження клієнтського сертифіката: %v", err)
	}

	caCert, err := os.ReadFile("certs/ca.crt")
	if err != nil {
		log.Fatalf("Помилка читання CA-сертифіката: %v", err)
	}

	caCertPool := x509.NewCertPool()
	if !caCertPool.AppendCertsFromPEM(caCert) {
		log.Fatal("Не вдалося додати CA-сертифікат до пулу довіри")
	}

	clientTLSConfig := &tls.Config{
		Certificates: []tls.Certificate{clientCert},
		RootCAs:      caCertPool,
		MinVersion:   tls.VersionTLS13,
	}

	fmt.Println("=== Агент диспетчеризації (mTLS Client) ===")
	fmt.Println("[КЛІЄНТ] Підключення до 127.0.0.1:8443...")

	conn, err := tls.Dial("tcp", "127.0.0.1:8443", clientTLSConfig)
	if err != nil {
		log.Fatalf("Помилка mTLS-з'єднання: %v", err)
	}
	defer conn.Close()

	fmt.Println("[КЛІЄНТ] mTLS-рукостискання успішне")

	alert := "CRITICAL_ERROR: Database connection timeout on node-04"
	fmt.Printf("[КЛІЄНТ] Відправка алерту: %s\n", alert)

	_, err = conn.Write([]byte(alert + "\n"))
	if err != nil {
		log.Fatalf("Помилка відправки повідомлення: %v", err)
	}

	reply, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		log.Fatalf("Помилка читання відповіді сервера: %v", err)
	}

	fmt.Printf("[КЛІЄНТ] Відповідь від сервера: %s\n", strings.TrimSpace(reply))
}

package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net"
	"os"
	"securealert/email"
	"strings"
	"time"
)

func handleConnection(conn net.Conn) {
	defer conn.Close()

	remoteAddr := conn.RemoteAddr().String()
	fmt.Printf("[ПІДКЛЮЧЕННЯ] Встановлено mTLS-з'єднання від %s\n", remoteAddr)

	reader := bufio.NewReader(conn)
	rawMessage, err := reader.ReadString('\n')
	if err != nil {
		log.Printf("[ПОМИЛКА] Не вдалося прочитати повідомлення від %s: %v\n", remoteAddr, err)
		return
	}

	alertText := strings.TrimSpace(rawMessage)
	timestamp := time.Now().Format(time.RFC3339)

	fmt.Printf("[ПОВІДОМЛЕННЯ] (%s) Отримано інцидент: %s\n", timestamp, alertText)

	emailBody := fmt.Sprintf(
		"Зафіксовано критичний інцидент.\nЧас реєстрації: %s\nДжерело: %s\nПовідомлення: %s",
		timestamp, remoteAddr, alertText,
	)

	err = email.SendAlert("duty-engineer@internal.net", "CRITICAL ALERT: Security Gateway", emailBody)
	if err != nil {
		log.Printf("[SMTP] Помилка надсилання листа: %v\n", err)
		_, _ = conn.Write([]byte("[SERVER]: ALERT RECEIVED, EMAIL DELIVERY FAILED\n"))
		return
	}

	fmt.Println("[SMTP] Лист про інцидент успішно надіслано на duty-engineer@internal.net")
	_, _ = conn.Write([]byte("[SERVER]: ALERT RECEIVED AND VERIFIED\n"))
}

func main() {
	cert, err := tls.LoadX509KeyPair("certs/server.crt", "certs/server.key")
	if err != nil {
		log.Fatalf("Помилка завантаження серверного сертифіката: %v", err)
	}

	caCert, err := os.ReadFile("certs/ca.crt")
	if err != nil {
		log.Fatalf("Помилка читання CA-сертифіката: %v", err)
	}

	caCertPool := x509.NewCertPool()
	if !caCertPool.AppendCertsFromPEM(caCert) {
		log.Fatal("Не вдалося додати CA-сертифікат до пулу довіри")
	}

	serverTLSConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    caCertPool,
		MinVersion:   tls.VersionTLS13,
	}

	listener, err := tls.Listen("tcp", ":8443", serverTLSConfig)
	if err != nil {
		log.Fatalf("Не вдалося запустити mTLS-сервер: %v", err)
	}
	defer listener.Close()

	fmt.Println("=== Захищений шлюз критичних сповіщень (mTLS: 8443, SMTP: 1025) ===")
	fmt.Println("[СЕРВЕР] Слухач mTLS відкрито на порту :8443")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("[ПОМИЛКА] Помилка прийняття з'єднання: %v\n", err)
			continue
		}
		go handleConnection(conn)
	}
}

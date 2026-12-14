package main

import (
	"fmt"
	"os"

	"dns-server/handler"

	"github.com/joho/godotenv"
	"github.com/miekg/dns"
)

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("env file not found, using os env variable")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "53"
	}

	fmt.Println("starting dns server at", port)
	server := &dns.Server{
		Addr:    ":" + port,
		Net:     "udp",
		Handler: &handler.DNSHandler{},
	}

	err := server.ListenAndServe()
	if err != nil {
		fmt.Println("server Fail to start", err)
	}
}

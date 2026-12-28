package main

import (
	"fmt"
	"log"
	"net/smtp"
	"sync"
	"time"
)

func emailWorker(id int, ch chan Recipient, wg *sync.WaitGroup) {

	defer wg.Done()

	for rec := range ch {

		smtpHost := "localhost"
		smtpPort := "1025"

		format := fmt.Sprintf("To: %s\r\nSubject: Test Email\r\n\r\n%s\r\n", rec.Email, "Just testing our mail campaign.")

		msg := []byte(format)

		fmt.Printf("Worker %d: Sending email to %s \n", id, rec.Email)

		err := smtp.SendMail(smtpHost+":"+smtpPort, nil, "sonukr96710@gmail.com", []string{rec.Email}, msg)
		if err != nil {
			log.Fatal(err)
		}

		time.Sleep(50 * time.Millisecond)
		fmt.Printf("Worker %d: Sent email to %s \n", id, rec.Email)

	}
}

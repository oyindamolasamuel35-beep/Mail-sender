package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"net/smtp"
	"os"
)

// Email config
var (
	from     = "your_email@gmail.com"
	password = "your_app_password"
	smtpHost = "smtp.gmail.com"
	smtpPort = "587"
)

// Read CSV file
func readCSV(filePath string) [][]string {
	file, err := os.Open(filePath)
	if err != nil {
		log.Fatal("❌ Cannot open CSV file:", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	records, err := reader.ReadAll()
	if err != nil {
		log.Fatal("❌ Cannot read CSV file:", err)
	}

	return records
}

// Build email message
func buildMessage(name string) []byte {
	subject := "Subject: 🚀 Tech Quiz Invitation\n"
	body := fmt.Sprintf(
		"Hello %s,\n\nYou're invited to our Tech Quiz!\nJoin now and test your skills.\n\nBest regards,\nTeam",
		name,
	)

	return []byte(subject + "\n" + body)
}

// Send email
func sendEmail(to string, message []byte) {
	auth := smtp.PlainAuth("", from, password, smtpHost)

	err := smtp.SendMail(
		smtpHost+":"+smtpPort,
		auth,
		from,
		[]string{to},
		message,
	)

	if err != nil {
		log.Printf("❌ Failed to send to %s: %v\n", to, err)
		return
	}

	log.Printf("✅ Email sent to %s\n", to)
}

func main() {
	fmt.Println("🚀 Starting bulk email sender...")

	records := readCSV("data/users.csv")

	for i, row := range records {
		if i == 0 {
			continue // skip header
		}

		name := row[0]
		email := row[1]

		message := buildMessage(name)
		sendEmail(email, message)
	}

	fmt.Println("🎉 All emails processed.")
}
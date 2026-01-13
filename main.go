package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"go-jwt-auth/jwt"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n==============================")
		fmt.Println(" JWT Role-Based Auth System ")
		fmt.Println("==============================")
		fmt.Println("1. Generate JWT")
		fmt.Println("2. Validate JWT")
		fmt.Println("3. Admin Action (Protected)")
		fmt.Println("4. Exit")
		fmt.Print("Choose an option: ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {

		case "1":
			fmt.Print("Enter User ID: ")
			userID, _ := reader.ReadString('\n')
			userID = strings.TrimSpace(userID)

			fmt.Print("Enter role (user/admin): ")
			role, _ := reader.ReadString('\n')
			role = strings.TrimSpace(role)

			if role != "user" && role != "admin" {
				fmt.Println("❌ Invalid role")
				continue
			}

			fmt.Print("Enter expiry time (minutes): ")
			expStr, _ := reader.ReadString('\n')
			expStr = strings.TrimSpace(expStr)

			expiry, err := strconv.Atoi(expStr)
			if err != nil || expiry <= 0 {
				fmt.Println("❌ Invalid expiry time")
				continue
			}

			token, err := jwtutil.GenerateToken(userID, role, expiry)
			if err != nil {
				fmt.Println("❌ Error generating token:", err)
				continue
			}

			fmt.Println("\nJWT Generated Successfully 🎉")
			fmt.Println("------------------------------")
			fmt.Println(token)
			fmt.Println("------------------------------")

		case "2":
			fmt.Print("Enter JWT Token: ")
			token, _ := reader.ReadString('\n')
			token = strings.TrimSpace(token)

			claims, err := jwtutil.ValidateToken(token)
			if err != nil {
				fmt.Println("❌ Token Invalid:", err)
				continue
			}

			jwtutil.PrintClaims(claims)

		case "3":
			fmt.Print("Enter JWT Token: ")
			token, _ := reader.ReadString('\n')
			token = strings.TrimSpace(token)

			claims, err := jwtutil.ValidateToken(token)
			if err != nil {
				fmt.Println("❌ Authentication failed:", err)
				continue
			}

			err = jwtutil.AuthorizeRole(claims, "admin")
			if err != nil {
				fmt.Println("❌ Authorization failed:", err)
				continue
			}

			fmt.Println("✅ Admin action allowed!")
			fmt.Println("🔒 Sensitive admin task executed")

		case "4":
			fmt.Println("👋 Exiting application")
			os.Exit(0)

		default:
			fmt.Println("❌ Invalid choice")
		}
	}
}

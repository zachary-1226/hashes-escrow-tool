package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

/*
Zachary's Hashes.com API Escrow Tool

This tool requires an API key from hashes.com
'Search Hashes' requires credits
See hashes.com for more info
*/

// main function
func main() {
	versionFlag := flag.Bool("version", false, "Display version")
	wsMode := flag.Bool("websocket", false, "start in websocket monitor mode (menu option 9)")
	flag.Parse()

	if *versionFlag {
		version := "Zachary's Hashes.com API Escrow Tool v1.0.0"
		fmt.Fprintln(os.Stderr, version)
		return
	}
	// check for API key
	getEncryptionKey()

	if *wsMode {
		apiKey := getAPIKey(false)
		if err := monitorWebsocket(apiKey); err != nil {
			fmt.Fprintf(os.Stderr, "An error occurred: %v\n", err)
		}
		return // exit
	}

	clearScreen()
	printZachary()
	fmt.Fprintln(os.Stderr, " ######################################################################")
	fmt.Fprintln(os.Stderr, "#              Zachary's Hashes.com API Escrow Tool v1.0.0             #")
	fmt.Fprintln(os.Stderr, "#            This tool requires an API key from hashes.com             #")
	fmt.Fprintln(os.Stderr, "#                   'Search Hashes' requires credits                   #")
	fmt.Fprintln(os.Stderr, "#                     See hashes.com for more info                     #")
	fmt.Fprintln(os.Stderr, " ######################################################################")
	fmt.Fprintln(os.Stderr)
	apiKey := getAPIKey(false)
	for {
		// CLI Menu
		time.Sleep(100 * time.Millisecond)
		fmt.Fprintln(os.Stderr)
		fmt.Fprintln(os.Stderr, "Select an option:")
		fmt.Fprintln(os.Stderr, "1.  Upload Founds")
		fmt.Fprintln(os.Stderr, "2.  Upload History")
		fmt.Fprintln(os.Stderr, "3.  Download Left Lists")
		fmt.Fprintln(os.Stderr, "4.  Search Hashes")
		fmt.Fprintln(os.Stderr, "5.  Hash Identifier")
		fmt.Fprintln(os.Stderr, "6.  Wallet Balance")
		fmt.Fprintln(os.Stderr, "7.  Show Profit")
		fmt.Fprintln(os.Stderr, "8.  Withdrawal History")
		fmt.Fprintln(os.Stderr, "9.  Monitor Escrow WebSocket")
		fmt.Fprintln(os.Stderr, "n.  Enter New API")
		fmt.Fprintln(os.Stderr, "r.  Remove API Key")
		fmt.Fprintln(os.Stderr, "c.  Clear Screen")
		fmt.Fprintln(os.Stderr, "q.  Quit")
		var choice string
		fmt.Scanln(&choice)

		switch strings.ToLower(choice) {
		case "1":
			// Upload Founds
			clearScreen()
			if err := uploadFounds(apiKey); err != nil {
				fmt.Fprintf(os.Stderr, "An error occurred: %v\n", err)
			}
		case "2":
			// Show Upload History
			clearScreen()
			if err := getFoundHistory(apiKey); err != nil {
				fmt.Fprintf(os.Stderr, "An error occurred: %v\n", err)
			}
		case "3":
			// Download Left Lists
			clearScreen()
			if err := downloadLeftList(apiKey); err != nil {
				fmt.Fprintf(os.Stderr, "An error occurred: %v\n", err)
			}
		case "4":
			// Search Hashes
			clearScreen()
			for {
				hashPlaintext := pasteHashes("Search Hashes.com")
				hashes := strings.Split(hashPlaintext, "\n")
				if len(hashes) > maxSearchHashes {
					fmt.Fprintf(os.Stderr, "Hashes.com search supports up to %d hashes per request. You entered %d. Please retry with %d or fewer hashes.\n", maxSearchHashes, len(hashes), maxSearchHashes)
					continue
				}
				if err := searchHashes(apiKey, hashes); err != nil {
					fmt.Fprintf(os.Stderr, "An error occurred: %v\n", err)
				}
				break
			}
		case "5":
			// Hash Identifier
			clearScreen()
			hashPlaintext := pasteHashes("Hashes.com Identifier")
			hashes := strings.Split(hashPlaintext, "\n")
			if len(hashes) == 0 {
				fmt.Fprintln(os.Stderr, "No hash provided.")
				break
			}
			for _, hash := range hashes {
				if err := hashIdentifier(hash, true); err != nil {
					fmt.Fprintf(os.Stderr, "An error occurred: %v\n", err)
				}
			}
		case "6":
			// Wallet Balance
			clearScreen()
			if err := getWalletBalances(apiKey); err != nil {
				fmt.Fprintf(os.Stderr, "An error occurred: %v\n", err)
			}
		case "7":
			// Show Profit
			clearScreen()
			if err := getProfit(apiKey); err != nil {
				fmt.Fprintf(os.Stderr, "An error occurred: %v\n", err)
			}
		case "8":
			// Withdrawal History
			clearScreen()
			if err := withdrawalHistory(apiKey); err != nil {
				fmt.Fprintf(os.Stderr, "An error occurred: %v\n", err)
			}
		case "9":
			// Monitor Escrow WebSocket // beta
			clearScreen()
			log.Println("Starting Hashes.com Escrow WebSocket Monitor\nPress CTR+C to quit")
			fmt.Fprintln(os.Stderr)
			if err := monitorWebsocket(apiKey); err != nil {
				fmt.Fprintf(os.Stderr, "An error occurred: %v\n", err)
			}
		case "n":
			// Enter New API
			getAPIKey(true)
		case "r":
			// Remove API Key
			clearScreen()
			removeAPIKey()
		case "c":
			// clear screen
			clearScreen()
		case "q":
			// exit program
			return
		default:
			fmt.Fprintln(os.Stderr, "Invalid choice, please try again.")
			time.Sleep(500 * time.Millisecond)
		}
	}
}

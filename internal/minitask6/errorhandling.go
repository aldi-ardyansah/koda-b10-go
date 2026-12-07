package minitask6

import (
	"fmt"
	"io"
	"os"
)

func HandleErrorHandling() {
	var (
		pathValid     = "internal/minitask6/errorhandling.go"
		pathInvalid   = "internal/minitask6/invalidfile.go"
		pathDirectory = "internal/minitask6/"
	)

	if err := openAndCloseFile(pathValid); err != nil {
		fmt.Println("Error:", err)
	}
	if err := openAndCloseFile(pathInvalid); err != nil {
		fmt.Println("Error:", err)
	}
	if err := openAndCloseFile(pathDirectory); err != nil {
		fmt.Println("Error:", err)
	}
}

func openAndCloseFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.ReadAll(file)
	if err != nil {
		return err
	}

	fmt.Printf("Successfully opened: %s\n", path)
	return nil
}

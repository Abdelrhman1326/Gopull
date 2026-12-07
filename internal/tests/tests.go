package tests

import (
	"fmt"
	"os"

	"github.com/Abdelrhman1326/Gopull/internal/tools"
)

func TestTools() {
	fmt.Println("testing tools...")
	if err := tools.Setup(); err != nil {
		fmt.Println("setup failed:", err)
		os.Exit(1)
	}
	fmt.Println("tools ready")
}

package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

const (
	ColorReset  = "\033[0m"
	ColorBright = "\033[1m"
	ColorDim    = "\033[2m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorPurple = "\033[35m"
	ColorCyan   = "\033[36m"
	ColorWhite  = "\033[37m"
)

type ServerConfig struct {
	Name     string
	URL      string
	Dir      string
	Command  []string
	WaitTime time.Duration
}

var config = struct {
	Frontend ServerConfig
	Backend  ServerConfig
}{
	Frontend: ServerConfig{
		Name:     "Next.js Frontend",
		URL:      "http://localhost:3000",
		Dir:      "C:\\Users\\Asus VivobookPro\\Documents\\CODING STUFF\\BYTESIZE - FRONTEND\\bytesize-frontend",
		Command:  []string{"npm", "run", "dev"},
		WaitTime: 15 * time.Second,
	},
	Backend: ServerConfig{
		Name:     "Go Backend",
		URL:      "http://localhost:8080",
		Dir:      "C:\\Users\\Asus VivobookPro\\Documents\\CODING STUFF\\BYTESIZE",
		Command:  []string{"go", "run", "main.go"},
		WaitTime: 2 * time.Second,
	},
}

func printBanner() {
	banner := fmt.Sprintf(`
██████╗ ██╗   ██╗████████╗███████╗███████╗██╗███████╗███████╗
██╔══██╗╚██╗ ██╔╝╚══██╔══╝██╔════╝██╔════╝██║╚══███╔╝██╔════╝
██████╔╝ ╚████╔╝    ██║   █████╗  ███████╗██║  ███╔╝ █████╗  
██╔══██╗  ╚██╔╝     ██║   ██╔══╝  ╚════██║██║ ███╔╝  ██╔══╝  
██████╔╝   ██║      ██║   ███████╗███████║██║███████╗███████╗
╚═════╝    ╚═╝      ╚═╝   ╚══════╝╚══════╝╚═╝╚══════╝╚══════╝
`)

	fmt.Println(banner)
	fmt.Printf("%s%sWelcome to ByteSize - Content-addressable storage with chunk-level deduplication%s\n", ColorBright, ColorWhite, ColorReset)
	fmt.Printf("%sUpload, view, and download your files with ease.%s\n\n", ColorDim, ColorReset)
}

func printUsage() {
	fmt.Printf("%sUsage:%s\n", ColorBright, ColorReset)
	fmt.Printf("  %sbytesize%s %srun%s\n\n", ColorGreen, ColorReset, ColorYellow, ColorReset)
	fmt.Printf("%sExamples:%s\n", ColorBright, ColorReset)
	fmt.Printf("  %sbytesize run%s      # Start both servers\n", ColorGreen, ColorReset)
}

func checkServerStatus(url string) bool {
	client := &http.Client{Timeout: 6 * time.Second}
	for i := 0; i < 5; i++ {
		resp, err := client.Get(url)
		if err == nil {
			defer resp.Body.Close()
			return resp.StatusCode < 500
		}
		time.Sleep(500 * time.Millisecond)
	}
	return false
}

func printServerInfo() {
	fmt.Printf("%sServer Information:%s\n", ColorBright, ColorReset)
	fmt.Printf("%sFrontend:%s %s\n", ColorCyan, ColorReset, config.Frontend.URL)
	fmt.Printf("%sBackend: %s %s\n\n", ColorPurple, ColorReset, config.Backend.URL)

	fmt.Printf("%sServer Status:%s\n", ColorBright, ColorReset)

	frontendStatus := checkServerStatus(config.Frontend.URL)
	backendStatus := checkServerStatus(config.Backend.URL)

	frontendStatusText := fmt.Sprintf("%s✗ Offline%s", ColorRed, ColorReset)
	if frontendStatus {
		frontendStatusText = fmt.Sprintf("%s✓ Running%s", ColorGreen, ColorReset)
	}

	backendStatusText := fmt.Sprintf("%s✗ Offline%s", ColorRed, ColorReset)
	if backendStatus {
		backendStatusText = fmt.Sprintf("%s✓ Running%s", ColorGreen, ColorReset)
	}

	fmt.Printf("Frontend: %s\n", frontendStatusText)
	fmt.Printf("Backend:  %s\n\n", backendStatusText)
}

func dirExists(path string) bool {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return false
	}
	return true
}

func printGoodbye() {
	goodbye := `
⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡿⢟⣫⣽⣶⣶⣶⣆⠠⣉⣴⣾⣿⣿⣿⣷⣶⠈⠍⠙⠿⢿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿
⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠃⣾⣿⣿⣿⣿⣿⣿⡌⠘⡿⠟⠻⢿⣿⣿⠿⠟⢸⣿⣿⡇⠁⢾⣿⣿⣿⣿⣿⡞⣿⣿⡿⣼⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿
⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠟⣫⠛⠋⣠⣾⣿⣿⣿⢡⣻⡏⢣⠀⣷⡄⣴⣿⣿⢣⡆⠸⢸⣿⡿⠁⣰⣷⣦⡌⢿⣿⣿⣿⢸⣿⠇⠿⢿⠟⠋⣩⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿
⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡿⢋⣥⣾⣿⣿⣷⣦⡹⣿⣿⣿⠘⡧⡇⠈⠀⡿⠟⠘⢛⣛⣘⡀⣘⣿⣟⣀⡀⠿⢿⢛⢅⡤⣿⣿⣿⡇⡿⠀⠀⠀⠠⢌⣒⣶⣖⡂⢩⣽⣿⣿⣿⣿⣿
⣿⣿⣿⣿⣿⣿⣿⣿⣿⠟⣴⣿⣿⣎⢿⣿⡿⢻⣧⠰⣾⣁⠀⣸⣷⡨⠐⠒⣒⡭⠅⡀⠙⠻⢶⣮⣝⡫⢙⢿⣶⡶⢦⣀⠉⢿⣿⡇⠁⠀⢀⣴⣾⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿
⣿⣿⣿⣿⣿⣿⣿⣿⠡⣾⣿⣿⣿⣿⣆⠹⣀⢘⡛⠃⠉⢀⠔⣩⡿⠁⢻⣶⣤⣵⣄⢦⢡⡠⢄⠙⢿⣿⣶⣅⠙⢷⣦⡙⠳⣄⠙⢁⡀⢀⣡⣤⣤⣤⡈⠙⠻⣿⣿⣿⣿⣿⣿⣿⣿
⣿⣿⣿⣿⣿⣿⣿⣿⣧⢻⣿⠿⣿⣿⣿⣦⠘⢈⠜⠁⠀⣠⣾⣿⠃⢠⣽⣏⢻⣿⣿⣧⡂⢿⣷⣄⠱⣽⣿⣿⣿⣆⠹⡹⣦⣀⠀⠀⠐⢎⣉⠛⢿⣿⣿⣷⡑⢻⣿⣿⣿⣿⣿⣿⣿
⣿⣿⣿⣿⣿⣿⣿⣿⣿⢃⣿⡐⢮⡙⢛⣛⡃⠀⠀⠀⣰⣿⣿⠃⠀⣼⣟⣿⡇⢻⣿⣿⣷⡈⢿⣿⡛⣷⠹⣿⣿⣿⣧⡀⢻⢻⣷⣄⠀⠈⢻⣿⡆⡍⠉⠙⢿⣌⣿⣿⣿⣿⣿⣿⣿
⡙⣿⣿⣿⣿⣿⣿⡟⣡⡏⠀⠀⠀⢨⣂⠙⠑⢀⡄⢀⣿⣿⣿⠀⡄⣿⢸⣿⡟⡄⢹⣿⣿⣷⡘⣿⡇⢸⣇⠹⣿⣿⣿⣿⠀⣧⣹⣿⣷⣄⠀⠀⢤⡀⠀⠀⠈⢿⣿⣿⣿⣿⣿⣿⣿
⣿⣮⠻⣿⣿⣿⣟⠀⣿⣿⣶⣾⣿⡆⠿⠁⢠⡾⠁⣸⣿⣿⡇⢰⢿⣿⢸⣿⣿⢰⣠⣿⣿⣿⣧⣸⣷⠀⣇⠀⢹⣿⣿⢹⠀⢸⣧⠡⡹⣿⣷⠑⠌⢻⣾⣶⣄⠈⠹⣿⣿⣿⣿⣿⣿
⣿⣿⣷⣝⠻⣿⣿⣇⣿⣿⣿⡟⢋⣠⠀⢠⢟⡼⠃⣿⣿⣿⡇⢸⢸⣿⠈⣿⣿⡈⣿⡏⢻⣿⣿⡇⢿⠀⣿⠀⠈⣿⣿⡸⠀⠀⢻⣇⢱⠙⣿⣇⠈⢆⠉⢉⣛⡃⠠⠘⢿⣿⣿⣿⣿
⣄⠉⠙⠻⢦⡈⢻⣿⡘⠿⠋⠔⠛⠋⠀⢏⠞⣱⠀⣿⣿⣿⡇⢸⢸⡟⠀⣿⣿⡇⢹⣇⠀⢻⣿⣿⣸⠀⣿⠀⠀⢸⣿⡇⠀⠀⠘⣿⡎⠀⠛⣿⠀⠘⡆⠀⠙⠻⣿⣶⣤⣙⡻⣿⣿
⣭⣭⣄⡀⠀⠈⠀⠙⣿⣆⠀⠀⠠⠃⢰⠊⣼⠏⢠⣿⣿⣿⣇⠀⢸⡇⠀⣿⣿⡇⣿⣿⠀⢆⢻⣿⡇⠀⣿⠀⠀⢸⡿⠀⠾⠞⠂⠛⣣⣦⣆⢹⠀⠀⠸⣦⠀⢀⠀⠀⠀⣀⠀⣿⣿
⠭⠭⣛⣛⠻⠶⢤⡀⠈⠻⠀⠀⠀⠀⠈⠞⢡⡆⢰⣿⣿⣿⣿⡀⢺⣿⠀⣿⣿⡇⣿⣿⢠⠘⡌⣿⠇⣠⠿⣀⣵⢆⠏⠀⠀⠨⣭⣭⣑⡒⠀⠈⠁⠀⠂⢿⣇⠀⠀⠉⠂⠀⠁⣿⣿
⠿⠗⣒⣂⣤⣤⠄⠀⠀⠀⠀⠀⠀⡀⣀⣴⣿⡇⠈⣿⡿⣿⣿⡇⢸⣿⠀⣿⣿⢧⢹⡿⠼⢀⣁⣙⠺⢶⣿⣿⣿⡸⣤⡀⠠⢰⢸⣿⡿⠇⢶⠠⡀⠀⠀⢸⣿⠀⠀⠀⠀⠀⠀⠸⣿
⡶⢖⣒⣭⡥⠖⠋⠁⠀⠀⠷⠐⠀⠘⣿⣿⣿⣇⢀⢹⣿⠘⣿⣧⠘⣿⠀⣿⠀⠋⠀⠐⠛⢿⣿⡿⠃⣿⣿⣿⣿⢰⠖⣩⡏⢿⣿⣿⣿⣿⣿⣿⡆⠀⠀⢸⠏⢷⡰⣄⠀⠀⠀⠀⠘
⡇⠀⠀⠀⠀⠀⠀⡀⠀⡀⢻⡷⢰⣧⠘⠿⠟⠋⠁⠻⠘⣿⣧⡘⣿⣄⠡⠀⠀⡀⠆⡭⢨⢸⠟⢁⣾⣿⣿⣿⣿⣶⣾⡟⣿⢘⣿⣿⣿⣿⣿⣿⣧⠀⠀⣸⠀⠈⠃⠘⢿⣦⠀⢀⠀
⠁⠀⠀⠀⠀⠀⣰⣿⣿⡇⠘⢇⣿⣿⠀⡈⠻⣿⣿⡀⢷⠹⣿⣇⠘⠖⡀⠂⠸⠿⠦⠀⡒⢠⣴⣿⣿⣿⣿⣿⣿⣿⣿⣷⣿⣾⡿⠿⣿⣿⣿⣿⡏⠁⠈⠉⠁⠀⢢⣄⣀⡙⠳⢤⣄
⠀⠀⠀⠂⠀⣾⣿⣿⣿⠀⣶⣄⢻⠃⠀⠿⠶⠌⠻⠧⠈⣦⠹⣿⣷⣄⢥⣦⡀⢿⣄⣠⣷⣾⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠟⠩⠒⠀⣼⣿⣿⣿⡇⠀⠀⠀⠀⠀⢸⣿⣿⣿⣶⣶⣶
⠀⠀⠀⢀⣼⣿⣿⣿⣿⡇⠘⣧⡀⢸⡀⢀⠉⠛⣛⡛⡀⣌⢧⠘⣿⣿⣷⣝⠻⣄⠈⢛⠻⠿⣿⣿⣿⣿⣿⣿⣿⣿⡟⠁⠀⠀⠀⠀⣿⣿⣿⣿⢣⡆⠀⠀⠀⠀⢸⣿⣿⣿⣿⣿⣿
⠠⠀⡇⡄⣿⣿⣿⣿⣿⢣⣷⡜⠃⣼⡧⢈⡳⣦⠀⠴⠶⠸⣎⢣⡈⢿⣿⣿⣷⣍⠳⠆⠍⠓⠶⠾⢿⣿⣿⣿⣿⡟⠀⠀⠀⠀⠀⠀⣿⣿⣿⡏⣼⠁⠀⣠⠀⠀⣸⣿⣿⣿⣿⣿⣿
⡸⠃⠐⠀⣿⣿⣿⣿⣿⢸⣿⣷⠠⣿⡇⠀⠻⣦⡌⡁⣠⠄⢹⡆⠑⢄⠻⣿⣿⣿⣷⣤⡀⠒⢶⣶⣶⣿⣿⣿⣿⡇⢀⣤⣄⠑⢦⡀⣿⣿⠟⣸⣧⣾⣾⣿⠀⣰⣿⣿⣿⣿⣿⣿⣿
⢀⣤⠀⢀⣿⣿⣿⡿⠋⡐⣿⣿⡇⠛⣠⣷⣄⠐⢥⡀⠹⣈⣀⢻⣆⢮⡢⡙⢿⣏⡛⠿⠿⠷⠴⣭⡙⠛⠿⣿⣿⣿⡌⠙⣿⣷⣮⣇⢻⠟⡰⣿⣿⣿⣿⣿⣼⣿⣿⣿⣿⣿⣿⣿⣿
⣴⣿⡆⠶⣬⢻⣿⣄⢰⣿⣮⠻⣧⣤⠉⠻⠿⠿⠦⠍⠀⠙⠃⠀⢿⡷⠙⢮⡀⠙⢿⣄⠐⢶⣶⣶⣶⣿⣿⣿⣿⣿⣿⣦⣈⣙⡛⢿⠘⠀⠀⢬⡙⢿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿
⡄⢴⣿⣿⠶⠘⠏⣴⢸⣿⡿⠱⠞⠃⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⠀⣇⡆⠀⠉⠂⠀⠙⢦⡈⠹⣆⠀⠈⠉⠛⠛⠻⠿⠿⢿⣿⣿⡗⠀⠀⠀⠡⡄⢳⢸⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿
⣿⣶⡄⣰⣿⣿⣷⣿⡆⠟⣠⢀⣴⣶⣆⢻⣶⣦⣄⡀⠀⠀⠀⠀⠀⠈⠀⠀⠀⠀⠐⠥⣈⠳⢄⠙⢷⣄⠀⠀⣀⣤⡶⠀⠀⠀⠀⣀⡀⠀⠀⠀⠈⢀⢸⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿
⣿⣿⣷⣮⣍⣉⠈⢋⣚⣛⠁⢸⣿⣿⢿⣦⠹⣿⣿⣿⣿⣶⣤⣴⣤⡄⢀⠀⠀⢀⡀⢻⣦⣤⡀⠀⢀⣈⣛⠿⣿⡟⣁⠀⠀⠈⣎⢿⢇⡄⢿⡐⢀⠈⠀⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿
⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣦⡈⢹⣷⣄⡙⠧⢹⣿⣿⣿⣿⣿⣿⣿⡇⠟⣡⣶⣿⡇⠘⣻⢿⣷⣌⠲⣦⣽⣿⣾⡇⠻⣷⣦⡀⢸⡎⣼⡇⢸⣿⡏⠄⠀⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿
⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⢰⣿⣿⣿⣦⡘⢿⣿⣿⣿⣿⣿⠟⣡⣾⣿⣿⣿⣿⣄⠻⡀⠙⠻⣷⣌⡛⠿⣿⣿⣦⣽⣿⣿⢸⣷⠸⡇⢸⣿⣿⡄⠂⢸⣿⣿⣿⣿⣿⣿⣿⣿⣿
⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⡏⠘⣩⣵⡶⣶⡆⠀⠹⣿⣿⣿⠇⣼⣿⣿⣿⣋⣉⣩⣿⣧⡈⠀⢐⢮⡛⢿⣶⣤⣉⣛⣿⠿⠏⠼⠿⡇⢃⣸⣿⣿⣷⡄⢸⣿⣿⣿⣿⣿⣿⣿⣿⣿
⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⣧⡜⢛⣅⣴⣿⣧⡉⠠⡀⠻⢃⡾⠟⣛⠻⠯⠩⠭⠭⣽⣿⣿⣦⡀⠁⠙⢷⣬⡛⢿⣿⣿⢋⣄⠀⠀⠈⠄⢿⣿⣿⣿⣷⠈⣿⣿⣿⣿⣿⣿⣿⣿⣿
⣿⣿⣿⣿⣿⣿⣿⣿⣿⣿⠻⢠⣾⣿⡿⠟⡩⠶⠛⠓⠈⢠⡀⠈⠛⠿⢿⣿⣿⣿⣷⣬⣲⣾⣿⣿⣆⠀⠙⢿⣿⣿⣿⡏⠀⠀⠉⠀⠀⢠⡀⠻⣿⣿⣿⠀⢿⣿⣿⣿⣿⣿⣿⣿⣿
`
	fmt.Printf("%s\n", goodbye)
	fmt.Printf("%sSee you again soon!%s\n", ColorBright, ColorReset)
}

func startBothServers() {
	fmt.Printf("%sStarting ByteSize servers...%s\n\n", ColorBright, ColorReset)

	// Check if directories exist
	if !dirExists(config.Backend.Dir) {
		fmt.Printf("%sError: Backend directory '%s' not found%s\n", ColorRed, config.Backend.Dir, ColorReset)
		os.Exit(1)
	}
	if !dirExists(config.Frontend.Dir) {
		fmt.Printf("%sError: Frontend directory '%s' not found%s\n", ColorRed, config.Frontend.Dir, ColorReset)
		os.Exit(1)
	}

	// Start backend
	fmt.Printf("%sStarting backend...%s\n", ColorPurple, ColorReset)
	backendDir, _ := filepath.Abs(config.Backend.Dir)
	backendCmd := exec.Command(config.Backend.Command[0], config.Backend.Command[1:]...)
	backendCmd.Dir = backendDir
	backendCmd.Stdout = nil
	backendCmd.Stderr = nil

	if err := backendCmd.Start(); err != nil {
		fmt.Printf("%sFailed to start backend: %v%s\n", ColorRed, err, ColorReset)
		os.Exit(1)
	}

	// Wait a bit for backend to start
	time.Sleep(config.Backend.WaitTime)

	// Start frontend
	fmt.Printf("%sStarting frontend...%s\n", ColorCyan, ColorReset)
	frontendDir, _ := filepath.Abs(config.Frontend.Dir)
	frontendCmd := exec.Command(config.Frontend.Command[0], config.Frontend.Command[1:]...)
	frontendCmd.Dir = frontendDir
	frontendCmd.Stdout = nil
	frontendCmd.Stderr = nil

	if err := frontendCmd.Start(); err != nil {
		fmt.Printf("%sFailed to start frontend: %v%s\n", ColorRed, err, ColorReset)
		backendCmd.Process.Kill()
		os.Exit(1)
	}

	time.Sleep(config.Frontend.WaitTime)

	if runtime.GOOS == "windows" {
		cmd := exec.Command("cmd", "/c", "cls")
		cmd.Stdout = os.Stdout
		cmd.Run()
	} else {
		cmd := exec.Command("clear")
		cmd.Stdout = os.Stdout
		cmd.Run()
	}

	printBanner()
	printServerInfo()

	fmt.Printf("%sQuick Start:%s\n", ColorBright, ColorReset)
	fmt.Printf("1. Open %s%s%s in your browser\n", ColorCyan, config.Frontend.URL, ColorReset)
	fmt.Printf("2. Configure your API key if needed\n")
	fmt.Printf("3. Start uploading files!\n\n")
	fmt.Printf("%sPress Ctrl+C to stop all servers%s\n", ColorDim, ColorReset)

	// Handle Ctrl+C for both processes
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		fmt.Printf("\n%s Stopping all servers...%s\n", ColorYellow, ColorReset)
		if backendCmd.Process != nil {
			backendCmd.Process.Kill()
		}
		if frontendCmd.Process != nil {
			frontendCmd.Process.Kill()
		}
		printGoodbye()
		os.Exit(0)
	}()
	select {}
}

func main() {
	if len(os.Args) < 2 {
		printBanner()
		printUsage()
		return
	}

	command := os.Args[1]

	switch command {
	case "run":
		printBanner()
		startBothServers()

	default:
		fmt.Printf("%s Unknown command: %s%s\n\n", ColorRed, command, ColorReset)
		printUsage()
		os.Exit(1)
	}
}

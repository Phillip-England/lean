package tailwind

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

const (
	Version = "v4.0.0"
	BaseURL = "https://github.com/tailwindlabs/tailwindcss/releases/download/" + Version + "/"
)

func BuildOneOff(projectPath string) error {
	// 1. Determine Binary Name based on OS/Arch
	binaryName, err := getBinaryName()
	if err != nil {
		return err
	}

	// 2. Define paths
	tempBinaryPath := filepath.Join(projectPath, "tailwindcss-temp")
	if runtime.GOOS == "windows" {
		tempBinaryPath += ".exe"
	}

	inputPath := filepath.Join(projectPath, "static", "input.css")
	outputDir := filepath.Join(projectPath, "dist", "static")
	outputPath := filepath.Join(outputDir, "output.css")

	// 3. Ensure Output Directory Exists
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// 4. Download Binary
	fmt.Println("Downloading Tailwind CSS...")
	if err := downloadFile(BaseURL+binaryName, tempBinaryPath); err != nil {
		return fmt.Errorf("failed to download tailwind: %w", err)
	}
	defer os.Remove(tempBinaryPath) // Ensure cleanup happens even if build fails

	// 5. Make Executable (Linux/Mac)
	if runtime.GOOS != "windows" {
		if err := os.Chmod(tempBinaryPath, 0755); err != nil {
			return fmt.Errorf("failed to chmod binary: %w", err)
		}
	}

	// 6. Run Compilation
	fmt.Println("Compiling CSS...")
	cmd := exec.Command(tempBinaryPath, "-i", inputPath, "-o", outputPath, "--minify")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("tailwind compilation failed: %w", err)
	}

	// 7. Cleanup is handled by defer
	fmt.Println("Cleaning up binary...")
	return nil
}

func getBinaryName() (string, error) {
	switch runtime.GOOS {
	case "darwin":
		if runtime.GOARCH == "arm64" {
			return "tailwindcss-macos-arm64", nil
		}
		return "tailwindcss-macos-x64", nil
	case "linux":
		if runtime.GOARCH == "arm64" {
			return "tailwindcss-linux-arm64", nil
		}
		return "tailwindcss-linux-x64", nil
	case "windows":
		return "tailwindcss-windows-x64.exe", nil
	default:
		return "", fmt.Errorf("unsupported os: %s", runtime.GOOS)
	}
}

func downloadFile(url, filepath string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	out, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

//go:build windows
// +build windows

package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"syscall"

	"github.com/masterzen/winrm"
	"golang.org/x/sys/windows"
)

// isAdmin checks if the program is running with administrator privileges
func isAdmin() bool {
	var sid *windows.SID
	err := windows.AllocateAndInitializeSid(
		&windows.SECURITY_NT_AUTHORITY,
		2,
		windows.SECURITY_BUILTIN_DOMAIN_RID,
		windows.DOMAIN_ALIAS_RID_ADMINS,
		0, 0, 0, 0, 0, 0,
		&sid)
	if err != nil {
		return false
	}
	defer windows.FreeSid(sid)

	token := windows.Token(0)
	member, err := token.IsMember(sid)
	if err != nil {
		return false
	}
	return member
}

// enableWinRM enables WinRM service if not already enabled
func enableWinRM() error {
	fmt.Println("Checking WinRM service status...")
	
	// Check if WinRM is running
	checkCmd := exec.Command("powershell", "-Command", "Get-Service", "WinRM")
	checkCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_, err := checkCmd.CombinedOutput()
	
	if err != nil {
		return fmt.Errorf("failed to check WinRM service: %v", err)
	}
	
	fmt.Println("Enabling WinRM...")
	
	// Enable WinRM
	enableCmd := exec.Command("powershell", "-Command", "Enable-PSRemoting", "-Force")
	enableCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := enableCmd.Run(); err != nil {
		return fmt.Errorf("failed to enable WinRM: %v", err)
	}
	
	// Configure WinRM to allow local connections
	configCmd := exec.Command("powershell", "-Command", "Set-Item", "WSMan:\\localhost\\Client\\TrustedHosts", "-Value", "localhost", "-Force")
	configCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := configCmd.Run(); err != nil {
		return fmt.Errorf("failed to configure WinRM: %v", err)
	}
	
	fmt.Println("WinRM enabled successfully!")
	return nil
}

func main() {
	// Check if running as administrator
	if !isAdmin() {
		log.Fatal("ERROR: This program must be run as Administrator.\nPlease right-click and select 'Run as administrator'")
	}

	fmt.Println("Running with Administrator privileges ✓")

	// Enable WinRM if not already enabled
	if err := enableWinRM(); err != nil {
		log.Fatalf("Failed to enable WinRM: %v", err)
	}

	// WinRM connection parameters for local machine
	endpoint := winrm.NewEndpoint("localhost", 5985, false, false, nil, nil, nil, 0)
	
	// Get current user
	username := os.Getenv("USERNAME")
	
	// Create client with credentials
	client, err := winrm.NewClient(endpoint, username, "YourPassword")
	if err != nil {
		log.Fatal(err)
	}

	// Get system information using PowerShell
	commands := []string{
		"Get-ComputerInfo | Select-Object CsName, WindowsVersion, OsArchitecture",
		"Get-WmiObject -Class Win32_OperatingSystem | Select-Object Caption, Version, BuildNumber",
		"systeminfo | findstr /B /C:\"OS Name\" /C:\"OS Version\" /C:\"System Type\"",
	}

	for _, cmd := range commands {
		fmt.Printf("\nExecuting: %s\n", cmd)
		fmt.Println("---")
		
		stdout, stderr, _, err := client.RunWithString(cmd, "")
		if err != nil {
			log.Printf("Error executing command: %v\n", err)
			continue
		}
		
		if stderr != "" {
			fmt.Printf("Error: %s\n", stderr)
		}
		
		if stdout != "" {
			fmt.Println(stdout)
		}
	}
}
package ui

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type logStreamMsg struct {
	line string
	next tea.Cmd
}

type taskFinishedMsg struct {
	err     error
	success bool
	module  string // The base name of the module that finished
	task    string // "sim" or "synth"
}

// runSimulation starts the simulation pipeline
func runSimulation(modulePath string, allFiles []string) tea.Cmd {
	return func() tea.Msg {
		// We'll use a channel to stream logs to the UI
		// Since we need to return a single Cmd, we'll create a pipe
		pr, pw := io.Pipe()
		
		// Run the pipeline in a goroutine
		go func() {
			defer pw.Close()
			
			moduleName := strings.TrimSuffix(filepath.Base(modulePath), ".vhd")
			
			log := func(msg string) {
				fmt.Fprintln(pw, ">>> "+msg)
			}
			
			// 1. Recreate build directory
			log("Cleaning build directory...")
			os.RemoveAll("build")
			if err := os.MkdirAll("build", 0755); err != nil {
				fmt.Fprintln(pw, "Error creating build dir:", err)
				return
			}
			
			// 2. Import specific VHDL files
			log("Importing dependencies...")
			
			args := append([]string{"-i", "--workdir=build"}, allFiles...)
			cmdI := exec.Command("ghdl", args...)
			cmdI.Stdout = pw
			cmdI.Stderr = pw
			if err := cmdI.Run(); err != nil {
				fmt.Fprintln(pw, "Import failed:", err)
				return
			}
			
			// 3. Make module
			log("Building module...")
			cmdM := exec.Command("ghdl", "-m", "--workdir=build", moduleName)
			cmdM.Stdout = pw
			cmdM.Stderr = pw
			if err := cmdM.Run(); err != nil {
				fmt.Fprintln(pw, "Build failed:", err)
				return
			}
			
			// 4. Execute and generate VCD
			log("Executing simulation...")
			vcdFile := filepath.Join("build", "result.vcd")
			cmdR := exec.Command("ghdl", "-r", "--workdir=build", moduleName, "--vcd="+vcdFile)
			cmdR.Stdout = pw
			cmdR.Stderr = pw
			if err := cmdR.Run(); err != nil {
				fmt.Fprintln(pw, "Execution failed:", err)
				return
			}
			
			log("Simulation completed successfully.")
			// The surfer launch will be triggered by taskFinishedMsg in the update loop
		}()
		
		scanner := bufio.NewScanner(pr)
		return startStream(scanner, filepath.Base(modulePath), "sim")()
	}
}

func startStream(scanner *bufio.Scanner, moduleName string, taskType string) tea.Cmd {
	return func() tea.Msg {
		if scanner.Scan() {
			return logStreamMsg{
				line: scanner.Text(),
				next: startStream(scanner, moduleName, taskType),
			}
		}
		
		err := scanner.Err()
		// Stream ended. Tell the app it's finished.
		success := (err == nil)
		return taskFinishedMsg{err: err, success: success, module: strings.TrimSuffix(moduleName, ".vhd"), task: taskType}
	}
}

// getWaveformCommand constructs the surfer command, injecting a session file if it exists
func getWaveformCommand(moduleName string) *exec.Cmd {
	wavesDir := "waves"
	os.MkdirAll(wavesDir, 0755)

	sessionFile := filepath.Join(wavesDir, fmt.Sprintf("%s.surf.ron", moduleName))
	vcdFile := filepath.Join("build", "result.vcd")

	if _, err := os.Stat(sessionFile); err == nil {
		return exec.Command("surfer", "--state-file", sessionFile, vcdFile)
	}
	return exec.Command("surfer", vcdFile)
}

// launchSurfer conditionally launches surfer based on save file existence.
func launchSurfer(module string) tea.Cmd {
	return func() tea.Msg {
		cmd := getWaveformCommand(module)
		
		// Detach from the TUI process so it continues running in background
		if err := cmd.Start(); err != nil {
			return logStreamMsg{line: "Error launching Surfer: " + err.Error(), next: nil}
		}
		
		return nil
	}
}

// runCircuitGeneration starts the synthesis and schematic pipeline
func runCircuitGeneration(modulePath string, allFiles []string) tea.Cmd {
	return func() tea.Msg {
		pr, pw := io.Pipe()
		
		go func() {
			defer pw.Close()
			moduleName := strings.TrimSuffix(filepath.Base(modulePath), ".vhd")
			
			log := func(msg string) {
				fmt.Fprintln(pw, ">>> "+msg)
			}
			
			os.MkdirAll("build", 0755)
			
			// 1. Import specific VHDL files
			log("Importing dependencies...")
			args := append([]string{"-i", "--workdir=build"}, allFiles...)
			cmdI := exec.Command("ghdl", args...)
			cmdI.Stdout, cmdI.Stderr = pw, pw
			if err := cmdI.Run(); err != nil { return }
			
			log("Building for synthesis...")
			cmdM := exec.Command("ghdl", "-m", "--workdir=build", moduleName)
			cmdM.Stdout, cmdM.Stderr = pw, pw
			if err := cmdM.Run(); err != nil { return }
			
			// 2. Synth to Verilog
			log("Synthesizing to Verilog...")
			vFile := filepath.Join("build", "synth.v")
			cmdS := exec.Command("ghdl", "--synth", "--workdir=build", "--out=verilog", moduleName)
			f, err := os.Create(vFile)
			if err != nil { fmt.Fprintln(pw, "Error creating verilog file"); return }
			cmdS.Stdout = f
			cmdS.Stderr = pw
			if err := cmdS.Run(); err != nil { f.Close(); return }
			f.Close()
			
			// 3. Yosys to JSON
			log("Generating netlist with Yosys...")
			jsonFile := filepath.Join("build", "netlist.json")
			yosysCmd := fmt.Sprintf("prep -top %s; write_json %s", moduleName, jsonFile)
			cmdY := exec.Command("yosys", "-p", yosysCmd, vFile)
			cmdY.Stdout, cmdY.Stderr = pw, pw
			if err := cmdY.Run(); err != nil { return }
			
			// 4. NetlistSVG
			log("Drawing schematic with netlistsvg...")
			svgFile := filepath.Join("build", "schematic.svg")
			cmdSVG := exec.Command("netlistsvg", jsonFile, "-o", svgFile)
			cmdSVG.Stdout, cmdSVG.Stderr = pw, pw
			if err := cmdSVG.Run(); err != nil { return }
			
			log("Circuit generated successfully. Opening browser...")
			// Open in browser
			exec.Command("open", svgFile).Start()
		}()
		
		scanner := bufio.NewScanner(pr)
		return startStream(scanner, filepath.Base(modulePath), "synth")()
	}
}

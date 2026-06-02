# Specification Document for AI Agent: VHDL Pre-Synthesis TUI (vhdui)

## 1. Project Description
The goal is to build a Terminal User Interface (TUI) application in **Go**, designed as a fast, lightweight alternative to heavy IDEs like Vivado for the VHDL pre-synthesis phase. The interface must be heavily inspired by the design and UX of `lazygit`, featuring a keyboard-navigable, multi-pane layout. The application will automate simulations, synthesis, real-time code linting, and smartly manage waveform viewer states.

## 2. Tech Stack Required
* **Language:** Go (latest stable release).
* **Core TUI Libraries:**
    * `github.com/charmbracelet/bubbletea` (The Elm-like MVU architecture backbone).
    * `github.com/charmbracelet/lipgloss` (For declarative styling and Flexbox-like layouts).
    * `github.com/charmbracelet/bubbles` (For UI components: lists, viewports, text inputs).
* **Data Serialization:** `gopkg.in/yaml.v3` (or TOML) for persisting local configurations.
* **External Dependencies (invoked via `os/exec`):** `ghdl`, `yosys`, `netlistsvg`, `gtkwave`, `vim` (or `$EDITOR`), system default web browser.

## 3. UI Architecture (Lazygit-style Layout)
The interface should use a Flexbox-like layout via Lip Gloss, divided into three main areas:
1. **Sidebar (Left):** An interactive list (`bubbles/list`) displaying the available VHDL modules in the current directory.
2. **Main Panel (Center/Right - Top):** The main visual output area. Implement "tabs" to switch between:
    * *File Preview:* Syntax-highlighted content of the selected `.vhd` source.
    * *Dependency Graph:* A textual tree view showing the module's dependencies.
3. **Bottom Panel (Center/Right - Bottom):** Also utilizing "tabs" navigable via keyboard:
    * *Log:* A `bubbles/viewport` streaming the standard output (stdout/stderr) of background processes (GHDL, Yosys) in real-time.
    * *Problems (Linter):* Displays syntax errors caught by the background linter.

## 4. Core Workflows (Business Logic)
The app targets a `build/` directory for all generated artifacts. Ensure smooth state transitions (e.g., showing a spinner while compiling).

* **Edit (`e`):** Suspends the Bubble Tea TUI, opens Vim on the currently selected VHDL file, and seamlessly resumes the TUI upon closing the editor.
* **Simulation (`s`):**
    1. Recreates/cleans the `build/` directory.
    2. Runs `ghdl -a` sequentially on: main packages, extra modules (read from config), the selected UUT module, tester engine, and the specific testbench.
    3. Elaborates the design via `ghdl -e`.
    4. Executes the generated binary, exporting a VCD file (`--vcd=build/result.vcd`).
    5. Launches GTKWave (refer to feature 5D for intelligent state management).
* **Circuit Generation (`c`):** Runs initial `ghdl -a` analysis, then `ghdl --synth` to export Verilog. Passes the Verilog to `yosys` to generate a JSON netlist. Finally, uses `netlistsvg` to create an SVG schematic and opens it in the system browser.

## 5. Advanced Features

### A. Asynchronous Linting (Real-time Feedback)
* Whenever a file is selected in the sidebar, or when returning from the "Edit" state, trigger a background job (`tea.Cmd`): `ghdl -a --syntax-only <file>.vhd`.
* This execution **must not block** the UI thread. Parse any resulting errors and render them in the "Problems" panel.

### B. Configuration Persistence (Project State)
* The app must manage a local config file (e.g., `.vhdl-tui.yaml`) in the project root.
* It should store per-module preferences (e.g., a comma-separated list for `--modules` and an integer for `--test <num>`).
* The application should automatically read these flags and apply them during the Simulation workflow without asking the user every time.

### C. Dependency Graph Generation
* By analyzing the VHDL file or parsing GHDL outputs, identify which packages and submodules are instantiated by the currently selected module.
* Display this relationship as a hierarchical list/tree in the "Dependencies" tab.

### D. Smart GTKWave State Management (Waveform Automation)
The application must transparently manage GTKWave save files (`.gtkw`) to preserve user workflow:
1. **Hidden Directory:** On startup, ensure a `.vhdl-tui/waves/` directory exists.
2. **Execution Logic:** When a simulation finishes successfully and `build/result.vcd` is ready, check for the existence of `.vhdl-tui/waves/<module>.gtkw`.
3. **Dynamic Command (`os/exec` detached):**
    * *If `.gtkw` DOES NOT exist:* Run `gtkwave build/result.vcd`. (The user will configure signals manually and save the state in the `.vhdl-tui/waves/` folder for future use).
    * *If `.gtkw` EXISTS:* Run `gtkwave build/result.vcd .vhdl-tui/waves/<module>.gtkw`. This automatically restores the previously saved signals, colors, and zoom levels.

## 6. Application State (Bubble Tea Model)
The main `Model` struct should encapsulate:
* `Files`: Data source for the sidebar list.
* `ActiveTab`: Enums tracking the focused panel ("Log", "Problems", "File", "Dependencies").
* `LinterErrors`: A slice of parsed error strings.
* `Config`: The struct mapping the YAML configuration.
* `IsCompiling`: A boolean lock to prevent duplicate task spawning and to show loading indicators.

## 7. Step-by-Step Implementation Plan (AI Instructions)
Please implement this iteratively, providing modular, well-documented Go code:
1. **Setup & UI Skeleton:** Initialize Bubble Tea and lipgloss. Build the layout, borders, and the tab system (visuals only).
2. **File System & Navigation:** Implement the `bubbles/list` for the sidebar to read `.vhd` files and display the raw text in the Main panel.
3. **Editor Integration:** Implement the `os/exec` logic to suspend the TUI, attach `$EDITOR` to stdout/stdin, and safely resume.
4. **Configuration & State Manager:** Write the module to read/write the `.vhdl-tui.yaml` and initialize the `.vhdl-tui/waves/` directory.
5. **Linter Engine:** Implement the asynchronous `tea.Cmd` for `ghdl --syntax-only` and the error parser.
6. **Task Runner & GTKWave Controller:** Build the execution engine for the Simulation/Circuit workflows. Connect stdout/stderr to a Go channel to stream output to the "Log" panel. Implement the conditional logic to launch GTKWave with or without the `.gtkw` save file.
7. **Dependency Analyzer:** Write the parser logic to populate the "Dependencies" tab.

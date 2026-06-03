# VHTUI

VHTUI (VHDL Terminal User Interface) is a powerful, minimalist, "caveman-friendly" terminal application for managing, navigating, and executing VHDL projects. Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea), it allows you to stay in the terminal while rapidly bootstrapping new VHDL modules, assigning component roles, resolving dependencies, and automatically executing simulations.

## Features

- **Interactive File Explorer**: Easily navigate your filesystem, open recent projects, or create a brand new VHDL project entirely within the TUI.
- **Hierarchical VHDL Project View**: View your VHDL files in an expandable/collapsible tree view representing the actual file structure.
- **Dependency Analysis**: VHTUI automatically scans your VHDL code to show you what packages and entities each file depends on.
- **Role Assignment & Top-Level Selection**: Dynamically tag files as `Source`, `Testbench`, `Package`, or completely disable them without deleting the files. Select which entity should act as the top-level module for your current run.
- **Seamless External Tooling**: 
  - Edit files automatically in your `$EDITOR` (defaults to `nvim`).
  - Automatically compiles your dependencies using `ghdl`.
  - Runs simulations and automatically streams the waveform data to `surfer` in the background (while perfectly retaining your Surfer configurations).

## Dependencies

For VHTUI to correctly parse, compile, and visualize your VHDL workflows, ensure the following are installed and accessible on your `$PATH`:

1. **[GHDL](https://ghdl.github.io/ghdl/)**: Required to analyze syntax, map dependencies, compile circuits, and run simulations.
2. **[Surfer](https://gitlab.com/surfer-project/surfer)**: Required to view the waveforms (`.vcd` files) outputted by your testbench simulations.

*Note: By default, VHTUI expects `nvim` for text editing if you haven't explicitly set your `$EDITOR` environment variable.*

## How to Use

Simply launch the tool by running the binary in your terminal:
```bash
vhtui
```

### 1. Home / Project Menu
When you first start VHTUI, you're greeted with the project menu.
- Use **Left/Right/Up/Down** arrows to navigate.
- **`right`**: Navigate *into* a directory.
- **`enter`**: Open the highlighted directory as your active project.
- **`left`**, **`backspace`**, or **`esc`**: Go back up one directory level.
- **`n`**: Create a new project folder (type the name, hit enter, and you'll immediately enter it).

### 2. Main App (Project View)
Once inside a project, you'll see a sidebar containing your files, a main viewer for code/dependencies, and a bottom log view.
- **`SPACE`**: Expand or collapse directories in the hierarchical tree.
- **`tab`**: Cycle focus between the Sidebar, Main View, and Bottom Log panes.
- **`1` / `2`**: Switch tabs within the active pane (e.g., switch between File View and Dependencies).
- **`e`**: Edit the currently highlighted file.
- **`n`**: Add a new file to the active directory.
- **`a`**: Open the "All Files" menu to manage file roles.
- **`f`**: Maximize/minimize the bottom log pane.

### 3. File Roles & Execution
Before running a simulation or generating a circuit, you must assign roles to your files. Press **`a`** to open the "All Files" role manager:
- **`s`**: Mark file as **Source**.
- **`t`**: Mark file as **Testbench**.
- **`p`**: Mark file as **Package**.
- **`-`**: Disable file.
- **`m`**: Set the file as the **Top-Level** entry point (must be a Source or Testbench).
- **`/`**: Filter/search files by name.

Once your top-level module is set, return to the main app (`esc`) and trigger an execution pipeline:
- **`c`**: **Circuit Design** - Compiles the top-level source and its dependencies.
- **`s`**: **Simulate** - Compiles the top-level testbench, runs the simulation, and seamlessly opens Surfer in the background to inspect the resulting `result.vcd` waveform. (VHTUI will automatically save and load your Surfer state in a `waves/<module_name>.surf.ron` file to preserve your layout!)

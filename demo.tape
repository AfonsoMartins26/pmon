# Records the pmon demo.  Requires https://github.com/charmbracelet/vhs
#
#   vhs demo.tape   ->  demo.gif
#
# It runs pmon --demo, so the recording shows a simulated machine and never the
# processes of whoever records it.

Output demo.gif

Set Shell zsh
Set FontSize 15
Set Width 1200
Set Height 640
Set Padding 20
Set Theme "Catppuccin Mocha"

Hide
Type "go build -o /tmp/pmon ./cmd/pmon" Enter
Sleep 3s
Type "clear" Enter
Show

Type "/tmp/pmon --demo" Enter
Sleep 4s

# The list, sorted by CPU, refreshing.
Sleep 2s

# Sort by memory, then flip the direction.
Type "m"
Sleep 2s
Type "m"
Sleep 2s

# Back to CPU.
Type "c"
Sleep 2s

# Find the runaway process.
Type "/"
Sleep 500ms
Type "watch"
Sleep 2500ms
Enter
Sleep 1s

# Kill it with SIGTERM, leaving the confirmation dialog on screen.
Type "k"
Sleep 2500ms
Enter
Sleep 2500ms

# Clear the filter and go back to the full list.
Type "/"
Escape
Sleep 2s

Type "q"
Sleep 1s

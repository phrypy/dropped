# Render with: vhs assets/demo.tape   (requires `dropped` on PATH)
Output assets/demo.gif

Set FontSize 18
Set Width 1180
Set Height 540
Set Padding 24
Set Theme "Catppuccin Mocha"

# Setup (hidden): work in a temp dir so the command reads cleanly as AGENTS.md
Hide
Type "export PATH=$HOME/.local/bin:$PATH; cd $(mktemp -d); cp /Users/phry/Projects/dropped/testdata/sample/AGENTS.md .; clear"
Enter
Sleep 500ms
Show

Type "dropped --target codex AGENTS.md"
Sleep 1s
Enter
Sleep 4500ms

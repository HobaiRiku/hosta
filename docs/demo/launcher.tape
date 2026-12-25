# Rendered by docs/demo/render.sh; do not run it against a real SSH config.
Output "/tmp/launcher.gif"

Set Shell bash
Set FontSize 22
Set LetterSpacing 0
Set Width 1800
Set Height 620
Set Padding 28
Set Margin 0
Set WindowBar Colorful
Set Theme "Catppuccin Mocha"
Set CursorBlink false
Env COLORTERM truecolor

Hide
Type "hosta" Enter
Sleep 1s
Show
Type "prod"
Sleep 300ms
Down
Tab
Sleep 500ms
Screenshot "/out/launcher.png"
Sleep 200ms

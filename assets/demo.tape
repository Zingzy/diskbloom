# VHS tape for the diskbloom README hero GIF + stills.
# Re-record with: go build -o /tmp/diskbloom . && vhs assets/demo.tape
# (expects a demo directory at ~/demo)

Output assets/demo.gif

Set FontSize 15
Set Width 1400
Set Height 800
Set Padding 16
Set TypingSpeed 55ms
Set Theme "Catppuccin Mocha"

Hide
Type "PATH=/tmp:$PATH; clear"
Enter
Show

Type "diskbloom ~/demo"
Sleep 600ms
Enter
Sleep 3s

Screenshot assets/hero.png

# wander across the top level
Right
Sleep 800ms
Down
Sleep 800ms
Up
Sleep 800ms

# dive: node_modules -> next -> dist, three levels deep
Enter
Sleep 1.8s
Screenshot assets/drill.png
Enter
Sleep 1.4s
Enter
Sleep 1.6s

# climb back out
Escape
Sleep 900ms
Escape
Sleep 900ms
Escape
Sleep 1.2s

# a second dive into photos
Down
Sleep 700ms
Down
Sleep 700ms
Enter
Sleep 1.6s
Escape
Sleep 1.4s

Sleep 1s

Hide
Type "q"

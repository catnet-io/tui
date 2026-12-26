# Records demo/demo.gif, used in README.md, with VHS
# (https://github.com/charmbracelet/vhs).
#
# Never record on a real network: the image would publish its addresses.
# Record on the virtual lab of the website repository, on Linux, as root.
# Needs vhs, ttyd, ffmpeg, iproute2 and ping.
#
#   git clone https://github.com/catnet-io/catnet-io.github.io ../site
#   ../site/scripts/samples/lab.sh up
#   PATH="/folder/with/catnet-tui:$PATH" vhs demo/demo.tape
#   ../site/scripts/samples/lab.sh down
#
# This script is for the interface after 0.2.0. Use the published catnet-tui, because README.md
# describes that version.
# Run it by hand, not in CI, and check demo/demo.gif before you commit it.

Output demo/demo.gif

Set Shell "bash"
Set FontSize 18
Set Width 1200
Set Height 700
Set Theme "Dracula"
Set TypingSpeed 60ms
Set Padding 20

# Enter the lab without showing it.
Hide
Type "ip netns exec lab-scan bash --norc"
Enter
Type "PS1='$ ' && clear"
Enter
Sleep 500ms
Show

Type "catnet-tui"
Enter
Sleep 1s

Type "192.168.10.0/27"
Sleep 300ms
Enter
Wait+Screen@30s /Done/
Sleep 1500ms

# Move between hosts.
Down@300ms 3
Sleep 500ms
Up@300ms 3
Sleep 1s

# Group by service, open one, and go back.
Tab
Sleep 2s
Enter
Sleep 2s
Escape
Sleep 1500ms

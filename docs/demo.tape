Output docs/demo.gif
Set Theme "Dracula"
Set Width 96
Set Height 18
Set FontSize 15
Set TypingSpeed 28ms
Set Padding 14

Type "cat > ci.env <<'EOF'"
Enter
Type "IMAGE_NAME=${IMAGE_TAG}"
Enter
Type "REGISTRY=${REGISTRY:-registry.internal}"
Enter
Type "REF=refs/heads/main"
Enter
Type "DEFAULTED=${MISSING_KEY:-fallback}"
Enter
Type "ESCAPED_DOLLAR=\\$HOME"
Enter
Type "EOF"
Enter
Type "cat > base.json <<'EOF'"
Enter
Type "{\"IMAGE_TAG\":\"1.4.2\",\"REGISTRY\":\"registry.internal\",\"MISSING_KEY\":\"\"}"
Enter
Type "EOF"
Enter
Sleep 300ms
Type "envdrift check ci.env --base-env base.json"
Enter
Sleep 4s

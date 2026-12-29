#!/bin/sh
# Fix missing EOF newlines in all tracked text files
# Usage: sh scripts/fix-eof-newlines.sh

git ls-files '*.ts' '*.go' '*.html' '*.css' '*.json' '*.md' '*.yml' '*.yaml' '*.gitignore' '*.gitattributes' | while read -r file; do
  if [ -f "$file" ]; then
    if [ -n "$(tail -c 1 "$file")" ]; then
      echo "" >> "$file"
      echo "Fixed: $file"
    fi
  fi
done

echo "Done."

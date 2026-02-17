---
title: Code Syntax Highlighting Test
date: 2026-02-15
tags:
  - code
  - testing
---

This post tests syntax highlighting for various languages.

## Go Example

```go
package main

import "fmt"

func main() {
    message := "Hello, World!"
    fmt.Println(message)
}
```

## JavaScript Example

```javascript
const greet = (name) => {
  return `Hello, ${name}!`;
};

console.log(greet("World"));
```

## Python Example

```python
def fibonacci(n):
    if n <= 1:
        return n
    return fibonacci(n-1) + fibonacci(n-2)

for i in range(10):
    print(fibonacci(i))
```

## Bash Example

```bash
#!/bin/bash
for file in *.md; do
    echo "Processing $file"
done
```

# Test Document for Markdown Viewer (mdview)

## 1. Introduction and Formatting

This document serves as a comprehensive test case for rendering Markdown in a Command-Line Interface (CLI) environment using the Go application `mdview`. We test various **inline formatting** and structural elements.

---

### Basic Text Emphasis

* This text is **bold** (strong emphasis).
* This text is *italic* (emphasis).
* This text is ***bold and italic***.
* We can also use ~~strikethrough~~ for deleted text.

> **Note:** Blockquotes should be clearly visually distinct from regular paragraphs.
>
> *This is a nested list item within the blockquote.*

## 2. Lists and Structure

### Unordered List

* Apple
* Banana
* Cherry
    * Sub-item 1
    * Sub-item 2

### Ordered List

1.  First step: Prepare the environment.
2.  Second step: Run the viewer.
3.  Third step: Check the output quality.

## 3. Code and Links

### Inline Code

When discussing variables, we often use `renderer.Render()` or the configuration file `config.yaml`.

### Code Block with Syntax Highlighting

This block should display proper syntax highlighting (e.g., Go language):

```go
package main

import "fmt"

func main() {
    // Check if the file exists
    if _, err := os.Stat("test.md"); os.IsNotExist(err) {
        fmt.Println("File not found.")
    }
}
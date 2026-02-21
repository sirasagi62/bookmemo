# book-memo-cli

A CLI tool to automatically generate reading memos in Markdown format by fetching book information from an ISBN.

## Overview

This tool uses the Google Books API to retrieve book details based on an ISBN and creates a Markdown file with YAML front matter.

The following fields are automatically populated:

* ISBN
* Author
* Title
* Published Date
* Date Read (defaults to the current date)

After creating the file, the tool automatically changes the working directory to the memo location and launches `nvim`.

## Prerequisites

* Go 1.16 or higher
* Neovim (`nvim`)

## Installation and Build

```
go install github.com/sirasagi62/bookmemo
```

## Usage

Run the command in your terminal:

```bash
bookmemo

```

1. **ISBN**: Enter the book's ISBN.
2. **Auto-fetch**: Book details are fetched from the Google Books API. If not found, you will be prompted to enter them manually.
3. **File ID**: Enter an English ID/title for the filename (e.g., `Practical Vim`).

### Output Directory

Files are created in the following directory:
`~/project/reading-memo/<File ID>-<Title>.md`

### Editor Launch

Upon file creation, the tool changes the current working directory to `~/project/reading-memo` and opens the file in `nvim`.

## Output Format

Example of the generated Markdown header:

```markdown
---
isbn: 9781680501278
author: Drew Neil
title: Practical Vim
published: 2015
date_read: 2026-02-21
---

# Conditions for Innovation Diffusion

```

## License

MIT License

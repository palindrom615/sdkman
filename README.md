# sdkman (patched fork)

[![Build Status](https://travis-ci.org/palindrom615/sdkman.svg?branch=master)](https://travis-ci.org/palindrom615/sdkman) [![release](https://github.com/palindrom615/sdkman/workflows/release/badge.svg)](https://github.com/palindrom615/sdkman/releases)

**cli stands for client!**

This is a fork of [palindrom615/sdkman](https://github.com/palindrom615/sdkman), an unofficial client of [SDKMAN!](https://sdkman.io/) for managing parallel versions of multiple Software Development Kits.

## What this fork adds

On Windows, `sdk use` needs to point the `current` directory at the chosen SDK version. The upstream implementation tries a symlink first, then falls back to copying the entire SDK directory (~300 MB) when symlink creation fails (which happens without Developer Mode or admin rights).

This fork adds a **Windows directory junction** as an intermediate fallback:

| Strategy | Requires | Disk cost |
|---|---|---|
| Symlink | Developer Mode or admin rights | none |
| **Junction** *(new)* | **nothing** | **none** |
| Copy | nothing | ~300 MB per candidate |

Junctions are transparent to PATH resolution and are cleaned up correctly by `os.Remove`, so `sdk use` switches versions efficiently even on a standard Windows account.

The change is in `sdk/Use()` (`sdk/sdk.go`) with platform-specific implementation in `sdk/junction_windows.go` (using `syscall`, no new dependencies) and a no-op stub in `sdk/junction_others.go` for Linux/macOS.

A pull request has been opened upstream: [palindrom615/sdkman#...](https://github.com/palindrom615/sdkman/pulls)

## Installation

### Windows & scoop

```powershell
scoop bucket add palindrom615 https://github.com/palindrom615/scoop-bucket
scoop install sdkman
```

### macOS & homebrew

```zsh
brew tap palindrom615/homebrew-tap
brew install sdkman
```

### Arch linux & aur

with yay:

```bash
yay -S sdkman
```

without yay:

```bash
git clone https://aur.archlinux.org/sdkman
cd sdkman
makepkg -si
```

### with go

If go is already installed on your computer, one line is enough to get executable:

```sh
go install --mod=mod github.com/palindrom615/sdkman
```

## Activation

### Windows

For setting up permanent enviornment variables, execute below after install sdks.

```powershell
Invoke-Expression (sdk export windows)
```

### powershell

For using only on powershell, add line below in your `$PROFILE`

```powershell
Add-Content $Profile "Invoke-Expression (sdk export posh)"
```

### bash, fish, zsh

```bash
# You should add "eval $(sdk" export bash)" on your .bashrc file
echo "eval \$(sdk export bash)" >> ~/.bashrc
echo "eval \$(sdk export zsh)" >> ~/.zshrc
echo "eval (sdk export fish)" >> ~/.config/config.fish
```

## Usage

### Install SDK

```
sdk install java
sdk install gradle@6.0.1
```

### Show list of SDK

```
sdk list java
```

### Set default version of SDK

```
# should be installed first!
sdk use java@8.0.242-amzn
```

### Show currently using SDKs

```
sdk current
```

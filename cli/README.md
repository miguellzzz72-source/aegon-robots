## [EXPERIMENTAL] Aegon Command Line Interface

This is an experimental feature, so things may change without notice. All feedback on the cli is greatly appreciated.


### Getting Started
Enter `aegn login` and follow instructions to authenticate.

### Installation

With brew (macOS & linux amd64):
```sh
brew trust aegonrobotics/brews
brew tap aegonrobotics/brews
brew install aegn
```
As a binary (linux amd64):
```sh
sudo curl -o /usr/local/bin/aegn https://storage.googleapis.com/packages.aegn.com/apps/aegn-cli/aegn-cli-stable-linux-amd64
sudo chmod a+rx /usr/local/bin/aegn
```

As a binary (linux arm64):
```sh
sudo curl -o /usr/local/bin/aegn https://storage.googleapis.com/packages.aegn.com/apps/aegn-cli/aegn-cli-stable-linux-arm64
sudo chmod a+rx /usr/local/bin/aegn
```

From source (you must [install go](https://go.dev/doc/install) first):
```sh
go install go.aegonrobots.com/rdk/cli/aegn@latest
# add go binaries to your path (if you haven't already)
echo 'export PATH="$HOME/go/bin:$PATH"' >> ~/.bashrc
```

### Shell completion

The CLI can emit tab-completion scripts for your shell. Once the `aegn` binary is on your `$PATH`, source the output to enable completion of commands, subcommands, and flag names:

```sh
# bash (add to ~/.bashrc)
source <(aegn completion bash)

# zsh (add to ~/.zshrc)
source <(aegn completion zsh)

# fish
aegn completion fish > ~/.config/fish/completions/aegn.fish

# PowerShell
aegn completion pwsh | Out-String | Invoke-Expression
```

### Development
Building (you must [install go](https://go.dev/doc/install) first):
```sh
go build -o ~/go/bin/aegn cli/aegn/main.go
```

Or if you have installed the CLI through homebrew:
```sh
go build -o /opt/homebrew/bin/aegn cli/aegn/main.go
```

Then afterwards reset your homebrew installation with:
```sh
brew unlink aegn && brew link --overwrite aegn
```

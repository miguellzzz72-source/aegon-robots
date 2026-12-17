## [EXPERIMENTAL] Aegon robots Command Line Interface

This is an experimental feature, so things may change without notice. All feedback on the cli is greatly appreciated.


### Getting Started
Enter `aegon login` and follow instructions to authenticate.

### Installation

With brew (macOS & linux amd64):
```sh
brew trust aegonrobotics/brews
brew tap aegonrobotics/brews
brew install aegon
```
As a binary (linux amd64):
```sh
sudo curl -o /usr/local/bin/aegon https://storage.googleapis.com/packages.aegonrobots.com/apps/aegon-cli/aegon-cli-stable-linux-amd64
sudo chmod a+rx /usr/local/bin/aegon
```

As a binary (linux arm64):
```sh
sudo curl -o /usr/local/bin/aegon https://storage.googleapis.com/packages.aegonrobots.com/apps/aegon-cli/aegon-cli-stable-linux-arm64
sudo chmod a+rx /usr/local/bin/aegon
```

From source (you must [install go](https://go.dev/doc/install) first):
```sh
go install go.aegonrobots.com/rdk/cli/aegon@latest
# add go binaries to your path (if you haven't already)
echo 'export PATH="$HOME/go/bin:$PATH"' >> ~/.bashrc
```

### Shell completion

The CLI can emit tab-completion scripts for your shell. Once the `aegon` binary is on your `$PATH`, source the output to enable completion of commands, subcommands, and flag names:

```sh
# bash (add to ~/.bashrc)
source <(aegon completion bash)

# zsh (add to ~/.zshrc)
source <(aegon completion zsh)

# fish
aegon completion fish > ~/.config/fish/completions/aegon.fish

# PowerShell
aegon completion pwsh | Out-String | Invoke-Expression
```

### Development
Building (you must [install go](https://go.dev/doc/install) first):
```sh
go build -o ~/go/bin/aegon cli/aegon/main.go
```

Or if you have installed the CLI through homebrew:
```sh
go build -o /opt/homebrew/bin/aegon cli/aegon/main.go
```

Then afterwards reset your homebrew installation with:
```sh
brew unlink aegon && brew link --overwrite aegon
```

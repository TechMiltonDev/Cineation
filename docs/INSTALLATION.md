# Installing Cineation

Cineation is distributed as a standalone Go server executable. Choose the archive matching your operating system and CPU from the [GitHub Releases page](https://github.com/TechMiltonDev/Cineation/releases).

## Supported downloads

- Windows x64: `cineation-<version>-windows-amd64.zip`
- Linux x64: `cineation-<version>-linux-amd64.tar.gz`
- Linux ARM64: `cineation-<version>-linux-arm64.tar.gz`
- macOS Intel: `cineation-<version>-darwin-amd64.tar.gz`
- macOS Apple Silicon: `cineation-<version>-darwin-arm64.tar.gz`

Each archive contains the executable, the project license, the README, and this installation guide. The release also includes `SHA256SUMS.txt` to verify downloaded files.

## Before starting

Cineation does not include an AI provider or API key. Configure an OpenAI-compatible gateway such as FreeLLMAPI and keep the key on the machine running Cineation. Never publish your API key or place it in frontend files.

## Windows (PowerShell)

1. Extract the ZIP archive to a folder where you want to keep Cineation.
2. Open PowerShell in that folder.
3. Configure the provider and start the server:

```powershell
$env:AI_ENGINE = "direct"
$env:AI_BASE_URL = "http://localhost:3001/v1"
$env:AI_API_KEY = "your-api-key"
$env:AI_MODEL = "auto:smart"
.\cineation.exe
```

## Linux / macOS

1. Extract the archive.
2. Open a terminal in the extracted folder.
3. Make the executable runnable and start it:

```bash
chmod +x ./cineation
export AI_ENGINE="direct"
export AI_BASE_URL="http://localhost:3001/v1"
export AI_API_KEY="your-api-key"
export AI_MODEL="auto:smart"
./cineation
```

## Open the studio

By default, the server listens on port `3000`. Open [http://localhost:3000](http://localhost:3000) in your browser.

Set `ADDR` to change the listen address and `DATA_DIR` to change where local projects are stored. See the main README for all environment variables and the optional OpenCode mode.

## Updating

Download and extract the newer release, then stop the old server and replace its executable. Keep your `DATA_DIR` folder: it contains your locally stored projects and should not be deleted during an update. Back it up before replacing application files.

## Verifying downloads

Download `SHA256SUMS.txt` from the same release and compare the checksum for your archive using `Get-FileHash -Algorithm SHA256` on Windows or `sha256sum` on Linux/macOS.
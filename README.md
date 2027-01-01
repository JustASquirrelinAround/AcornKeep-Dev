# AcornKeep development downloads

These standalone Linux builds come from [Milestone 1 source aaba70a](https://github.com/JustASquirrelinAround/AcornKeep-Dev/tree/aaba70a08d3701ad30e93c9060bd27dc71a69949). They include SQLite and the web interface. No Go installation or Docker is required. Use test data. Automatic backups are not available yet.

Run `uname -m` on your Linux computer to choose a download.

| Result | Download |
| --- | --- |
| `x86_64` | [Intel or AMD, 64-bit](https://raw.githubusercontent.com/JustASquirrelinAround/AcornKeep-Dev/dev-builds/acornkeep-dev-linux-amd64.tar) |
| `aarch64` or `arm64` | [ARM, 64-bit](https://raw.githubusercontent.com/JustASquirrelinAround/AcornKeep-Dev/dev-builds/acornkeep-dev-linux-arm64.tar) |

Download [SHA256SUMS](https://raw.githubusercontent.com/JustASquirrelinAround/AcornKeep-Dev/dev-builds/SHA256SUMS) into the same folder as the archive. Run `sha256sum --check --ignore-missing SHA256SUMS` and check that your archive reports `OK`.

AcornKeep listens on all IPv4 addresses by default. HTTP is unencrypted. Limit port 8787 to trusted devices with your firewall. To restrict it to the server itself, use `ACORNKEEP_LISTEN=127.0.0.1:8787 ./acornkeep` instead of the last command below.

For Intel or AMD, run the commands below. For ARM, change `amd64` to `arm64`.

```sh
tar -xf acornkeep-dev-linux-amd64.tar
cd acornkeep-dev
./acornkeep
```

Open [http://127.0.0.1:8787](http://127.0.0.1:8787) on that computer or use the server’s LAN address from another computer. Then enter the code from the terminal. Stop with Ctrl+C. Restart from the same folder to keep using your notebook. See [the project README](https://github.com/JustASquirrelinAround/AcornKeep-Dev#use-another-computer) for local network access.

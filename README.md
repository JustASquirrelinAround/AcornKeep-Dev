# AcornKeep development downloads

These standalone Linux builds come from [Milestone 1 source d37bf5b](https://github.com/JustASquirrelinAround/AcornKeep-Dev/tree/d37bf5b968eaee08beef5945f665ff344ad0b7a2). They include SQLite and the web interface. No Go installation or Docker is required. Use test data. Automatic backups are not available yet.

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

## Upgrading

Stop AcornKeep and back up your entire data directory. Replace only the executable. Keep the original working directory and data path. Allow room for a snapshot and a temporary database copy.

Version 3 adds a searchable Server field. All entries use the same three-step editor. Use test data during development. Earlier versions cannot open the upgraded database. Keep snapshots private because they can contain text you later delete.

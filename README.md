# AcornKeep development downloads

These standalone Linux builds come from [Milestone 1 source f43cc55](https://github.com/JustASquirrelinAround/AcornKeep-Dev/tree/f43cc5524f1fa059b197ee7c8052685ae8908dfe). They include SQLite and the web interface. No Go installation or Docker is required. Use test data. Automatic backups are not available yet.

Run `uname -m` on your Linux computer to choose a download.

| Result | Download |
| --- | --- |
| `x86_64` | [Intel or AMD, 64-bit](https://raw.githubusercontent.com/JustASquirrelinAround/AcornKeep-Dev/dev-builds/acornkeep-dev-linux-amd64.tar) |
| `aarch64` or `arm64` | [ARM, 64-bit](https://raw.githubusercontent.com/JustASquirrelinAround/AcornKeep-Dev/dev-builds/acornkeep-dev-linux-arm64.tar) |

Download [SHA256SUMS](https://raw.githubusercontent.com/JustASquirrelinAround/AcornKeep-Dev/dev-builds/SHA256SUMS) into the same folder as the archive. Run `sha256sum --check --ignore-missing SHA256SUMS` and check that your archive reports `OK`.

For Intel or AMD, run the commands below. For ARM, change `amd64` to `arm64`.

```sh
tar -xf acornkeep-dev-linux-amd64.tar
cd acornkeep-dev
./acornkeep
```

Open [http://127.0.0.1:8787](http://127.0.0.1:8787) on that computer and enter the code from the terminal. Stop with Ctrl+C. Restart from the same folder to keep using your notebook. See [the project README](https://github.com/JustASquirrelinAround/AcornKeep-Dev#use-another-computer) for local network access.

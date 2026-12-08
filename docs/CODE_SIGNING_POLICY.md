# Code signing policy

The Windows policy below describes the upstream project. The unofficial macOS port has a separate policy in the final section.

BlockTuber's Windows executables (`blocktuber.exe` and `blocktuber-keyboard.exe`) are currently **not code signed**. If signing is added in the future, it will be noted on the release page.

## Team roles

This project is maintained by a single person.

- Committers and reviewers: [rikeigakaridev-crypto](https://github.com/rikeigakaridev-crypto) (shin_rikeigakari)
- Approvers: [rikeigakaridev-crypto](https://github.com/rikeigakaridev-crypto) (shin_rikeigakari)

Changes proposed by anyone else (for example, pull requests) are reviewed by the maintainer before they are merged. Every release is approved manually by the maintainer.

## How the binaries are built

All executables are built from the source code in this repository by GitHub Actions ([.github/workflows/build.yml](../.github/workflows/build.yml)) when a version tag is pushed. No binary is built or uploaded by hand.

## Privacy policy

This program will not transfer any information to other networked systems unless specifically requested by the user or the person installing or operating it.

BlockTuber communicates only inside the user's PC (`127.0.0.1`), between the helper app and the OBS browser source / settings page. It does not connect to the internet.

- `blocktuber.exe` reads mouse movement, the cursor position while the cursor is visible, and mouse button presses and whether a button is held down (only while "swing the arm on click" is enabled). It does not read the keyboard at all.
- `blocktuber-keyboard.exe` additionally reads whether the keys the user enabled in the settings (W/A/S/D, Space, and one crouch key chosen by the user, which can also be a mouse side button) are pressed. All other keys are discarded immediately. Nothing is recorded, stored, or sent outside the PC. If all keyboard options are off, it does not read the keyboard at all.

Settings are saved only on the user's PC (`%AppData%\BlockTuber`).

## Uninstallation

BlockTuber is not installed. Delete the executable and the folder `%AppData%\BlockTuber` to remove it completely (see the README).

## Unofficial macOS port

The macOS port is maintained separately by [sam-ple](https://github.com/sam-ple). The upstream Windows policy above remains unchanged in substance.

### Signing and distribution

The Apple Silicon applications are ad-hoc signed (`codesign --sign -`) and checked with `codesign --verify --strict` during the GitHub Actions build. They are not signed with an Apple Developer ID certificate and are not notarized. Ad-hoc signing does not establish the publisher's identity or replace Apple notarization. Follow the macOS README for first-launch approval and Input Monitoring permission.

### Build provenance

Release archives are built using [build-macos.yml](../.github/workflows/build-macos.yml), manually dispatched on the macOS branch. The maintainer tests the applications and manually publishes the original distribution ZIPs and their checksum file. Starting with v0.5.0-macos.1, the workflow generates SHA256SUMS.txt and GitHub build attestations for both distribution ZIPs. Earlier releases were not built with this attestation workflow.

After extracting the release files into the same directory, verify the checksums with:

```sh
shasum -a 256 -c SHA256SUMS.txt
```

With GitHub CLI installed, the build attestations can be verified with:

```sh
gh attestation verify BlockTuber-macos-arm64.zip -R sam-ple/blocktuber
gh attestation verify BlockTuber-keyboard-macos-arm64.zip -R sam-ple/blocktuber
```

Checksums verify file integrity; attestations link the archives to the GitHub Actions build. Neither establishes Apple notarization or guarantees that the software is free of vulnerabilities.

### Input and local data

The macOS port uses a listen-only mouse event tap and, in the keyboard edition, polls the enabled keys for animation. It uses macOS Input Monitoring permission. Settings and language files are stored under `~/Library/Application Support/BlockTuber/`. The local HTTP and WebSocket server uses `127.0.0.1:39391`, as in upstream. Loopback access is not a guarantee of isolation from other local processes.

### Uninstallation

Quit BlockTuber and delete the application bundles. To remove saved settings and language files, delete `~/Library/Application Support/BlockTuber/` if no longer needed. Remove the applications from Input Monitoring in System Settings if desired.

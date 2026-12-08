# BlockTuber for macOS

[日本語](README.md) | English

BlockTuber is an application developed by shin_rikeigakari that turns a Minecraft skin into an animated 3D avatar for OBS streaming.

This project is an independent, unofficial macOS port for Apple Silicon Macs.

**Looking for the original Windows version?** Visit [the original BlockTuber project](https://github.com/rikeigakaridev-crypto/blocktuber).

**No webcam. No microphone. No Minecraft installation required.**

**[Download for macOS](https://github.com/sam-ple/blocktuber/releases)**

## About

The goal of this project is to bring the original BlockTuber
experience to macOS while keeping changes to the upstream
code as minimal as possible.

This macOS port is currently experimental.

Based on upstream BlockTuber v0.5.0.

Basic functionality has been successfully tested on
an Apple M1 Mac.

## Features

- Minecraft skin support
- Mouse and trackpad tracking
- Automatic idle animations
- Automatic blinking
- Gentle arm movement
- Mouse click arm animations
- Selectable left or right arm for click animations
- Automatic cursor visibility detection
- Sleep mode
- Customizable avatar appearance
- Automatic settings saving
- Transparent background
- OBS browser source integration
- Native macOS application
- Embedded settings window powered by WKWebView
- Optional keyboard-controlled animations
- Customizable crouch key
- Mouse side button support for crouching
- Japanese and English language support
- Automatic language selection based on macOS preferences
- Additional languages through external JSON files

Mouse click animations are disabled by default
and can be enabled in the settings.

## Editions

Two editions are available for macOS.

| Feature | Standard | Keyboard |
| --- | --- | --- |
| Minecraft skin support | Yes | Yes |
| Mouse and trackpad tracking | Yes | Yes |
| Mouse click animations | Yes | Yes |
| OBS integration | Yes | Yes |
| Japanese and English | Yes | Yes |
| Additional language files | Yes | Yes |
| Keyboard tracking | No | Optional |
| Walking animations | No | Yes |
| Keyboard-controlled turning | No | Yes |
| Jumping animations | No | Yes |
| Crouching animations | No | Yes |
| Customizable crouch key | No | Yes |
| Mouse side button crouching | No | Yes |

### Standard Edition

The standard edition does not include keyboard tracking.

Recommended for users who only need mouse-based
avatar animations.

If you are unsure which edition to use,
choose the standard edition.

### Keyboard Edition

The keyboard edition supports optional keyboard-controlled
avatar animations. Read [Before Using the Keyboard Edition](#before-using-the-keyboard-edition) before use.

- W, A, S, D: Walking
- A, D: Turning when enabled
- Space: Jumping
- Shift: Crouching (default)

The crouch key can be changed in the settings.

Click the change button next to the crouch key setting,
then press the desired key or mouse side button
(Back or Forward).

Keyboard-controlled animations can be enabled or disabled
individually in the settings.

Both editions share the same settings and OBS source URL.

Only one edition can run at a time.

## Supported Platforms

| Platform | Status |
| --- | --- |
| Apple Silicon (ARM64) | Supported (experimental) |
| Intel Mac | Not supported |
| Windows | See the original project |

Tested on an Apple M1 Mac.

Compatibility with other Apple Silicon models and older
macOS versions has not been fully verified.

## Download

Download the macOS version from GitHub Releases.

https://github.com/sam-ple/blocktuber/releases

| Edition | Download file |
| --- | --- |
| Standard | `BlockTuber-macos-arm64.zip` |
| Keyboard | `BlockTuber-keyboard-macos-arm64.zip` |

Development builds are also available through GitHub Actions.

https://github.com/sam-ple/blocktuber/actions

A GitHub account is required to download Actions artifacts.

### Verifying downloads (optional)

Starting with v0.5.0-macos.1, distribution ZIPs are provided with SHA256 checksums and GitHub Actions build attestations. Verification is optional for normal use.

Place both distribution ZIPs and `SHA256SUMS.txt` in the same folder, navigate to that folder in Terminal, and run:

```sh
shasum -a 256 -c SHA256SUMS.txt
```

If GitHub CLI is installed, verify the build attestation using the command for the edition you downloaded:

```sh
gh attestation verify BlockTuber-macos-arm64.zip -R sam-ple/blocktuber
gh attestation verify BlockTuber-keyboard-macos-arm64.zip -R sam-ple/blocktuber
```

Checksums verify file integrity, and build attestations link the archives to their GitHub Actions build. Neither replaces Apple notarization or guarantees software safety. See the [code signing policy](docs/CODE_SIGNING_POLICY.md) for details.

## Getting Started

1. Download your preferred edition from GitHub Releases.
2. Extract the downloaded ZIP file.
3. Move the extracted application to your Applications
   folder if desired.
4. Open `BlockTuber.app` or `BlockTuber-keyboard.app`.
5. If macOS blocks the app, follow [Allowing the App to Open](#allowing-the-app-to-open).
6. Grant [Input Monitoring](#input-monitoring) permission.
7. Restart BlockTuber after granting permission.
8. Load your Minecraft skin and customize your avatar.

Keep BlockTuber running while streaming.

Close the settings window to exit BlockTuber.

No external browser is required for the settings interface.

### Development Builds

GitHub Actions artifacts contain an application ZIP,
a standalone executable, and SHA-256 checksums.

Extract the application ZIP before opening the application.

### Terminal Mode

Standalone executables are included in development
builds for testing and troubleshooting.

Standard edition:

```sh
chmod +x blocktuber
./blocktuber
```

Keyboard edition:

```sh
chmod +x blocktuber-keyboard
./blocktuber-keyboard
```

Press Ctrl+C in Terminal to stop BlockTuber.

## OBS Setup

1. Start BlockTuber.
2. Open OBS Studio.
3. Add a Browser source.
4. Enter the following URL:

```text
http://127.0.0.1:39391/view
```

5. Set the width and height to match your stream resolution.
6. Adjust the avatar using the BlockTuber settings window.

The same OBS source URL is used by both editions.

## Language Settings

Use the globe icon (🌐) at the top right of the settings
window to change the display language.

The following options are available by default:

- Auto
- 日本語 (Japanese)
- English

Auto selects the language based on your macOS language
preferences, with English as the fallback when a matching
language is unavailable.

The selected language is saved automatically.

### Adding a Language

Additional languages can be added using external JSON files.

1. Download [helper/lang/en.json](helper/lang/en.json)
   as a translation template.
2. Save the file using a language code as its name,
   such as `fr.json` or `pt-BR.json`.
3. Translate the text values.
   - `_name` specifies the language name displayed
     in the language selection menu.
   - Preserve translation placeholders such as `{n}`
     and `{url}`.
   - Preserve JSON escape sequences such as `\n`.
4. Place the JSON file in the following directory:

```text
~/Library/Application Support/BlockTuber/lang/
```

5. Create the directory if it does not exist.
6. Restart BlockTuber.
7. Select the new language using the globe icon.

A custom language file can also override existing
Japanese or English translations.

Language files are treated as text, not executable code.

macOS-specific native startup dialogs currently support
Japanese and English.

## Before Using the Keyboard Edition

The keyboard edition can read the state of selected
keys while other applications are active.

Although BlockTuber does not record typed text,
this type of input monitoring may raise concerns:

- Security software may flag keyboard monitoring
  as suspicious.
- Some games may consider external input monitoring
  incompatible with their anti-cheat policies.
- Speedrun submissions may be rejected under rules
  that restrict external keyboard monitoring tools.

BlockTuber does not send keyboard input to games
or modify game data.

Check the relevant game or speedrunning rules
before using the keyboard edition.

If you are concerned about keyboard monitoring,
use the standard edition.

## macOS Security

The macOS applications use ad-hoc code signing
and are not notarized by Apple.

macOS may display a security warning when opening
the application for the first time.

### Allowing the App to Open

This applies to both editions. Follow these steps only if macOS blocks the application.

1. Verify that the file was downloaded from [this project's macOS releases](https://github.com/sam-ple/blocktuber/releases).
2. Attempt to open the app and dismiss the macOS warning.
3. Open System Settings > Privacy & Security.
4. Under Security, find the BlockTuber entry and click Open Anyway (このまま開く).
5. Confirm that you want to open the app and authenticate if prompted.

<img src="docs/macos/gatekeeper.webp" alt="Open Anyway button in macOS Privacy and Security settings" width="720">

The screenshot shows the Keyboard Edition with macOS set to Japanese. The same procedure applies to the Standard Edition. The interface may vary by macOS version. There is no need to disable system-wide security protections.

### Input Monitoring

BlockTuber requires Input Monitoring permission
to track mouse and trackpad input.

The keyboard edition also uses this permission
for optional keyboard tracking.

1. Open System Settings.
2. Go to Privacy & Security.
3. Select Input Monitoring.
4. Enable permission for the BlockTuber edition you are using. If it is not listed, use the + button to add the app.
5. Restart BlockTuber.

<img src="docs/macos/input-monitoring.webp" alt="Input Monitoring permission enabled for BlockTuber-keyboard" width="720">

The screenshot shows the Keyboard Edition with macOS set to Japanese. The Standard Edition also requires Input Monitoring for mouse tracking.

The standard and keyboard editions have separate
application identifiers and may require separate permissions.

When launching the standalone executable from Terminal,
permission for Terminal may also be required.

After updating BlockTuber, macOS may require the application
to be registered again in Input Monitoring.

If necessary, remove the previous BlockTuber entry,
add the new application, and restart BlockTuber.

## Troubleshooting

| Problem | Solution |
| --- | --- |
| BlockTuber does not open | Check macOS Security and Input Monitoring permissions. |
| Avatar does not respond to mouse movement | Check Input Monitoring permission and the selected animation mode. |
| Mouse clicks do not animate the avatar | Enable mouse click animations in the settings. |
| Keyboard settings are unavailable | Make sure you are using the keyboard edition. |
| Keyboard animations do not work | Check Input Monitoring permission and enable the desired keyboard animation settings. |
| Custom crouch key does not work | Try another supported key or mouse button. |
| Additional language is unavailable | Check the JSON file name, format, and language directory, then restart BlockTuber. |
| BlockTuber stops opening after an update | Remove and re-register BlockTuber in Input Monitoring. |
| OBS does not display the avatar | Start BlockTuber and refresh the OBS Browser source. Check the source URL. |
| Server cannot start | Check whether BlockTuber is already running or port 39391 is in use. |

## Privacy

The macOS input implementation monitors mouse movement
and mouse button events for avatar animations.

The standard edition does not include keyboard tracking.

The keyboard edition reads the current state of selected
keys when keyboard-controlled animations are enabled.

Keyboard tracking is limited to the enabled animation
groups:

- W, A, S, D for walking and turning
- Space for jumping
- The selected crouch key

If a mouse side button is selected for crouching,
the selected mouse button is checked instead.

When all keyboard-controlled animations are disabled,
keyboard input is not read.

Selecting only a mouse side button for crouching
does not require keyboard tracking.

The keyboard tracking implementation does not record
typed text or maintain a keystroke history.

The avatar and settings interface use a local server
on 127.0.0.1.

## Known Limitations

- Apple Silicon Macs only.
- Intel Macs are not currently supported.
- Applications are not notarized by Apple.
- Input Monitoring permission may need to be granted
  again after an update.
- Both editions use the same local server port and
  cannot run simultaneously.
- Automatic cursor visibility detection relies on
  a deprecated macOS API and may not work reliably
  on all macOS versions.
- Some custom keys may behave differently depending
  on the keyboard layout.
- Mouse side button compatibility may vary depending
  on the mouse and its configuration.
- macOS-specific native startup dialogs currently
  support Japanese and English.
- Compatibility with all macOS versions and Apple Silicon
  models has not been fully verified.

## Development

This project aims to maintain compatibility with the
original BlockTuber project.

The `main` branch is intended to track the upstream
repository.

macOS-specific development takes place in the `macos`
branch.

New upstream features are evaluated for macOS compatibility.

See also the [development and build guide](docs/DEVELOP.md).

### Versioning

Starting with v0.5.0-macos, macOS releases follow
the corresponding upstream BlockTuber version.

The `-macos` suffix identifies the unofficial macOS port.

| macOS release | Upstream version |
| --- | --- |
| v0.1.0-macos | v0.4.2 |
| v0.5.0-macos | v0.5.0 |
| v0.5.0-macos.1 | v0.5.0 |

Suffixes such as `-macos.1` identify macOS-specific revisions of the same upstream version.

The initial macOS release used independent version
numbering.

Matching upstream version numbers does not imply
identical platform compatibility or stability.

## Roadmap

- [x] Initial macOS port
- [x] Apple Silicon build
- [x] M1 Mac testing
- [x] Mouse and trackpad tracking
- [x] Minecraft gameplay testing
- [x] OBS integration
- [x] Automatic permission checking
- [x] Upstream mouse click animation support
- [x] Native macOS application
- [x] Embedded settings window
- [x] Application termination and settings saving
- [x] Native startup warning dialog implementation
- [x] Automatic cursor visibility detection implementation
- [x] Mouse button release recovery implementation
- [x] Optional keyboard tracking
- [x] Separate standard and keyboard editions
- [x] License files included in application bundles
- [x] GitHub Releases distribution
- [x] Upstream v0.5.0 integration
- [x] Japanese and English language support
- [x] Automatic macOS language selection
- [x] External language file support
- [x] Customizable crouch key
- [x] Mouse side button support for crouching
- [x] SHA256 checksums for distribution ZIPs
- [x] GitHub Actions build attestations
- [ ] Continued upstream feature compatibility
- [ ] Additional macOS compatibility testing
- [ ] Final stable release testing
- [ ] Code signing and notarization evaluation

## Credits

Original BlockTuber developer: shin_rikeigakari

Original repository:
https://github.com/rikeigakaridev-crypto/blocktuber

macOS port maintained by sam-ple.

This is an independent, unofficial fork of BlockTuber.

## License

This project is licensed under the MIT License.

See [LICENSE](LICENSE) for details.

Third-party license information is available in
[helper/licenses.txt](helper/licenses.txt).

Both license files are included in the Resources directory
of the distributed macOS application bundles.

## Disclaimer

NOT AN OFFICIAL MINECRAFT PRODUCT.
NOT APPROVED BY OR ASSOCIATED WITH MOJANG OR MICROSOFT.

Minecraft is a trademark of Microsoft.


# BlockTuber for macOS

An unofficial macOS port of BlockTuber for Apple Silicon Macs.

BlockTuber turns your Minecraft skin into an animated 3D
avatar for OBS streaming.

**No webcam. No microphone. No Minecraft installation required.**

## About

The goal of this project is to bring the original BlockTuber
experience to macOS while keeping changes to the upstream
code as minimal as possible.

This macOS port is currently experimental.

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
| Keyboard tracking | No | Optional |
| Walking animations | No | Yes |
| Keyboard-controlled turning | No | Yes |
| Jumping animations | No | Yes |
| Crouching animations | No | Yes |

### Standard Edition

The standard edition does not include keyboard tracking.

Recommended for users who only need mouse-based
avatar animations.

### Keyboard Edition

The keyboard edition supports optional keyboard-controlled
avatar animations.

- W, A, S, D: Walking
- A, D: Turning when enabled
- Space: Jumping
- Shift or Control: Crouching

Keyboard-controlled animations can be enabled or disabled
in the settings.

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

## Getting Started

1. Download your preferred edition from GitHub Releases.
2. Extract the downloaded ZIP file.
3. Move the extracted application to your Applications
   folder if desired.
4. Open `BlockTuber.app` or `BlockTuber-keyboard.app`.
5. Allow Input Monitoring permission if required.
6. Restart BlockTuber after granting permission.
7. Load your Minecraft skin and customize your avatar.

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

## macOS Security

The macOS applications use ad-hoc code signing
and are not notarized by Apple.

macOS may display a security warning when opening
the application for the first time.

If macOS blocks the application, verify that the file
was obtained from a trusted release before allowing it
to run through System Settings.

### Input Monitoring

BlockTuber requires Input Monitoring permission
to track mouse and trackpad input.

The keyboard edition also uses this permission
for optional keyboard tracking.

1. Open System Settings.
2. Go to Privacy & Security.
3. Select Input Monitoring.
4. Enable permission for the BlockTuber edition
   you are using.
5. Restart BlockTuber.

The standard and keyboard editions have separate
application identifiers and may require separate permissions.

When launching the standalone executable from Terminal,
permission for Terminal may also be required.

After updating BlockTuber, macOS may require the application
to be registered again in Input Monitoring.

If necessary, remove the previous BlockTuber entry,
add the new application, and restart BlockTuber.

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

## Troubleshooting

| Problem | Solution |
| --- | --- |
| BlockTuber does not open | Check macOS Security and Input Monitoring permissions. |
| Avatar does not respond to mouse movement | Check Input Monitoring permission and the selected animation mode. |
| Mouse clicks do not animate the avatar | Enable mouse click animations in the settings. |
| Keyboard settings are unavailable | Make sure you are using the keyboard edition. |
| Keyboard animations do not work | Check Input Monitoring permission and enable the desired keyboard animation settings. |
| BlockTuber stops opening after an update | Remove and re-register BlockTuber in Input Monitoring. |
| OBS does not display the avatar | Start BlockTuber and refresh the OBS Browser source. Check the source URL. |
| Server cannot start | Check whether BlockTuber is already running or port 39391 is in use. |

## Privacy

The macOS input implementation monitors mouse movement
and mouse button events for avatar animations.

The standard edition does not include keyboard tracking.

The keyboard edition reads the current state of selected
keys when keyboard-controlled animations are enabled.

Keyboard tracking is limited to the keys used for
walking, jumping, and crouching animations.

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
- [ ] Final release testing
- [ ] GitHub Releases distribution
- [ ] Continued upstream feature compatibility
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

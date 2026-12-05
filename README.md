
# BlockTuber for macOS

An unofficial macOS port of BlockTuber for Apple Silicon Macs.

BlockTuber turns your Minecraft skin into an animated 3D
avatar for OBS streaming.

**No webcam. No microphone. No Minecraft installation required.**

## Development Status

This macOS port is currently under active development.

Basic functionality has been successfully tested on
an Apple M1 Mac.

The goal of this project is to bring the original BlockTuber
experience to macOS while keeping changes to the upstream
code as minimal as possible.

## Features

- Minecraft skin support
- Mouse and trackpad tracking
- Automatic idle animations
- Automatic blinking
- Gentle arm movement
- Mouse click arm animations
- Selectable left or right arm for click animations
- Sleep mode
- Customizable avatar appearance
- Automatic settings saving
- Transparent background
- OBS browser source integration
- Native macOS application
- Embedded settings window powered by WKWebView

Mouse click animations are disabled by default
and can be enabled in the settings.

New upstream features are evaluated for macOS compatibility.

## Supported Platforms

| Platform | Status |
| --- | --- |
| Apple Silicon (ARM64) | Supported (experimental) |
| Intel Mac | Not supported |
| Windows | See the original project |

## Download

Development builds are available through GitHub Actions.

https://github.com/sam-ple/blocktuber/actions

A GitHub account is required to download Actions artifacts.

Public releases through GitHub Releases are planned.

## Getting Started

1. Download the ARM64 artifact from GitHub Actions.
2. Extract the downloaded ZIP file.
3. Extract `BlockTuber-macos-arm64.zip`.
4. Open `BlockTuber.app`.
5. Allow Input Monitoring permission if required.
6. Load your Minecraft skin and customize your avatar.

Keep BlockTuber running while streaming.

Close the settings window to exit BlockTuber.

No external browser is required for the settings interface.

### Terminal Mode

A standalone executable is also included in development
builds for testing and troubleshooting.

```sh
chmod +x blocktuber
./blocktuber
```

Press Ctrl+C in Terminal to stop BlockTuber.

## macOS Security

The current development builds use ad-hoc code signing
and are not notarized by Apple.

If macOS blocks the application, verify that the file
was obtained from a trusted build before allowing it
to run through System Settings.

### Input Monitoring

BlockTuber requires Input Monitoring permission
to track mouse and trackpad input.

1. Open System Settings.
2. Go to Privacy & Security.
3. Select Input Monitoring.
4. Enable permission for BlockTuber.
5. Restart BlockTuber.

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

## Troubleshooting

| Problem | Solution |
| --- | --- |
| BlockTuber does not open | Check macOS Security and Input Monitoring permissions. |
| Avatar does not respond to mouse movement | Check Input Monitoring permission and the selected animation mode. |
| BlockTuber stops opening after an update | Remove and re-register BlockTuber in Input Monitoring. |
| OBS does not display the avatar | Start BlockTuber and refresh the OBS Browser source. Check the source URL. |
| Server cannot start | Check whether BlockTuber is already running or port 39391 is in use. |

## Privacy

The current macOS input implementation captures
mouse movement and mouse button events.

Keyboard tracking is not currently implemented
in the macOS version.

The avatar and settings interface use a local server
on 127.0.0.1.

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
- [ ] Native startup warning dialog testing
- [ ] Single-instance behavior testing
- [ ] Automatic cursor visibility detection
- [ ] Mouse button release recovery
- [ ] Optional keyboard tracking
- [ ] Upstream feature compatibility
- [ ] GitHub Releases distribution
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

## Disclaimer

NOT AN OFFICIAL MINECRAFT PRODUCT.
NOT APPROVED BY OR ASSOCIATED WITH MOJANG OR MICROSOFT.

Minecraft is a trademark of Microsoft.

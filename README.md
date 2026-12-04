# BlockTuber for macOS

An unofficial macOS port of BlockTuber for Apple Silicon Macs.

BlockTuber turns your Minecraft skin into an animated 3D
avatar for OBS streaming, without requiring a webcam
or microphone.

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
- Sleep mode
- Customizable avatar appearance
- Transparent background
- OBS browser source integration

New upstream features will be evaluated for macOS compatibility.

## Supported Platforms

| Platform | Status |
| --- | --- |
| Apple Silicon (ARM64) | Supported (experimental) |
| Intel Mac | Not supported |
| Windows | See the original project |

## Download

Pre-release builds are available through GitHub Actions.

https://github.com/sam-ple/blocktuber/actions

A standalone macOS application is planned for a future release.

## Getting Started

1. Download the ARM64 build from GitHub Actions.
2. Extract the downloaded ZIP file.
3. Open Terminal in the extracted folder.
4. Run the following commands:

```sh
chmod +x blocktuber
./blocktuber
```

5. The settings page will open in your default browser.
6. Load your Minecraft skin and customize your avatar.

Keep BlockTuber running while streaming.

Press Ctrl+C in Terminal to stop BlockTuber.

## macOS Security

The current development builds are not notarized by Apple.

If macOS blocks the application, verify that the file
was obtained from a trusted build before allowing it
to run through System Settings.

### Input Monitoring

BlockTuber requires Input Monitoring permission
to track mouse and trackpad movement.

1. Open System Settings.
2. Go to Privacy & Security.
3. Select Input Monitoring.
4. Enable permission for Terminal or BlockTuber,
   depending on how the application was launched.
5. Restart Terminal and BlockTuber.

If the avatar only performs idle animations,
check the Input Monitoring permission.

## OBS Setup

1. Start BlockTuber.
2. Open OBS Studio.
3. Add a Browser source.
4. Enter the following URL:

```text
http://127.0.0.1:39391/view
```

5. Set the width and height to match your stream resolution.
6. Adjust the avatar using the BlockTuber settings page.

## Privacy

The macOS input implementation is designed to capture
mouse movement rather than keyboard input.

The avatar and settings interface use a local server
on 127.0.0.1.

## Roadmap

- [x] Initial macOS port
- [x] Apple Silicon build
- [x] M1 Mac testing
- [x] Mouse and trackpad tracking
- [x] Minecraft gameplay testing
- [x] OBS integration
- [x] Automatic permission checking (implemented, testing pending)
- [ ] Upstream mouse click animation support
- [ ] Native macOS application
- [ ] Embedded settings window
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

Minecraft is a trademark
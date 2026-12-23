# Android Actions job image

The versioned Android build-box base provides SDK 35, the old NDK, Java, and
native build tools. The runner also installs stable SDK 36 and NDK r30 side by
side. This does not change an application's declared minimum or target API.
A pinned Node distribution supplies Node and npm together. Java setup actions
can select the application's required JDK independently.

The immutable release version includes the Android base, Node, build tools, SDK
platform, and NDK, for example
`1.29.0-node26.12.1.buildtools.37.0.0.sdk.36.ndk.30.0.16248370`.
Updating any of these pins produces a distinct version without overwriting an
existing tag. Renovate manages the base, Node, and build tools. Qualify stable
SDK platform and NDK updates against a consuming application before advancing
those pins. Use a version tag and digest in runner labels.

The image intentionally supports amd64: this upstream Android SDK/NDK bundle is
an amd64 toolchain. Build checks verify Node, npm, SDK command-line tools, both
SDK platforms and the pinned NDK before publication. Build-tools 37 preserve
the signing verification contract used by current consumers. A generated APK fixture checks
v3 signing, original-to-successor certificate order, and restricted rotation
capabilities on every build; no production signing keys are used. The inherited Yarn APT repository
uses its current public certificates in a repository-specific keyring, restricted
to reviewed primary fingerprints. Every build checks authenticated package-index
refreshes, including future signing-subkey changes. Validate the consuming application's
normal unsigned build before changing production runner labels.

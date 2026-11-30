# Changelog

## 4.3.2 - 2026-11-30

### Fixes

- Write Apple's returned SINF authorization into downloaded mobile packages before reporting completion. Missing authorization could allow installation but prevent launch, as seen with Muze.
- Propagate authorization-write failures as failed downloads. Add archive-level regression coverage for main app and extension license entries.

## 4.3.1 - 2026-11-30

### Fixes

- Resolve account storefronts from Apple's scoped bag instead of the retired availableStoreFronts URL, which returns HTTP 404 and blocks downloads such as Muze.
- Backport upstream ipatool fix `3b02b4c55576` onto the existing engine; keep authentication and purchase behavior unchanged.
- Verify the storefront resolver with upstream regression tests and an opt-in live Muze catalog check that needs no account credentials.
- Display free-license acquisition errors in the product page instead of hiding a failed request behind the button animation.

## 4.3.0 - 2026-11-10

### Features

- Bundle a modern ipatool engine in the Apple Silicon Mac app, including native Apple authentication, AMD provisioning and the restore-image HTTP 403 fix.
- Add explicit import of an existing local ipatool login and account sign-in from the graphical interface.
- Store each account's session in a separate local Keychain entry. Download manifests contain public account metadata only.
- Route Mac downloads, free-license acquisition and version history through the bundled engine. Preserve paused downloads for HTTP range resume.

### Fixes

- Include app version and platform when reusing downloaded packages, so updates cannot select an older cached release.
- Use the shared version configuration for the Mac app's displayed version.
- Preserve local signing configuration during packaging and include the engine's MIT license in the app.

### Distribution

- macOS 15 or newer on Apple Silicon. The iOS app is outside this fork's release scope.
- The ZIP is ad-hoc signed. Developer ID signing and notarization are not configured.
- Based on Lakr233/Asspp; the bundled engine uses majd/ipatool commit `f137223276dd`.

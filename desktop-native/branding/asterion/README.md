# Asterion for macOS

The `asterion` build tag selects the B2 chat spirit for the Mac LAN fork. Default builds keep Alma's assets. Keep the bundle ID, data directory, backend and phone pairing scheme stable across updates.

Keep the GUI's system HOME for the login Keychain. The packaging script moves any legacy HOME override to ASTERION_SERVER_HOME for the backend. Launch the packaged app normally without passing HOME. ALMA_DATA_DIR and the native window state remain in the LAN profile.

From desktop-native, supply a matching local LAN build and a fresh output directory. This repackages the desktop UI only. Rebuild the LAN backend separately when its sources change.

```sh
branding/asterion/package.sh "$HOME/Applications/Asterion.app" "$TMPDIR/asterion-$(date +%s)"
```

[B2 · Chat spirit](portrait.png) was generated with OpenAI's built-in imagegen using the ip-as-logo Mascot style. The packaged icon uses an Apple-style mask. The menu bar uses a separate monochrome glyph with the same dome, eyes and raised tail. Regenerate the embedded PNGs after changing the source or glyph.

```sh
work=$(mktemp -d)
swift branding/asterion/icons.swift "$work"
cp "$work/AppIcon.iconset/icon_512x512@2x.png" internal/brand/dock.png
cp "$work/tray.png" internal/brand/tray.png
sips -z 512 512 branding/asterion/portrait.png --out internal/brand/avatar.png
```

## B2 prompt

Create one complete full-bleed 1:1 square image, approximately 1536 × 1536 pixels.
Background: fill the entire square with solid muted periwinkle blue #535CA8. Keep muted periwinkle blue #535CA8 visible in every open area and in the corners not occupied by the character; the assigned emergence corner must be occupied by the character.
Subject: place one extremely simplified quiet chat spirit with a wide low capsule dome, straight lower edge ending in one broad integrated, rounded speech-bubble tail that curls upward on the right, like a tiny friendly ghost drifting out of a conversation. Two widely spaced tiny vertical lozenge eyes, low and slightly toward the right. The left body occupies the lower left corner. No separate outline or inner speech bubble, no arms. Reduce the character to one confident continuous silhouette and one defining feature. It feels calm and quietly friendly, not childish.
Complexity: use only 4–7 large basic shapes and at most two broad internal color regions. Use two small, widely spaced eyes and no mouth unless the character reads as lifeless without one; any mouth is one tiny short neutral mark, never a wide smile. Remove every nonessential line, outline, anatomical detail, texture, and decoration. Keep the character readable at 32 × 32.
Color behavior: use exactly three semantic colors in the complete image: pale apricot #FFCE98 and dark aubergine #292039 for the character plus the muted periwinkle blue #535CA8 background, related as muted-contrast. Organize both character colors into broad purposeful masses and reuse the secondary color for facial marks. Keep a large lightness difference between the character body and the background. Unless the user asks for vivid color, keep the background gently muted and restrained while remaining clearly chromatic, clean, and intentional rather than gray or muddy.
Composition: keep the character upright and emerging from the lower-left corner, filling about 85–95% of the square so it remains visually dominant. Cropping at the bottom or left side is welcome when it strengthens the corner emergence. Preserve both paired identifying features. Never center or bottom-center the character.
Style: make reduction, confidence, and restraint the strongest qualities; the character is friendly through proportion, not through exaggerated cuteness. Construct the silhouette from a few geometric primitives — circles, rounded rectangles, and straight edges — with one consistent family of corner radii, as if drawn with a compass and ruler. Pair broad curves with at least one long straight edge or flat cut so the form has tension rather than looking like a soft blob. Use compact proportions, thick weighty forms, and an ultra-clean graphic treatment. Prefer one clear shape over several explanatory details. Add an extremely, extremely subtle, almost imperceptible sense of depth through a barely-there neo-skeuomorphic treatment.
Finish: show only the character on the full-canvas background, with clean surfaces and normal square outer corners.
Constraints: Use no text or watermark. Add no borders, frames, cards, or presentation masks. Include one character only, with no extra subjects or scenery. Use no fragile lines, sharp spiky tips, unnecessary outlines, tiny details, or decorative marks. Add no blush marks, sparkles, open grins, tongues, or exaggerated emotions. Add no photorealistic material, dramatic bevel, glossy hotspot, deep occlusion, extrusion, strong three-dimensional rendering, or external cast shadow. Keep the background solid and uniform, with no texture, vignette, or lighting variation.

## Keeping upstream merges small

Keep Mac customizations in native modules. Alma plugins can add tools and
commands, but the bundle identity, Keychain startup and LAN listener belong
to the host. Rebuild the app when those change.

- Keep icons and name selection in `internal/brand`. Put desktop label
  overrides in `internal/i18n/asterion.go`, loaded before the catalog is
  cached. Leave both copies of the upstream locale JSON untouched.
- Put the Mac LAN row in `internal/app/asterion_lan.go`. The upstream
  Remote Access page owns polling, QR generation and phone management.
  Hide the relay switch, account, connection and relay server settings
  while LAN-only is active. Keep the phone pairing format unchanged.
- After merging, run `go test -tags asterion ./internal/brand ./internal/sidecar ./internal/i18n ./internal/app -run 'Test(Asterion|MobileRelay)'`
  in `desktop-native` and `go test ./internal/mobilerelay` in `server-go`.
  Verify the app and both bundled servers report the same version before
  replacing an installation.

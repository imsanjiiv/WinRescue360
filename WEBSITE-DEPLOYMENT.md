# Deploy WinRescue360 website on Vercel

Copy `index.html`, `style.css`, `app.js`, `.nojekyll`, and `assets/` to the existing GitHub repository root. Keep application source files. Commit to the branch connected to Vercel (normally main). Use framework preset Other, no build or install command, and root as the static output (or leave the output default if already working). No server or API key is needed.

The site defaults to white; the theme choice is stored locally. It uses the existing published v0.4.9 release as fallback. It checks GitHub public Releases API for newer published EXE assets with a SHA-256 digest. It does not claim an unpublished build is downloadable. Publish the v0.5.0-preview release with the matching EXE and checksum to enable discovery. Keep preview label and unsigned warning until verified and signed. GitHub may rate-limit the API; pinned fallback remains usable.

The desktop app theme is session-only. The website product tour is an illustration and cannot run Windows repairs.

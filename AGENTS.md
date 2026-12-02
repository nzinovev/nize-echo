# nize-echo

This public repository owns the Go implementation, database migrations, React admin, tests and deployment configuration. Read CLAUDE.md for engineering conventions and commands.

## Design source of truth

The private [nize-echo-design repository](https://github.com/nzinovev/nize-echo-design) owns the product specification, interface requirements, visual system, screens, decisions and handoffs.

Before a UI change, locate the studio relative to the website root at `../nize-echo-design` or read the override with `git config --local --get nize.designRepo`. Set an override with `git config --local nize.designRepo ../path-to-studio`. Read the studio's AGENTS.md, current concept, component guidance and the relevant approved screens. Compare the handoff revision and commit with [the implementation baseline](docs/design-version.json). Reuse compatible website components. Record any missing design context and leave conformance unverified until the comparison is possible.

Ship only public implementation code, required tokens and cleared assets. Private screens, research, exports, credentials and unpublished content stay outside the website repository, image and binary. The design checkout and version metadata serve as references for contributors. Public builds, tests, CI and deployment use this repository independently.

# Contributing to Open SSC

Thanks for your interest! 🥐 The project is young, so feedback from people who actually run a shop is just as
valuable as code.

## Ways to help

- 🐛 **Report bugs**: what you did, what you expected, and your OS and camera if it's about scanning.
- 💡 **Suggest features**: card terminals, receipt printers, scanners, reports. Tell us how your shop works.
- 🧑‍💻 **Write code**: kiosk, dashboard, sync, scanning or the shared catalog.
- 🎨 **Design and copy**: the kiosk is used by customers in a hurry; clearer is better.
- 📝 **Improve docs**.

## Development setup

See [Quick start](README.md#-quick-start) for requirements. Then:

```bash
cd dashboard && wails3 dev -config ./build/config.yml -port 9246   # terminal 1
cd kiosk && wails3 dev                                             # terminal 2
```

Before opening a pull request:

```bash
go test -race ./catalog/... ./kiosk/checkout/... ./kiosk/catalogsync/... ./kiosk/scanner/... \
  ./dashboard/store/... ./dashboard/server/... ./dashboard/products/...
cd kiosk/frontend && bunx tsc --noEmit && bun run lint
cd dashboard/frontend && bunx tsc --noEmit && bun run lint
```

If you change a bound Go service, regenerate the bindings in that app with
`wails3 generate bindings -clean=true -i` and commit them.

## Ground rules

- **Go owns the state.** The basket and catalog live in Go services; the frontends render them. New inputs
  (a scanner, a terminal) go through the same service calls as a tap.
- **Kiosks only read.** Everything a kiosk knows comes from the dashboard's catalog API.
- **A sale never stops.** No network, no dashboard, no camera: the kiosk keeps selling with what it has.
- **Tests for behaviour.** Basket, sync, store and scanning logic have tests; add one with your change.
- **Assets must be yours or permissively licensed**, with the source and licence noted.

## Workflow

1. Fork and create a branch: `feat/receipt-printer`, `fix/basket-rounding`.
2. Keep pull requests focused. Screenshots help a lot for UI changes.
3. Use [Conventional Commits](https://www.conventionalcommits.org/): `feat(kiosk): print receipts`.
4. Open a PR and fill in the template.

## Code of Conduct

By participating you agree to follow our [Code of Conduct](CODE_OF_CONDUCT.md).

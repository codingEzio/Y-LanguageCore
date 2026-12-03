# Language Learning Shared

Shared layout controls and search normalization for six language-learning apps.

- The Go package in `controls/` lays out actions and supporting content with
  Asuka. Callers provide the colors and button nodes.
- The TypeScript module in `search.ts` normalizes whitespace, case and Latin
  accents for catalog and offline search. Spanish search preserves ñ by default.

## Verify

With Go 1.26 and Deno installed, run:

```sh
go test ./...
deno check search.ts
```

Go fetches the modules pinned in `go.mod` and `go.sum` on the first build.
The TypeScript module uses standard JavaScript APIs.

## License

The library uses GPL-3.0-only. See [LICENSE](LICENSE).
Go dependencies are fetched separately. Asuka v0.1.0 uses the MIT License,
and golang.org/x/text v0.43.0 uses the BSD 3-Clause License.

# pink-tts

Thin Go CLI client for the pink-silero TTS daemon. CLI-mode pink-tools service.

**Repository:** https://github.com/pink-tools/pink-tts

**Language:** Go 1.25

## File Structure

```
pink-tts/
├── main.go                   # CLI entry: HTTP POST → /tts → write WAV
├── .github/workflows/release.yml
├── .githooks/pre-commit
├── ai-docs/CLAUDE.md
├── context.md                # Embedded agent context
├── go.mod / go.sum
├── Makefile
├── README.md
└── RELEASE_NOTES.md
```

## Architecture

```
┌──────────────────────────────────────────────────────┐
│                pink-tts (Go binary)                  │
├──────────────────────────────────────────────────────┤
│  main.go                                             │
│  └── tts <text> [-o file] [-s speaker] [--speed x]  │
│        ↓                                             │
│  POST http://${SILERO_LOCAL_ADDR}/tts                │
│        ↓                                             │
│  Write response body → output file                   │
│  Print path to stdout                                │
└──────────────────────────────────────────────────────┘
                         │
                         ▼
                  pink-silero daemon
                  (separate service)
```

## CLI Commands

```bash
pink-tts tts "text"                       # Synthesize → /tmp/pink-tts.wav
pink-tts tts -o out.wav "text"            # Custom output
pink-tts tts -s xenia --speed 1.5 "text"  # Voice + speed
```

Prints output path on stdout. Exits non-zero on error.

## Configuration

| Env / Flag | Default | Description |
|------------|---------|-------------|
| `SILERO_LOCAL_ADDR` | `localhost:7466` | pink-silero daemon address |
| `-o, --output` | `/tmp/pink-tts.wav` | Output WAV path |
| `-s, --speaker` | `baya` | baya, kseniya, xenia, aidar, eugene, random |
| `--speed` | `1.25` | Speed factor 0.5-3.0 |

## Dependencies

### Go
```
github.com/pink-tools/pink-core
```

### Runtime
- **pink-silero** daemon must be running (auto-installed via pink-orchestrator dependency chain)

## Build Process

**Trigger:** Tag `v*` push.

**Build matrix:** macos-arm64, macos-amd64, linux-amd64, windows-amd64.

## License

MIT.

## Related Projects

- **pink-silero** — the daemon this client talks to (github.com/pink-tools/pink-silero)
- **pink-agent** — orchestrating LLM agent that uses pink-tts for spoken replies

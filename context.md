# pink-tts

Text-to-speech CLI. Thin client that calls a local pink-silero daemon.

    pink-tts tts "text" [options]

Options:
  -o, --output <path>     Output WAV file (default: /tmp/pink-tts.wav)
  -s, --speaker <name>    Voice: baya (default), kseniya, xenia, aidar, eugene, random
  --speed <float>         Speed factor 0.5-3.0 (default: 1.25)

Environment:
  SILERO_LOCAL_ADDR       pink-silero daemon address (default: localhost:7466)

Requires pink-silero daemon running locally.

#!/bin/sh
set -eu
printf 'Go: '; go version
printf 'just: '; if command -v just >/dev/null 2>&1; then just --version; else echo 'missing (required)'; fi
printf 'time: '; if [ -x /usr/bin/time ]; then echo /usr/bin/time; else echo 'missing'; fi
printf 'pprof: '; if go tool pprof -h >/dev/null 2>&1; then echo available; else echo 'missing (run go tool pprof or check module tools)'; fi
printf 'benchstat: '; if command -v benchstat >/dev/null 2>&1; then echo available; else echo 'optional, missing'; fi
printf 'hyperfine: '; if command -v hyperfine >/dev/null 2>&1; then hyperfine --version; else echo 'optional, missing'; fi

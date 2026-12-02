# go_prac

Go practice examples. Most examples are tests, so you can read and run each topic on its own.

```sh
go test ./...                 # run everything
go test -v ./concurrency/...  # run one topic
```

Requires Go 1.27 or later.

## Topics

| Directory | What it shows |
|---|---|
| `assertex` | testify `assert` usage |
| `builtin` | built-in functions, generics, maps, slices |
| `cacheex` | in-memory caches: bigcache, go-cache, go-generics-cache, golang-lru, ristretto |
| `concurrency` | fan-in, graceful shutdown, limiter, worker queue, `select`/ticker patterns |
| `concurrency/concex` | `sourcegraph/conc` pools and streams |
| `concurrency/ctxex` | `context` cancellation and causes, tested with `testing/synctest` |
| `concurrency/rillex` | `destel/rill` channel pipelines |
| `concurrency/runex` | `oklog/run` actor groups |
| `concurrency/syncex` | `sync`, `errgroup`, `singleflight` |
| `dbex/bunex` | bun ORM on pure Go SQLite (`modernc.org/sqlite`): CRUD, relations (has-one/many, m2m, nested), hooks, soft delete, CTE/subquery/window, bulk update, JSON columns, migrations, fixtures |
| `ds` | stack and queue implementations, including thread-safe versions |
| `embed_fileex` | `embed` |
| `env-flag-conf` | flag and config parsing: `flag`, `ff` |
| `errorex` | error wrapping and inspection |
| `failsafeex` | `failsafe-go` retry, circuit breaker, and other policies |
| `grpcex` | gRPC hello world |
| `httpex` | the same API built on `net/http`, chi, gin, and gorilla/mux, with middleware |
| `humaex` | huma API framework |
| `interning` | `unique` package |
| `io` | `io` pipelines |
| `iterex` | range-over-func iterators |
| `jsonex` | `encoding/json` |
| `jsonex/jsonv2ex` | `encoding/json/v2` and `jsontext`: v1 vs v2 behavior, `omitzero`/`embed`/`case:` tags, options, caller-side marshalers, token streaming |
| `loggerex` | `slog` and zap |
| `loop` | loop forms (C-style, while, infinite) with fuzz tests |
| `monitor/prometheusex` | Prometheus metrics |
| `other` | functional options, builders, config patterns |
| `ratelimitex` | `x/time/rate` and `uber-go/ratelimit` |
| `redisex` | go-redis, redigo, rueidis, redis_rate (with miniredis) |
| `sortex` | `sort` and `slices` search and sort |
| `switchex` | `switch` statements |
| `testingex` | `testing` helpers: cleanup, env, temp dirs, `fstest`, `synctest` |
| `viperex` | viper |

## TODO

Topics planned but not written yet:

- `env-flag-conf`: cli, cobra, env, envconfig, go-flags, godotenv, ini, koanf, kong, pflag, viper
- `urlex`: `net/url`

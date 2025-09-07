# Mini‑router: Go + C (cgo) + Bazel

Minimalny szkic pokazujący integrację Go + C (cgo), budowanie i testy przez Bazel,
metryki (expvar) i profilowanie (pprof).

## Wymagania
- Bazel 6/7+ z bzlmod
- Narzędzia kompilacji C (gcc/clang)

## Szybki start
```sh
# Zbuduj wszystko
bazel build //...

# Uruchom binarkę serwisu routera
bazel run //cmd/router -- -http :8080 -n 1000
# Metryki/diagnoza: http://localhost:8080/debug/vars
# Profilowanie:      http://localhost:8080/debug/pprof/

# Testy (z pokryciem)
bazel test //router:router_test --combined_report=lcov
```

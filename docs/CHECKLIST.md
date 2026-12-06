# Pre-PR Checklist

- [ ] **Branch and files:** Work on a branch named `feature/roleN-name`. Run `git status`, then `git add` only your own files. Never use `git add .`. Do not change `go.mod`. Do not upload files from the GitHub website.
- [ ] **Scoped formatting only:** Run `gofmt -l <your-changed-files>` on only the files you added or modified. Do not run `gofmt -w .` on the whole repository.
- [ ] **Static analysis:** Run `go vet ./...` and confirm there are zero warnings or errors.
- [ ] **Unit and package tests:** Run `go test ./...` and verify all tests pass locally. If Windows blocks it ("Application Control policy has blocked this file"), rely on the CI check on your Pull Request.
- [ ] **CI race detector:** CI runs `go test -race ./...` on Linux, so avoid shared mutable state and unsynchronized goroutine access.
- [ ] **Bad input never crashes:** If you changed the parser or a reader, run the fuzz test for 30 seconds, for example `go test ./internal/parser -run '^$' -fuzz FuzzParse -fuzztime 30s`. Other targets: `FuzzNewCSV` and `FuzzNewBinary` in `internal/reader`. If a crash is found, Go saves the input in `testdata/fuzz/`: fix the code and commit that file as a regression test.
- [ ] **Contract and error consistency:** Verify that exit codes and `error: ...` messages on `stderr` match `docs/contracts.md`, without breaking existing error messages.
- [ ] **Right folders:** Code goes in `internal/<package>` or `cmd/<tool>`, documents go in `docs/`.

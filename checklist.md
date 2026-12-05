# Pre-PR Checklist

- [ ] **Scoped formatting only:** Run `gofmt -l <your-changed-files>` on only the files you added or modified. Do not reformat unrelated files across the repository.
- [ ] **Static analysis:** Run `go vet ./...` and confirm there are zero warnings or errors.
- [ ] **Unit & package tests:** Run `go test ./...` and verify all tests pass locally.
- [ ] **CI race detector note:** Keep in mind that CI runs `go test -race ./...` on Linux, so avoid shared mutable state or unsynchronized goroutine access.
- [ ] **Contract & error consistency:** Verify exit codes and `error: ...` formatting on `stderr` match `docs/contracts.md` without breaking existing error messages.
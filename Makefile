GO ?= go
FUZZTIME ?= 30s
RAPID_CHECKS ?= 5000
MUTATE_MIN_SCORE ?= 90

.PHONY: test test-v1 test-v2 test-prptest test-alloc bench fuzz-v1 fuzz-v2 fuzz test-heavy mutate

test: test-v1 test-v2 test-prptest test-alloc

test-v1:
	$(GO) vet ./...
	$(GO) test -race -cover ./...

test-v2:
	cd v2 && $(GO) vet ./... && $(GO) test -race -cover ./...

test-prptest:
	cd v2/prptest && $(GO) vet ./... && $(GO) test -race ./...

test-alloc:
	cd v2 && $(GO) test -v -count=1 -run TestV2Allocs ./...

bench:
	cd v2 && $(GO) test -bench=. -benchmem -run=^$$ ./...

fuzz-v1:
	$(GO) test -fuzz=FuzzV1ListingProperties -fuzztime=$(FUZZTIME) .

fuzz-v2:
	cd v2 && $(GO) test -fuzz=FuzzV2ListingProperties -fuzztime=$(FUZZTIME) .

fuzz: fuzz-v1 fuzz-v2

test-heavy:
	cd v2/prptest && $(GO) test -v -race -count=1 -rapid.checks=$(RAPID_CHECKS) ./...

mutate:
	cd v2/prptest && $(GO) run ./cmd/mutate -dir .. -min-score $(MUTATE_MIN_SCORE)

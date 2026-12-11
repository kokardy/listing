package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type mutantStatus int

const (
	statusKilled mutantStatus = iota
	statusTimeout
	statusLived
	statusBuildErr
)

func (s mutantStatus) String() string {
	switch s {
	case statusKilled:
		return "KILLED"
	case statusTimeout:
		return "TIMEOUT"
	case statusLived:
		return "LIVED"
	case statusBuildErr:
		return "BUILD_ERR"
	default:
		return "UNKNOWN"
	}
}

type mutant struct {
	id          int
	file        string
	line        int
	col         int
	startOffset int
	endOffset   int
	replacement string
	desc        string
}

type mutantResult struct {
	m      mutant
	status mutantStatus
	dur    time.Duration
	output string
}

type sourceFile struct {
	name    string
	content []byte
}

func main() {
	defaultWorkers := runtime.NumCPU()
	if defaultWorkers > 4 {
		defaultWorkers = 4
	}
	if defaultWorkers < 1 {
		defaultWorkers = 1
	}

	dirFlag := flag.String("dir", "..", "target Go module directory to mutate")
	workersFlag := flag.Int("workers", defaultWorkers, "number of parallel test workers")
	timeoutFlag := flag.Duration("timeout", 5*time.Second, "per-mutant test timeout")
	minScoreFlag := flag.Float64("min-score", 90.0, "minimum mutation score percentage required")
	verboseFlag := flag.Bool("verbose", false, "print every mutant result")
	flag.Parse()

	targetDir, err := filepath.Abs(*dirFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mutate: resolve dir: %v\n", err)
		os.Exit(2)
	}
	workers := *workersFlag
	if workers < 1 {
		workers = 1
	}

	if err := runBaseline(targetDir, *timeoutFlag*2); err != nil {
		fmt.Fprintf(os.Stderr, "mutate: baseline test failed in %s:\n%v\n", targetDir, err)
		os.Exit(2)
	}

	sources, allFiles, err := loadModuleFiles(targetDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mutate: load files: %v\n", err)
		os.Exit(2)
	}

	mutants, err := collectMutants(sources)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mutate: collect mutants: %v\n", err)
		os.Exit(2)
	}
	if len(mutants) == 0 {
		fmt.Println("mutate: no mutants generated")
		return
	}

	fmt.Printf("mutate: %d mutants across %d file(s), running with %d worker(s)...\n",
		len(mutants), len(sources), workers)

	sourceByName := make(map[string][]byte, len(sources))
	for _, sf := range sources {
		sourceByName[sf.name] = sf.content
	}

	if workers > len(mutants) {
		workers = len(mutants)
	}

	results := make([]mutantResult, len(mutants))
	var nextIdx atomic.Int64
	var wg sync.WaitGroup
	var errMu sync.Mutex
	var workerErr error

	startAll := time.Now()
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tmpDir, err := prepareWorkspace(allFiles)
			if err != nil {
				errMu.Lock()
				if workerErr == nil {
					workerErr = err
				}
				errMu.Unlock()
				return
			}
			defer os.RemoveAll(tmpDir)

			for {
				idx := int(nextIdx.Add(1) - 1)
				if idx >= len(mutants) {
					return
				}
				m := mutants[idx]
				orig := sourceByName[m.file]
				res := executeMutant(tmpDir, m, orig, *timeoutFlag)
				results[idx] = res
			}
		}()
	}
	wg.Wait()

	if workerErr != nil {
		fmt.Fprintf(os.Stderr, "mutate: worker setup error: %v\n", workerErr)
		os.Exit(2)
	}

	var killed, timedOut, lived, buildErr int
	var livedList []mutantResult
	for _, r := range results {
		if *verboseFlag {
			fmt.Printf("[%s] #%d %s:%d:%d %s (%s)\n",
				r.status, r.m.id, r.m.file, r.m.line, r.m.col, r.m.desc, r.dur.Round(time.Millisecond))
		}
		switch r.status {
		case statusKilled:
			killed++
		case statusTimeout:
			timedOut++
		case statusLived:
			lived++
			livedList = append(livedList, r)
		case statusBuildErr:
			buildErr++
		}
	}

	effective := killed + timedOut + lived
	score := 100.0
	if effective > 0 {
		score = float64(killed+timedOut) * 100.0 / float64(effective)
	}

	fmt.Printf("\nMutation Summary (%s):\n", time.Since(startAll).Round(time.Millisecond))
	fmt.Printf("  Total: %d, Killed: %d, Timeout: %d, Lived: %d, BuildErr: %d\n",
		len(results), killed, timedOut, lived, buildErr)
	fmt.Printf("  Score: %.1f%% (min required: %.1f%%)\n", score, *minScoreFlag)

	if len(livedList) > 0 {
		fmt.Println("\nLived mutants:")
		for _, r := range livedList {
			fmt.Printf("  - %s:%d:%d: %s\n", r.m.file, r.m.line, r.m.col, r.m.desc)
		}
	}

	if score < *minScoreFlag {
		fmt.Fprintf(os.Stderr, "mutate: score %.1f%% is below minimum %.1f%%\n", score, *minScoreFlag)
		os.Exit(1)
	}
}

func runBaseline(targetDir string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "test", "-count=1", ".")
	cmd.Dir = targetDir
	cmd.WaitDelay = 2 * time.Second
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w\n%s", err, string(out))
	}
	return nil
}

func loadModuleFiles(targetDir string) ([]sourceFile, []sourceFile, error) {
	entries, err := os.ReadDir(targetDir)
	if err != nil {
		return nil, nil, err
	}

	var sources []sourceFile
	var allFiles []sourceFile
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if name != "go.mod" && name != "go.sum" && !strings.HasSuffix(name, ".go") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(targetDir, name))
		if err != nil {
			return nil, nil, err
		}
		sf := sourceFile{name: name, content: data}
		allFiles = append(allFiles, sf)
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
			sources = append(sources, sf)
		}
	}

	sort.Slice(sources, func(i, j int) bool {
		return sources[i].name < sources[j].name
	})
	return sources, allFiles, nil
}

func collectMutants(sources []sourceFile) ([]mutant, error) {
	fset := token.NewFileSet()
	var mutants []mutant
	id := 1

	for _, sf := range sources {
		fileAST, err := parser.ParseFile(fset, sf.name, sf.content, 0)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", sf.name, err)
		}
		tf := fset.File(fileAST.Pos())

		for _, decl := range fileAST.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				switch node := n.(type) {
				case *ast.BinaryExpr:
					ops := binaryReplacements(node.Op)
					if len(ops) == 0 {
						return true
					}
					pos := fset.Position(node.OpPos)
					offset := tf.Offset(node.OpPos)
					opLen := len(node.Op.String())
					for _, rep := range ops {
						mutants = append(mutants, mutant{
							id:          id,
							file:        sf.name,
							line:        pos.Line,
							col:         pos.Column,
							startOffset: offset,
							endOffset:   offset + opLen,
							replacement: " " + rep + " ",
							desc:        fmt.Sprintf("%s -> %s", node.Op.String(), rep),
						})
						id++
					}
				case *ast.IncDecStmt:
					var rep string
					switch node.Tok {
					case token.INC:
						rep = "--"
					case token.DEC:
						rep = "++"
					default:
						return true
					}
					pos := fset.Position(node.TokPos)
					offset := tf.Offset(node.TokPos)
					mutants = append(mutants, mutant{
						id:          id,
						file:        sf.name,
						line:        pos.Line,
						col:         pos.Column,
						startOffset: offset,
						endOffset:   offset + 2,
						replacement: rep,
						desc:        fmt.Sprintf("%s -> %s", node.Tok.String(), rep),
					})
					id++
				case *ast.UnaryExpr:
					if node.Op != token.NOT {
						return true
					}
					pos := fset.Position(node.OpPos)
					offset := tf.Offset(node.OpPos)
					mutants = append(mutants, mutant{
						id:          id,
						file:        sf.name,
						line:        pos.Line,
						col:         pos.Column,
						startOffset: offset,
						endOffset:   offset + 1,
						replacement: " ",
						desc:        "remove !",
					})
					id++
				}
				return true
			})
		}
	}

	return mutants, nil
}

func binaryReplacements(op token.Token) []string {
	switch op {
	case token.LSS: // <
		return []string{"<=", ">="}
	case token.LEQ: // <=
		return []string{"<", ">"}
	case token.GTR: // >
		return []string{">=", "<="}
	case token.GEQ: // >=
		return []string{">", "<"}
	case token.EQL: // ==
		return []string{"!="}
	case token.NEQ: // !=
		return []string{"=="}
	case token.LAND: // &&
		return []string{"||"}
	case token.LOR: // ||
		return []string{"&&"}
	case token.ADD: // +
		return []string{"-"}
	case token.SUB: // -
		return []string{"+"}
	default:
		return nil
	}
}

func prepareWorkspace(files []sourceFile) (string, error) {
	tmpDir, err := os.MkdirTemp("", "listing-mutate-*")
	if err != nil {
		return "", err
	}
	for _, f := range files {
		dst := filepath.Join(tmpDir, f.name)
		if err := os.WriteFile(dst, f.content, 0o600); err != nil {
			_ = os.RemoveAll(tmpDir)
			return "", err
		}
	}
	return tmpDir, nil
}

func applyMutant(orig []byte, m mutant) []byte {
	var buf bytes.Buffer
	buf.Grow(len(orig) + len(m.replacement))
	buf.Write(orig[:m.startOffset])
	buf.WriteString(m.replacement)
	buf.Write(orig[m.endOffset:])
	return buf.Bytes()
}

func executeMutant(tmpDir string, m mutant, orig []byte, timeout time.Duration) mutantResult {
	targetPath := filepath.Join(tmpDir, m.file)
	mutated := applyMutant(orig, m)
	if err := os.WriteFile(targetPath, mutated, 0o600); err != nil {
		return mutantResult{m: m, status: statusBuildErr, output: err.Error()}
	}
	defer func() {
		_ = os.WriteFile(targetPath, orig, 0o600)
	}()

	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "go", "test", "-count=1", "-timeout="+timeout.String(), ".")
	cmd.Dir = tmpDir
	cmd.WaitDelay = 2 * time.Second

	var outBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = io.MultiWriter(&outBuf)

	err := cmd.Run()
	dur := time.Since(start)
	outStr := outBuf.String()

	if errors.Is(ctx.Err(), context.DeadlineExceeded) || strings.Contains(outStr, "panic: test timed out") {
		return mutantResult{m: m, status: statusTimeout, dur: dur, output: outStr}
	}
	if err == nil {
		return mutantResult{m: m, status: statusLived, dur: dur, output: outStr}
	}
	if isBuildFailure(outStr) {
		return mutantResult{m: m, status: statusBuildErr, dur: dur, output: outStr}
	}
	return mutantResult{m: m, status: statusKilled, dur: dur, output: outStr}
}

func isBuildFailure(out string) bool {
	markers := []string{
		"[build failed]",
		"cannot use ",
		"mismatched types",
		"invalid operation:",
		"syntax error:",
		"non-boolean condition",
		"is not a type",
	}
	for _, marker := range markers {
		if strings.Contains(out, marker) {
			return true
		}
	}
	return false
}

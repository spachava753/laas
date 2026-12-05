# The census of vego (post-F42 and F43)

The output of `vegocensus summary` on the census files of the run recorded in vego/ROADMAP.md, "What stops vego on real code" (2026-12-05, after F42 and F43). The corpora: laas, without its vego package, whose functions are counted not loaded; the trial at 7746bd0 without findings/; the standard library of go1.27.3 without cmd, runtime, internal, vendor, syscall, unsafe, and text/template; and the 33 modules of vego/census.list. The last section weighs each module equally and leaves laas out, as the orchestrator ruled.

A function that gets through met no refusal of vego on the weakest contract, `// @Ensures True`; it is not verified. The census ran as a project that declares `sizes` and `inputs` in its trust file, and proved nothing.

## Corpus laas

- functions with a body: 2160, of which not loaded: 1810
- get through: 186 (8.6%), of which 0 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 1, with 5 statements not entered
- reach what only a declaration of the trust file allows: 23
- assume a callee, method, or function type of the module with the weakest contract: 231

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `package:not-loaded` | 1810 | 0 | 1810 | 1810 |  |
| `no-entry:std` | 85 | 38 | 71 | 0 | `os.Stat` (8, 0); `(*sync.Cond).Broadcast` (6, 1); `(*go/token.FileSet).Position` (5, 0) |
| `recursion:through-method` | 26 | 10 | 20 | 0 | `(github.com/spachava753/laas/vego/internal/logic.Env).Qualified` (23, 7); `(github.com/spachava753/laas/vego/internal/logic.Env).Path` (4, 0); `(github.com/spachava753/laas/vego/internal/logic.Typer).PathType` (3, 0) |
| `recursion:through-call` | 25 | 2 | 7 | 0 | `(*sync/atomic.Pointer[T]).CompareAndSwap` (9, 0); `(*sync/atomic.Pointer[T]).Load` (8, 1); `(*sync.Cond).Broadcast` (7, 0) |
| `error:unknown-origin` | 23 | 4 | 5 | 0 | `formatted` (13, 3); `errors.Is` (7, 0); `Error called` (4, 1) |
| `recursion:through-value` | 14 | 2 | 6 | 0 | `paused` (7, 0); `compare` (2, 2); `match` (2, 0) |
| `type:map-key` | 14 | 2 | 11 | 0 | `map[*github.com/spachava753/laas/cmd/vegocensus.fn]float64` (9, 2); `map[*github.com/spachava753/laas/vego/internal/logic.Term]int` (1, 0); `map[[32]byte]bool` (1, 0) |
| `assign:target` | 13 | 0 | 2 | 0 |  |
| `func-value:no-contract` | 12 | 1 | 1 | 0 | `func(*golang.org/x/tools/go/analysis.Pass) (any, error)` (3, 0); `func()` (2, 1); `func() int64` (1, 0) |
| `handover:unknown-code` | 12 | 0 | 1 | 0 |  |
| `append:in-expression` | 11 | 0 | 2 | 0 |  |
| `expr:index` | 11 | 0 | 2 | 0 | `map[*go/ast.Ident]go/types.Object` (3, 0); `map[*github.com/spachava753/laas/vego/internal/logic.Term]int` (2, 0); `map[*go/ast.SelectorExpr]*go/types.Selection` (2, 0) |
| `channel:use` | 10 | 0 | 1 | 0 | `<-chan struct{}` (8, 0); `<-chan time.Time` (3, 0); `chan struct{}` (3, 0) |
| `dyntype:assert` | 8 | 0 | 3 | 0 |  |
| `global:read` | 7 | 0 | 4 | 0 |  |
| `iface-method:no-contract` | 6 | 0 | 0 | 0 | `(io/fs.FileInfo).ModTime` (3, 0); `(io/fs.FileInfo).Mode` (3, 0); `(io/fs.FileInfo).Size` (3, 0) |
| `no-entry:other` | 6 | 0 | 2 | 0 | `(*golang.org/x/tools/go/analysis.Pass).ReportRangef` (4, 0); `github.com/fzipp/gocyclo.Complexity` (1, 0); `golang.org/x/tools/go/analysis/checker.Analyze` (1, 0) |
| `convert:to-error` | 5 | 0 | 0 | 0 |  |
| `format:runs-code` | 5 | 2 | 2 | 0 |  |
| `generic:method-call` | 5 | 0 | 1 | 0 |  |
| `select:statement` | 5 | 0 | 1 | 0 |  |
| `generic:type-args` | 4 | 1 | 3 | 0 |  |
| `recover:call` | 4 | 1 | 1 | 0 |  |
| `type:array-elem` | 4 | 1 | 1 | 0 | `numbers: [2]float64` (2, 0); `numbers: [2]int` (2, 1) |
| `address-of:other` | 3 | 0 | 0 | 0 | `cache` (1, 0); `internal` (1, 0); `none` (1, 0) |
| `assign:multi-value` | 3 | 0 | 2 | 0 |  |
| `contract:unusable` | 3 | 1 | 3 | 0 |  |
| `dyntype:errors-as` | 3 | 0 | 1 | 0 |  |
| `generic:called` | 3 | 0 | 1 | 0 | `github.com/spachava753/laas/evals/golang-docs.sortedKeys` (3, 0) |
| `json:decode` | 3 | 2 | 2 | 0 |  |
| `stmt:range-other` | 3 | 0 | 0 | 0 | `map[string][2]float64` (2, 0); `map[*go/ast.Ident]go/types.Object` (1, 0) |
| `call:builtin` | 2 | 0 | 0 | 0 | `close` (2, 0) |
| `call:initialiser-only` | 2 | 0 | 0 | 0 |  |
| `generic:iterator` | 2 | 0 | 0 | 0 |  |
| `goroutine:go` | 2 | 0 | 0 | 0 |  |
| `json:encode` | 2 | 0 | 2 | 0 |  |
| `json:form` | 2 | 0 | 0 | 0 |  |
| `stmt:expression` | 2 | 0 | 0 | 0 |  |
| `type:array` | 2 | 2 | 2 | 0 | `strings: [5]string` (1, 1); `strings: [6]string` (1, 1) |
| `closure:recursive` | 1 | 0 | 1 | 0 |  |
| `convert:iface-no-contract` | 1 | 0 | 0 | 0 | `(go/types.Object).Exported` (1, 0) |
| `convert:value` | 1 | 1 | 1 | 0 | `[]rune to string` (1, 0); `string to []rune` (1, 0) |
| `func-literal:signature` | 1 | 0 | 1 | 0 |  |
| `func-value:calls-values` | 1 | 0 | 0 | 0 |  |
| `generic:declared` | 1 | 0 | 1 | 1 |  |
| `no-entry:impossible` | 1 | 0 | 0 | 0 | `io.Copy` (1, 0) |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `package` | 1810 | 0 | 1810 | 1810 |  |
| `no-entry` | 85 | 40 | 73 | 0 |  |
| `recursion` | 56 | 17 | 33 | 0 |  |
| `error` | 23 | 4 | 5 | 0 |  |
| `type` | 17 | 6 | 14 | 0 |  |
| `generic` | 14 | 1 | 6 | 1 |  |
| `assign` | 13 | 1 | 4 | 0 |  |
| `func-value` | 13 | 1 | 1 | 0 |  |
| `handover` | 12 | 0 | 1 | 0 |  |
| `append` | 11 | 0 | 2 | 0 |  |
| `dyntype` | 11 | 0 | 4 | 0 |  |
| `expr` | 11 | 0 | 2 | 0 |  |
| `channel` | 10 | 0 | 1 | 0 |  |
| `convert` | 7 | 1 | 1 | 0 |  |
| `global` | 7 | 0 | 4 | 0 |  |
| `iface-method` | 6 | 0 | 0 | 0 |  |
| `json` | 6 | 2 | 4 | 0 |  |
| `format` | 5 | 2 | 2 | 0 |  |
| `select` | 5 | 0 | 1 | 0 |  |
| `stmt` | 5 | 0 | 0 | 0 |  |
| `call` | 4 | 0 | 0 | 0 |  |
| `recover` | 4 | 1 | 1 | 0 |  |
| `address-of` | 3 | 0 | 0 | 0 |  |
| `contract` | 3 | 1 | 3 | 0 |  |
| `goroutine` | 2 | 0 | 0 | 0 |  |
| `closure` | 1 | 0 | 1 | 0 |  |
| `func-literal` | 1 | 0 | 1 | 0 |  |

### Greedy order of classes

Get through with nothing fixed: 186.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 38 | 224 |
| 2 | `recursion:through-method` | 10 | 234 |
| 3 | `error:unknown-origin` | 9 | 243 |
| 4 | `func-value:no-contract` | 4 | 247 |
| 5 | `type:map-key` | 5 | 252 |
| 6 | `recursion:through-value` | 4 | 256 |
| 7 | `recursion:through-call` | 5 | 261 |
| 8 | `global:read` | 5 | 266 |
| 9 | `append:in-expression` | 4 | 270 |
| 10 | `expr:index` | 4 | 274 |
| 11 | `assign:target` | 4 | 278 |
| 12 | `handover:unknown-code` | 4 | 282 |
| 13 | `dyntype:assert` | 7 | 289 |
| 14 | `contract:unusable` | 3 | 292 |
| 15 | `format:runs-code` | 3 | 295 |
| 16 | `generic:type-args` | 3 | 298 |
| 17 | `no-entry:other` | 3 | 301 |
| 18 | `iface-method:no-contract` | 3 | 304 |
| 19 | `recover:call` | 3 | 307 |
| 20 | `assign:multi-value` | 2 | 309 |

### Greedy order of groups

Get through with nothing fixed: 186.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 40 | 226 |
| 2 | `recursion` | 19 | 245 |
| 3 | `error` | 9 | 254 |
| 4 | `type` | 9 | 263 |
| 5 | `func-value` | 5 | 268 |
| 6 | `global` | 5 | 273 |
| 7 | `append` | 4 | 277 |
| 8 | `expr` | 4 | 281 |
| 9 | `assign` | 6 | 287 |
| 10 | `generic` | 4 | 291 |
| 11 | `handover` | 5 | 296 |
| 12 | `dyntype` | 9 | 305 |
| 13 | `json` | 5 | 310 |
| 14 | `format` | 4 | 314 |
| 15 | `iface-method` | 5 | 319 |
| 16 | `address-of` | 3 | 322 |
| 17 | `call` | 3 | 325 |
| 18 | `contract` | 3 | 328 |
| 19 | `convert` | 3 | 331 |
| 20 | `channel` | 3 | 334 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 186.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 40 | 226 |
| 2 | `recursion:through-method` | 10 | 236 |
| 3 | `error:unknown-origin` | 9 | 245 |
| 4 | `func-value:no-contract` | 4 | 249 |
| 5 | `type:map-key` | 5 | 254 |
| 6 | `recursion:through-value` | 4 | 258 |
| 7 | `recursion:through-call` | 6 | 264 |
| 8 | `global:read` | 5 | 269 |
| 9 | `append:in-expression` | 4 | 273 |
| 10 | `handover:unknown-code` | 5 | 278 |
| 11 | `dyntype:assert` | 7 | 285 |
| 12 | `expr:index` | 4 | 289 |
| 13 | `assign:target` | 4 | 293 |
| 14 | `type:array-elem` | 4 | 297 |
| 15 | `contract:unusable` | 3 | 300 |
| 16 | `format:runs-code` | 3 | 303 |
| 17 | `generic:type-args` | 3 | 306 |
| 18 | `iface-method:no-contract` | 3 | 309 |
| 19 | `json:decode` | 3 | 312 |
| 20 | `recover:call` | 3 | 315 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 186.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 40 | 226 |
| 2 | `recursion` | 19 | 245 |
| 3 | `error` | 9 | 254 |
| 4 | `type` | 9 | 263 |
| 5 | `func-value` | 5 | 268 |
| 6 | `global` | 5 | 273 |
| 7 | `generic` | 5 | 278 |
| 8 | `json` | 5 | 283 |
| 9 | `append` | 5 | 288 |
| 10 | `handover` | 6 | 294 |
| 11 | `dyntype` | 9 | 303 |
| 12 | `expr` | 4 | 307 |
| 13 | `assign` | 8 | 315 |
| 14 | `convert` | 4 | 319 |
| 15 | `format` | 4 | 323 |
| 16 | `iface-method` | 5 | 328 |
| 17 | `call` | 3 | 331 |
| 18 | `channel` | 3 | 334 |
| 19 | `contract` | 3 | 337 |
| 20 | `recover` | 3 | 340 |

### Callees without an entry

| callee | class | functions stopped | stopped alone |
| --- | --- | --- | --- |
| `os.Stat` | `no-entry:std` | 8 | 0 |
| `(*sync.Cond).Broadcast` | `no-entry:std` | 6 | 1 |
| `(*go/token.FileSet).Position` | `no-entry:std` | 5 | 0 |
| `os.Lstat` | `no-entry:std` | 5 | 1 |
| `(*golang.org/x/tools/go/analysis.Pass).ReportRangef` | `no-entry:other` | 4 | 0 |
| `(*os/exec.Cmd).Run` | `no-entry:std` | 4 | 0 |
| `(*sync/atomic.Bool).Load` | `no-entry:std` | 4 | 0 |
| `os.MkdirTemp` | `no-entry:std` | 4 | 0 |
| `os.RemoveAll` | `no-entry:std` | 4 | 0 |
| `os/exec.CommandContext` | `no-entry:std` | 4 | 0 |
| `path/filepath.FromSlash` | `no-entry:std` | 4 | 1 |
| `(*bytes.Reader).Read` | `no-entry:std` | 3 | 0 |
| `(*flag.FlagSet).Parse` | `no-entry:std` | 3 | 0 |
| `(*flag.FlagSet).String` | `no-entry:std` | 3 | 0 |
| `(*math/big.Int).Int64` | `no-entry:std` | 3 | 0 |
| `(*math/big.Int).IsInt64` | `no-entry:std` | 3 | 0 |
| `(*math/big.Int).String` | `no-entry:std` | 3 | 2 |
| `(*os.Process).Kill` | `no-entry:std` | 3 | 0 |
| `(*os/exec.Cmd).Output` | `no-entry:std` | 3 | 0 |
| `(*sync/atomic.Bool).Store` | `no-entry:std` | 3 | 0 |
| `bytes.NewReader` | `no-entry:std` | 3 | 0 |
| `flag.NewFlagSet` | `no-entry:std` | 3 | 0 |
| `go/ast.Inspect` | `no-entry:std` | 3 | 0 |
| `os/exec.Command` | `no-entry:std` | 3 | 0 |
| `os/exec.LookPath` | `no-entry:std` | 3 | 0 |
| `path/filepath.Abs` | `no-entry:std` | 3 | 0 |
| `path/filepath.WalkDir` | `no-entry:std` | 3 | 1 |
| `(*bufio.Scanner).Buffer` | `no-entry:std` | 2 | 1 |
| `(*compress/gzip.Reader).Read` | `no-entry:std` | 2 | 0 |
| `(*flag.FlagSet).Args` | `no-entry:std` | 2 | 0 |
| `(*flag.FlagSet).IntVar` | `no-entry:std` | 2 | 0 |
| `(*go/ast.CommentGroup).Text` | `no-entry:std` | 2 | 0 |
| `(*go/ast.File).Pos` | `no-entry:std` | 2 | 0 |
| `(*go/types.Package).Path` | `no-entry:std` | 2 | 0 |
| `(*go/types.Selection).Obj` | `no-entry:std` | 2 | 0 |
| `(*go/types.object).Name` | `no-entry:std` | 2 | 0 |
| `(*go/types.object).Type` | `no-entry:std` | 2 | 0 |
| `(*math/big.Int).SetString` | `no-entry:std` | 2 | 0 |
| `(*net/http.Client).Do` | `no-entry:std` | 2 | 0 |
| `(*os.File).Name` | `no-entry:std` | 2 | 0 |
| `(*sync/atomic.Int64).Load` | `no-entry:std` | 2 | 1 |
| `(*time.Timer).Stop` | `no-entry:std` | 2 | 0 |
| `compress/gzip.NewReader` | `no-entry:std` | 2 | 0 |
| `crypto/sha256.New` | `no-entry:std` | 2 | 0 |
| `go/ast.Unparen` | `no-entry:std` | 2 | 0 |
| `go/parser.ParseFile` | `no-entry:std` | 2 | 0 |
| `go/token.NewFileSet` | `no-entry:std` | 2 | 0 |
| `math/big.NewInt` | `no-entry:std` | 2 | 1 |
| `net/http.NewRequestWithContext` | `no-entry:std` | 2 | 0 |
| `os.Chtimes` | `no-entry:std` | 2 | 0 |

## Corpus trial

- functions with a body: 191, of which not loaded: 37
- get through: 127 (66.5%), of which 1 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 1, with 5 statements not entered
- reach what only a declaration of the trust file allows: 7
- assume a callee, method, or function type of the module with the weakest contract: 0

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `package:not-loaded` | 37 | 0 | 37 | 37 |  |
| `no-entry:std` | 9 | 1 | 5 | 0 | `flag.Parse` (2, 0); `(*bufio.Scanner).Buffer` (1, 0); `(*encoding/json.Decoder).DisallowUnknownFields` (1, 0) |
| `iface-method:no-contract` | 8 | 6 | 6 | 0 | `(sort.Interface).Len` (5, 2); `(sort.Interface).Swap` (4, 0); `(sort.Interface).Less` (2, 0) |
| `error:unknown-origin` | 7 | 1 | 1 | 0 | `formatted` (6, 1); `Error called` (1, 0) |
| `func-value:calls-values` | 3 | 3 | 3 | 0 |  |
| `global:read` | 3 | 0 | 0 | 0 |  |
| `no-entry:other` | 3 | 0 | 1 | 0 | `(*github.com/modelcontextprotocol/go-sdk/mcp.Server).Run` (1, 0); `github.com/modelcontextprotocol/go-sdk/mcp.AddTool` (1, 0); `github.com/modelcontextprotocol/go-sdk/mcp.NewServer` (1, 0) |
| `recursion:through-method` | 3 | 3 | 3 | 0 | `(io.Writer).Write` (2, 2); `(io.Reader).Read` (1, 1) |
| `json:encode` | 2 | 0 | 2 | 0 |  |
| `json:form` | 2 | 0 | 1 | 0 |  |
| `append:in-expression` | 1 | 0 | 0 | 0 |  |
| `call:initialiser-only` | 1 | 0 | 0 | 0 |  |
| `convert:iface-foreign-impl` | 1 | 0 | 0 | 0 |  |
| `format:runs-code` | 1 | 0 | 0 | 0 |  |
| `func-value:no-contract` | 1 | 0 | 0 | 0 | `func(*golang.org/x/tools/go/analysis.Pass) (any, error)` (1, 0) |
| `generic:called` | 1 | 0 | 0 | 0 |  |
| `generic:declared` | 1 | 0 | 1 | 1 |  |
| `generic:iterator` | 1 | 0 | 0 | 0 |  |
| `global:type` | 1 | 0 | 1 | 0 |  |
| `handover:apart` | 1 | 0 | 0 | 0 |  |
| `handover:unknown-code` | 1 | 0 | 1 | 0 |  |
| `json:decode` | 1 | 1 | 1 | 0 |  |
| `scoped:kept` | 1 | 0 | 1 | 0 |  |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `package` | 37 | 0 | 37 | 37 |  |
| `no-entry` | 9 | 1 | 6 | 0 |  |
| `iface-method` | 8 | 6 | 6 | 0 |  |
| `error` | 7 | 1 | 1 | 0 |  |
| `func-value` | 4 | 3 | 3 | 0 |  |
| `global` | 4 | 0 | 1 | 0 |  |
| `json` | 4 | 1 | 4 | 0 |  |
| `generic` | 3 | 0 | 1 | 1 |  |
| `recursion` | 3 | 3 | 3 | 0 |  |
| `handover` | 2 | 0 | 1 | 0 |  |
| `append` | 1 | 0 | 0 | 0 |  |
| `call` | 1 | 0 | 0 | 0 |  |
| `convert` | 1 | 0 | 0 | 0 |  |
| `format` | 1 | 0 | 0 | 0 |  |
| `scoped` | 1 | 0 | 1 | 0 |  |

### Greedy order of classes

Get through with nothing fixed: 127.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `iface-method:no-contract` | 6 | 133 |
| 2 | `func-value:calls-values` | 3 | 136 |
| 3 | `recursion:through-method` | 3 | 139 |
| 4 | `error:unknown-origin` | 1 | 140 |
| 5 | `no-entry:std` | 2 | 142 |
| 6 | `global:read` | 1 | 143 |
| 7 | `handover:unknown-code` | 1 | 144 |
| 8 | `json:decode` | 1 | 145 |
| 9 | `json:form` | 1 | 146 |

### Greedy order of groups

Get through with nothing fixed: 127.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `iface-method` | 6 | 133 |
| 2 | `func-value` | 3 | 136 |
| 3 | `recursion` | 3 | 139 |
| 4 | `error` | 1 | 140 |
| 5 | `no-entry` | 2 | 142 |
| 6 | `global` | 2 | 144 |
| 7 | `handover` | 2 | 146 |
| 8 | `json` | 2 | 148 |
| 9 | `generic` | 2 | 150 |
| 10 | `append` | 1 | 151 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 127.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `iface-method:no-contract` | 6 | 133 |
| 2 | `func-value:calls-values` | 3 | 136 |
| 3 | `recursion:through-method` | 3 | 139 |
| 4 | `error:unknown-origin` | 1 | 140 |
| 5 | `no-entry:std` | 2 | 142 |
| 6 | `global:read` | 1 | 143 |
| 7 | `func-value:no-contract` | 1 | 144 |
| 8 | `generic:iterator` | 1 | 145 |
| 9 | `handover:unknown-code` | 1 | 146 |
| 10 | `json:decode` | 1 | 147 |
| 11 | `json:form` | 1 | 148 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 127.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `iface-method` | 6 | 133 |
| 2 | `func-value` | 3 | 136 |
| 3 | `recursion` | 3 | 139 |
| 4 | `error` | 1 | 140 |
| 5 | `no-entry` | 2 | 142 |
| 6 | `global` | 2 | 144 |
| 7 | `handover` | 2 | 146 |
| 8 | `json` | 2 | 148 |
| 9 | `generic` | 2 | 150 |
| 10 | `append` | 1 | 151 |

### Callees without an entry

| callee | class | functions stopped | stopped alone |
| --- | --- | --- | --- |
| `flag.Parse` | `no-entry:std` | 2 | 0 |
| `(*github.com/modelcontextprotocol/go-sdk/mcp.Server).Run` | `no-entry:other` | 1 | 0 |
| `github.com/modelcontextprotocol/go-sdk/mcp.AddTool` | `no-entry:other` | 1 | 0 |
| `github.com/modelcontextprotocol/go-sdk/mcp.NewServer` | `no-entry:other` | 1 | 0 |
| `github.com/modelcontextprotocol/go-sdk/mcp.NewStreamableHTTPHandler` | `no-entry:other` | 1 | 0 |
| `github.com/spachava753/laas/vego.RefuseCachedRuns` | `no-entry:other` | 1 | 0 |
| `github.com/spachava753/laas/vego.TrustReport` | `no-entry:other` | 1 | 0 |
| `golang.org/x/tools/go/analysis/checker.Analyze` | `no-entry:other` | 1 | 0 |
| `golang.org/x/tools/go/analysis/multichecker.Main` | `no-entry:other` | 1 | 0 |
| `golang.org/x/tools/go/packages.Load` | `no-entry:other` | 1 | 0 |
| `golang.org/x/tools/go/packages.PrintErrors` | `no-entry:other` | 1 | 0 |
| `(*bufio.Scanner).Buffer` | `no-entry:std` | 1 | 0 |
| `(*encoding/json.Decoder).DisallowUnknownFields` | `no-entry:std` | 1 | 0 |
| `(*flag.FlagSet).Output` | `no-entry:std` | 1 | 0 |
| `(*flag.FlagSet).Set` | `no-entry:std` | 1 | 0 |
| `(*go/ast.CommentGroup).Pos` | `no-entry:std` | 1 | 0 |
| `(*go/ast.FuncDecl).End` | `no-entry:std` | 1 | 0 |
| `(*go/ast.FuncDecl).Pos` | `no-entry:std` | 1 | 0 |
| `(*go/token.FileSet).Position` | `no-entry:std` | 1 | 0 |
| `(*go/types.Package).Path` | `no-entry:std` | 1 | 0 |
| `(*net/http.ServeMux).HandleFunc` | `no-entry:std` | 1 | 0 |
| `(reflect.Value).Interface` | `no-entry:std` | 1 | 0 |
| `context.Background` | `no-entry:std` | 1 | 0 |
| `flag.Args` | `no-entry:std` | 1 | 0 |
| `flag.PrintDefaults` | `no-entry:std` | 1 | 0 |
| `flag.Var` | `no-entry:std` | 1 | 0 |
| `go/parser.ParseFile` | `no-entry:std` | 1 | 0 |
| `go/token.NewFileSet` | `no-entry:std` | 1 | 0 |
| `net/http.ListenAndServe` | `no-entry:std` | 1 | 0 |
| `os.Stat` | `no-entry:std` | 1 | 0 |
| `path/filepath.WalkDir` | `no-entry:std` | 1 | 1 |
| `reflect.Zero` | `no-entry:std` | 1 | 0 |

### Refusals made only when a proof fails

A census proves nothing, so it makes these wherever they are reached; the prover would often prove what they ask.

| class | functions met in | the only thing met | top details |
| --- | --- | --- | --- |
| `handover:apart-unproved` | 1 | 1 |  |

## Corpus std

- functions with a body: 10825, of which not loaded: 116
- get through: 4575 (42.3%), of which 0 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 267, with 2921 statements not entered
- reach what only a declaration of the trust file allows: 51
- assume a callee, method, or function type of the module with the weakest contract: 7208

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion:through-call` | 2757 | 1065 | 1793 | 58 | `(*sync.Pool).Get` (173, 37); `(*sync.Pool).Put` (169, 81); `(*sync.Once).Do` (140, 45) |
| `recursion:through-method` | 1966 | 644 | 1070 | 42 | `(io.Writer).Write` (178, 58); `(go/ast.Node).Pos` (143, 32); `(io.Reader).Read` (105, 47) |
| `func-value:calls-values` | 797 | 184 | 329 | 21 |  |
| `global:read` | 675 | 130 | 368 | 20 |  |
| `recursion:through-value` | 569 | 149 | 263 | 11 | `fn` (94, 28); `f` (74, 35); `state` (20, 4) |
| `type:uintptr` | 388 | 84 | 273 | 11 | `uintptr` (168, 35); `reflect.flag` (134, 36); `syscall.Errno` (115, 9) |
| `dyntype:assert` | 355 | 37 | 164 | 8 |  |
| `func-value:no-contract` | 335 | 54 | 120 | 15 | `func()` (50, 3); `encoding/json/v2.marshaler` (18, 0); `encoding/json/v2.unmarshaler` (17, 0) |
| `assign:target` | 301 | 75 | 141 | 6 |  |
| `convert:to-error` | 274 | 34 | 59 | 9 |  |
| `type:unsafe-pointer` | 201 | 15 | 106 | 8 | `unsafe.Pointer` (201, 15) |
| `error:unknown-origin` | 184 | 22 | 30 | 9 | `formatted` (86, 6); `Error called` (73, 15); `errors.Is` (19, 0) |
| `convert:value` | 182 | 6 | 6 | 7 | `uintptr to int` (20, 0); `unsafe.Pointer to *internal/unsafeheader.Slice` (17, 0); `unsafe.Pointer to *reflect.structType` (15, 0) |
| `generic:called` | 165 | 36 | 79 | 6 | `os.doInRoot` (15, 0); `reflect.TypeAssert` (14, 0); `encoding/json/internal/jsonwire.NewInvalidCharacterError` (11, 0) |
| `generic:declared` | 163 | 0 | 163 | 163 |  |
| `global:followed-code` | 156 | 1 | 5 | 7 |  |
| `channel:use` | 147 | 16 | 61 | 4 | `<-chan struct{}` (56, 0); `chan struct{}` (45, 2); `chan bool` (20, 1) |
| `dyntype:switch` | 141 | 20 | 57 | 2 |  |
| `call:builtin` | 136 | 42 | 51 | 1 | `clear` (37, 13); `imag` (29, 0); `real` (28, 0) |
| `error:sentinel` | 135 | 16 | 68 | 5 |  |
| `convert:iface-no-contract` | 127 | 19 | 45 | 1 | `(text/template/parse.Node).Position` (23, 11); `(go/types.Object).Exported` (20, 1); `(sync.Locker).Lock` (12, 0) |
| `type:array-in-struct` | 119 | 56 | 104 | 3 | `numbers: *image/jpeg.decoder` (30, 14); `numbers: *compress/flate.huffmanEncoder` (26, 12); `numbers: *image/jpeg.encoder` (13, 6) |
| `package:not-loaded` | 116 | 0 | 116 | 116 |  |
| `type:map-key` | 116 | 16 | 64 | 3 | `go/ast.CommentMap` (6, 0); `map[*crypto/x509.policyGraphNode]bool` (5, 0); `map[*encoding/gob.typeInfo]bool` (5, 0) |
| `handover:unknown-code` | 111 | 17 | 27 | 5 |  |
| `recursion:through-format` | 110 | 22 | 36 | 5 | `fmt.Errorf` (70, 3); `fmt.Sprintf` (24, 8); `log.Printf` (11, 7) |
| `expr:index` | 99 | 3 | 17 | 3 | `[128]byte` (9, 0); `[1]uintptr` (6, 0); `[50]uintptr` (6, 0) |
| `address-of:global` | 85 | 0 | 0 | 0 | `handlers` (4, 0); `lookupCache` (4, 0); `mimeTypes` (4, 0) |
| `recursion:through-trusted` | 82 | 21 | 39 | 7 |  |
| `format:runs-code` | 74 | 15 | 20 | 2 |  |
| `generic:method-call` | 65 | 24 | 39 | 1 |  |
| `type:array` | 65 | 12 | 22 | 0 | `numbers: [1]uintptr` (6, 0); `numbers: [50]uintptr` (6, 0); `structs: [16]unicode/utf8.acceptRange` (6, 4) |
| `select:statement` | 62 | 3 | 16 | 2 |  |
| `global:assign` | 55 | 8 | 23 | 0 |  |
| `expr:value-shape` | 54 | 9 | 38 | 2 |  |
| `type:complex` | 52 | 8 | 38 | 3 | `complex128` (52, 8); `complex64` (1, 0) |
| `goroutine:go` | 51 | 2 | 4 | 2 |  |
| `append:in-expression` | 43 | 15 | 28 | 2 |  |
| `contract:unusable` | 43 | 4 | 14 | 2 |  |
| `format:slice-pack` | 40 | 11 | 32 | 0 |  |
| `pointer:to-array` | 37 | 7 | 21 | 0 | `numbers: *hash/crc32.Table` (4, 0); `numbers: [6]float64` (4, 0); `arrays: *hash/crc32.slicing8Table` (3, 0) |
| `assign:multi-value` | 36 | 1 | 21 | 0 |  |
| `generic:type-args` | 36 | 8 | 14 | 0 |  |
| `pointer:to-non-struct` | 36 | 2 | 9 | 2 | `*unsafe.Pointer` (13, 0); `*uintptr` (10, 0); `*encoding/json/v2.seenPointers` (7, 0) |
| `limit:paths` | 35 | 0 | 2 | 35 |  |
| `recover:call` | 35 | 10 | 16 | 0 |  |
| `stmt:goto` | 34 | 3 | 12 | 10 |  |
| `convert:iface-by-contract` | 32 | 0 | 6 | 2 |  |
| `func-value:trusted-callee` | 32 | 0 | 7 | 2 |  |
| `scoped:kept` | 31 | 1 | 25 | 3 |  |
| `convert:iface-states` | 30 | 4 | 7 | 0 |  |
| `copy:elements` | 29 | 6 | 10 | 2 |  |
| `convert:multi-value` | 28 | 1 | 6 | 1 |  |
| `generic:iterator` | 27 | 8 | 10 | 1 |  |
| `scoped:written` | 27 | 0 | 22 | 2 |  |
| `stmt:expression` | 25 | 0 | 8 | 1 |  |
| `func-literal:signature` | 22 | 0 | 22 | 1 |  |
| `convert:unplaced` | 20 | 0 | 0 | 0 |  |
| `stmt:range-other` | 19 | 0 | 2 | 0 | `map[*crypto/x509.policyGraphNode]bool` (3, 0); `go/ast.CommentMap` (2, 0); `map[*text/template/parse.ActionNode][]string` (2, 0) |
| `func-value:made-from` | 14 | 0 | 6 | 0 |  |
| `call:multi-value-args` | 13 | 4 | 8 | 0 |  |
| `convert:iface-wraps-writer` | 13 | 0 | 1 | 2 |  |
| `scoped:hidden` | 12 | 2 | 12 | 1 |  |
| `func-value:method-expr` | 11 | 1 | 5 | 2 |  |
| `type:iface-literal` | 11 | 2 | 5 | 0 | `net.Error` (10, 2); `testing.fuzzCrashError` (1, 0) |
| `defer:in-loop` | 8 | 1 | 2 | 0 |  |
| `func-literal:captures` | 8 | 6 | 7 | 0 |  |
| `global:type` | 8 | 1 | 5 | 0 |  |
| `limit:internal` | 8 | 0 | 7 | 8 |  |
| `type:array-elem` | 8 | 1 | 3 | 0 | `numbers: [2]uint64` (4, 0); `numbers: [2]uint16` (1, 1); `numbers: [32]byte` (1, 0) |
| `iface-method:form` | 7 | 2 | 7 | 0 |  |
| `json:form` | 7 | 3 | 6 | 0 |  |
| `limit:facts` | 7 | 0 | 0 | 7 |  |
| `copy:value-with-state` | 6 | 1 | 6 | 0 |  |
| `exit:context` | 6 | 0 | 0 | 0 |  |
| `operator:nil-compare` | 6 | 0 | 0 | 0 | `*crypto/mldsa.PrivateKey` (2, 0); `<-chan struct{}` (2, 0); `<-chan time.Time` (1, 0) |
| `convert:iface-array` | 5 | 0 | 0 | 1 | `numbers: [1]unsafe.Pointer` (1, 0); `numbers: [4]byte` (1, 0); `numbers: reflect.layoutType` (1, 0) |
| `defer:form` | 5 | 0 | 1 | 0 |  |
| `stmt:range-form` | 5 | 2 | 3 | 0 |  |
| `address-of:field` | 3 | 0 | 0 | 0 | `funcLookupCache.m` (1, 0); `nssConfig.mu` (1, 0); `vars.keysMu` (1, 0) |
| `func-value:method-value` | 3 | 0 | 1 | 0 |  |
| `json:encode` | 3 | 0 | 2 | 0 |  |
| `closure:recursive` | 2 | 0 | 2 | 0 |  |
| `json:decode` | 2 | 2 | 2 | 0 |  |
| `limit:attempts` | 2 | 0 | 0 | 2 |  |
| `limit:formula` | 2 | 0 | 0 | 2 |  |
| `annotation:unreadable` | 1 | 0 | 0 | 1 |  |
| `call:form` | 1 | 0 | 0 | 0 |  |
| `call:initialiser-only` | 1 | 0 | 0 | 0 |  |
| `func-literal:value` | 1 | 0 | 0 | 0 |  |
| `handover:footprint` | 1 | 0 | 0 | 0 |  |
| `handover:sort` | 1 | 0 | 0 | 0 |  |
| `operator:pointer` | 1 | 0 | 1 | 0 |  |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion` | 4245 | 2251 | 3201 | 70 |  |
| `func-value` | 1075 | 250 | 468 | 30 |  |
| `global` | 839 | 151 | 401 | 26 |  |
| `type` | 802 | 211 | 615 | 16 |  |
| `convert` | 664 | 67 | 130 | 20 |  |
| `dyntype` | 456 | 57 | 221 | 10 |  |
| `generic` | 446 | 76 | 305 | 171 |  |
| `assign` | 313 | 83 | 162 | 6 |  |
| `error` | 299 | 39 | 98 | 12 |  |
| `expr` | 152 | 12 | 55 | 5 |  |
| `call` | 151 | 46 | 59 | 1 |  |
| `channel` | 147 | 16 | 61 | 4 |  |
| `package` | 116 | 0 | 116 | 116 |  |
| `format` | 114 | 26 | 52 | 2 |  |
| `handover` | 113 | 17 | 27 | 5 |  |
| `address-of` | 86 | 0 | 0 | 0 |  |
| `stmt` | 83 | 5 | 25 | 11 |  |
| `pointer` | 73 | 9 | 30 | 2 |  |
| `select` | 62 | 3 | 16 | 2 |  |
| `scoped` | 61 | 3 | 59 | 4 |  |
| `limit` | 53 | 0 | 9 | 53 |  |
| `goroutine` | 51 | 2 | 4 | 2 |  |
| `append` | 43 | 15 | 28 | 2 |  |
| `contract` | 43 | 4 | 14 | 2 |  |
| `copy` | 35 | 7 | 16 | 2 |  |
| `recover` | 35 | 10 | 16 | 0 |  |
| `func-literal` | 31 | 6 | 29 | 1 |  |
| `json` | 12 | 5 | 10 | 0 |  |
| `defer` | 11 | 1 | 3 | 0 |  |
| `iface-method` | 7 | 2 | 7 | 0 |  |
| `operator` | 7 | 0 | 1 | 0 |  |
| `exit` | 6 | 0 | 0 | 0 |  |
| `closure` | 2 | 0 | 2 | 0 |  |
| `annotation` | 1 | 0 | 0 | 1 |  |

### Greedy order of classes

Get through with nothing fixed: 4575.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1065 | 5640 |
| 2 | `recursion:through-method` | 861 | 6501 |
| 3 | `func-value:calls-values` | 370 | 6871 |
| 4 | `global:read` | 275 | 7146 |
| 5 | `recursion:through-value` | 287 | 7433 |
| 6 | `func-value:no-contract` | 146 | 7579 |
| 7 | `dyntype:assert` | 138 | 7717 |
| 8 | `type:uintptr` | 136 | 7853 |
| 9 | `convert:to-error` | 159 | 8012 |
| 10 | `assign:target` | 135 | 8147 |
| 11 | `generic:called` | 109 | 8256 |
| 12 | `convert:iface-no-contract` | 87 | 8343 |
| 13 | `error:sentinel` | 85 | 8428 |
| 14 | `error:unknown-origin` | 87 | 8515 |
| 15 | `dyntype:switch` | 80 | 8595 |
| 16 | `global:followed-code` | 85 | 8680 |
| 17 | `call:builtin` | 75 | 8755 |
| 18 | `type:array-in-struct` | 78 | 8833 |
| 19 | `recursion:through-format` | 68 | 8901 |
| 20 | `recursion:through-trusted` | 59 | 8960 |

### Greedy order of groups

Get through with nothing fixed: 4575.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2251 | 6826 |
| 2 | `func-value` | 553 | 7379 |
| 3 | `global` | 409 | 7788 |
| 4 | `type` | 325 | 8113 |
| 5 | `convert` | 424 | 8537 |
| 6 | `dyntype` | 259 | 8796 |
| 7 | `error` | 205 | 9001 |
| 8 | `generic` | 213 | 9214 |
| 9 | `assign` | 222 | 9436 |
| 10 | `call` | 129 | 9565 |
| 11 | `expr` | 107 | 9672 |
| 12 | `format` | 96 | 9768 |
| 13 | `address-of` | 77 | 9845 |
| 14 | `handover` | 76 | 9921 |
| 15 | `pointer` | 68 | 9989 |
| 16 | `channel` | 47 | 10036 |
| 17 | `stmt` | 59 | 10095 |
| 18 | `scoped` | 42 | 10137 |
| 19 | `select` | 41 | 10178 |
| 20 | `goroutine` | 43 | 10221 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 4575.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1065 | 5640 |
| 2 | `recursion:through-method` | 861 | 6501 |
| 3 | `func-value:calls-values` | 370 | 6871 |
| 4 | `global:read` | 275 | 7146 |
| 5 | `recursion:through-value` | 287 | 7433 |
| 6 | `func-value:no-contract` | 146 | 7579 |
| 7 | `dyntype:assert` | 138 | 7717 |
| 8 | `type:uintptr` | 136 | 7853 |
| 9 | `convert:to-error` | 159 | 8012 |
| 10 | `assign:target` | 135 | 8147 |
| 11 | `generic:called` | 109 | 8256 |
| 12 | `convert:iface-no-contract` | 87 | 8343 |
| 13 | `error:sentinel` | 85 | 8428 |
| 14 | `error:unknown-origin` | 87 | 8515 |
| 15 | `dyntype:switch` | 80 | 8595 |
| 16 | `global:followed-code` | 86 | 8681 |
| 17 | `call:builtin` | 75 | 8756 |
| 18 | `type:array-in-struct` | 78 | 8834 |
| 19 | `recursion:through-format` | 68 | 8902 |
| 20 | `recursion:through-trusted` | 59 | 8961 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 4575.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2251 | 6826 |
| 2 | `func-value` | 553 | 7379 |
| 3 | `global` | 409 | 7788 |
| 4 | `type` | 330 | 8118 |
| 5 | `convert` | 425 | 8543 |
| 6 | `dyntype` | 261 | 8804 |
| 7 | `error` | 205 | 9009 |
| 8 | `generic` | 215 | 9224 |
| 9 | `assign` | 223 | 9447 |
| 10 | `call` | 129 | 9576 |
| 11 | `expr` | 111 | 9687 |
| 12 | `format` | 97 | 9784 |
| 13 | `address-of` | 77 | 9861 |
| 14 | `handover` | 76 | 9937 |
| 15 | `pointer` | 68 | 10005 |
| 16 | `channel` | 48 | 10053 |
| 17 | `scoped` | 42 | 10095 |
| 18 | `stmt` | 42 | 10137 |
| 19 | `select` | 41 | 10178 |
| 20 | `goroutine` | 43 | 10221 |

### Callees without an entry

| callee | class | functions stopped | stopped alone |
| --- | --- | --- | --- |

### Refusals made only when a proof fails

A census proves nothing, so it makes these wherever they are reached; the prover would often prove what they ask.

| class | functions met in | the only thing met | top details |
| --- | --- | --- | --- |
| `error:compare-unproved` | 39 | 0 |  |
| `format:length-unknown` | 2 | 0 |  |

### Panics of the verifier (limit:internal)

- `compress/flate.(*fastEncL1).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x121e5a0?, 0x12f28d7cba00}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL2).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x121e5a0?, 0x12f28d7e0f40}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL3).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x121e5a0?, 0x12f28d7fbd80}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL4).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x121e5a0?, 0x12f28d91a500}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL5).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x121e5a0?, 0x12f28d935480}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL6).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x121e5a0?, 0x12f28d939780}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `crypto/tls.(*permanentError).Unwrap`: internal error: e.err at /home/spachava/.local/share/mise/installs/go/1.27.3/src/crypto/tls/conn.go:192:52 is checked as a conversion to error, which the list of conversions does not have there; at (*fnVerifier).evalConverted < (*fnVerifier).evalAs < (*fnVerifier).returnStmt < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).verify
- `os.Getwd`: runtime error: slice bounds out of range [58:57]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1

Functions of generated files, left out of every count above: 802.

## Corpus modules

- functions with a body: 5015, of which not loaded: 0
- get through: 2458 (49.0%), of which 2 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 181, with 1314 statements not entered
- reach what only a declaration of the trust file allows: 56
- assume a callee, method, or function type of the module with the weakest contract: 2756

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry:std` | 822 | 252 | 545 | 18 | `reflect.ValueOf` (89, 0); `(reflect.Value).Type` (85, 0); `(reflect.Value).Kind` (69, 1) |
| `recursion:through-call` | 581 | 146 | 263 | 11 | `fmt.Errorf` (86, 4); `reflect.ValueOf` (49, 10); `github.com/modelcontextprotocol/go-sdk/internal/json.Unmarshal` (43, 11) |
| `recursion:through-method` | 311 | 55 | 109 | 10 | `(github.com/go-sql-driver/mysql.Logger).Print` (53, 16); `(io.Closer).Close` (32, 2); `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (26, 1) |
| `recursion:through-value` | 300 | 141 | 211 | 2 | `cb` (62, 54); `ErrorHandler` (44, 22); `tree.Comparator` (31, 24) |
| `func-value:calls-values` | 254 | 65 | 116 | 8 |  |
| `error:unknown-origin` | 221 | 13 | 28 | 7 | `formatted` (177, 8); `Error called` (27, 4); `errors.Is` (20, 0) |
| `iface-method:no-contract` | 198 | 28 | 65 | 9 | `(reflect.Type).Kind` (71, 9); `(reflect.Type).Elem` (56, 0); `(reflect.Type).Field` (18, 0) |
| `global:read` | 189 | 40 | 77 | 8 |  |
| `format:runs-code` | 181 | 71 | 81 | 4 |  |
| `func-value:no-contract` | 157 | 22 | 54 | 8 | `func()` (15, 1); `func() *github.com/dlclark/regexp2/syntax.CharSet` (10, 9); `context.CancelCauseFunc` (7, 0) |
| `generic:declared` | 150 | 0 | 150 | 150 |  |
| `recursion:through-format` | 120 | 30 | 63 | 4 | `fmt.Errorf` (68, 14); `fmt.Sprintf` (54, 15); `fmt.Fprintf` (3, 0) |
| `channel:use` | 115 | 19 | 42 | 1 | `chan struct{}` (48, 2); `<-chan struct{}` (40, 3); `<-chan time.Time` (10, 0) |
| `assign:target` | 111 | 24 | 43 | 3 |  |
| `handover:unknown-code` | 97 | 26 | 37 | 4 |  |
| `generic:called` | 96 | 30 | 55 | 2 | `github.com/modelcontextprotocol/go-sdk/mcp.orZero` (23, 0); `github.com/modelcontextprotocol/go-sdk/mcp.handleSend` (19, 0); `github.com/modelcontextprotocol/go-sdk/mcp.AddTool` (17, 1) |
| `convert:iface-no-contract` | 82 | 6 | 55 | 1 | `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (50, 0); `(net/http.Handler).ServeHTTP` (5, 0); `(context.Context).Deadline` (3, 1) |
| `type:map-key` | 66 | 18 | 37 | 1 | `map[interface{}]interface{}` (9, 7); `map[*github.com/modelcontextprotocol/go-sdk/mcp.ServerSession]github.com/modelcontextprotocol/go-sdk/jsonrpc.ID` (8, 0); `map[interface{}]struct{}` (8, 6) |
| `convert:to-error` | 63 | 19 | 23 | 1 |  |
| `dyntype:assert` | 62 | 4 | 29 | 2 |  |
| `json:encode` | 59 | 26 | 38 | 1 |  |
| `scoped:kept` | 57 | 1 | 54 | 1 |  |
| `convert:value` | 47 | 29 | 37 | 1 | `[]rune to string` (30, 17); `string to []rune` (15, 8); `unsafe.Pointer to *string` (3, 0) |
| `select:statement` | 47 | 0 | 17 | 0 |  |
| `error:sentinel` | 42 | 9 | 21 | 2 |  |
| `json:decode` | 38 | 8 | 26 | 0 |  |
| `goroutine:go` | 37 | 1 | 2 | 0 |  |
| `no-entry:other` | 36 | 6 | 16 | 0 | `(*golang.org/x/oauth2.Config).Exchange` (7, 0); `(*golang.org/x/oauth2.Token).Extra` (6, 1); `golang.org/x/oauth2.SetAuthURLParam` (6, 1) |
| `address-of:other` | 35 | 0 | 0 | 0 | `elements` (12, 0); `claims` (2, 0); `mbe` (2, 0) |
| `expr:index` | 35 | 5 | 11 | 1 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (9, 2); `[6]byte` (4, 0); `map[reflect.Type]bool` (4, 0) |
| `call:multi-value-args` | 30 | 28 | 30 | 0 |  |
| `assign:multi-value` | 28 | 7 | 12 | 1 |  |
| `generic:method-call` | 27 | 2 | 7 | 0 |  |
| `convert:multi-value` | 26 | 0 | 8 | 1 |  |
| `copy:elements` | 25 | 15 | 20 | 0 |  |
| `stmt:range-other` | 25 | 5 | 13 | 1 | `map[interface{}]struct{}` (9, 3); `map[interface{}]interface{}` (3, 2); `map[float64]string` (2, 0) |
| `call:builtin` | 24 | 4 | 5 | 1 | `close` (19, 3); `copy` (4, 1); `imag` (1, 0) |
| `convert:unplaced` | 24 | 0 | 0 | 0 |  |
| `dyntype:switch` | 24 | 0 | 5 | 1 |  |
| `json:form` | 21 | 0 | 3 | 0 |  |
| `append:in-expression` | 20 | 6 | 7 | 0 |  |
| `format:slice-pack` | 19 | 10 | 13 | 0 |  |
| `func-literal:signature` | 19 | 0 | 19 | 2 |  |
| `generic:type-args` | 18 | 1 | 6 | 0 |  |
| `global:assign` | 17 | 1 | 9 | 1 |  |
| `expr:value-shape` | 16 | 6 | 7 | 0 |  |
| `func-value:made-from` | 13 | 2 | 2 | 1 |  |
| `generic:iterator` | 12 | 1 | 5 | 1 |  |
| `global:type` | 12 | 0 | 4 | 0 |  |
| `limit:paths` | 12 | 0 | 1 | 12 |  |
| `call:initialiser-only` | 11 | 5 | 6 | 0 |  |
| `convert:iface-foreign-impl` | 11 | 0 | 0 | 2 |  |
| `stmt:expression` | 11 | 0 | 2 | 0 |  |
| `stmt:goto` | 10 | 3 | 8 | 4 |  |
| `type:uintptr` | 10 | 1 | 4 | 0 | `uintptr` (10, 1); `syscall.Errno` (1, 0) |
| `pointer:to-non-struct` | 9 | 1 | 7 | 1 | `*github.com/google/go-cmp/cmp.pointerReferences` (8, 1); `*uintptr` (1, 0) |
| `func-literal:value` | 8 | 1 | 8 | 0 |  |
| `no-entry:impossible` | 8 | 0 | 4 | 1 | `io.Copy` (6, 0); `(*bytes.Buffer).ReadFrom` (1, 0); `io.CopyN` (1, 0) |
| `recover:call` | 8 | 0 | 2 | 1 |  |
| `type:array` | 8 | 7 | 7 | 0 | `arrays: [6][2]float64` (3, 2); `arrays: [3][3]float64` (1, 0); `references, N > 8: [25]reflect.Type` (1, 1) |
| `expr:other` | 7 | 0 | 5 | 0 |  |
| `type:unsafe-pointer` | 7 | 1 | 5 | 0 | `unsafe.Pointer` (7, 1) |
| `address-of:global` | 6 | 0 | 0 | 0 | `upgrader` (5, 0); `fieldCache` (1, 0) |
| `convert:iface-states` | 5 | 0 | 0 | 0 |  |
| `iface-method:no-contract-other` | 5 | 0 | 2 | 0 | `(golang.org/x/oauth2.TokenSource).Token` (4, 0); `(github.com/go-jose/go-jose/v4.Signer).Sign` (1, 0) |
| `convert:iface-optional` | 4 | 0 | 0 | 1 |  |
| `defer:in-loop` | 4 | 1 | 1 | 0 |  |
| `func-value:method-value` | 4 | 0 | 0 | 0 |  |
| `scoped:written` | 4 | 0 | 4 | 1 |  |
| `type:complex` | 4 | 0 | 0 | 1 | `complex128` (4, 0) |
| `type:iface-literal` | 4 | 1 | 1 | 2 | `net.Error` (2, 1); `github.com/modelcontextprotocol/go-sdk/mcp.binder[*github.com/modelcontextprotocol/go-sdk/mcp.ClientSession, *github.com/modelcontextprotocol/go-sdk/mcp.clientSessionState]` (1, 0); `github.com/modelcontextprotocol/go-sdk/mcp.binder[*github.com/modelcontextprotocol/go-sdk/mcp.ServerSession, *github.com/modelcontextprotocol/go-sdk/mcp.ServerSessionState]` (1, 0) |
| `convert:iface-array` | 3 | 0 | 0 | 0 | `numbers: [5]byte` (1, 0); `numbers: github.com/google/uuid.UUID` (1, 0); `structs: github.com/google/go-cmp/cmp.trunkReferences` (1, 0) |
| `defer:form` | 3 | 0 | 0 | 0 |  |
| `global:followed-code` | 3 | 0 | 0 | 0 |  |
| `operator:nil-compare` | 3 | 0 | 0 | 0 | `<-chan struct{}` (2, 0); `chan struct{}` (1, 0) |
| `stmt:range-form` | 3 | 2 | 2 | 0 |  |
| `type:array-elem` | 3 | 1 | 1 | 0 | `numbers: github.com/google/uuid.UUID` (1, 1); `numbers: github.com/lucasb-eyer/go-colorful.edgeIdxs` (1, 0); `structs: [2]github.com/google/go-cmp/cmp/internal/value.Pointer` (1, 0) |
| `closure:recursive` | 2 | 0 | 2 | 0 |  |
| `contract:unusable` | 2 | 0 | 0 | 0 |  |
| `convert:iface-wraps-writer` | 2 | 0 | 0 | 1 |  |
| `func-literal:captures` | 2 | 0 | 0 | 0 |  |
| `generic:as-value` | 2 | 0 | 0 | 0 |  |
| `handover:footprint` | 2 | 0 | 0 | 0 |  |
| `handover:sort` | 2 | 0 | 0 | 0 |  |
| `iface-method:form` | 2 | 1 | 1 | 0 |  |
| `limit:internal` | 2 | 0 | 0 | 2 |  |
| `annotation:unreadable` | 1 | 1 | 1 | 0 |  |
| `assign:in-place` | 1 | 0 | 0 | 0 |  |
| `copy:value-with-state` | 1 | 1 | 1 | 0 |  |
| `dyntype:errors-as` | 1 | 0 | 0 | 0 |  |
| `exit:context` | 1 | 1 | 1 | 0 |  |
| `limit:attempts` | 1 | 0 | 0 | 1 |  |
| `pointer:to-array` | 1 | 0 | 0 | 0 | `numbers: *github.com/google/uuid.UUID` (1, 0) |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion` | 1115 | 408 | 646 | 15 |  |
| `no-entry` | 845 | 259 | 565 | 18 |  |
| `func-value` | 393 | 94 | 172 | 13 |  |
| `generic` | 291 | 42 | 223 | 153 |  |
| `error` | 254 | 22 | 49 | 8 |  |
| `convert` | 239 | 58 | 123 | 7 |  |
| `global` | 207 | 48 | 90 | 8 |  |
| `iface-method` | 204 | 29 | 68 | 9 |  |
| `format` | 200 | 81 | 94 | 4 |  |
| `assign` | 127 | 33 | 55 | 4 |  |
| `channel` | 115 | 19 | 42 | 1 |  |
| `json` | 107 | 39 | 67 | 1 |  |
| `handover` | 101 | 26 | 37 | 4 |  |
| `type` | 98 | 29 | 55 | 4 |  |
| `dyntype` | 81 | 4 | 34 | 3 |  |
| `call` | 65 | 37 | 41 | 1 |  |
| `scoped` | 59 | 1 | 58 | 2 |  |
| `expr` | 55 | 11 | 23 | 1 |  |
| `stmt` | 49 | 10 | 25 | 5 |  |
| `select` | 47 | 0 | 17 | 0 |  |
| `address-of` | 41 | 0 | 0 | 0 |  |
| `goroutine` | 37 | 1 | 2 | 0 |  |
| `func-literal` | 29 | 1 | 27 | 2 |  |
| `copy` | 26 | 16 | 21 | 0 |  |
| `append` | 20 | 6 | 7 | 0 |  |
| `limit` | 15 | 0 | 1 | 15 |  |
| `pointer` | 10 | 1 | 7 | 1 |  |
| `recover` | 8 | 0 | 2 | 1 |  |
| `defer` | 7 | 1 | 1 | 0 |  |
| `operator` | 3 | 0 | 0 | 0 |  |
| `closure` | 2 | 0 | 2 | 0 |  |
| `contract` | 2 | 0 | 0 | 0 |  |
| `annotation` | 1 | 1 | 1 | 0 |  |
| `exit` | 1 | 1 | 1 | 0 |  |

### Greedy order of classes

Get through with nothing fixed: 2458.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 252 | 2710 |
| 2 | `recursion:through-call` | 192 | 2902 |
| 3 | `recursion:through-value` | 158 | 3060 |
| 4 | `recursion:through-method` | 92 | 3152 |
| 5 | `func-value:calls-values` | 105 | 3257 |
| 6 | `format:runs-code` | 88 | 3345 |
| 7 | `iface-method:no-contract` | 90 | 3435 |
| 8 | `global:read` | 88 | 3523 |
| 9 | `recursion:through-format` | 90 | 3613 |
| 10 | `error:unknown-origin` | 74 | 3687 |
| 11 | `convert:iface-no-contract` | 63 | 3750 |
| 12 | `generic:called` | 53 | 3803 |
| 13 | `func-value:no-contract` | 54 | 3857 |
| 14 | `handover:unknown-code` | 52 | 3909 |
| 15 | `assign:target` | 47 | 3956 |
| 16 | `convert:to-error` | 40 | 3996 |
| 17 | `json:encode` | 41 | 4037 |
| 18 | `convert:value` | 38 | 4075 |
| 19 | `scoped:kept` | 35 | 4110 |
| 20 | `channel:use` | 35 | 4145 |

### Greedy order of groups

Get through with nothing fixed: 2458.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 408 | 2866 |
| 2 | `no-entry` | 337 | 3203 |
| 3 | `func-value` | 189 | 3392 |
| 4 | `convert` | 144 | 3536 |
| 5 | `format` | 114 | 3650 |
| 6 | `iface-method` | 106 | 3756 |
| 7 | `global` | 118 | 3874 |
| 8 | `error` | 131 | 4005 |
| 9 | `generic` | 95 | 4100 |
| 10 | `json` | 68 | 4168 |
| 11 | `handover` | 63 | 4231 |
| 12 | `assign` | 64 | 4295 |
| 13 | `dyntype` | 60 | 4355 |
| 14 | `type` | 57 | 4412 |
| 15 | `call` | 54 | 4466 |
| 16 | `expr` | 46 | 4512 |
| 17 | `channel` | 39 | 4551 |
| 18 | `scoped` | 44 | 4595 |
| 19 | `address-of` | 34 | 4629 |
| 20 | `stmt` | 34 | 4663 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 2469.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 252 | 2721 |
| 2 | `recursion:through-call` | 195 | 2916 |
| 3 | `recursion:through-value` | 158 | 3074 |
| 4 | `recursion:through-method` | 92 | 3166 |
| 5 | `func-value:calls-values` | 106 | 3272 |
| 6 | `format:runs-code` | 89 | 3361 |
| 7 | `iface-method:no-contract` | 91 | 3452 |
| 8 | `global:read` | 90 | 3542 |
| 9 | `recursion:through-format` | 90 | 3632 |
| 10 | `error:unknown-origin` | 89 | 3721 |
| 11 | `convert:iface-no-contract` | 63 | 3784 |
| 12 | `generic:called` | 56 | 3840 |
| 13 | `func-value:no-contract` | 55 | 3895 |
| 14 | `handover:unknown-code` | 55 | 3950 |
| 15 | `assign:target` | 47 | 3997 |
| 16 | `json:encode` | 42 | 4039 |
| 17 | `convert:to-error` | 44 | 4083 |
| 18 | `convert:value` | 38 | 4121 |
| 19 | `scoped:kept` | 35 | 4156 |
| 20 | `channel:use` | 35 | 4191 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 2469.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 411 | 2880 |
| 2 | `no-entry` | 331 | 3211 |
| 3 | `func-value` | 192 | 3403 |
| 4 | `convert` | 144 | 3547 |
| 5 | `format` | 115 | 3662 |
| 6 | `error` | 109 | 3771 |
| 7 | `global` | 121 | 3892 |
| 8 | `iface-method` | 127 | 4019 |
| 9 | `generic` | 96 | 4115 |
| 10 | `json` | 92 | 4207 |
| 11 | `assign` | 66 | 4273 |
| 12 | `handover` | 68 | 4341 |
| 13 | `dyntype` | 62 | 4403 |
| 14 | `type` | 65 | 4468 |
| 15 | `call` | 56 | 4524 |
| 16 | `expr` | 41 | 4565 |
| 17 | `channel` | 39 | 4604 |
| 18 | `scoped` | 44 | 4648 |
| 19 | `select` | 34 | 4682 |
| 20 | `func-literal` | 26 | 4708 |

### Callees without an entry

| callee | class | functions stopped | stopped alone |
| --- | --- | --- | --- |
| `reflect.ValueOf` | `no-entry:std` | 89 | 0 |
| `(reflect.Value).Type` | `no-entry:std` | 85 | 0 |
| `(reflect.Value).Kind` | `no-entry:std` | 69 | 1 |
| `(reflect.Value).Interface` | `no-entry:std` | 57 | 0 |
| `(reflect.Value).Elem` | `no-entry:std` | 45 | 0 |
| `(reflect.Value).Len` | `no-entry:std` | 44 | 0 |
| `(reflect.Value).IsNil` | `no-entry:std` | 42 | 0 |
| `(reflect.Value).Set` | `no-entry:std` | 41 | 1 |
| `context.Background` | `no-entry:std` | 41 | 0 |
| `(reflect.Value).IsValid` | `no-entry:std` | 36 | 1 |
| `(reflect.Value).Index` | `no-entry:std` | 30 | 0 |
| `flag.Parse` | `no-entry:std` | 28 | 1 |
| `net/url.Parse` | `no-entry:std` | 25 | 6 |
| `reflect.Indirect` | `no-entry:std` | 25 | 0 |
| `reflect.New` | `no-entry:std` | 24 | 0 |
| `reflect.TypeOf` | `no-entry:std` | 24 | 3 |
| `(reflect.Value).String` | `no-entry:std` | 23 | 0 |
| `(reflect.Value).Bool` | `no-entry:std` | 20 | 0 |
| `(*sync/atomic.Bool).Load` | `no-entry:std` | 15 | 1 |
| `(*encoding/base64.Encoding).EncodeToString` | `no-entry:std` | 14 | 3 |
| `(*log/slog.Logger).Error` | `no-entry:std` | 14 | 0 |
| `(*net/http.Request).Context` | `no-entry:std` | 14 | 0 |
| `(*net/url.URL).String` | `no-entry:std` | 14 | 0 |
| `(reflect.Value).Int` | `no-entry:std` | 14 | 0 |
| `(reflect.Value).MapIndex` | `no-entry:std` | 14 | 0 |
| `context.WithValue` | `no-entry:std` | 14 | 2 |
| `errors.Join` | `no-entry:std` | 14 | 1 |
| `(reflect.Value).Field` | `no-entry:std` | 13 | 0 |
| `strconv.ParseFloat` | `no-entry:std` | 13 | 4 |
| `(reflect.Value).Float` | `no-entry:std` | 12 | 0 |
| `strings.ContainsRune` | `no-entry:std` | 12 | 9 |
| `(*log/slog.Logger).Info` | `no-entry:std` | 11 | 1 |
| `(*strings.Replacer).Replace` | `no-entry:std` | 11 | 2 |
| `(reflect.Value).FieldByIndex` | `no-entry:std` | 11 | 0 |
| `context.WithTimeout` | `no-entry:std` | 11 | 0 |
| `unicode.ToLower` | `no-entry:std` | 11 | 11 |
| `(reflect.Value).MapKeys` | `no-entry:std` | 10 | 0 |
| `(reflect.Value).Uint` | `no-entry:std` | 10 | 0 |
| `flag.Args` | `no-entry:std` | 10 | 0 |
| `strconv.FormatFloat` | `no-entry:std` | 10 | 3 |
| `(*bytes.Reader).Read` | `no-entry:std` | 9 | 0 |
| `(*net/http.Client).Do` | `no-entry:std` | 9 | 0 |
| `(reflect.Value).CanSet` | `no-entry:std` | 9 | 0 |
| `(reflect.Value).SetMapIndex` | `no-entry:std` | 9 | 0 |
| `bytes.NewReader` | `no-entry:std` | 9 | 0 |
| `io.ReadFull` | `no-entry:std` | 9 | 2 |
| `net/http.ListenAndServe` | `no-entry:std` | 9 | 0 |
| `reflect.MakeSlice` | `no-entry:std` | 9 | 0 |
| `(*strings.Reader).Read` | `no-entry:std` | 8 | 0 |
| `(crypto.Hash).Available` | `no-entry:std` | 8 | 0 |

### Refusals made only when a proof fails

A census proves nothing, so it makes these wherever they are reached; the prover would often prove what they ask.

| class | functions met in | the only thing met | top details |
| --- | --- | --- | --- |
| `error:compare-unproved` | 3 | 0 |  |
| `format:length-unknown` | 1 | 1 |  |
| `global:unreliable` | 2 | 1 |  |

### Panics of the verifier (limit:internal)

- `github.com/coder/acp-go-sdk/example/gemini.main`: runtime error: slice bounds out of range [984:983]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/modelcontextprotocol/go-sdk/mcp.(*streamableServerConn).Write`: runtime error: slice bounds out of range [:-1]; at (*fnVerifier).rangeStmt.func8() < (*fnVerifier).unsupported < (*fnVerifier).branch < (*fnVerifier).appendTo < (*fnVerifier).assign < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt

Functions of generated files, left out of every count above: 4853.

### Modules of modules

| module | functions | get through | not looked at in full | first three classes (functions stopped) |
| --- | --- | --- | --- | --- |
| `github.com/BurntSushi/toml` | 271 | 108 | 4 | `no-entry:std` (70), `recursion:through-format` (61), `recursion:through-call` (44) |
| `github.com/Masterminds/semver/v3` | 61 | 53 | 0 | `no-entry:std` (4), `call:initialiser-only` (2), `format:runs-code` (1) |
| `github.com/anmitsu/go-shlex` | 11 | 5 | 0 | `no-entry:std` (3), `recursion:through-call` (2), `func-value:calls-values` (1) |
| `github.com/aymanbagabas/go-udiff` | 79 | 55 | 4 | `generic:called` (8), `recursion:through-value` (5), `no-entry:std` (4) |
| `github.com/buger/jsonparser` | 137 | 67 | 0 | `recursion:through-value` (62), `convert:value` (4), `func-value:no-contract` (4) |
| `github.com/coder/acp-go-sdk` | 151 | 61 | 3 | `no-entry:std` (32), `convert:to-error` (19), `format:runs-code` (19) |
| `github.com/coreos/go-oidc/v3` | 59 | 14 | 0 | `no-entry:std` (22), `error:unknown-origin` (12), `no-entry:other` (10) |
| `github.com/dlclark/regexp2` | 300 | 236 | 2 | `no-entry:std` (24), `convert:value` (12), `global:read` (12) |
| `github.com/dustin/go-humanize` | 36 | 19 | 0 | `no-entry:std` (14), `stmt:range-other` (2), `call:initialiser-only` (1) |
| `github.com/emirpasic/gods` | 739 | 532 | 0 | `recursion:through-call` (45), `recursion:through-value` (44), `format:runs-code` (37) |
| `github.com/fatih/structtag` | 16 | 16 | 0 |  |
| `github.com/felixge/httpsnoop` | 18 | 11 | 0 | `scoped:kept` (3), `format:slice-pack` (2), `recursion:through-value` (2) |
| `github.com/fzipp/gocyclo` | 29 | 15 | 0 | `no-entry:std` (8), `recursion:through-call` (6), `format:runs-code` (3) |
| `github.com/go-openapi/jsonpointer` | 39 | 14 | 0 | `no-entry:std` (16), `recursion:through-call` (12), `recursion:through-value` (5) |
| `github.com/go-sql-driver/mysql` | 192 | 66 | 4 | `no-entry:std` (62), `recursion:through-method` (61), `global:read` (18) |
| `github.com/golang-jwt/jwt/v5` | 124 | 61 | 1 | `no-entry:std` (30), `func-value:calls-values` (11), `iface-method:no-contract` (9) |
| `github.com/google/go-cmp` | 339 | 194 | 4 | `no-entry:std` (57), `recursion:through-call` (53), `iface-method:no-contract` (40) |
| `github.com/google/jsonschema-go` | 65 | 12 | 7 | `no-entry:std` (33), `recursion:through-call` (17), `expr:index` (10) |
| `github.com/google/shlex` | 10 | 7 | 0 | `convert:value` (1), `copy:value-with-state` (1), `no-entry:std` (1) |
| `github.com/google/uuid` | 71 | 33 | 0 | `no-entry:std` (17), `recursion:through-call` (17), `global:read` (10) |
| `github.com/gorilla/websocket` | 132 | 35 | 3 | `no-entry:std` (43), `recursion:through-call` (36), `recursion:through-method` (28) |
| `github.com/hashicorp/go-version` | 53 | 47 | 0 | `call:initialiser-only` (3), `call:multi-value-args` (1), `copy:elements` (1) |
| `github.com/hashicorp/golang-lru/v2` | 77 | 0 | 77 | `generic:declared` (77) |
| `github.com/hashicorp/hcl` | 181 | 111 | 0 | `no-entry:std` (30), `recursion:through-call` (22), `format:runs-code` (16) |
| `github.com/jpillora/backoff` | 5 | 1 | 0 | `no-entry:std` (4) |
| `github.com/kevinburke/ssh_config` | 80 | 53 | 1 | `channel:use` (4), `func-value:calls-values` (4), `global:read` (4) |
| `github.com/kisielk/errcheck` | 48 | 11 | 0 | `no-entry:std` (27), `recursion:through-call` (14), `global:read` (5) |
| `github.com/lucasb-eyer/go-colorful` | 169 | 106 | 1 | `call:multi-value-args` (21), `no-entry:std` (20), `assign:target` (10) |
| `github.com/magiconair/properties` | 141 | 40 | 0 | `recursion:through-value` (45), `no-entry:std` (24), `global:read` (17) |
| `github.com/mitchellh/mapstructure` | 42 | 2 | 1 | `no-entry:std` (33), `recursion:through-call` (23), `iface-method:no-contract` (21) |
| `github.com/modelcontextprotocol/go-sdk` | 955 | 283 | 65 | `recursion:through-call` (210), `no-entry:std` (177), `recursion:through-method` (146) |
| `github.com/pelletier/go-toml` | 322 | 154 | 4 | `no-entry:std` (45), `recursion:through-format` (34), `func-value:calls-values` (32) |
| `github.com/sergi/go-diff` | 63 | 36 | 0 | `convert:value` (16), `no-entry:std` (7), `append:in-expression` (2) |

## Corpus modules, each module weighted equally

- functions with a body: 33.0, of which not loaded: 0.0
- get through: 16.0 (48.5%), of which 0.0 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 1.4, with 9.7 statements not entered
- reach what only a declaration of the trust file allows: 0.4
- assume a callee, method, or function type of the module with the weakest contract: 16.8

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry:std` | 7.5 | 3.3 | 5.7 | 0.1 | `reflect.ValueOf` (1.0, 0.0); `(reflect.Value).Type` (0.9, 0.0); `(reflect.Value).Kind` (0.8, 0.0) |
| `recursion:through-call` | 3.5 | 0.9 | 1.5 | 0.1 | `reflect.ValueOf` (0.6, 0.0); `(reflect.Value).Kind` (0.4, 0.0); `io.ReadFull` (0.3, 0.1) |
| `iface-method:no-contract` | 1.6 | 0.2 | 0.3 | 0.1 | `(reflect.Type).Kind` (0.6, 0.1); `(reflect.Type).Elem` (0.5, 0.0); `(reflect.Type).Key` (0.2, 0.0) |
| `recursion:through-value` | 1.6 | 0.8 | 1.2 | 0.0 | `cb` (0.5, 0.4); `ErrorHandler` (0.3, 0.2); `apply` (0.1, 0.0) |
| `format:runs-code` | 1.4 | 0.4 | 0.4 | 0.1 |  |
| `generic:declared` | 1.2 | 0.0 | 1.2 | 1.2 |  |
| `global:read` | 1.2 | 0.2 | 0.5 | 0.0 |  |
| `error:unknown-origin` | 1.1 | 0.1 | 0.2 | 0.0 | `formatted` (0.9, 0.1); `Error called` (0.2, 0.0); `errors.Is` (0.1, 0.0) |
| `recursion:through-method` | 1.0 | 0.2 | 0.4 | 0.0 | `(github.com/go-sql-driver/mysql.Logger).Print` (0.3, 0.1); `(io.Closer).Close` (0.1, 0.0); `(github.com/go-openapi/jsonpointer.JSONSetable).JSONSet` (0.1, 0.0) |
| `func-value:calls-values` | 0.9 | 0.3 | 0.5 | 0.0 |  |
| `func-value:no-contract` | 0.8 | 0.1 | 0.3 | 0.0 | `func() time.Time` (0.1, 0.0); `func(github.com/felixge/httpsnoop.WriteHeaderFunc) github.com/felixge/httpsnoop.WriteHeaderFunc` (0.1, 0.0); `func(mapKey string, fieldName string) bool` (0.0, 0.0) |
| `assign:target` | 0.6 | 0.1 | 0.2 | 0.0 |  |
| `convert:value` | 0.5 | 0.4 | 0.5 | 0.0 | `[]rune to string` (0.3, 0.2); `string to []rune` (0.2, 0.1); `unsafe.Pointer to *string` (0.0, 0.0) |
| `channel:use` | 0.5 | 0.1 | 0.3 | 0.0 | `chan struct{}` (0.2, 0.0); `<-chan struct{}` (0.2, 0.0); `<-chan time.Time` (0.0, 0.0) |
| `recursion:through-format` | 0.5 | 0.1 | 0.2 | 0.0 | `fmt.Errorf` (0.3, 0.1); `fmt.Sprintf` (0.2, 0.0); `fmt.Fprintf` (0.0, 0.0) |
| `handover:unknown-code` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `scoped:kept` | 0.4 | 0.0 | 0.4 | 0.0 |  |
| `expr:index` | 0.4 | 0.1 | 0.1 | 0.0 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (0.1, 0.0); `[6]byte` (0.1, 0.0); `map[*go/ast.Ident]go/types.Object` (0.0, 0.0) |
| `convert:to-error` | 0.3 | 0.1 | 0.1 | 0.0 |  |
| `generic:called` | 0.3 | 0.2 | 0.2 | 0.0 | `github.com/aymanbagabas/go-udiff/lcs.commonPrefixLen` (0.0, 0.0); `github.com/aymanbagabas/go-udiff/lcs.commonSuffixLen` (0.0, 0.0); `github.com/google/jsonschema-go/jsonschema.Ptr` (0.0, 0.0) |
| `dyntype:assert` | 0.3 | 0.0 | 0.1 | 0.0 |  |
| `type:map-key` | 0.3 | 0.0 | 0.2 | 0.0 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (0.1, 0.0); `map[reflect.Type]bool` (0.0, 0.0); `map[interface{}]interface{}` (0.0, 0.0) |
| `json:decode` | 0.3 | 0.1 | 0.1 | 0.0 |  |
| `format:slice-pack` | 0.2 | 0.2 | 0.2 | 0.0 |  |
| `convert:iface-no-contract` | 0.2 | 0.1 | 0.1 | 0.0 | `(go/ast.Visitor).Visit` (0.1, 0.0); `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (0.1, 0.0); `(encoding/json/v2.Marshaler).MarshalJSON` (0.0, 0.0) |
| `no-entry:other` | 0.2 | 0.0 | 0.1 | 0.0 | `(*golang.org/x/oauth2.Config).Exchange` (0.1, 0.0); `github.com/go-jose/go-jose/v4.ParseSigned` (0.1, 0.0); `(*golang.org/x/oauth2.Token).Extra` (0.0, 0.0) |
| `call:multi-value-args` | 0.2 | 0.2 | 0.2 | 0.0 |  |
| `json:encode` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `error:sentinel` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `func-literal:value` | 0.2 | 0.0 | 0.2 | 0.0 |  |
| `convert:multi-value` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `convert:unplaced` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `select:statement` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `copy:elements` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `goroutine:go` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `call:initialiser-only` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `global:assign` | 0.1 | 0.0 | 0.1 | 0.0 |  |
| `dyntype:switch` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `stmt:range-other` | 0.1 | 0.0 | 0.0 | 0.0 | `map[float64]string` (0.1, 0.0); `map[interface{}]struct{}` (0.0, 0.0); `map[reflect.Value]struct{}` (0.0, 0.0) |
| `address-of:other` | 0.1 | 0.0 | 0.0 | 0.0 | `v` (0.0, 0.0); `elements` (0.0, 0.0); `claims` (0.0, 0.0) |
| `call:builtin` | 0.1 | 0.0 | 0.0 | 0.0 | `close` (0.1, 0.0); `copy` (0.0, 0.0); `imag` (0.0, 0.0) |
| `assign:multi-value` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `append:in-expression` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `copy:value-with-state` | 0.1 | 0.1 | 0.1 | 0.0 |  |
| `generic:iterator` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `json:form` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `generic:type-args` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `expr:value-shape` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `limit:paths` | 0.1 | 0.0 | 0.0 | 0.1 |  |
| `global:type` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `func-value:made-from` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `convert:iface-foreign-impl` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `func-literal:signature` | 0.1 | 0.0 | 0.1 | 0.0 |  |
| `func-literal:captures` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `type:unsafe-pointer` | 0.1 | 0.0 | 0.0 | 0.0 | `unsafe.Pointer` (0.1, 0.0) |
| `recover:call` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `type:array` | 0.0 | 0.0 | 0.0 | 0.0 | `arrays: [6][2]float64` (0.0, 0.0); `structs: [12]sync.Pool` (0.0, 0.0); `arrays: [3][3]float64` (0.0, 0.0) |
| `address-of:global` | 0.0 | 0.0 | 0.0 | 0.0 | `upgrader` (0.0, 0.0); `fieldCache` (0.0, 0.0) |
| `stmt:expression` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `stmt:goto` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `iface-method:no-contract-other` | 0.0 | 0.0 | 0.0 | 0.0 | `(golang.org/x/oauth2.TokenSource).Token` (0.0, 0.0); `(github.com/go-jose/go-jose/v4.Signer).Sign` (0.0, 0.0) |
| `type:uintptr` | 0.0 | 0.0 | 0.0 | 0.0 | `uintptr` (0.0, 0.0); `syscall.Errno` (0.0, 0.0) |
| `convert:iface-states` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `pointer:to-non-struct` | 0.0 | 0.0 | 0.0 | 0.0 | `*github.com/google/go-cmp/cmp.pointerReferences` (0.0, 0.0); `*uintptr` (0.0, 0.0) |
| `closure:recursive` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `contract:unusable` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `defer:form` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `generic:method-call` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `no-entry:impossible` | 0.0 | 0.0 | 0.0 | 0.0 | `io.Copy` (0.0, 0.0); `io.CopyN` (0.0, 0.0); `(*bytes.Buffer).ReadFrom` (0.0, 0.0) |
| `type:complex` | 0.0 | 0.0 | 0.0 | 0.0 | `complex128` (0.0, 0.0) |
| `type:array-elem` | 0.0 | 0.0 | 0.0 | 0.0 | `numbers: github.com/google/uuid.UUID` (0.0, 0.0); `numbers: github.com/lucasb-eyer/go-colorful.edgeIdxs` (0.0, 0.0); `structs: [2]github.com/google/go-cmp/cmp/internal/value.Pointer` (0.0, 0.0) |
| `convert:iface-array` | 0.0 | 0.0 | 0.0 | 0.0 | `numbers: github.com/google/uuid.UUID` (0.0, 0.0); `numbers: [5]byte` (0.0, 0.0); `structs: github.com/google/go-cmp/cmp.trunkReferences` (0.0, 0.0) |
| `expr:other` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `stmt:range-form` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `convert:iface-optional` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `type:iface-literal` | 0.0 | 0.0 | 0.0 | 0.0 | `net.Error` (0.0, 0.0); `github.com/modelcontextprotocol/go-sdk/mcp.binder[*github.com/modelcontextprotocol/go-sdk/mcp.ClientSession, *github.com/modelcontextprotocol/go-sdk/mcp.clientSessionState]` (0.0, 0.0); `github.com/modelcontextprotocol/go-sdk/mcp.binder[*github.com/modelcontextprotocol/go-sdk/mcp.ServerSession, *github.com/modelcontextprotocol/go-sdk/mcp.ServerSessionState]` (0.0, 0.0) |
| `pointer:to-array` | 0.0 | 0.0 | 0.0 | 0.0 | `numbers: *github.com/google/uuid.UUID` (0.0, 0.0) |
| `exit:context` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `func-value:method-value` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `convert:iface-wraps-writer` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `scoped:written` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `defer:in-loop` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `limit:internal` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `handover:sort` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `iface-method:form` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `assign:in-place` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `global:followed-code` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `operator:nil-compare` | 0.0 | 0.0 | 0.0 | 0.0 | `<-chan struct{}` (0.0, 0.0); `chan struct{}` (0.0, 0.0) |
| `limit:attempts` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `generic:as-value` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `handover:footprint` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `annotation:unreadable` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `dyntype:errors-as` | 0.0 | 0.0 | 0.0 | 0.0 |  |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry` | 7.6 | 3.3 | 5.8 | 0.1 |  |
| `recursion` | 5.9 | 2.3 | 3.3 | 0.1 |  |
| `generic` | 1.7 | 0.2 | 1.5 | 1.2 |  |
| `iface-method` | 1.7 | 0.2 | 0.3 | 0.1 |  |
| `func-value` | 1.6 | 0.5 | 0.8 | 0.1 |  |
| `format` | 1.6 | 0.5 | 0.6 | 0.1 |  |
| `convert` | 1.4 | 0.6 | 0.7 | 0.0 |  |
| `error` | 1.3 | 0.2 | 0.3 | 0.0 |  |
| `global` | 1.3 | 0.3 | 0.6 | 0.0 |  |
| `assign` | 0.7 | 0.1 | 0.3 | 0.0 |  |
| `json` | 0.5 | 0.2 | 0.3 | 0.0 |  |
| `call` | 0.5 | 0.3 | 0.3 | 0.0 |  |
| `channel` | 0.5 | 0.1 | 0.3 | 0.0 |  |
| `expr` | 0.5 | 0.1 | 0.2 | 0.0 |  |
| `type` | 0.5 | 0.1 | 0.3 | 0.0 |  |
| `dyntype` | 0.4 | 0.0 | 0.1 | 0.0 |  |
| `handover` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `scoped` | 0.4 | 0.0 | 0.4 | 0.0 |  |
| `func-literal` | 0.3 | 0.0 | 0.2 | 0.0 |  |
| `copy` | 0.3 | 0.2 | 0.2 | 0.0 |  |
| `stmt` | 0.2 | 0.0 | 0.1 | 0.0 |  |
| `address-of` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `select` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `goroutine` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `append` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `limit` | 0.1 | 0.0 | 0.0 | 0.1 |  |
| `pointer` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `recover` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `defer` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `closure` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `contract` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `exit` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `operator` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `annotation` | 0.0 | 0.0 | 0.0 | 0.0 |  |

### Greedy order of classes

Get through with nothing fixed: 16.0.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 3.3 | 19.3 |
| 2 | `recursion:through-call` | 1.3 | 20.6 |
| 3 | `recursion:through-value` | 0.9 | 21.5 |
| 4 | `iface-method:no-contract` | 0.6 | 22.1 |
| 5 | `format:runs-code` | 0.7 | 22.8 |
| 6 | `global:read` | 0.6 | 23.3 |
| 7 | `recursion:through-method` | 0.5 | 23.8 |
| 8 | `error:unknown-origin` | 0.5 | 24.3 |
| 9 | `func-value:calls-values` | 0.5 | 24.8 |
| 10 | `convert:value` | 0.5 | 25.3 |
| 11 | `recursion:through-format` | 0.4 | 25.6 |
| 12 | `func-value:no-contract` | 0.3 | 25.9 |
| 13 | `scoped:kept` | 0.3 | 26.2 |
| 14 | `assign:target` | 0.2 | 26.4 |
| 15 | `generic:called` | 0.2 | 26.6 |
| 16 | `call:multi-value-args` | 0.2 | 26.8 |
| 17 | `format:slice-pack` | 0.2 | 27.0 |
| 18 | `convert:iface-no-contract` | 0.2 | 27.3 |
| 19 | `expr:index` | 0.2 | 27.5 |
| 20 | `channel:use` | 0.2 | 27.7 |

### Greedy order of groups

Get through with nothing fixed: 16.0.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 3.3 | 19.3 |
| 2 | `recursion` | 2.9 | 22.2 |
| 3 | `func-value` | 0.9 | 23.0 |
| 4 | `convert` | 0.9 | 23.9 |
| 5 | `format` | 0.8 | 24.7 |
| 6 | `iface-method` | 0.8 | 25.5 |
| 7 | `global` | 0.8 | 26.3 |
| 8 | `error` | 0.8 | 27.2 |
| 9 | `call` | 0.4 | 27.5 |
| 10 | `generic` | 0.3 | 27.9 |
| 11 | `json` | 0.3 | 28.2 |
| 12 | `assign` | 0.4 | 28.5 |
| 13 | `expr` | 0.3 | 28.9 |
| 14 | `type` | 0.3 | 29.1 |
| 15 | `scoped` | 0.3 | 29.4 |
| 16 | `func-literal` | 0.3 | 29.7 |
| 17 | `handover` | 0.3 | 29.9 |
| 18 | `dyntype` | 0.4 | 30.3 |
| 19 | `copy` | 0.3 | 30.5 |
| 20 | `channel` | 0.2 | 30.8 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 16.0.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 3.3 | 19.3 |
| 2 | `recursion:through-call` | 1.3 | 20.6 |
| 3 | `recursion:through-value` | 0.9 | 21.6 |
| 4 | `iface-method:no-contract` | 0.6 | 22.1 |
| 5 | `format:runs-code` | 0.7 | 22.8 |
| 6 | `global:read` | 0.6 | 23.4 |
| 7 | `error:unknown-origin` | 0.6 | 24.0 |
| 8 | `recursion:through-method` | 0.5 | 24.5 |
| 9 | `func-value:calls-values` | 0.5 | 25.0 |
| 10 | `convert:value` | 0.5 | 25.4 |
| 11 | `recursion:through-format` | 0.4 | 25.8 |
| 12 | `func-value:no-contract` | 0.3 | 26.1 |
| 13 | `scoped:kept` | 0.3 | 26.3 |
| 14 | `assign:target` | 0.2 | 26.6 |
| 15 | `generic:called` | 0.2 | 26.8 |
| 16 | `call:multi-value-args` | 0.2 | 27.0 |
| 17 | `handover:unknown-code` | 0.2 | 27.2 |
| 18 | `format:slice-pack` | 0.2 | 27.4 |
| 19 | `convert:iface-no-contract` | 0.2 | 27.6 |
| 20 | `expr:index` | 0.2 | 27.8 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 16.0.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 3.3 | 19.3 |
| 2 | `recursion` | 2.9 | 22.2 |
| 3 | `func-value` | 0.9 | 23.1 |
| 4 | `convert` | 0.9 | 23.9 |
| 5 | `format` | 0.8 | 24.7 |
| 6 | `iface-method` | 0.8 | 25.5 |
| 7 | `global` | 0.8 | 26.3 |
| 8 | `error` | 0.8 | 27.2 |
| 9 | `call` | 0.4 | 27.6 |
| 10 | `json` | 0.4 | 28.0 |
| 11 | `assign` | 0.4 | 28.3 |
| 12 | `generic` | 0.4 | 28.7 |
| 13 | `expr` | 0.3 | 29.0 |
| 14 | `type` | 0.3 | 29.3 |
| 15 | `scoped` | 0.3 | 29.6 |
| 16 | `func-literal` | 0.3 | 29.9 |
| 17 | `handover` | 0.3 | 30.2 |
| 18 | `dyntype` | 0.4 | 30.5 |
| 19 | `copy` | 0.3 | 30.8 |
| 20 | `channel` | 0.2 | 31.0 |

### Callees without an entry

| callee | class | functions stopped | stopped alone |
| --- | --- | --- | --- |
| `reflect.ValueOf` | `no-entry:std` | 1.0 | 0.0 |
| `(reflect.Value).Type` | `no-entry:std` | 0.9 | 0.0 |
| `(reflect.Value).Kind` | `no-entry:std` | 0.8 | 0.0 |
| `(reflect.Value).Interface` | `no-entry:std` | 0.6 | 0.0 |
| `reflect.Indirect` | `no-entry:std` | 0.5 | 0.0 |
| `(reflect.Value).Set` | `no-entry:std` | 0.5 | 0.0 |
| `(reflect.Value).Elem` | `no-entry:std` | 0.4 | 0.0 |
| `(reflect.Value).Len` | `no-entry:std` | 0.4 | 0.0 |
| `(reflect.Value).IsValid` | `no-entry:std` | 0.3 | 0.0 |
| `(reflect.Value).IsNil` | `no-entry:std` | 0.3 | 0.0 |
| `(reflect.Value).Index` | `no-entry:std` | 0.3 | 0.0 |
| `(reflect.Value).String` | `no-entry:std` | 0.3 | 0.0 |
| `reflect.New` | `no-entry:std` | 0.2 | 0.0 |
| `(*strings.Reader).Read` | `no-entry:std` | 0.2 | 0.0 |
| `strings.NewReader` | `no-entry:std` | 0.2 | 0.0 |
| `reflect.TypeOf` | `no-entry:std` | 0.2 | 0.0 |
| `(reflect.Value).Bool` | `no-entry:std` | 0.2 | 0.0 |
| `math/rand.Float64` | `no-entry:std` | 0.2 | 0.2 |
| `sync/atomic.AddUint64` | `no-entry:std` | 0.2 | 0.2 |
| `sync/atomic.LoadUint64` | `no-entry:std` | 0.2 | 0.2 |
| `sync/atomic.StoreUint64` | `no-entry:std` | 0.2 | 0.2 |
| `errors.Join` | `no-entry:std` | 0.2 | 0.0 |
| `(reflect.Value).MapIndex` | `no-entry:std` | 0.2 | 0.0 |
| `context.Background` | `no-entry:std` | 0.2 | 0.0 |
| `(reflect.Value).FieldByIndex` | `no-entry:std` | 0.2 | 0.0 |
| `flag.Parse` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).SetMapIndex` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).CanAddr` | `no-entry:std` | 0.1 | 0.0 |
| `(*strings.Replacer).Replace` | `no-entry:std` | 0.1 | 0.1 |
| `strconv.FormatFloat` | `no-entry:std` | 0.1 | 0.1 |
| `(reflect.Value).FieldByName` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).Float` | `no-entry:std` | 0.1 | 0.0 |
| `strconv.ParseFloat` | `no-entry:std` | 0.1 | 0.1 |
| `(reflect.Value).CanSet` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).Int` | `no-entry:std` | 0.1 | 0.0 |
| `io.ReadFull` | `no-entry:std` | 0.1 | 0.0 |
| `net/url.Parse` | `no-entry:std` | 0.1 | 0.0 |
| `(*math/big.Int).Cmp` | `no-entry:std` | 0.1 | 0.0 |
| `reflect.MakeMap` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).MapKeys` | `no-entry:std` | 0.1 | 0.0 |
| `strings.ContainsRune` | `no-entry:std` | 0.1 | 0.1 |
| `(*encoding/base64.Encoding).EncodeToString` | `no-entry:std` | 0.1 | 0.0 |
| `(*encoding/json.Decoder).Token` | `no-entry:std` | 0.1 | 0.0 |
| `(*net/url.URL).String` | `no-entry:std` | 0.1 | 0.0 |
| `(*bufio.Reader).UnreadRune` | `no-entry:std` | 0.1 | 0.1 |
| `unicode.IsNumber` | `no-entry:std` | 0.1 | 0.1 |
| `(reflect.StructTag).Get` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).Field` | `no-entry:std` | 0.1 | 0.0 |
| `reflect.Zero` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).Uint` | `no-entry:std` | 0.1 | 0.0 |

### Refusals made only when a proof fails

A census proves nothing, so it makes these wherever they are reached; the prover would often prove what they ask.

| class | functions met in | the only thing met | top details |
| --- | --- | --- | --- |
| `error:compare-unproved` | 0.0 | 0.0 |  |
| `format:length-unknown` | 0.0 | 0.0 |  |
| `global:unreliable` | 0.0 | 0.0 |  |

### Panics of the verifier (limit:internal)

- `github.com/coder/acp-go-sdk/example/gemini.main`: runtime error: slice bounds out of range [984:983]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/modelcontextprotocol/go-sdk/mcp.(*streamableServerConn).Write`: runtime error: slice bounds out of range [:-1]; at (*fnVerifier).rangeStmt.func8() < (*fnVerifier).unsupported < (*fnVerifier).branch < (*fnVerifier).appendTo < (*fnVerifier).assign < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt

## All corpora

- functions with a body: 18191, of which not loaded: 1963
- get through: 7346 (40.4%), of which 3 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 450, with 4245 statements not entered
- reach what only a declaration of the trust file allows: 137
- assume a callee, method, or function type of the module with the weakest contract: 10195

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion:through-call` | 3363 | 1213 | 2063 | 69 | `fmt.Errorf` (223, 20); `(*sync.Pool).Get` (178, 37); `(*sync.Pool).Put` (170, 81) |
| `recursion:through-method` | 2306 | 712 | 1202 | 52 | `(io.Writer).Write` (193, 64); `(go/ast.Node).Pos` (143, 32); `(io.Reader).Read` (113, 51) |
| `package:not-loaded` | 1963 | 0 | 1963 | 1963 |  |
| `func-value:calls-values` | 1055 | 252 | 448 | 29 |  |
| `no-entry:std` | 916 | 291 | 621 | 18 | `reflect.ValueOf` (89, 0); `(reflect.Value).Type` (85, 0); `(reflect.Value).Kind` (69, 1) |
| `recursion:through-value` | 883 | 292 | 480 | 13 | `fn` (98, 29); `f` (91, 37); `cb` (62, 54) |
| `global:read` | 874 | 170 | 449 | 28 |  |
| `func-value:no-contract` | 505 | 77 | 175 | 23 | `func()` (67, 5); `encoding/json/v2.marshaler` (18, 0); `encoding/json/v2.unmarshaler` (17, 0) |
| `error:unknown-origin` | 435 | 40 | 64 | 16 | `formatted` (282, 18); `Error called` (105, 20); `errors.Is` (46, 0) |
| `assign:target` | 425 | 99 | 186 | 9 |  |
| `dyntype:assert` | 425 | 41 | 196 | 10 |  |
| `type:uintptr` | 398 | 85 | 277 | 11 | `uintptr` (178, 36); `reflect.flag` (134, 36); `syscall.Errno` (116, 9) |
| `convert:to-error` | 342 | 53 | 82 | 10 |  |
| `generic:declared` | 315 | 0 | 315 | 315 |  |
| `channel:use` | 272 | 35 | 104 | 5 | `<-chan struct{}` (104, 3); `chan struct{}` (96, 4); `<-chan time.Time` (31, 1) |
| `generic:called` | 265 | 66 | 135 | 8 | `github.com/modelcontextprotocol/go-sdk/mcp.orZero` (23, 0); `github.com/modelcontextprotocol/go-sdk/mcp.handleSend` (19, 0); `github.com/modelcontextprotocol/go-sdk/mcp.AddTool` (17, 1) |
| `format:runs-code` | 261 | 88 | 103 | 6 |  |
| `convert:value` | 230 | 36 | 44 | 8 | `[]rune to string` (42, 22); `uintptr to int` (22, 0); `string to []rune` (19, 9) |
| `recursion:through-format` | 230 | 52 | 99 | 9 | `fmt.Errorf` (138, 17); `fmt.Sprintf` (78, 23); `log.Printf` (11, 7) |
| `handover:unknown-code` | 221 | 43 | 66 | 9 |  |
| `iface-method:no-contract` | 212 | 34 | 71 | 9 | `(reflect.Type).Kind` (71, 9); `(reflect.Type).Elem` (56, 0); `(reflect.Type).Field` (18, 0) |
| `convert:iface-no-contract` | 210 | 25 | 100 | 2 | `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (50, 0); `(text/template/parse.Node).Position` (23, 11); `(go/types.Object).Exported` (21, 1) |
| `type:unsafe-pointer` | 208 | 16 | 111 | 8 | `unsafe.Pointer` (208, 16) |
| `type:map-key` | 196 | 36 | 112 | 4 | `map[*github.com/spachava753/laas/cmd/vegocensus.fn]float64` (9, 2); `map[interface{}]interface{}` (9, 7); `map[*github.com/modelcontextprotocol/go-sdk/mcp.ServerSession]github.com/modelcontextprotocol/go-sdk/jsonrpc.ID` (8, 0) |
| `error:sentinel` | 177 | 25 | 89 | 7 |  |
| `dyntype:switch` | 165 | 20 | 62 | 3 |  |
| `call:builtin` | 162 | 46 | 56 | 2 | `close` (41, 5); `clear` (37, 13); `imag` (30, 0) |
| `global:followed-code` | 159 | 1 | 5 | 7 |  |
| `expr:index` | 145 | 8 | 30 | 4 | `[128]byte` (9, 0); `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (9, 2); `map[reflect.Type]bool` (8, 1) |
| `type:array-in-struct` | 119 | 56 | 104 | 3 | `numbers: *image/jpeg.decoder` (30, 14); `numbers: *compress/flate.huffmanEncoder` (26, 12); `numbers: *image/jpeg.encoder` (13, 6) |
| `select:statement` | 114 | 3 | 34 | 2 |  |
| `generic:method-call` | 97 | 26 | 47 | 1 |  |
| `address-of:global` | 91 | 0 | 0 | 0 | `upgrader` (5, 0); `handlers` (4, 0); `lookupCache` (4, 0) |
| `goroutine:go` | 90 | 3 | 6 | 2 |  |
| `scoped:kept` | 89 | 2 | 80 | 4 |  |
| `recursion:through-trusted` | 82 | 21 | 39 | 7 |  |
| `append:in-expression` | 75 | 21 | 37 | 2 |  |
| `type:array` | 75 | 21 | 31 | 0 | `numbers: [1]uintptr` (6, 0); `numbers: [50]uintptr` (6, 0); `structs: [16]unicode/utf8.acceptRange` (6, 4) |
| `global:assign` | 72 | 9 | 32 | 1 |  |
| `expr:value-shape` | 70 | 15 | 45 | 2 |  |
| `assign:multi-value` | 67 | 8 | 35 | 1 |  |
| `json:encode` | 66 | 26 | 44 | 1 |  |
| `format:slice-pack` | 59 | 21 | 45 | 0 |  |
| `generic:type-args` | 58 | 10 | 23 | 0 |  |
| `type:complex` | 56 | 8 | 38 | 4 | `complex128` (56, 8); `complex64` (1, 0) |
| `convert:multi-value` | 54 | 1 | 14 | 2 |  |
| `copy:elements` | 54 | 21 | 30 | 2 |  |
| `contract:unusable` | 48 | 5 | 17 | 2 |  |
| `limit:paths` | 47 | 0 | 3 | 47 |  |
| `recover:call` | 47 | 11 | 19 | 1 |  |
| `stmt:range-other` | 47 | 5 | 15 | 1 | `map[interface{}]struct{}` (9, 3); `map[*crypto/x509.policyGraphNode]bool` (3, 0); `map[interface{}]interface{}` (3, 2) |
| `no-entry:other` | 45 | 6 | 19 | 0 | `(*golang.org/x/oauth2.Config).Exchange` (7, 0); `(*golang.org/x/oauth2.Token).Extra` (6, 1); `golang.org/x/oauth2.SetAuthURLParam` (6, 1) |
| `pointer:to-non-struct` | 45 | 3 | 16 | 3 | `*unsafe.Pointer` (13, 0); `*uintptr` (11, 0); `*github.com/google/go-cmp/cmp.pointerReferences` (8, 1) |
| `convert:unplaced` | 44 | 0 | 0 | 0 |  |
| `json:decode` | 44 | 13 | 31 | 0 |  |
| `stmt:goto` | 44 | 6 | 20 | 14 |  |
| `call:multi-value-args` | 43 | 32 | 38 | 0 |  |
| `func-literal:signature` | 42 | 0 | 42 | 3 |  |
| `generic:iterator` | 42 | 9 | 15 | 2 |  |
| `address-of:other` | 38 | 0 | 0 | 0 | `elements` (12, 0); `claims` (2, 0); `mbe` (2, 0) |
| `pointer:to-array` | 38 | 7 | 21 | 0 | `numbers: *hash/crc32.Table` (4, 0); `numbers: [6]float64` (4, 0); `arrays: *hash/crc32.slicing8Table` (3, 0) |
| `stmt:expression` | 38 | 0 | 10 | 1 |  |
| `convert:iface-states` | 35 | 4 | 7 | 0 |  |
| `convert:iface-by-contract` | 32 | 0 | 6 | 2 |  |
| `func-value:trusted-callee` | 32 | 0 | 7 | 2 |  |
| `json:form` | 32 | 3 | 10 | 0 |  |
| `scoped:written` | 31 | 0 | 26 | 3 |  |
| `func-value:made-from` | 27 | 2 | 8 | 1 |  |
| `global:type` | 21 | 1 | 10 | 0 |  |
| `call:initialiser-only` | 15 | 5 | 6 | 0 |  |
| `convert:iface-wraps-writer` | 15 | 0 | 1 | 3 |  |
| `type:array-elem` | 15 | 3 | 5 | 0 | `numbers: [2]uint64` (4, 0); `numbers: [2]float64` (2, 0); `numbers: [2]int` (2, 1) |
| `type:iface-literal` | 15 | 3 | 6 | 2 | `net.Error` (12, 3); `github.com/modelcontextprotocol/go-sdk/mcp.binder[*github.com/modelcontextprotocol/go-sdk/mcp.ClientSession, *github.com/modelcontextprotocol/go-sdk/mcp.clientSessionState]` (1, 0); `github.com/modelcontextprotocol/go-sdk/mcp.binder[*github.com/modelcontextprotocol/go-sdk/mcp.ServerSession, *github.com/modelcontextprotocol/go-sdk/mcp.ServerSessionState]` (1, 0) |
| `convert:iface-foreign-impl` | 12 | 0 | 0 | 2 |  |
| `defer:in-loop` | 12 | 2 | 3 | 0 |  |
| `scoped:hidden` | 12 | 2 | 12 | 1 |  |
| `func-value:method-expr` | 11 | 1 | 5 | 2 |  |
| `func-literal:captures` | 10 | 6 | 7 | 0 |  |
| `limit:internal` | 10 | 0 | 7 | 10 |  |
| `func-literal:value` | 9 | 1 | 8 | 0 |  |
| `iface-method:form` | 9 | 3 | 8 | 0 |  |
| `no-entry:impossible` | 9 | 0 | 4 | 1 | `io.Copy` (7, 0); `(*bytes.Buffer).ReadFrom` (1, 0); `io.CopyN` (1, 0) |
| `operator:nil-compare` | 9 | 0 | 0 | 0 | `<-chan struct{}` (4, 0); `*crypto/mldsa.PrivateKey` (2, 0); `<-chan time.Time` (1, 0) |
| `convert:iface-array` | 8 | 0 | 0 | 1 | `numbers: [1]unsafe.Pointer` (1, 0); `numbers: [4]byte` (1, 0); `numbers: [5]byte` (1, 0) |
| `defer:form` | 8 | 0 | 1 | 0 |  |
| `stmt:range-form` | 8 | 4 | 5 | 0 |  |
| `copy:value-with-state` | 7 | 2 | 7 | 0 |  |
| `exit:context` | 7 | 1 | 1 | 0 |  |
| `expr:other` | 7 | 0 | 5 | 0 |  |
| `func-value:method-value` | 7 | 0 | 1 | 0 |  |
| `limit:facts` | 7 | 0 | 0 | 7 |  |
| `closure:recursive` | 5 | 0 | 5 | 0 |  |
| `iface-method:no-contract-other` | 5 | 0 | 2 | 0 | `(golang.org/x/oauth2.TokenSource).Token` (4, 0); `(github.com/go-jose/go-jose/v4.Signer).Sign` (1, 0) |
| `convert:iface-optional` | 4 | 0 | 0 | 1 |  |
| `dyntype:errors-as` | 4 | 0 | 1 | 0 |  |
| `address-of:field` | 3 | 0 | 0 | 0 | `funcLookupCache.m` (1, 0); `nssConfig.mu` (1, 0); `vars.keysMu` (1, 0) |
| `handover:footprint` | 3 | 0 | 0 | 0 |  |
| `handover:sort` | 3 | 0 | 0 | 0 |  |
| `limit:attempts` | 3 | 0 | 0 | 3 |  |
| `annotation:unreadable` | 2 | 1 | 1 | 1 |  |
| `generic:as-value` | 2 | 0 | 0 | 0 |  |
| `limit:formula` | 2 | 0 | 0 | 2 |  |
| `assign:in-place` | 1 | 0 | 0 | 0 |  |
| `call:form` | 1 | 0 | 0 | 0 |  |
| `handover:apart` | 1 | 0 | 0 | 0 |  |
| `operator:pointer` | 1 | 0 | 1 | 0 |  |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion` | 5419 | 2679 | 3883 | 85 |  |
| `package` | 1963 | 0 | 1963 | 1963 |  |
| `func-value` | 1485 | 348 | 644 | 43 |  |
| `global` | 1057 | 199 | 496 | 34 |  |
| `no-entry` | 939 | 300 | 644 | 18 |  |
| `type` | 917 | 246 | 684 | 20 |  |
| `convert` | 911 | 126 | 254 | 27 |  |
| `generic` | 754 | 119 | 535 | 326 |  |
| `error` | 583 | 66 | 153 | 20 |  |
| `dyntype` | 548 | 61 | 259 | 13 |  |
| `assign` | 453 | 117 | 221 | 10 |  |
| `format` | 320 | 109 | 148 | 6 |  |
| `channel` | 272 | 35 | 104 | 5 |  |
| `handover` | 228 | 43 | 66 | 9 |  |
| `iface-method` | 225 | 37 | 81 | 9 |  |
| `call` | 221 | 83 | 100 | 2 |  |
| `expr` | 218 | 23 | 80 | 6 |  |
| `stmt` | 137 | 15 | 50 | 16 |  |
| `address-of` | 130 | 0 | 0 | 0 |  |
| `json` | 129 | 47 | 85 | 1 |  |
| `scoped` | 121 | 4 | 118 | 6 |  |
| `select` | 114 | 3 | 34 | 2 |  |
| `goroutine` | 90 | 3 | 6 | 2 |  |
| `pointer` | 83 | 10 | 37 | 3 |  |
| `append` | 75 | 21 | 37 | 2 |  |
| `limit` | 68 | 0 | 10 | 68 |  |
| `copy` | 61 | 23 | 37 | 2 |  |
| `func-literal` | 61 | 7 | 57 | 3 |  |
| `contract` | 48 | 5 | 17 | 2 |  |
| `recover` | 47 | 11 | 19 | 1 |  |
| `defer` | 18 | 2 | 4 | 0 |  |
| `operator` | 10 | 0 | 1 | 0 |  |
| `exit` | 7 | 1 | 1 | 0 |  |
| `closure` | 5 | 0 | 5 | 0 |  |
| `annotation` | 2 | 1 | 1 | 1 |  |

### Greedy order of classes

Get through with nothing fixed: 7346.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1213 | 8559 |
| 2 | `recursion:through-method` | 942 | 9501 |
| 3 | `func-value:calls-values` | 469 | 9970 |
| 4 | `recursion:through-value` | 438 | 10408 |
| 5 | `no-entry:std` | 369 | 10777 |
| 6 | `global:read` | 366 | 11143 |
| 7 | `func-value:no-contract` | 195 | 11338 |
| 8 | `assign:target` | 157 | 11495 |
| 9 | `dyntype:assert` | 154 | 11649 |
| 10 | `error:unknown-origin` | 154 | 11803 |
| 11 | `type:uintptr` | 146 | 11949 |
| 12 | `convert:to-error` | 193 | 12142 |
| 13 | `generic:called` | 166 | 12308 |
| 14 | `convert:iface-no-contract` | 153 | 12461 |
| 15 | `recursion:through-format` | 151 | 12612 |
| 16 | `format:runs-code` | 156 | 12768 |
| 17 | `iface-method:no-contract` | 139 | 12907 |
| 18 | `error:sentinel` | 127 | 13034 |
| 19 | `handover:unknown-code` | 127 | 13161 |
| 20 | `dyntype:switch` | 109 | 13270 |

### Greedy order of groups

Get through with nothing fixed: 7346.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2679 | 10025 |
| 2 | `func-value` | 726 | 10751 |
| 3 | `global` | 476 | 11227 |
| 4 | `no-entry` | 438 | 11665 |
| 5 | `convert` | 378 | 12043 |
| 6 | `type` | 570 | 12613 |
| 7 | `error` | 317 | 12930 |
| 8 | `generic` | 298 | 13228 |
| 9 | `dyntype` | 314 | 13542 |
| 10 | `assign` | 283 | 13825 |
| 11 | `format` | 240 | 14065 |
| 12 | `call` | 182 | 14247 |
| 13 | `iface-method` | 178 | 14425 |
| 14 | `expr` | 160 | 14585 |
| 15 | `handover` | 161 | 14746 |
| 16 | `json` | 94 | 14840 |
| 17 | `address-of` | 112 | 14952 |
| 18 | `channel` | 89 | 15041 |
| 19 | `stmt` | 97 | 15138 |
| 20 | `scoped` | 89 | 15227 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 7357.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1216 | 8573 |
| 2 | `recursion:through-method` | 942 | 9515 |
| 3 | `func-value:calls-values` | 470 | 9985 |
| 4 | `recursion:through-value` | 438 | 10423 |
| 5 | `no-entry:std` | 372 | 10795 |
| 6 | `global:read` | 368 | 11163 |
| 7 | `func-value:no-contract` | 195 | 11358 |
| 8 | `error:unknown-origin` | 162 | 11520 |
| 9 | `dyntype:assert` | 158 | 11678 |
| 10 | `assign:target` | 159 | 11837 |
| 11 | `type:uintptr` | 146 | 11983 |
| 12 | `convert:to-error` | 194 | 12177 |
| 13 | `generic:called` | 169 | 12346 |
| 14 | `convert:iface-no-contract` | 153 | 12499 |
| 15 | `recursion:through-format` | 151 | 12650 |
| 16 | `format:runs-code` | 158 | 12808 |
| 17 | `iface-method:no-contract` | 143 | 12951 |
| 18 | `error:sentinel` | 127 | 13078 |
| 19 | `handover:unknown-code` | 132 | 13210 |
| 20 | `dyntype:switch` | 109 | 13319 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 7357.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2682 | 10039 |
| 2 | `func-value` | 729 | 10768 |
| 3 | `global` | 478 | 11246 |
| 4 | `no-entry` | 430 | 11676 |
| 5 | `convert` | 378 | 12054 |
| 6 | `type` | 578 | 12632 |
| 7 | `error` | 322 | 12954 |
| 8 | `generic` | 304 | 13258 |
| 9 | `dyntype` | 316 | 13574 |
| 10 | `assign` | 290 | 13864 |
| 11 | `format` | 241 | 14105 |
| 12 | `call` | 184 | 14289 |
| 13 | `iface-method` | 176 | 14465 |
| 14 | `expr` | 163 | 14628 |
| 15 | `handover` | 166 | 14794 |
| 16 | `json` | 121 | 14915 |
| 17 | `channel` | 87 | 15002 |
| 18 | `scoped` | 87 | 15089 |
| 19 | `address-of` | 83 | 15172 |
| 20 | `select` | 78 | 15250 |

### Callees without an entry

| callee | class | functions stopped | stopped alone |
| --- | --- | --- | --- |
| `reflect.ValueOf` | `no-entry:std` | 89 | 0 |
| `(reflect.Value).Type` | `no-entry:std` | 85 | 0 |
| `(reflect.Value).Kind` | `no-entry:std` | 69 | 1 |
| `(reflect.Value).Interface` | `no-entry:std` | 59 | 0 |
| `(reflect.Value).Elem` | `no-entry:std` | 45 | 0 |
| `(reflect.Value).Len` | `no-entry:std` | 44 | 0 |
| `context.Background` | `no-entry:std` | 43 | 0 |
| `(reflect.Value).IsNil` | `no-entry:std` | 42 | 0 |
| `(reflect.Value).Set` | `no-entry:std` | 41 | 1 |
| `(reflect.Value).IsValid` | `no-entry:std` | 36 | 1 |
| `(reflect.Value).Index` | `no-entry:std` | 30 | 0 |
| `flag.Parse` | `no-entry:std` | 30 | 1 |
| `net/url.Parse` | `no-entry:std` | 25 | 6 |
| `reflect.Indirect` | `no-entry:std` | 25 | 0 |
| `reflect.New` | `no-entry:std` | 24 | 0 |
| `reflect.TypeOf` | `no-entry:std` | 24 | 3 |
| `(reflect.Value).String` | `no-entry:std` | 23 | 0 |
| `(reflect.Value).Bool` | `no-entry:std` | 20 | 0 |
| `(*sync/atomic.Bool).Load` | `no-entry:std` | 19 | 1 |
| `(*encoding/base64.Encoding).EncodeToString` | `no-entry:std` | 14 | 3 |
| `(*log/slog.Logger).Error` | `no-entry:std` | 14 | 0 |
| `(*net/http.Request).Context` | `no-entry:std` | 14 | 0 |
| `(*net/url.URL).String` | `no-entry:std` | 14 | 0 |
| `(reflect.Value).Int` | `no-entry:std` | 14 | 0 |
| `(reflect.Value).MapIndex` | `no-entry:std` | 14 | 0 |
| `context.WithValue` | `no-entry:std` | 14 | 2 |
| `errors.Join` | `no-entry:std` | 14 | 1 |
| `(reflect.Value).Field` | `no-entry:std` | 13 | 0 |
| `os.Stat` | `no-entry:std` | 13 | 0 |
| `strconv.ParseFloat` | `no-entry:std` | 13 | 4 |
| `(*bytes.Reader).Read` | `no-entry:std` | 12 | 0 |
| `(*strings.Replacer).Replace` | `no-entry:std` | 12 | 3 |
| `(reflect.Value).Float` | `no-entry:std` | 12 | 0 |
| `bytes.NewReader` | `no-entry:std` | 12 | 0 |
| `strings.ContainsRune` | `no-entry:std` | 12 | 9 |
| `(*log/slog.Logger).Info` | `no-entry:std` | 11 | 1 |
| `(*net/http.Client).Do` | `no-entry:std` | 11 | 0 |
| `(reflect.Value).FieldByIndex` | `no-entry:std` | 11 | 0 |
| `context.WithTimeout` | `no-entry:std` | 11 | 0 |
| `flag.Args` | `no-entry:std` | 11 | 0 |
| `unicode.ToLower` | `no-entry:std` | 11 | 11 |
| `(*sync.Cond).Broadcast` | `no-entry:std` | 10 | 1 |
| `(reflect.Value).MapKeys` | `no-entry:std` | 10 | 0 |
| `(reflect.Value).Uint` | `no-entry:std` | 10 | 0 |
| `net/http.ListenAndServe` | `no-entry:std` | 10 | 0 |
| `net/http.NewRequestWithContext` | `no-entry:std` | 10 | 0 |
| `os/exec.CommandContext` | `no-entry:std` | 10 | 0 |
| `strconv.FormatFloat` | `no-entry:std` | 10 | 3 |
| `(*strings.Reader).Read` | `no-entry:std` | 9 | 0 |
| `(reflect.Value).CanSet` | `no-entry:std` | 9 | 0 |

### Refusals made only when a proof fails

A census proves nothing, so it makes these wherever they are reached; the prover would often prove what they ask.

| class | functions met in | the only thing met | top details |
| --- | --- | --- | --- |
| `error:compare-unproved` | 42 | 0 |  |
| `format:length-unknown` | 3 | 1 |  |
| `global:unreliable` | 2 | 1 |  |
| `handover:apart-unproved` | 1 | 1 |  |

### Panics of the verifier (limit:internal)

- `compress/flate.(*fastEncL1).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x121e5a0?, 0x12f28d7cba00}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL2).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x121e5a0?, 0x12f28d7e0f40}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL3).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x121e5a0?, 0x12f28d7fbd80}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL4).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x121e5a0?, 0x12f28d91a500}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL5).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x121e5a0?, 0x12f28d935480}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL6).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x121e5a0?, 0x12f28d939780}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `crypto/tls.(*permanentError).Unwrap`: internal error: e.err at /home/spachava/.local/share/mise/installs/go/1.27.3/src/crypto/tls/conn.go:192:52 is checked as a conversion to error, which the list of conversions does not have there; at (*fnVerifier).evalConverted < (*fnVerifier).evalAs < (*fnVerifier).returnStmt < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).verify
- `os.Getwd`: runtime error: slice bounds out of range [58:57]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/coder/acp-go-sdk/example/gemini.main`: runtime error: slice bounds out of range [984:983]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/modelcontextprotocol/go-sdk/mcp.(*streamableServerConn).Write`: runtime error: slice bounds out of range [:-1]; at (*fnVerifier).rangeStmt.func8() < (*fnVerifier).unsupported < (*fnVerifier).branch < (*fnVerifier).appendTo < (*fnVerifier).assign < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt

## All corpora, each module weighted equally

- functions with a body: 36.0, of which not loaded: 1.0
- get through: 17.2 (47.7%), of which 0.0 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 1.4, with 10.0 statements not entered
- reach what only a declaration of the trust file allows: 0.4
- assume a callee, method, or function type of the module with the weakest contract: 17.6

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry:std` | 7.6 | 3.3 | 5.7 | 0.1 | `reflect.ValueOf` (1.0, 0.0); `(reflect.Value).Type` (0.9, 0.0); `(reflect.Value).Kind` (0.8, 0.0) |
| `recursion:through-call` | 3.8 | 1.0 | 1.7 | 0.1 | `reflect.ValueOf` (0.6, 0.0); `(reflect.Value).Kind` (0.4, 0.0); `io.ReadFull` (0.3, 0.1) |
| `iface-method:no-contract` | 1.7 | 0.2 | 0.4 | 0.1 | `(reflect.Type).Kind` (0.6, 0.1); `(reflect.Type).Elem` (0.5, 0.0); `(reflect.Type).Key` (0.2, 0.0) |
| `recursion:through-value` | 1.6 | 0.8 | 1.2 | 0.0 | `cb` (0.5, 0.4); `ErrorHandler` (0.3, 0.2); `fn` (0.1, 0.0) |
| `format:runs-code` | 1.4 | 0.4 | 0.4 | 0.1 |  |
| `global:read` | 1.3 | 0.2 | 0.5 | 0.0 |  |
| `recursion:through-method` | 1.2 | 0.3 | 0.6 | 0.1 | `(github.com/go-sql-driver/mysql.Logger).Print` (0.3, 0.1); `(io.Closer).Close` (0.1, 0.0); `(io.Writer).Write` (0.1, 0.0) |
| `generic:declared` | 1.2 | 0.0 | 1.2 | 1.2 |  |
| `error:unknown-origin` | 1.2 | 0.1 | 0.2 | 0.0 | `formatted` (0.9, 0.1); `Error called` (0.2, 0.0); `errors.Is` (0.1, 0.0) |
| `package:not-loaded` | 1.0 | 0.0 | 1.0 | 1.0 |  |
| `func-value:calls-values` | 1.0 | 0.3 | 0.6 | 0.0 |  |
| `func-value:no-contract` | 0.8 | 0.1 | 0.3 | 0.0 | `func() time.Time` (0.1, 0.0); `func(github.com/felixge/httpsnoop.WriteHeaderFunc) github.com/felixge/httpsnoop.WriteHeaderFunc` (0.1, 0.0); `func()` (0.1, 0.0) |
| `assign:target` | 0.6 | 0.1 | 0.2 | 0.0 |  |
| `convert:value` | 0.6 | 0.4 | 0.5 | 0.0 | `[]rune to string` (0.3, 0.2); `string to []rune` (0.2, 0.1); `unsafe.Pointer to *string` (0.0, 0.0) |
| `channel:use` | 0.5 | 0.1 | 0.3 | 0.0 | `chan struct{}` (0.2, 0.0); `<-chan struct{}` (0.2, 0.0); `<-chan time.Time` (0.1, 0.0) |
| `recursion:through-format` | 0.5 | 0.1 | 0.2 | 0.0 | `fmt.Errorf` (0.3, 0.1); `fmt.Sprintf` (0.2, 0.0); `fmt.Fprintf` (0.0, 0.0) |
| `handover:unknown-code` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `scoped:kept` | 0.4 | 0.0 | 0.4 | 0.0 |  |
| `expr:index` | 0.4 | 0.1 | 0.1 | 0.0 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (0.1, 0.0); `[6]byte` (0.1, 0.0); `map[*go/ast.Ident]go/types.Object` (0.0, 0.0) |
| `dyntype:assert` | 0.3 | 0.0 | 0.1 | 0.0 |  |
| `convert:to-error` | 0.3 | 0.1 | 0.1 | 0.0 |  |
| `generic:called` | 0.3 | 0.2 | 0.2 | 0.0 | `github.com/aymanbagabas/go-udiff/lcs.commonPrefixLen` (0.0, 0.0); `github.com/aymanbagabas/go-udiff/lcs.commonSuffixLen` (0.0, 0.0); `github.com/google/jsonschema-go/jsonschema.Ptr` (0.0, 0.0) |
| `type:map-key` | 0.3 | 0.0 | 0.2 | 0.0 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (0.1, 0.0); `map[reflect.Type]bool` (0.0, 0.0); `map[interface{}]interface{}` (0.0, 0.0) |
| `json:decode` | 0.3 | 0.1 | 0.1 | 0.0 |  |
| `convert:iface-no-contract` | 0.2 | 0.1 | 0.1 | 0.0 | `(go/ast.Visitor).Visit` (0.1, 0.0); `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (0.1, 0.0); `(encoding/json/v2.Marshaler).MarshalJSON` (0.0, 0.0) |
| `format:slice-pack` | 0.2 | 0.2 | 0.2 | 0.0 |  |
| `no-entry:other` | 0.2 | 0.0 | 0.1 | 0.0 | `(*golang.org/x/oauth2.Config).Exchange` (0.1, 0.0); `github.com/go-jose/go-jose/v4.ParseSigned` (0.1, 0.0); `(*golang.org/x/oauth2.Token).Extra` (0.0, 0.0) |
| `json:encode` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `error:sentinel` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `call:multi-value-args` | 0.2 | 0.2 | 0.2 | 0.0 |  |
| `func-literal:value` | 0.2 | 0.0 | 0.2 | 0.0 |  |
| `convert:multi-value` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `select:statement` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `copy:elements` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `goroutine:go` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `convert:unplaced` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `call:initialiser-only` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `dyntype:switch` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `global:assign` | 0.2 | 0.0 | 0.1 | 0.0 |  |
| `stmt:range-other` | 0.1 | 0.0 | 0.0 | 0.0 | `map[float64]string` (0.1, 0.0); `map[interface{}]struct{}` (0.0, 0.0); `map[reflect.Value]struct{}` (0.0, 0.0) |
| `call:builtin` | 0.1 | 0.0 | 0.0 | 0.0 | `close` (0.1, 0.0); `copy` (0.0, 0.0); `imag` (0.0, 0.0) |
| `address-of:other` | 0.1 | 0.0 | 0.0 | 0.0 | `v` (0.0, 0.0); `elements` (0.0, 0.0); `claims` (0.0, 0.0) |
| `assign:multi-value` | 0.1 | 0.0 | 0.1 | 0.0 |  |
| `append:in-expression` | 0.1 | 0.0 | 0.1 | 0.0 |  |
| `json:form` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `generic:iterator` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `copy:value-with-state` | 0.1 | 0.1 | 0.1 | 0.0 |  |
| `generic:type-args` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `expr:value-shape` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `limit:paths` | 0.1 | 0.0 | 0.0 | 0.1 |  |
| `global:type` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `type:uintptr` | 0.1 | 0.0 | 0.0 | 0.0 | `uintptr` (0.1, 0.0); `syscall.Errno` (0.0, 0.0); `reflect.flag` (0.0, 0.0) |
| `type:unsafe-pointer` | 0.1 | 0.0 | 0.0 | 0.0 | `unsafe.Pointer` (0.1, 0.0) |
| `convert:iface-foreign-impl` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `func-value:made-from` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `func-literal:signature` | 0.1 | 0.0 | 0.1 | 0.0 |  |
| `func-literal:captures` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `address-of:global` | 0.0 | 0.0 | 0.0 | 0.0 | `upgrader` (0.0, 0.0); `fieldCache` (0.0, 0.0); `handlers` (0.0, 0.0) |
| `type:array` | 0.0 | 0.0 | 0.0 | 0.0 | `arrays: [6][2]float64` (0.0, 0.0); `structs: [12]sync.Pool` (0.0, 0.0); `arrays: [3][3]float64` (0.0, 0.0) |
| `recover:call` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `stmt:expression` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `stmt:goto` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `iface-method:no-contract-other` | 0.0 | 0.0 | 0.0 | 0.0 | `(golang.org/x/oauth2.TokenSource).Token` (0.0, 0.0); `(github.com/go-jose/go-jose/v4.Signer).Sign` (0.0, 0.0) |
| `generic:method-call` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `contract:unusable` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `pointer:to-non-struct` | 0.0 | 0.0 | 0.0 | 0.0 | `*github.com/google/go-cmp/cmp.pointerReferences` (0.0, 0.0); `*uintptr` (0.0, 0.0); `*unsafe.Pointer` (0.0, 0.0) |
| `convert:iface-states` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `closure:recursive` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `defer:form` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `type:complex` | 0.0 | 0.0 | 0.0 | 0.0 | `complex128` (0.0, 0.0); `complex64` (0.0, 0.0) |
| `no-entry:impossible` | 0.0 | 0.0 | 0.0 | 0.0 | `io.Copy` (0.0, 0.0); `io.CopyN` (0.0, 0.0); `(*bytes.Buffer).ReadFrom` (0.0, 0.0) |
| `type:array-elem` | 0.0 | 0.0 | 0.0 | 0.0 | `numbers: github.com/google/uuid.UUID` (0.0, 0.0); `numbers: github.com/lucasb-eyer/go-colorful.edgeIdxs` (0.0, 0.0); `structs: [2]github.com/google/go-cmp/cmp/internal/value.Pointer` (0.0, 0.0) |
| `convert:iface-array` | 0.0 | 0.0 | 0.0 | 0.0 | `numbers: github.com/google/uuid.UUID` (0.0, 0.0); `numbers: [5]byte` (0.0, 0.0); `structs: github.com/google/go-cmp/cmp.trunkReferences` (0.0, 0.0) |
| `expr:other` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `stmt:range-form` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `convert:iface-optional` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `type:iface-literal` | 0.0 | 0.0 | 0.0 | 0.0 | `net.Error` (0.0, 0.0); `github.com/modelcontextprotocol/go-sdk/mcp.binder[*github.com/modelcontextprotocol/go-sdk/mcp.ClientSession, *github.com/modelcontextprotocol/go-sdk/mcp.clientSessionState]` (0.0, 0.0); `github.com/modelcontextprotocol/go-sdk/mcp.binder[*github.com/modelcontextprotocol/go-sdk/mcp.ServerSession, *github.com/modelcontextprotocol/go-sdk/mcp.ServerSessionState]` (0.0, 0.0) |
| `global:followed-code` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `pointer:to-array` | 0.0 | 0.0 | 0.0 | 0.0 | `numbers: *github.com/google/uuid.UUID` (0.0, 0.0); `numbers: *hash/crc32.Table` (0.0, 0.0); `numbers: [6]float64` (0.0, 0.0) |
| `exit:context` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `scoped:written` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `convert:iface-wraps-writer` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `func-value:method-value` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `type:array-in-struct` | 0.0 | 0.0 | 0.0 | 0.0 | `numbers: *image/jpeg.decoder` (0.0, 0.0); `numbers: *compress/flate.huffmanEncoder` (0.0, 0.0); `numbers: *image/jpeg.encoder` (0.0, 0.0) |
| `defer:in-loop` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `limit:internal` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `recursion:through-trusted` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `iface-method:form` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `handover:sort` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `handover:apart` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `operator:nil-compare` | 0.0 | 0.0 | 0.0 | 0.0 | `<-chan struct{}` (0.0, 0.0); `chan struct{}` (0.0, 0.0); `*crypto/mldsa.PrivateKey` (0.0, 0.0) |
| `assign:in-place` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `limit:attempts` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `convert:iface-by-contract` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `func-value:trusted-callee` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `dyntype:errors-as` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `handover:footprint` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `generic:as-value` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `annotation:unreadable` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `scoped:hidden` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `func-value:method-expr` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `limit:facts` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `address-of:field` | 0.0 | 0.0 | 0.0 | 0.0 | `funcLookupCache.m` (0.0, 0.0); `nssConfig.mu` (0.0, 0.0); `vars.keysMu` (0.0, 0.0) |
| `limit:formula` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `call:form` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `operator:pointer` | 0.0 | 0.0 | 0.0 | 0.0 |  |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry` | 7.7 | 3.3 | 5.9 | 0.1 |  |
| `recursion` | 6.3 | 2.5 | 3.7 | 0.1 |  |
| `func-value` | 1.8 | 0.5 | 0.9 | 0.1 |  |
| `generic` | 1.8 | 0.2 | 1.5 | 1.2 |  |
| `iface-method` | 1.7 | 0.2 | 0.4 | 0.1 |  |
| `format` | 1.6 | 0.5 | 0.6 | 0.1 |  |
| `convert` | 1.4 | 0.6 | 0.8 | 0.0 |  |
| `global` | 1.4 | 0.3 | 0.6 | 0.0 |  |
| `error` | 1.4 | 0.2 | 0.3 | 0.0 |  |
| `package` | 1.0 | 0.0 | 1.0 | 1.0 |  |
| `assign` | 0.7 | 0.2 | 0.3 | 0.0 |  |
| `json` | 0.6 | 0.2 | 0.3 | 0.0 |  |
| `type` | 0.5 | 0.1 | 0.3 | 0.0 |  |
| `call` | 0.5 | 0.3 | 0.3 | 0.0 |  |
| `channel` | 0.5 | 0.1 | 0.3 | 0.0 |  |
| `expr` | 0.5 | 0.1 | 0.2 | 0.0 |  |
| `dyntype` | 0.5 | 0.0 | 0.1 | 0.0 |  |
| `handover` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `scoped` | 0.4 | 0.0 | 0.4 | 0.0 |  |
| `func-literal` | 0.3 | 0.0 | 0.3 | 0.0 |  |
| `copy` | 0.3 | 0.2 | 0.2 | 0.0 |  |
| `stmt` | 0.2 | 0.0 | 0.1 | 0.0 |  |
| `address-of` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `select` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `goroutine` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `append` | 0.1 | 0.0 | 0.1 | 0.0 |  |
| `limit` | 0.1 | 0.0 | 0.0 | 0.1 |  |
| `pointer` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `recover` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `defer` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `contract` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `closure` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `exit` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `operator` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `annotation` | 0.0 | 0.0 | 0.0 | 0.0 |  |

### Greedy order of classes

Get through with nothing fixed: 17.2.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 3.3 | 20.5 |
| 2 | `recursion:through-call` | 1.4 | 21.9 |
| 3 | `recursion:through-value` | 1.0 | 22.8 |
| 4 | `iface-method:no-contract` | 0.6 | 23.4 |
| 5 | `format:runs-code` | 0.7 | 24.1 |
| 6 | `global:read` | 0.6 | 24.7 |
| 7 | `recursion:through-method` | 0.6 | 25.3 |
| 8 | `error:unknown-origin` | 0.5 | 25.8 |
| 9 | `func-value:calls-values` | 0.5 | 26.4 |
| 10 | `convert:value` | 0.5 | 26.8 |
| 11 | `recursion:through-format` | 0.4 | 27.2 |
| 12 | `func-value:no-contract` | 0.3 | 27.5 |
| 13 | `scoped:kept` | 0.3 | 27.8 |
| 14 | `assign:target` | 0.2 | 28.0 |
| 15 | `generic:called` | 0.2 | 28.2 |
| 16 | `call:multi-value-args` | 0.2 | 28.4 |
| 17 | `format:slice-pack` | 0.2 | 28.7 |
| 18 | `convert:iface-no-contract` | 0.2 | 28.9 |
| 19 | `expr:index` | 0.2 | 29.1 |
| 20 | `handover:unknown-code` | 0.2 | 29.3 |

### Greedy order of groups

Get through with nothing fixed: 17.2.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 3.3 | 20.5 |
| 2 | `recursion` | 3.1 | 23.6 |
| 3 | `func-value` | 0.9 | 24.5 |
| 4 | `convert` | 0.9 | 25.4 |
| 5 | `format` | 0.8 | 26.2 |
| 6 | `iface-method` | 0.8 | 27.1 |
| 7 | `global` | 0.9 | 27.9 |
| 8 | `error` | 0.9 | 28.8 |
| 9 | `call` | 0.4 | 29.2 |
| 10 | `generic` | 0.3 | 29.5 |
| 11 | `json` | 0.3 | 29.9 |
| 12 | `assign` | 0.4 | 30.2 |
| 13 | `expr` | 0.3 | 30.6 |
| 14 | `type` | 0.3 | 30.9 |
| 15 | `handover` | 0.3 | 31.2 |
| 16 | `dyntype` | 0.4 | 31.6 |
| 17 | `scoped` | 0.3 | 31.8 |
| 18 | `func-literal` | 0.3 | 32.1 |
| 19 | `copy` | 0.3 | 32.4 |
| 20 | `channel` | 0.2 | 32.6 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 17.2.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 3.3 | 20.5 |
| 2 | `recursion:through-call` | 1.4 | 21.9 |
| 3 | `recursion:through-value` | 1.0 | 22.9 |
| 4 | `iface-method:no-contract` | 0.6 | 23.5 |
| 5 | `format:runs-code` | 0.7 | 24.2 |
| 6 | `global:read` | 0.6 | 24.8 |
| 7 | `recursion:through-method` | 0.6 | 25.4 |
| 8 | `error:unknown-origin` | 0.6 | 26.0 |
| 9 | `func-value:calls-values` | 0.5 | 26.6 |
| 10 | `convert:value` | 0.5 | 27.0 |
| 11 | `recursion:through-format` | 0.4 | 27.4 |
| 12 | `func-value:no-contract` | 0.3 | 27.7 |
| 13 | `scoped:kept` | 0.3 | 27.9 |
| 14 | `assign:target` | 0.2 | 28.2 |
| 15 | `generic:called` | 0.2 | 28.4 |
| 16 | `handover:unknown-code` | 0.2 | 28.6 |
| 17 | `call:multi-value-args` | 0.2 | 28.8 |
| 18 | `format:slice-pack` | 0.2 | 29.1 |
| 19 | `convert:iface-no-contract` | 0.2 | 29.3 |
| 20 | `expr:index` | 0.2 | 29.5 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 17.2.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 3.3 | 20.5 |
| 2 | `recursion` | 3.1 | 23.6 |
| 3 | `func-value` | 0.9 | 24.6 |
| 4 | `convert` | 0.9 | 25.4 |
| 5 | `format` | 0.8 | 26.3 |
| 6 | `iface-method` | 0.8 | 27.1 |
| 7 | `global` | 0.9 | 27.9 |
| 8 | `error` | 0.9 | 28.8 |
| 9 | `call` | 0.4 | 29.3 |
| 10 | `json` | 0.4 | 29.7 |
| 11 | `generic` | 0.4 | 30.0 |
| 12 | `assign` | 0.4 | 30.4 |
| 13 | `type` | 0.3 | 30.8 |
| 14 | `expr` | 0.4 | 31.1 |
| 15 | `handover` | 0.3 | 31.4 |
| 16 | `dyntype` | 0.4 | 31.8 |
| 17 | `scoped` | 0.3 | 32.1 |
| 18 | `func-literal` | 0.3 | 32.4 |
| 19 | `copy` | 0.3 | 32.7 |
| 20 | `channel` | 0.2 | 32.9 |

### Callees without an entry

| callee | class | functions stopped | stopped alone |
| --- | --- | --- | --- |
| `reflect.ValueOf` | `no-entry:std` | 1.0 | 0.0 |
| `(reflect.Value).Type` | `no-entry:std` | 0.9 | 0.0 |
| `(reflect.Value).Kind` | `no-entry:std` | 0.8 | 0.0 |
| `(reflect.Value).Interface` | `no-entry:std` | 0.6 | 0.0 |
| `reflect.Indirect` | `no-entry:std` | 0.5 | 0.0 |
| `(reflect.Value).Set` | `no-entry:std` | 0.5 | 0.0 |
| `(reflect.Value).Elem` | `no-entry:std` | 0.4 | 0.0 |
| `(reflect.Value).Len` | `no-entry:std` | 0.4 | 0.0 |
| `(reflect.Value).IsValid` | `no-entry:std` | 0.3 | 0.0 |
| `(reflect.Value).IsNil` | `no-entry:std` | 0.3 | 0.0 |
| `(reflect.Value).Index` | `no-entry:std` | 0.3 | 0.0 |
| `(reflect.Value).String` | `no-entry:std` | 0.3 | 0.0 |
| `reflect.New` | `no-entry:std` | 0.2 | 0.0 |
| `(*strings.Reader).Read` | `no-entry:std` | 0.2 | 0.0 |
| `strings.NewReader` | `no-entry:std` | 0.2 | 0.0 |
| `reflect.TypeOf` | `no-entry:std` | 0.2 | 0.0 |
| `(reflect.Value).Bool` | `no-entry:std` | 0.2 | 0.0 |
| `math/rand.Float64` | `no-entry:std` | 0.2 | 0.2 |
| `sync/atomic.AddUint64` | `no-entry:std` | 0.2 | 0.2 |
| `sync/atomic.LoadUint64` | `no-entry:std` | 0.2 | 0.2 |
| `sync/atomic.StoreUint64` | `no-entry:std` | 0.2 | 0.2 |
| `errors.Join` | `no-entry:std` | 0.2 | 0.0 |
| `(reflect.Value).MapIndex` | `no-entry:std` | 0.2 | 0.0 |
| `context.Background` | `no-entry:std` | 0.2 | 0.0 |
| `(reflect.Value).FieldByIndex` | `no-entry:std` | 0.2 | 0.0 |
| `flag.Parse` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).SetMapIndex` | `no-entry:std` | 0.1 | 0.0 |
| `(*strings.Replacer).Replace` | `no-entry:std` | 0.1 | 0.1 |
| `(reflect.Value).CanAddr` | `no-entry:std` | 0.1 | 0.0 |
| `strconv.FormatFloat` | `no-entry:std` | 0.1 | 0.1 |
| `(reflect.Value).FieldByName` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).Float` | `no-entry:std` | 0.1 | 0.0 |
| `strconv.ParseFloat` | `no-entry:std` | 0.1 | 0.1 |
| `(reflect.Value).CanSet` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).Int` | `no-entry:std` | 0.1 | 0.0 |
| `io.ReadFull` | `no-entry:std` | 0.1 | 0.0 |
| `net/url.Parse` | `no-entry:std` | 0.1 | 0.0 |
| `(*math/big.Int).Cmp` | `no-entry:std` | 0.1 | 0.0 |
| `reflect.MakeMap` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).MapKeys` | `no-entry:std` | 0.1 | 0.0 |
| `strings.ContainsRune` | `no-entry:std` | 0.1 | 0.1 |
| `(*encoding/base64.Encoding).EncodeToString` | `no-entry:std` | 0.1 | 0.0 |
| `(*encoding/json.Decoder).Token` | `no-entry:std` | 0.1 | 0.0 |
| `(*net/url.URL).String` | `no-entry:std` | 0.1 | 0.0 |
| `reflect.Zero` | `no-entry:std` | 0.1 | 0.0 |
| `unicode.IsNumber` | `no-entry:std` | 0.1 | 0.1 |
| `(*bufio.Reader).UnreadRune` | `no-entry:std` | 0.1 | 0.1 |
| `(reflect.StructTag).Get` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).Field` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).Uint` | `no-entry:std` | 0.1 | 0.0 |

### Refusals made only when a proof fails

A census proves nothing, so it makes these wherever they are reached; the prover would often prove what they ask.

| class | functions met in | the only thing met | top details |
| --- | --- | --- | --- |
| `error:compare-unproved` | 0.0 | 0.0 |  |
| `format:length-unknown` | 0.0 | 0.0 |  |
| `global:unreliable` | 0.0 | 0.0 |  |
| `handover:apart-unproved` | 0.0 | 0.0 |  |

### Panics of the verifier (limit:internal)

- `compress/flate.(*fastEncL1).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x121e5a0?, 0x12f28d7cba00}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL2).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x121e5a0?, 0x12f28d7e0f40}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL3).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x121e5a0?, 0x12f28d7fbd80}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL4).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x121e5a0?, 0x12f28d91a500}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL5).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x121e5a0?, 0x12f28d935480}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL6).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x121e5a0?, 0x12f28d939780}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `crypto/tls.(*permanentError).Unwrap`: internal error: e.err at /home/spachava/.local/share/mise/installs/go/1.27.3/src/crypto/tls/conn.go:192:52 is checked as a conversion to error, which the list of conversions does not have there; at (*fnVerifier).evalConverted < (*fnVerifier).evalAs < (*fnVerifier).returnStmt < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).verify
- `os.Getwd`: runtime error: slice bounds out of range [58:57]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/coder/acp-go-sdk/example/gemini.main`: runtime error: slice bounds out of range [984:983]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/modelcontextprotocol/go-sdk/mcp.(*streamableServerConn).Write`: runtime error: slice bounds out of range [:-1]; at (*fnVerifier).rangeStmt.func8() < (*fnVerifier).unsupported < (*fnVerifier).branch < (*fnVerifier).appendTo < (*fnVerifier).assign < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt


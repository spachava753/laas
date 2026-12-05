# The census of vego (post-F44 and F45)

The output of `vegocensus summary` on the census files of the run recorded in vego/ROADMAP.md, "What stops vego on real code" (2026-12-05, after F44 and F45). The corpora: laas, without its vego package, whose functions are counted not loaded; the trial at 7746bd0 without findings/; the standard library of go1.27.3 without cmd, runtime, internal, vendor, syscall, unsafe, and text/template; and the 33 modules of vego/census.list. The last section weighs each module equally and leaves laas out, as the orchestrator ruled.

A function that gets through met no refusal of vego on the weakest contract, `// @Ensures True`; it is not verified. The census ran as a project that declares `sizes` and `inputs` in its trust file, and proved nothing.

## Corpus laas

- functions with a body: 2324, of which not loaded: 1974
- get through: 189 (8.1%), of which 0 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 1, with 5 statements not entered
- reach what only a declaration of the trust file allows: 23
- assume a callee, method, or function type of the module with the weakest contract: 231

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `package:not-loaded` | 1974 | 0 | 1974 | 1974 |  |
| `no-entry:std` | 85 | 38 | 71 | 0 | `os.Stat` (8, 0); `(*sync.Cond).Broadcast` (6, 1); `(*go/token.FileSet).Position` (5, 0) |
| `recursion:through-call` | 25 | 4 | 9 | 0 | `(*sync/atomic.Pointer[T]).CompareAndSwap` (9, 0); `(*sync/atomic.Pointer[T]).Load` (8, 1); `(*sync.Cond).Broadcast` (7, 1) |
| `recursion:through-method` | 25 | 9 | 19 | 0 | `(github.com/spachava753/laas/vego/internal/logic.Env).Qualified` (23, 7); `(github.com/spachava753/laas/vego/internal/logic.Env).Path` (4, 0); `(github.com/spachava753/laas/vego/internal/logic.Typer).PathType` (3, 0) |
| `error:unknown-origin` | 23 | 4 | 5 | 0 | `formatted` (13, 3); `errors.Is` (7, 0); `Error called` (4, 1) |
| `type:map-key` | 14 | 2 | 11 | 0 | `map[*github.com/spachava753/laas/cmd/vegocensus.fn]float64` (9, 2); `map[*github.com/spachava753/laas/vego/internal/logic.Term]int` (1, 0); `map[[32]byte]bool` (1, 0) |
| `assign:target` | 13 | 0 | 2 | 0 |  |
| `func-value:no-contract` | 12 | 2 | 3 | 0 | `func(*golang.org/x/tools/go/analysis.Pass) (any, error)` (3, 0); `func()` (2, 1); `func() int64` (1, 0) |
| `handover:unknown-code` | 12 | 0 | 1 | 0 |  |
| `recursion:through-value` | 12 | 0 | 4 | 0 | `paused` (7, 0); `match` (2, 0); `visit` (2, 0) |
| `append:in-expression` | 11 | 0 | 2 | 0 |  |
| `expr:index` | 11 | 0 | 2 | 0 | `map[*go/ast.Ident]go/types.Object` (3, 0); `map[*github.com/spachava753/laas/vego/internal/logic.Term]int` (2, 0); `map[*go/ast.SelectorExpr]*go/types.Selection` (2, 0) |
| `channel:use` | 10 | 0 | 1 | 0 | `<-chan struct{}` (8, 0); `<-chan time.Time` (3, 0); `chan struct{}` (3, 0) |
| `dyntype:assert` | 8 | 0 | 3 | 0 |  |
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
| `global:read` | 2 | 0 | 0 | 0 |  |
| `goroutine:go` | 2 | 0 | 0 | 0 |  |
| `json:encode` | 2 | 0 | 2 | 0 |  |
| `json:form` | 2 | 0 | 0 | 0 |  |
| `stmt:expression` | 2 | 0 | 0 | 0 |  |
| `type:array` | 2 | 2 | 2 | 0 | `strings: [5]string` (1, 1); `strings: [6]string` (1, 1) |
| `closure:recursive` | 1 | 0 | 1 | 0 |  |
| `convert:iface-no-contract` | 1 | 0 | 0 | 0 | `(go/types.Object).Exported` (1, 0) |
| `convert:value` | 1 | 1 | 1 | 0 | `[]rune to string` (1, 0); `string to []rune` (1, 0) |
| `func-literal:signature` | 1 | 0 | 1 | 0 |  |
| `generic:declared` | 1 | 0 | 1 | 1 |  |
| `no-entry:impossible` | 1 | 0 | 0 | 0 | `io.Copy` (1, 0) |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `package` | 1974 | 0 | 1974 | 1974 |  |
| `no-entry` | 85 | 40 | 73 | 0 |  |
| `recursion` | 53 | 16 | 32 | 0 |  |
| `error` | 23 | 4 | 5 | 0 |  |
| `type` | 17 | 6 | 14 | 0 |  |
| `generic` | 14 | 1 | 6 | 1 |  |
| `assign` | 13 | 1 | 4 | 0 |  |
| `func-value` | 12 | 2 | 3 | 0 |  |
| `handover` | 12 | 0 | 1 | 0 |  |
| `append` | 11 | 0 | 2 | 0 |  |
| `dyntype` | 11 | 0 | 4 | 0 |  |
| `expr` | 11 | 0 | 2 | 0 |  |
| `channel` | 10 | 0 | 1 | 0 |  |
| `convert` | 7 | 1 | 1 | 0 |  |
| `iface-method` | 6 | 0 | 0 | 0 |  |
| `json` | 6 | 2 | 4 | 0 |  |
| `format` | 5 | 2 | 2 | 0 |  |
| `select` | 5 | 0 | 1 | 0 |  |
| `stmt` | 5 | 0 | 0 | 0 |  |
| `call` | 4 | 0 | 0 | 0 |  |
| `recover` | 4 | 1 | 1 | 0 |  |
| `address-of` | 3 | 0 | 0 | 0 |  |
| `contract` | 3 | 1 | 3 | 0 |  |
| `global` | 2 | 0 | 0 | 0 |  |
| `goroutine` | 2 | 0 | 0 | 0 |  |
| `closure` | 1 | 0 | 1 | 0 |  |
| `func-literal` | 1 | 0 | 1 | 0 |  |

### Greedy order of classes

Get through with nothing fixed: 189.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 38 | 227 |
| 2 | `error:unknown-origin` | 9 | 236 |
| 3 | `recursion:through-method` | 9 | 245 |
| 4 | `func-value:no-contract` | 6 | 251 |
| 5 | `type:map-key` | 5 | 256 |
| 6 | `recursion:through-call` | 4 | 260 |
| 7 | `recursion:through-value` | 5 | 265 |
| 8 | `append:in-expression` | 4 | 269 |
| 9 | `expr:index` | 4 | 273 |
| 10 | `assign:target` | 4 | 277 |
| 11 | `handover:unknown-code` | 4 | 281 |
| 12 | `dyntype:assert` | 7 | 288 |
| 13 | `contract:unusable` | 3 | 291 |
| 14 | `format:runs-code` | 3 | 294 |
| 15 | `generic:type-args` | 3 | 297 |
| 16 | `no-entry:other` | 3 | 300 |
| 17 | `recover:call` | 3 | 303 |
| 18 | `assign:multi-value` | 2 | 305 |
| 19 | `call:initialiser-only` | 2 | 307 |
| 20 | `dyntype:errors-as` | 2 | 309 |

### Greedy order of groups

Get through with nothing fixed: 189.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 40 | 229 |
| 2 | `recursion` | 18 | 247 |
| 3 | `error` | 9 | 256 |
| 4 | `type` | 9 | 265 |
| 5 | `func-value` | 7 | 272 |
| 6 | `append` | 4 | 276 |
| 7 | `expr` | 4 | 280 |
| 8 | `assign` | 6 | 286 |
| 9 | `generic` | 4 | 290 |
| 10 | `handover` | 5 | 295 |
| 11 | `dyntype` | 9 | 304 |
| 12 | `json` | 5 | 309 |
| 13 | `format` | 4 | 313 |
| 14 | `iface-method` | 4 | 317 |
| 15 | `address-of` | 3 | 320 |
| 16 | `call` | 3 | 323 |
| 17 | `contract` | 3 | 326 |
| 18 | `convert` | 3 | 329 |
| 19 | `channel` | 3 | 332 |
| 20 | `stmt` | 4 | 336 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 189.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 40 | 229 |
| 2 | `error:unknown-origin` | 9 | 238 |
| 3 | `recursion:through-method` | 9 | 247 |
| 4 | `func-value:no-contract` | 6 | 253 |
| 5 | `recursion:through-call` | 5 | 258 |
| 6 | `type:map-key` | 5 | 263 |
| 7 | `recursion:through-value` | 5 | 268 |
| 8 | `append:in-expression` | 4 | 272 |
| 9 | `handover:unknown-code` | 5 | 277 |
| 10 | `dyntype:assert` | 7 | 284 |
| 11 | `expr:index` | 4 | 288 |
| 12 | `assign:target` | 4 | 292 |
| 13 | `type:array-elem` | 4 | 296 |
| 14 | `contract:unusable` | 3 | 299 |
| 15 | `format:runs-code` | 3 | 302 |
| 16 | `generic:type-args` | 3 | 305 |
| 17 | `json:decode` | 3 | 308 |
| 18 | `recover:call` | 3 | 311 |
| 19 | `assign:multi-value` | 2 | 313 |
| 20 | `call:initialiser-only` | 2 | 315 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 189.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 40 | 229 |
| 2 | `recursion` | 18 | 247 |
| 3 | `error` | 9 | 256 |
| 4 | `type` | 9 | 265 |
| 5 | `func-value` | 7 | 272 |
| 6 | `generic` | 5 | 277 |
| 7 | `json` | 5 | 282 |
| 8 | `append` | 5 | 287 |
| 9 | `handover` | 6 | 293 |
| 10 | `dyntype` | 9 | 302 |
| 11 | `expr` | 4 | 306 |
| 12 | `assign` | 8 | 314 |
| 13 | `convert` | 4 | 318 |
| 14 | `format` | 4 | 322 |
| 15 | `iface-method` | 4 | 326 |
| 16 | `call` | 3 | 329 |
| 17 | `channel` | 3 | 332 |
| 18 | `contract` | 3 | 335 |
| 19 | `recover` | 3 | 338 |
| 20 | `select` | 4 | 342 |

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
- get through: 133 (69.6%), of which 1 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 1, with 5 statements not entered
- reach what only a declaration of the trust file allows: 7
- assume a callee, method, or function type of the module with the weakest contract: 0

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `package:not-loaded` | 37 | 0 | 37 | 37 |  |
| `no-entry:std` | 9 | 2 | 5 | 0 | `flag.Parse` (2, 0); `(*bufio.Scanner).Buffer` (1, 0); `(*encoding/json.Decoder).DisallowUnknownFields` (1, 0) |
| `iface-method:no-contract` | 8 | 6 | 6 | 0 | `(sort.Interface).Len` (5, 2); `(sort.Interface).Swap` (4, 0); `(sort.Interface).Less` (2, 0) |
| `error:unknown-origin` | 7 | 1 | 1 | 0 | `formatted` (6, 1); `Error called` (1, 0) |
| `no-entry:other` | 3 | 0 | 1 | 0 | `(*github.com/modelcontextprotocol/go-sdk/mcp.Server).Run` (1, 0); `github.com/modelcontextprotocol/go-sdk/mcp.AddTool` (1, 0); `github.com/modelcontextprotocol/go-sdk/mcp.NewServer` (1, 0) |
| `json:encode` | 2 | 0 | 2 | 0 |  |
| `json:form` | 2 | 0 | 1 | 0 |  |
| `append:in-expression` | 1 | 0 | 0 | 0 |  |
| `call:initialiser-only` | 1 | 0 | 0 | 0 |  |
| `convert:iface-foreign-impl` | 1 | 0 | 0 | 0 |  |
| `format:runs-code` | 1 | 0 | 0 | 0 |  |
| `func-value:calls-values` | 1 | 0 | 0 | 0 |  |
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
| `no-entry` | 9 | 2 | 6 | 0 |  |
| `iface-method` | 8 | 6 | 6 | 0 |  |
| `error` | 7 | 1 | 1 | 0 |  |
| `json` | 4 | 1 | 4 | 0 |  |
| `generic` | 3 | 0 | 1 | 1 |  |
| `func-value` | 2 | 0 | 0 | 0 |  |
| `handover` | 2 | 0 | 1 | 0 |  |
| `append` | 1 | 0 | 0 | 0 |  |
| `call` | 1 | 0 | 0 | 0 |  |
| `convert` | 1 | 0 | 0 | 0 |  |
| `format` | 1 | 0 | 0 | 0 |  |
| `global` | 1 | 0 | 1 | 0 |  |
| `scoped` | 1 | 0 | 1 | 0 |  |

### Greedy order of classes

Get through with nothing fixed: 133.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `iface-method:no-contract` | 6 | 139 |
| 2 | `no-entry:std` | 2 | 141 |
| 3 | `error:unknown-origin` | 2 | 143 |
| 4 | `handover:unknown-code` | 1 | 144 |
| 5 | `json:decode` | 1 | 145 |
| 6 | `json:form` | 1 | 146 |

### Greedy order of groups

Get through with nothing fixed: 133.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `iface-method` | 6 | 139 |
| 2 | `no-entry` | 2 | 141 |
| 3 | `error` | 2 | 143 |
| 4 | `json` | 2 | 145 |
| 5 | `generic` | 2 | 147 |
| 6 | `append` | 1 | 148 |
| 7 | `func-value` | 1 | 149 |
| 8 | `handover` | 1 | 150 |
| 9 | `global` | 1 | 151 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 133.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `iface-method:no-contract` | 6 | 139 |
| 2 | `no-entry:std` | 2 | 141 |
| 3 | `error:unknown-origin` | 2 | 143 |
| 4 | `func-value:no-contract` | 1 | 144 |
| 5 | `generic:iterator` | 1 | 145 |
| 6 | `handover:unknown-code` | 1 | 146 |
| 7 | `json:decode` | 1 | 147 |
| 8 | `json:form` | 1 | 148 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 133.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `iface-method` | 6 | 139 |
| 2 | `no-entry` | 2 | 141 |
| 3 | `error` | 2 | 143 |
| 4 | `json` | 2 | 145 |
| 5 | `generic` | 2 | 147 |
| 6 | `append` | 1 | 148 |
| 7 | `func-value` | 1 | 149 |
| 8 | `handover` | 1 | 150 |
| 9 | `global` | 1 | 151 |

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
- get through: 4691 (43.3%), of which 10 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 279, with 3089 statements not entered
- reach what only a declaration of the trust file allows: 51
- assume a callee, method, or function type of the module with the weakest contract: 7209

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion:through-call` | 2784 | 1136 | 1861 | 64 | `(*sync.Pool).Get` (181, 38); `(*sync.Pool).Put` (177, 87); `(*sync.Once).Do` (141, 48) |
| `recursion:through-method` | 1965 | 699 | 1101 | 44 | `(io.Writer).Write` (178, 61); `(go/ast.Node).Pos` (143, 30); `(io.Reader).Read` (104, 48) |
| `func-value:calls-values` | 792 | 186 | 344 | 25 |  |
| `recursion:through-value` | 572 | 155 | 267 | 12 | `fn` (94, 30); `f` (76, 36); `state` (20, 4) |
| `type:uintptr` | 388 | 86 | 275 | 11 | `uintptr` (168, 37); `reflect.flag` (134, 36); `syscall.Errno` (115, 9) |
| `dyntype:assert` | 354 | 39 | 164 | 11 |  |
| `func-value:no-contract` | 339 | 64 | 136 | 16 | `func()` (52, 6); `encoding/json/v2.marshaler` (18, 0); `encoding/json/v2.unmarshaler` (17, 0) |
| `assign:target` | 301 | 77 | 141 | 7 |  |
| `convert:to-error` | 272 | 34 | 71 | 8 |  |
| `global:read` | 232 | 55 | 129 | 12 |  |
| `type:unsafe-pointer` | 201 | 15 | 107 | 8 | `unsafe.Pointer` (201, 15) |
| `convert:value` | 182 | 6 | 6 | 7 | `uintptr to int` (20, 0); `unsafe.Pointer to *internal/unsafeheader.Slice` (17, 0); `unsafe.Pointer to *reflect.structType` (15, 0) |
| `error:unknown-origin` | 180 | 22 | 29 | 10 | `formatted` (86, 6); `Error called` (68, 15); `errors.Is` (19, 0) |
| `generic:called` | 165 | 38 | 81 | 6 | `os.doInRoot` (15, 0); `reflect.TypeAssert` (14, 0); `encoding/json/internal/jsonwire.NewInvalidCharacterError` (11, 0) |
| `generic:declared` | 163 | 0 | 163 | 163 |  |
| `channel:use` | 145 | 16 | 60 | 5 | `<-chan struct{}` (54, 0); `chan struct{}` (45, 2); `chan bool` (20, 1) |
| `dyntype:switch` | 141 | 21 | 58 | 2 |  |
| `call:builtin` | 136 | 44 | 52 | 1 | `clear` (37, 14); `imag` (29, 0); `real` (28, 0) |
| `convert:iface-no-contract` | 127 | 19 | 46 | 1 | `(text/template/parse.Node).Position` (22, 11); `(go/types.Object).Exported` (20, 1); `(sync.Locker).Lock` (12, 0) |
| `global:followed-code` | 127 | 0 | 18 | 1 |  |
| `type:array-in-struct` | 119 | 57 | 105 | 4 | `numbers: *image/jpeg.decoder` (30, 12); `numbers: *compress/flate.huffmanEncoder` (26, 13); `numbers: *image/jpeg.encoder` (12, 8) |
| `type:map-key` | 119 | 17 | 67 | 3 | `go/ast.CommentMap` (6, 0); `map[*crypto/x509.policyGraphNode]bool` (5, 1); `map[*encoding/gob.typeInfo]bool` (5, 0) |
| `package:not-loaded` | 116 | 0 | 116 | 116 |  |
| `handover:unknown-code` | 111 | 18 | 28 | 5 |  |
| `recursion:through-format` | 106 | 24 | 39 | 5 | `fmt.Errorf` (66, 2); `fmt.Sprintf` (24, 10); `log.Printf` (11, 8) |
| `expr:index` | 91 | 3 | 15 | 3 | `[128]byte` (9, 0); `[1]uintptr` (6, 0); `[50]uintptr` (6, 0) |
| `recursion:through-trusted` | 80 | 21 | 39 | 6 |  |
| `format:runs-code` | 74 | 14 | 19 | 2 |  |
| `error:sentinel` | 70 | 12 | 29 | 3 |  |
| `generic:method-call` | 65 | 25 | 39 | 2 |  |
| `type:array` | 64 | 12 | 22 | 0 | `numbers: [1]uintptr` (6, 0); `numbers: [50]uintptr` (6, 0); `structs: [16]unicode/utf8.acceptRange` (6, 4) |
| `select:statement` | 62 | 4 | 16 | 3 |  |
| `expr:value-shape` | 54 | 32 | 37 | 3 |  |
| `type:complex` | 52 | 8 | 38 | 3 | `complex128` (52, 8); `complex64` (1, 0) |
| `goroutine:go` | 51 | 2 | 4 | 2 |  |
| `append:in-expression` | 47 | 15 | 29 | 2 |  |
| `format:slice-pack` | 40 | 11 | 32 | 0 |  |
| `scoped:kept` | 40 | 1 | 32 | 12 |  |
| `contract:unusable` | 38 | 4 | 12 | 6 |  |
| `assign:multi-value` | 36 | 1 | 21 | 0 |  |
| `generic:type-args` | 36 | 8 | 14 | 0 |  |
| `pointer:to-non-struct` | 36 | 2 | 9 | 2 | `*unsafe.Pointer` (13, 0); `*uintptr` (10, 0); `*encoding/json/v2.seenPointers` (7, 0) |
| `recover:call` | 35 | 10 | 16 | 1 |  |
| `stmt:goto` | 34 | 3 | 12 | 10 |  |
| `limit:paths` | 33 | 0 | 2 | 33 |  |
| `pointer:to-array` | 33 | 7 | 17 | 0 | `numbers: *hash/crc32.Table` (4, 0); `arrays: *hash/crc32.slicing8Table` (3, 0); `numbers: image/jpeg.block` (3, 0) |
| `convert:iface-by-contract` | 32 | 0 | 6 | 3 |  |
| `convert:iface-states` | 30 | 4 | 7 | 1 |  |
| `func-value:trusted-callee` | 30 | 0 | 6 | 4 |  |
| `copy:elements` | 29 | 6 | 12 | 2 |  |
| `convert:multi-value` | 28 | 1 | 6 | 1 |  |
| `scoped:written` | 27 | 0 | 22 | 3 |  |
| `generic:iterator` | 26 | 8 | 10 | 1 |  |
| `stmt:expression` | 25 | 0 | 8 | 1 |  |
| `stmt:range-other` | 24 | 0 | 6 | 0 | `map[*crypto/x509.policyGraphNode]bool` (3, 0); `map[net.Conn]net/http.ConnState` (3, 0); `go/ast.CommentMap` (2, 0) |
| `func-literal:signature` | 22 | 0 | 22 | 1 |  |
| `convert:unplaced` | 20 | 0 | 0 | 0 |  |
| `global:assign` | 17 | 3 | 4 | 0 |  |
| `annotation:unreadable` | 15 | 0 | 0 | 14 |  |
| `func-value:made-from` | 14 | 0 | 6 | 0 |  |
| `call:multi-value-args` | 13 | 5 | 9 | 0 |  |
| `scoped:hidden` | 12 | 2 | 12 | 1 |  |
| `func-value:method-expr` | 11 | 1 | 4 | 3 |  |
| `type:iface-literal` | 11 | 2 | 5 | 0 | `net.Error` (10, 2); `testing.fuzzCrashError` (1, 0) |
| `convert:iface-wraps-writer` | 8 | 1 | 7 | 6 |  |
| `defer:in-loop` | 8 | 1 | 2 | 0 |  |
| `func-literal:captures` | 8 | 6 | 7 | 0 |  |
| `global:type` | 8 | 1 | 5 | 0 |  |
| `limit:facts` | 8 | 0 | 0 | 8 |  |
| `limit:internal` | 8 | 0 | 7 | 8 |  |
| `type:array-elem` | 8 | 1 | 3 | 0 | `numbers: [2]uint64` (4, 0); `numbers: [2]uint16` (1, 1); `numbers: [32]byte` (1, 0) |
| `iface-method:form` | 7 | 2 | 7 | 0 |  |
| `json:form` | 7 | 3 | 6 | 0 |  |
| `copy:value-with-state` | 6 | 2 | 6 | 0 |  |
| `exit:context` | 6 | 0 | 0 | 0 |  |
| `operator:nil-compare` | 6 | 0 | 0 | 0 | `*crypto/mldsa.PrivateKey` (2, 0); `<-chan struct{}` (2, 0); `<-chan time.Time` (1, 0) |
| `convert:iface-array` | 5 | 0 | 0 | 1 | `numbers: [1]unsafe.Pointer` (1, 0); `numbers: [4]byte` (1, 0); `numbers: reflect.layoutType` (1, 0) |
| `defer:form` | 5 | 0 | 0 | 1 |  |
| `stmt:range-form` | 5 | 2 | 3 | 0 |  |
| `func-value:method-value` | 3 | 0 | 1 | 0 |  |
| `json:encode` | 3 | 0 | 2 | 0 |  |
| `closure:recursive` | 2 | 0 | 2 | 0 |  |
| `json:decode` | 2 | 2 | 2 | 0 |  |
| `limit:attempts` | 2 | 0 | 0 | 2 |  |
| `limit:formula` | 2 | 0 | 0 | 2 |  |
| `call:form` | 1 | 0 | 0 | 0 |  |
| `call:initialiser-only` | 1 | 0 | 0 | 0 |  |
| `func-literal:value` | 1 | 0 | 0 | 0 |  |
| `handover:sort` | 1 | 0 | 0 | 0 |  |
| `operator:pointer` | 1 | 0 | 1 | 0 |  |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion` | 4263 | 2423 | 3307 | 77 |  |
| `func-value` | 1085 | 260 | 497 | 35 |  |
| `type` | 805 | 216 | 622 | 17 |  |
| `convert` | 658 | 68 | 149 | 25 |  |
| `dyntype` | 455 | 60 | 222 | 13 |  |
| `generic` | 445 | 79 | 307 | 172 |  |
| `global` | 366 | 61 | 156 | 13 |  |
| `assign` | 313 | 85 | 162 | 7 |  |
| `error` | 244 | 34 | 58 | 12 |  |
| `call` | 151 | 49 | 61 | 1 |  |
| `channel` | 145 | 16 | 60 | 5 |  |
| `expr` | 144 | 35 | 52 | 6 |  |
| `package` | 116 | 0 | 116 | 116 |  |
| `format` | 114 | 25 | 51 | 2 |  |
| `handover` | 112 | 18 | 28 | 5 |  |
| `stmt` | 88 | 5 | 29 | 11 |  |
| `scoped` | 70 | 3 | 66 | 14 |  |
| `pointer` | 69 | 9 | 26 | 2 |  |
| `select` | 62 | 4 | 16 | 3 |  |
| `limit` | 52 | 0 | 9 | 52 |  |
| `goroutine` | 51 | 2 | 4 | 2 |  |
| `append` | 47 | 15 | 29 | 2 |  |
| `contract` | 38 | 4 | 12 | 6 |  |
| `copy` | 35 | 8 | 18 | 2 |  |
| `recover` | 35 | 10 | 16 | 1 |  |
| `func-literal` | 31 | 6 | 29 | 1 |  |
| `annotation` | 15 | 0 | 0 | 14 |  |
| `json` | 12 | 5 | 10 | 0 |  |
| `defer` | 11 | 1 | 2 | 1 |  |
| `iface-method` | 7 | 2 | 7 | 0 |  |
| `operator` | 7 | 0 | 1 | 0 |  |
| `exit` | 6 | 0 | 0 | 0 |  |
| `closure` | 2 | 0 | 2 | 0 |  |

### Greedy order of classes

Get through with nothing fixed: 4691.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1136 | 5827 |
| 2 | `recursion:through-method` | 930 | 6757 |
| 3 | `func-value:calls-values` | 386 | 7143 |
| 4 | `recursion:through-value` | 294 | 7437 |
| 5 | `func-value:no-contract` | 154 | 7591 |
| 6 | `dyntype:assert` | 147 | 7738 |
| 7 | `type:uintptr` | 131 | 7869 |
| 8 | `convert:to-error` | 169 | 8038 |
| 9 | `global:read` | 130 | 8168 |
| 10 | `assign:target` | 138 | 8306 |
| 11 | `generic:called` | 108 | 8414 |
| 12 | `error:unknown-origin` | 88 | 8502 |
| 13 | `convert:iface-no-contract` | 83 | 8585 |
| 14 | `dyntype:switch` | 79 | 8664 |
| 15 | `type:array-in-struct` | 76 | 8740 |
| 16 | `call:builtin` | 77 | 8817 |
| 17 | `global:followed-code` | 69 | 8886 |
| 18 | `recursion:through-format` | 64 | 8950 |
| 19 | `recursion:through-trusted` | 59 | 9009 |
| 20 | `handover:unknown-code` | 54 | 9063 |

### Greedy order of groups

Get through with nothing fixed: 4691.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2423 | 7114 |
| 2 | `func-value` | 593 | 7707 |
| 3 | `type` | 314 | 8021 |
| 4 | `convert` | 429 | 8450 |
| 5 | `dyntype` | 250 | 8700 |
| 6 | `global` | 219 | 8919 |
| 7 | `assign` | 207 | 9126 |
| 8 | `generic` | 214 | 9340 |
| 9 | `error` | 176 | 9516 |
| 10 | `call` | 130 | 9646 |
| 11 | `expr` | 101 | 9747 |
| 12 | `format` | 95 | 9842 |
| 13 | `handover` | 75 | 9917 |
| 14 | `pointer` | 64 | 9981 |
| 15 | `stmt` | 48 | 10029 |
| 16 | `channel` | 60 | 10089 |
| 17 | `append` | 43 | 10132 |
| 18 | `scoped` | 42 | 10174 |
| 19 | `select` | 40 | 10214 |
| 20 | `goroutine` | 43 | 10257 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 4691.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1136 | 5827 |
| 2 | `recursion:through-method` | 931 | 6758 |
| 3 | `func-value:calls-values` | 386 | 7144 |
| 4 | `recursion:through-value` | 294 | 7438 |
| 5 | `func-value:no-contract` | 154 | 7592 |
| 6 | `dyntype:assert` | 147 | 7739 |
| 7 | `type:uintptr` | 131 | 7870 |
| 8 | `convert:to-error` | 169 | 8039 |
| 9 | `global:read` | 131 | 8170 |
| 10 | `assign:target` | 138 | 8308 |
| 11 | `generic:called` | 108 | 8416 |
| 12 | `error:unknown-origin` | 88 | 8504 |
| 13 | `convert:iface-no-contract` | 83 | 8587 |
| 14 | `dyntype:switch` | 79 | 8666 |
| 15 | `type:array-in-struct` | 76 | 8742 |
| 16 | `call:builtin` | 77 | 8819 |
| 17 | `global:followed-code` | 69 | 8888 |
| 18 | `recursion:through-format` | 64 | 8952 |
| 19 | `recursion:through-trusted` | 59 | 9011 |
| 20 | `handover:unknown-code` | 54 | 9065 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 4691.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2424 | 7115 |
| 2 | `func-value` | 593 | 7708 |
| 3 | `type` | 319 | 8027 |
| 4 | `convert` | 429 | 8456 |
| 5 | `dyntype` | 251 | 8707 |
| 6 | `global` | 222 | 8929 |
| 7 | `assign` | 209 | 9138 |
| 8 | `generic` | 216 | 9354 |
| 9 | `error` | 176 | 9530 |
| 10 | `call` | 130 | 9660 |
| 11 | `expr` | 105 | 9765 |
| 12 | `format` | 97 | 9862 |
| 13 | `handover` | 75 | 9937 |
| 14 | `pointer` | 64 | 10001 |
| 15 | `channel` | 46 | 10047 |
| 16 | `append` | 43 | 10090 |
| 17 | `scoped` | 42 | 10132 |
| 18 | `stmt` | 42 | 10174 |
| 19 | `select` | 40 | 10214 |
| 20 | `goroutine` | 43 | 10257 |

### Callees without an entry

| callee | class | functions stopped | stopped alone |
| --- | --- | --- | --- |

### Refusals made only when a proof fails

A census proves nothing, so it makes these wherever they are reached; the prover would often prove what they ask.

| class | functions met in | the only thing met | top details |
| --- | --- | --- | --- |
| `error:compare-unproved` | 34 | 0 |  |
| `format:length-unknown` | 2 | 0 |  |
| `global:unreliable` | 24 | 10 |  |

### Panics of the verifier (limit:internal)

- `compress/flate.(*fastEncL1).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x12cf420?, 0x1f6b4b270a00}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL2).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x12cf420?, 0x1f6b4b732a00}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL3).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x12cf420?, 0x1f6b4b91f000}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL4).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x12cf420?, 0x1f6b4b9675c0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL5).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x12cf420?, 0x1f6b4bb03800}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL6).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x12cf420?, 0x1f6b45b7b440}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `crypto/tls.(*permanentError).Unwrap`: internal error: e.err at /home/spachava/.local/share/mise/installs/go/1.27.3/src/crypto/tls/conn.go:192:52 is checked as a conversion to error, which the list of conversions does not have there; at (*fnVerifier).evalConverted < (*fnVerifier).evalAs < (*fnVerifier).returnStmt < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).verify
- `os.Getwd`: runtime error: slice bounds out of range [58:57]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1

Functions of generated files, left out of every count above: 802.

## Corpus modules

- functions with a body: 5015, of which not loaded: 0
- get through: 2538 (50.6%), of which 2 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 181, with 1314 statements not entered
- reach what only a declaration of the trust file allows: 56
- assume a callee, method, or function type of the module with the weakest contract: 2756

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry:std` | 822 | 275 | 569 | 18 | `reflect.ValueOf` (89, 0); `(reflect.Value).Type` (85, 0); `(reflect.Value).Kind` (69, 1) |
| `recursion:through-call` | 568 | 145 | 260 | 11 | `fmt.Errorf` (57, 0); `reflect.ValueOf` (49, 10); `github.com/modelcontextprotocol/go-sdk/internal/json.Unmarshal` (43, 21) |
| `recursion:through-method` | 311 | 58 | 112 | 10 | `(github.com/go-sql-driver/mysql.Logger).Print` (53, 17); `(io.Closer).Close` (32, 3); `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (26, 1) |
| `recursion:through-value` | 256 | 120 | 176 | 2 | `cb` (62, 54); `tree.Comparator` (31, 24); `f` (17, 2) |
| `func-value:calls-values` | 253 | 70 | 108 | 6 |  |
| `error:unknown-origin` | 220 | 18 | 33 | 7 | `formatted` (176, 8); `Error called` (27, 5); `errors.Is` (20, 0) |
| `iface-method:no-contract` | 198 | 28 | 66 | 9 | `(reflect.Type).Kind` (71, 9); `(reflect.Type).Elem` (56, 0); `(reflect.Type).Field` (18, 0) |
| `format:runs-code` | 181 | 72 | 81 | 4 |  |
| `func-value:no-contract` | 157 | 25 | 58 | 8 | `func()` (15, 1); `func() *github.com/dlclark/regexp2/syntax.CharSet` (10, 9); `context.CancelCauseFunc` (7, 0) |
| `generic:declared` | 150 | 0 | 150 | 150 |  |
| `channel:use` | 115 | 20 | 43 | 1 | `chan struct{}` (48, 2); `<-chan struct{}` (40, 3); `<-chan time.Time` (10, 0) |
| `assign:target` | 112 | 25 | 44 | 3 |  |
| `recursion:through-format` | 104 | 39 | 64 | 4 | `fmt.Errorf` (55, 25); `fmt.Sprintf` (51, 13); `fmt.Fprintf` (3, 0) |
| `handover:unknown-code` | 97 | 27 | 38 | 4 |  |
| `generic:called` | 96 | 27 | 56 | 2 | `github.com/modelcontextprotocol/go-sdk/mcp.orZero` (23, 0); `github.com/modelcontextprotocol/go-sdk/mcp.handleSend` (19, 0); `github.com/modelcontextprotocol/go-sdk/mcp.AddTool` (17, 1) |
| `convert:iface-no-contract` | 82 | 6 | 55 | 1 | `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (50, 0); `(net/http.Handler).ServeHTTP` (5, 0); `(context.Context).Deadline` (3, 1) |
| `type:map-key` | 66 | 18 | 37 | 1 | `map[interface{}]interface{}` (9, 7); `map[*github.com/modelcontextprotocol/go-sdk/mcp.ServerSession]github.com/modelcontextprotocol/go-sdk/jsonrpc.ID` (8, 0); `map[interface{}]struct{}` (8, 6) |
| `convert:to-error` | 63 | 19 | 23 | 1 |  |
| `dyntype:assert` | 62 | 4 | 29 | 2 |  |
| `json:encode` | 59 | 27 | 39 | 1 |  |
| `global:read` | 58 | 18 | 23 | 5 |  |
| `scoped:kept` | 57 | 1 | 54 | 1 |  |
| `convert:value` | 47 | 30 | 37 | 1 | `[]rune to string` (30, 18); `string to []rune` (15, 8); `unsafe.Pointer to *string` (3, 0) |
| `select:statement` | 47 | 0 | 17 | 0 |  |
| `json:decode` | 38 | 6 | 26 | 0 |  |
| `goroutine:go` | 37 | 1 | 2 | 0 |  |
| `no-entry:other` | 36 | 6 | 16 | 0 | `(*golang.org/x/oauth2.Config).Exchange` (7, 0); `(*golang.org/x/oauth2.Token).Extra` (6, 1); `golang.org/x/oauth2.SetAuthURLParam` (6, 1) |
| `address-of:other` | 35 | 0 | 0 | 0 | `elements` (12, 0); `claims` (2, 0); `mbe` (2, 0) |
| `call:multi-value-args` | 30 | 28 | 30 | 0 |  |
| `expr:index` | 30 | 5 | 10 | 1 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (9, 2); `map[reflect.Type]bool` (4, 0); `github.com/google/go-cmp/cmp/cmpopts.typesFilter` (2, 0) |
| `assign:multi-value` | 28 | 7 | 12 | 1 |  |
| `generic:method-call` | 27 | 2 | 7 | 0 |  |
| `convert:multi-value` | 26 | 0 | 8 | 1 |  |
| `copy:elements` | 25 | 15 | 20 | 0 |  |
| `stmt:range-other` | 25 | 5 | 13 | 1 | `map[interface{}]struct{}` (9, 3); `map[interface{}]interface{}` (3, 2); `map[float64]string` (2, 0) |
| `call:builtin` | 24 | 4 | 5 | 1 | `close` (19, 3); `copy` (4, 1); `imag` (1, 0) |
| `convert:unplaced` | 24 | 0 | 0 | 0 |  |
| `dyntype:switch` | 24 | 0 | 5 | 1 |  |
| `json:form` | 21 | 0 | 3 | 0 |  |
| `append:in-expression` | 20 | 6 | 8 | 0 |  |
| `format:slice-pack` | 19 | 11 | 14 | 0 |  |
| `func-literal:signature` | 19 | 0 | 19 | 2 |  |
| `generic:type-args` | 18 | 1 | 6 | 0 |  |
| `expr:value-shape` | 16 | 6 | 7 | 0 |  |
| `func-value:made-from` | 13 | 2 | 2 | 1 |  |
| `generic:iterator` | 12 | 1 | 5 | 1 |  |
| `global:type` | 12 | 0 | 4 | 0 |  |
| `limit:paths` | 12 | 0 | 1 | 12 |  |
| `call:initialiser-only` | 11 | 6 | 7 | 0 |  |
| `convert:iface-foreign-impl` | 11 | 0 | 0 | 2 |  |
| `stmt:expression` | 11 | 0 | 2 | 0 |  |
| `stmt:goto` | 10 | 4 | 9 | 4 |  |
| `type:uintptr` | 10 | 1 | 4 | 0 | `uintptr` (10, 1); `syscall.Errno` (1, 0) |
| `pointer:to-non-struct` | 9 | 1 | 7 | 1 | `*github.com/google/go-cmp/cmp.pointerReferences` (8, 1); `*uintptr` (1, 0) |
| `func-literal:value` | 8 | 1 | 8 | 0 |  |
| `no-entry:impossible` | 8 | 0 | 4 | 1 | `io.Copy` (6, 0); `(*bytes.Buffer).ReadFrom` (1, 0); `io.CopyN` (1, 0) |
| `recover:call` | 8 | 0 | 2 | 1 |  |
| `type:array` | 8 | 7 | 7 | 0 | `arrays: [6][2]float64` (3, 2); `arrays: [3][3]float64` (1, 0); `references, N > 8: [25]reflect.Type` (1, 1) |
| `expr:other` | 7 | 0 | 5 | 0 |  |
| `type:unsafe-pointer` | 7 | 1 | 5 | 0 | `unsafe.Pointer` (7, 1) |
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
| `operator:nil-compare` | 3 | 0 | 0 | 0 | `<-chan struct{}` (2, 0); `chan struct{}` (1, 0) |
| `stmt:range-form` | 3 | 2 | 2 | 0 |  |
| `type:array-elem` | 3 | 1 | 1 | 0 | `numbers: github.com/google/uuid.UUID` (1, 1); `numbers: github.com/lucasb-eyer/go-colorful.edgeIdxs` (1, 0); `structs: [2]github.com/google/go-cmp/cmp/internal/value.Pointer` (1, 0) |
| `closure:recursive` | 2 | 0 | 2 | 0 |  |
| `contract:unusable` | 2 | 0 | 0 | 0 |  |
| `convert:iface-wraps-writer` | 2 | 0 | 0 | 1 |  |
| `error:sentinel` | 2 | 2 | 2 | 0 |  |
| `func-literal:captures` | 2 | 0 | 0 | 0 |  |
| `generic:as-value` | 2 | 0 | 0 | 0 |  |
| `global:assign` | 2 | 1 | 2 | 0 |  |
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
| `recursion` | 1048 | 397 | 612 | 15 |  |
| `no-entry` | 845 | 282 | 589 | 18 |  |
| `func-value` | 394 | 102 | 168 | 12 |  |
| `generic` | 291 | 39 | 224 | 153 |  |
| `convert` | 239 | 59 | 123 | 7 |  |
| `error` | 222 | 20 | 35 | 7 |  |
| `iface-method` | 204 | 29 | 69 | 9 |  |
| `format` | 200 | 83 | 95 | 4 |  |
| `assign` | 128 | 34 | 56 | 4 |  |
| `channel` | 115 | 20 | 43 | 1 |  |
| `json` | 107 | 38 | 68 | 1 |  |
| `handover` | 101 | 27 | 38 | 4 |  |
| `type` | 98 | 29 | 55 | 4 |  |
| `dyntype` | 81 | 4 | 34 | 3 |  |
| `global` | 72 | 19 | 29 | 5 |  |
| `call` | 65 | 38 | 42 | 1 |  |
| `scoped` | 59 | 1 | 58 | 2 |  |
| `expr` | 50 | 11 | 22 | 1 |  |
| `stmt` | 49 | 11 | 26 | 5 |  |
| `select` | 47 | 0 | 17 | 0 |  |
| `goroutine` | 37 | 1 | 2 | 0 |  |
| `address-of` | 35 | 0 | 0 | 0 |  |
| `func-literal` | 29 | 1 | 27 | 2 |  |
| `copy` | 26 | 16 | 21 | 0 |  |
| `append` | 20 | 6 | 8 | 0 |  |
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

Get through with nothing fixed: 2538.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 275 | 2813 |
| 2 | `recursion:through-call` | 193 | 3006 |
| 3 | `recursion:through-value` | 135 | 3141 |
| 4 | `recursion:through-method` | 101 | 3242 |
| 5 | `func-value:calls-values` | 109 | 3351 |
| 6 | `iface-method:no-contract` | 90 | 3441 |
| 7 | `format:runs-code` | 96 | 3537 |
| 8 | `recursion:through-format` | 78 | 3615 |
| 9 | `error:unknown-origin` | 77 | 3692 |
| 10 | `convert:iface-no-contract` | 63 | 3755 |
| 11 | `func-value:no-contract` | 57 | 3812 |
| 12 | `generic:called` | 55 | 3867 |
| 13 | `handover:unknown-code` | 50 | 3917 |
| 14 | `assign:target` | 48 | 3965 |
| 15 | `convert:to-error` | 40 | 4005 |
| 16 | `json:encode` | 41 | 4046 |
| 17 | `convert:value` | 37 | 4083 |
| 18 | `global:read` | 36 | 4119 |
| 19 | `scoped:kept` | 36 | 4155 |
| 20 | `channel:use` | 36 | 4191 |

### Greedy order of groups

Get through with nothing fixed: 2538.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 397 | 2935 |
| 2 | `no-entry` | 369 | 3304 |
| 3 | `func-value` | 181 | 3485 |
| 4 | `convert` | 146 | 3631 |
| 5 | `format` | 116 | 3747 |
| 6 | `iface-method` | 112 | 3859 |
| 7 | `error` | 105 | 3964 |
| 8 | `generic` | 92 | 4056 |
| 9 | `json` | 66 | 4122 |
| 10 | `assign` | 61 | 4183 |
| 11 | `handover` | 64 | 4247 |
| 12 | `dyntype` | 58 | 4305 |
| 13 | `global` | 55 | 4360 |
| 14 | `type` | 57 | 4417 |
| 15 | `call` | 54 | 4471 |
| 16 | `expr` | 42 | 4513 |
| 17 | `scoped` | 41 | 4554 |
| 18 | `channel` | 44 | 4598 |
| 19 | `stmt` | 34 | 4632 |
| 20 | `select` | 32 | 4664 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 2549.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 275 | 2824 |
| 2 | `recursion:through-call` | 196 | 3020 |
| 3 | `recursion:through-value` | 135 | 3155 |
| 4 | `recursion:through-method` | 101 | 3256 |
| 5 | `func-value:calls-values` | 110 | 3366 |
| 6 | `iface-method:no-contract` | 91 | 3457 |
| 7 | `format:runs-code` | 97 | 3554 |
| 8 | `error:unknown-origin` | 91 | 3645 |
| 9 | `recursion:through-format` | 79 | 3724 |
| 10 | `convert:iface-no-contract` | 63 | 3787 |
| 11 | `func-value:no-contract` | 58 | 3845 |
| 12 | `generic:called` | 57 | 3902 |
| 13 | `handover:unknown-code` | 53 | 3955 |
| 14 | `assign:target` | 48 | 4003 |
| 15 | `convert:to-error` | 41 | 4044 |
| 16 | `json:encode` | 44 | 4088 |
| 17 | `global:read` | 39 | 4127 |
| 18 | `convert:value` | 38 | 4165 |
| 19 | `scoped:kept` | 36 | 4201 |
| 20 | `channel:use` | 36 | 4237 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 2549.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 400 | 2949 |
| 2 | `no-entry` | 363 | 3312 |
| 3 | `func-value` | 184 | 3496 |
| 4 | `convert` | 146 | 3642 |
| 5 | `format` | 117 | 3759 |
| 6 | `iface-method` | 111 | 3870 |
| 7 | `error` | 108 | 3978 |
| 8 | `generic` | 93 | 4071 |
| 9 | `json` | 90 | 4161 |
| 10 | `assign` | 66 | 4227 |
| 11 | `handover` | 66 | 4293 |
| 12 | `type` | 61 | 4354 |
| 13 | `dyntype` | 62 | 4416 |
| 14 | `global` | 57 | 4473 |
| 15 | `call` | 56 | 4529 |
| 16 | `scoped` | 41 | 4570 |
| 17 | `channel` | 44 | 4614 |
| 18 | `expr` | 37 | 4651 |
| 19 | `select` | 34 | 4685 |
| 20 | `goroutine` | 27 | 4712 |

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
| `(*sync/atomic.Bool).Load` | `no-entry:std` | 15 | 2 |
| `(*encoding/base64.Encoding).EncodeToString` | `no-entry:std` | 14 | 3 |
| `(*log/slog.Logger).Error` | `no-entry:std` | 14 | 0 |
| `(*net/http.Request).Context` | `no-entry:std` | 14 | 0 |
| `(*net/url.URL).String` | `no-entry:std` | 14 | 0 |
| `(reflect.Value).Int` | `no-entry:std` | 14 | 0 |
| `(reflect.Value).MapIndex` | `no-entry:std` | 14 | 0 |
| `context.WithValue` | `no-entry:std` | 14 | 2 |
| `errors.Join` | `no-entry:std` | 14 | 1 |
| `(reflect.Value).Field` | `no-entry:std` | 13 | 0 |
| `strconv.ParseFloat` | `no-entry:std` | 13 | 5 |
| `(reflect.Value).Float` | `no-entry:std` | 12 | 0 |
| `strings.ContainsRune` | `no-entry:std` | 12 | 9 |
| `(*log/slog.Logger).Info` | `no-entry:std` | 11 | 1 |
| `(*strings.Replacer).Replace` | `no-entry:std` | 11 | 6 |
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
| `io.ReadFull` | `no-entry:std` | 9 | 3 |
| `net/http.ListenAndServe` | `no-entry:std` | 9 | 0 |
| `reflect.MakeSlice` | `no-entry:std` | 9 | 0 |
| `(*strings.Reader).Read` | `no-entry:std` | 8 | 0 |
| `(crypto.Hash).Available` | `no-entry:std` | 8 | 0 |

### Refusals made only when a proof fails

A census proves nothing, so it makes these wherever they are reached; the prover would often prove what they ask.

| class | functions met in | the only thing met | top details |
| --- | --- | --- | --- |
| `error:compare-unproved` | 1 | 0 |  |
| `format:length-unknown` | 1 | 1 |  |
| `global:unreliable` | 6 | 1 |  |

### Panics of the verifier (limit:internal)

- `github.com/coder/acp-go-sdk/example/gemini.main`: runtime error: slice bounds out of range [984:983]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/modelcontextprotocol/go-sdk/mcp.(*streamableServerConn).Write`: runtime error: slice bounds out of range [:-1]; at (*fnVerifier).rangeStmt.func8() < (*fnVerifier).unsupported < (*fnVerifier).branch < (*fnVerifier).appendTo < (*fnVerifier).assign < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt

Functions of generated files, left out of every count above: 4853.

### Modules of modules

| module | functions | get through | not looked at in full | first three classes (functions stopped) |
| --- | --- | --- | --- | --- |
| `github.com/BurntSushi/toml` | 271 | 113 | 4 | `no-entry:std` (70), `recursion:through-format` (61), `recursion:through-call` (44) |
| `github.com/Masterminds/semver/v3` | 61 | 54 | 0 | `no-entry:std` (4), `call:initialiser-only` (2), `format:runs-code` (1) |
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
| `github.com/go-openapi/jsonpointer` | 39 | 16 | 0 | `no-entry:std` (16), `recursion:through-call` (12), `recursion:through-value` (5) |
| `github.com/go-sql-driver/mysql` | 192 | 77 | 4 | `no-entry:std` (62), `recursion:through-method` (61), `recursion:through-call` (14) |
| `github.com/golang-jwt/jwt/v5` | 124 | 63 | 1 | `no-entry:std` (30), `func-value:calls-values` (10), `iface-method:no-contract` (9) |
| `github.com/google/go-cmp` | 339 | 194 | 4 | `no-entry:std` (57), `recursion:through-call` (53), `iface-method:no-contract` (40) |
| `github.com/google/jsonschema-go` | 65 | 12 | 7 | `no-entry:std` (33), `recursion:through-call` (17), `expr:index` (10) |
| `github.com/google/shlex` | 10 | 7 | 0 | `convert:value` (1), `copy:value-with-state` (1), `no-entry:std` (1) |
| `github.com/google/uuid` | 71 | 34 | 0 | `no-entry:std` (17), `recursion:through-call` (17), `global:read` (4) |
| `github.com/gorilla/websocket` | 132 | 38 | 3 | `no-entry:std` (43), `recursion:through-call` (37), `recursion:through-method` (28) |
| `github.com/hashicorp/go-version` | 53 | 47 | 0 | `call:initialiser-only` (3), `call:multi-value-args` (1), `copy:elements` (1) |
| `github.com/hashicorp/golang-lru/v2` | 77 | 0 | 77 | `generic:declared` (77) |
| `github.com/hashicorp/hcl` | 181 | 111 | 0 | `no-entry:std` (30), `recursion:through-call` (22), `format:runs-code` (16) |
| `github.com/jpillora/backoff` | 5 | 1 | 0 | `no-entry:std` (4) |
| `github.com/kevinburke/ssh_config` | 80 | 49 | 1 | `func-value:calls-values` (9), `channel:use` (4), `global:read` (4) |
| `github.com/kisielk/errcheck` | 48 | 12 | 0 | `no-entry:std` (27), `recursion:through-call` (14), `iface-method:no-contract` (5) |
| `github.com/lucasb-eyer/go-colorful` | 169 | 106 | 1 | `call:multi-value-args` (21), `no-entry:std` (20), `assign:target` (10) |
| `github.com/magiconair/properties` | 141 | 78 | 0 | `no-entry:std` (24), `iface-method:no-contract` (12), `error:unknown-origin` (9) |
| `github.com/mitchellh/mapstructure` | 42 | 2 | 1 | `no-entry:std` (33), `recursion:through-call` (23), `iface-method:no-contract` (21) |
| `github.com/modelcontextprotocol/go-sdk` | 955 | 298 | 65 | `recursion:through-call` (202), `no-entry:std` (177), `recursion:through-method` (146) |
| `github.com/pelletier/go-toml` | 322 | 159 | 4 | `no-entry:std` (45), `func-value:calls-values` (36), `recursion:through-format` (34) |
| `github.com/sergi/go-diff` | 63 | 36 | 0 | `convert:value` (16), `no-entry:std` (7), `append:in-expression` (2) |

## Corpus modules, each module weighted equally

- functions with a body: 33.0, of which not loaded: 0.0
- get through: 16.5 (49.9%), of which 0.0 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 1.4, with 9.7 statements not entered
- reach what only a declaration of the trust file allows: 0.4
- assume a callee, method, or function type of the module with the weakest contract: 16.8

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry:std` | 7.5 | 3.5 | 5.8 | 0.1 | `reflect.ValueOf` (1.0, 0.0); `(reflect.Value).Type` (0.9, 0.0); `(reflect.Value).Kind` (0.8, 0.0) |
| `recursion:through-call` | 3.5 | 0.9 | 1.5 | 0.1 | `reflect.ValueOf` (0.6, 0.0); `(reflect.Value).Kind` (0.4, 0.0); `io.ReadFull` (0.3, 0.2) |
| `iface-method:no-contract` | 1.6 | 0.2 | 0.3 | 0.1 | `(reflect.Type).Kind` (0.6, 0.1); `(reflect.Type).Elem` (0.5, 0.0); `(reflect.Type).Key` (0.2, 0.0) |
| `format:runs-code` | 1.4 | 0.4 | 0.4 | 0.1 |  |
| `recursion:through-value` | 1.3 | 0.6 | 0.9 | 0.0 | `cb` (0.5, 0.4); `apply` (0.1, 0.0); `fn` (0.1, 0.0) |
| `generic:declared` | 1.2 | 0.0 | 1.2 | 1.2 |  |
| `error:unknown-origin` | 1.1 | 0.2 | 0.2 | 0.0 | `formatted` (0.9, 0.1); `Error called` (0.2, 0.0); `errors.Is` (0.1, 0.0) |
| `recursion:through-method` | 1.0 | 0.3 | 0.4 | 0.0 | `(github.com/go-sql-driver/mysql.Logger).Print` (0.3, 0.1); `(io.Closer).Close` (0.1, 0.0); `(github.com/go-openapi/jsonpointer.JSONSetable).JSONSet` (0.1, 0.0) |
| `func-value:calls-values` | 0.9 | 0.4 | 0.5 | 0.0 |  |
| `func-value:no-contract` | 0.8 | 0.1 | 0.3 | 0.0 | `func() time.Time` (0.1, 0.0); `func(github.com/felixge/httpsnoop.WriteHeaderFunc) github.com/felixge/httpsnoop.WriteHeaderFunc` (0.1, 0.0); `func(mapKey string, fieldName string) bool` (0.0, 0.0) |
| `assign:target` | 0.6 | 0.1 | 0.2 | 0.0 |  |
| `convert:value` | 0.5 | 0.4 | 0.5 | 0.0 | `[]rune to string` (0.3, 0.2); `string to []rune` (0.2, 0.1); `unsafe.Pointer to *string` (0.0, 0.0) |
| `channel:use` | 0.5 | 0.1 | 0.3 | 0.0 | `chan struct{}` (0.2, 0.0); `<-chan struct{}` (0.2, 0.0); `<-chan time.Time` (0.0, 0.0) |
| `handover:unknown-code` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `scoped:kept` | 0.4 | 0.0 | 0.4 | 0.0 |  |
| `recursion:through-format` | 0.3 | 0.1 | 0.2 | 0.0 | `fmt.Errorf` (0.2, 0.1); `fmt.Sprintf` (0.2, 0.0); `fmt.Fprintf` (0.0, 0.0) |
| `global:read` | 0.3 | 0.1 | 0.1 | 0.0 |  |
| `convert:to-error` | 0.3 | 0.1 | 0.1 | 0.0 |  |
| `generic:called` | 0.3 | 0.2 | 0.2 | 0.0 | `github.com/aymanbagabas/go-udiff/lcs.commonPrefixLen` (0.0, 0.0); `github.com/aymanbagabas/go-udiff/lcs.commonSuffixLen` (0.0, 0.0); `github.com/google/jsonschema-go/jsonschema.Ptr` (0.0, 0.0) |
| `dyntype:assert` | 0.3 | 0.0 | 0.1 | 0.0 |  |
| `expr:index` | 0.3 | 0.1 | 0.1 | 0.0 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (0.1, 0.0); `map[*go/ast.Ident]go/types.Object` (0.0, 0.0); `map[float64]string` (0.0, 0.0) |
| `type:map-key` | 0.3 | 0.0 | 0.2 | 0.0 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (0.1, 0.0); `map[reflect.Type]bool` (0.0, 0.0); `map[interface{}]interface{}` (0.0, 0.0) |
| `json:decode` | 0.3 | 0.1 | 0.1 | 0.0 |  |
| `format:slice-pack` | 0.2 | 0.2 | 0.2 | 0.0 |  |
| `convert:iface-no-contract` | 0.2 | 0.1 | 0.1 | 0.0 | `(go/ast.Visitor).Visit` (0.1, 0.0); `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (0.1, 0.0); `(encoding/json/v2.Marshaler).MarshalJSON` (0.0, 0.0) |
| `no-entry:other` | 0.2 | 0.0 | 0.1 | 0.0 | `(*golang.org/x/oauth2.Config).Exchange` (0.1, 0.0); `github.com/go-jose/go-jose/v4.ParseSigned` (0.1, 0.0); `(*golang.org/x/oauth2.Token).Extra` (0.0, 0.0) |
| `call:multi-value-args` | 0.2 | 0.2 | 0.2 | 0.0 |  |
| `json:encode` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `func-literal:value` | 0.2 | 0.0 | 0.2 | 0.0 |  |
| `convert:multi-value` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `convert:unplaced` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `select:statement` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `copy:elements` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `goroutine:go` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `call:initialiser-only` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `dyntype:switch` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `stmt:range-other` | 0.1 | 0.0 | 0.0 | 0.0 | `map[float64]string` (0.1, 0.0); `map[interface{}]struct{}` (0.0, 0.0); `map[reflect.Value]struct{}` (0.0, 0.0) |
| `address-of:other` | 0.1 | 0.0 | 0.0 | 0.0 | `v` (0.0, 0.0); `elements` (0.0, 0.0); `claims` (0.0, 0.0) |
| `call:builtin` | 0.1 | 0.0 | 0.0 | 0.0 | `close` (0.1, 0.0); `copy` (0.0, 0.0); `imag` (0.0, 0.0) |
| `assign:multi-value` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `append:in-expression` | 0.1 | 0.0 | 0.1 | 0.0 |  |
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
| `error:sentinel` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `global:assign` | 0.0 | 0.0 | 0.0 | 0.0 |  |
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
| `operator:nil-compare` | 0.0 | 0.0 | 0.0 | 0.0 | `<-chan struct{}` (0.0, 0.0); `chan struct{}` (0.0, 0.0) |
| `limit:attempts` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `generic:as-value` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `handover:footprint` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `annotation:unreadable` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `dyntype:errors-as` | 0.0 | 0.0 | 0.0 | 0.0 |  |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry` | 7.6 | 3.5 | 5.9 | 0.1 |  |
| `recursion` | 5.5 | 2.2 | 3.1 | 0.1 |  |
| `generic` | 1.7 | 0.2 | 1.5 | 1.2 |  |
| `iface-method` | 1.7 | 0.2 | 0.4 | 0.1 |  |
| `func-value` | 1.6 | 0.6 | 0.9 | 0.1 |  |
| `format` | 1.6 | 0.6 | 0.6 | 0.1 |  |
| `convert` | 1.4 | 0.6 | 0.7 | 0.0 |  |
| `error` | 1.1 | 0.2 | 0.3 | 0.0 |  |
| `assign` | 0.7 | 0.1 | 0.3 | 0.0 |  |
| `json` | 0.5 | 0.2 | 0.3 | 0.0 |  |
| `call` | 0.5 | 0.3 | 0.4 | 0.0 |  |
| `channel` | 0.5 | 0.1 | 0.3 | 0.0 |  |
| `type` | 0.5 | 0.1 | 0.3 | 0.0 |  |
| `dyntype` | 0.4 | 0.0 | 0.1 | 0.0 |  |
| `handover` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `global` | 0.4 | 0.1 | 0.2 | 0.0 |  |
| `expr` | 0.4 | 0.1 | 0.2 | 0.0 |  |
| `scoped` | 0.4 | 0.0 | 0.4 | 0.0 |  |
| `func-literal` | 0.3 | 0.0 | 0.2 | 0.0 |  |
| `copy` | 0.3 | 0.2 | 0.2 | 0.0 |  |
| `stmt` | 0.2 | 0.0 | 0.1 | 0.0 |  |
| `select` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `goroutine` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `address-of` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `append` | 0.1 | 0.0 | 0.1 | 0.0 |  |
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

Get through with nothing fixed: 16.5.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 3.5 | 19.9 |
| 2 | `recursion:through-call` | 1.4 | 21.3 |
| 3 | `recursion:through-value` | 0.8 | 22.1 |
| 4 | `iface-method:no-contract` | 0.6 | 22.7 |
| 5 | `format:runs-code` | 0.7 | 23.4 |
| 6 | `recursion:through-method` | 0.5 | 24.0 |
| 7 | `func-value:calls-values` | 0.5 | 24.5 |
| 8 | `error:unknown-origin` | 0.5 | 25.0 |
| 9 | `convert:value` | 0.4 | 25.4 |
| 10 | `func-value:no-contract` | 0.3 | 25.8 |
| 11 | `recursion:through-format` | 0.3 | 26.0 |
| 12 | `scoped:kept` | 0.3 | 26.3 |
| 13 | `assign:target` | 0.2 | 26.5 |
| 14 | `generic:called` | 0.2 | 26.7 |
| 15 | `call:multi-value-args` | 0.2 | 26.9 |
| 16 | `format:slice-pack` | 0.2 | 27.2 |
| 17 | `convert:iface-no-contract` | 0.2 | 27.4 |
| 18 | `channel:use` | 0.2 | 27.6 |
| 19 | `global:read` | 0.2 | 27.7 |
| 20 | `handover:unknown-code` | 0.2 | 27.9 |

### Greedy order of groups

Get through with nothing fixed: 16.5.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 3.5 | 20.0 |
| 2 | `recursion` | 2.8 | 22.8 |
| 3 | `func-value` | 0.9 | 23.7 |
| 4 | `convert` | 0.9 | 24.6 |
| 5 | `format` | 0.8 | 25.4 |
| 6 | `iface-method` | 0.8 | 26.3 |
| 7 | `error` | 0.7 | 27.0 |
| 8 | `call` | 0.4 | 27.4 |
| 9 | `assign` | 0.3 | 27.7 |
| 10 | `json` | 0.3 | 28.0 |
| 11 | `generic` | 0.3 | 28.3 |
| 12 | `global` | 0.3 | 28.6 |
| 13 | `scoped` | 0.3 | 28.9 |
| 14 | `func-literal` | 0.3 | 29.2 |
| 15 | `handover` | 0.3 | 29.4 |
| 16 | `dyntype` | 0.3 | 29.7 |
| 17 | `expr` | 0.3 | 30.0 |
| 18 | `type` | 0.3 | 30.3 |
| 19 | `copy` | 0.3 | 30.6 |
| 20 | `channel` | 0.2 | 30.8 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 16.5.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 3.5 | 20.0 |
| 2 | `recursion:through-call` | 1.4 | 21.4 |
| 3 | `recursion:through-value` | 0.8 | 22.2 |
| 4 | `iface-method:no-contract` | 0.6 | 22.8 |
| 5 | `format:runs-code` | 0.7 | 23.5 |
| 6 | `error:unknown-origin` | 0.6 | 24.1 |
| 7 | `recursion:through-method` | 0.6 | 24.6 |
| 8 | `func-value:calls-values` | 0.5 | 25.2 |
| 9 | `convert:value` | 0.4 | 25.6 |
| 10 | `func-value:no-contract` | 0.3 | 25.9 |
| 11 | `recursion:through-format` | 0.3 | 26.2 |
| 12 | `scoped:kept` | 0.3 | 26.5 |
| 13 | `assign:target` | 0.2 | 26.7 |
| 14 | `generic:called` | 0.2 | 26.9 |
| 15 | `call:multi-value-args` | 0.2 | 27.1 |
| 16 | `format:slice-pack` | 0.2 | 27.3 |
| 17 | `convert:iface-no-contract` | 0.2 | 27.5 |
| 18 | `handover:unknown-code` | 0.2 | 27.7 |
| 19 | `global:read` | 0.2 | 27.9 |
| 20 | `channel:use` | 0.2 | 28.1 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 16.5.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 3.5 | 20.0 |
| 2 | `recursion` | 2.8 | 22.8 |
| 3 | `func-value` | 0.9 | 23.7 |
| 4 | `convert` | 0.9 | 24.6 |
| 5 | `format` | 0.8 | 25.4 |
| 6 | `iface-method` | 0.8 | 26.3 |
| 7 | `error` | 0.7 | 27.0 |
| 8 | `call` | 0.4 | 27.4 |
| 9 | `json` | 0.4 | 27.8 |
| 10 | `assign` | 0.4 | 28.1 |
| 11 | `generic` | 0.3 | 28.5 |
| 12 | `global` | 0.3 | 28.8 |
| 13 | `type` | 0.3 | 29.1 |
| 14 | `expr` | 0.3 | 29.3 |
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

- functions with a body: 18355, of which not loaded: 2127
- get through: 7551 (41.1%), of which 13 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 462, with 4413 statements not entered
- reach what only a declaration of the trust file allows: 137
- assume a callee, method, or function type of the module with the weakest contract: 10196

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion:through-call` | 3377 | 1285 | 2130 | 75 | `fmt.Errorf` (191, 15); `(*sync.Pool).Get` (186, 38); `(*sync.Pool).Put` (178, 87) |
| `recursion:through-method` | 2301 | 766 | 1232 | 54 | `(io.Writer).Write` (190, 64); `(go/ast.Node).Pos` (143, 30); `(io.Reader).Read` (111, 52) |
| `package:not-loaded` | 2127 | 0 | 2127 | 2127 |  |
| `func-value:calls-values` | 1046 | 256 | 452 | 31 |  |
| `no-entry:std` | 916 | 315 | 645 | 18 | `reflect.ValueOf` (89, 0); `(reflect.Value).Type` (85, 0); `(reflect.Value).Kind` (69, 1) |
| `recursion:through-value` | 840 | 275 | 447 | 14 | `fn` (98, 31); `f` (93, 38); `cb` (62, 54) |
| `func-value:no-contract` | 509 | 91 | 197 | 24 | `func()` (69, 8); `encoding/json/v2.marshaler` (18, 0); `encoding/json/v2.unmarshaler` (17, 0) |
| `error:unknown-origin` | 430 | 45 | 68 | 17 | `formatted` (281, 18); `Error called` (100, 21); `errors.Is` (46, 0) |
| `assign:target` | 426 | 102 | 187 | 10 |  |
| `dyntype:assert` | 424 | 43 | 196 | 13 |  |
| `type:uintptr` | 398 | 87 | 279 | 11 | `uintptr` (178, 38); `reflect.flag` (134, 36); `syscall.Errno` (116, 9) |
| `convert:to-error` | 340 | 53 | 94 | 9 |  |
| `generic:declared` | 315 | 0 | 315 | 315 |  |
| `global:read` | 292 | 73 | 152 | 17 |  |
| `channel:use` | 270 | 36 | 104 | 6 | `<-chan struct{}` (102, 3); `chan struct{}` (96, 4); `<-chan time.Time` (31, 1) |
| `generic:called` | 265 | 65 | 138 | 8 | `github.com/modelcontextprotocol/go-sdk/mcp.orZero` (23, 0); `github.com/modelcontextprotocol/go-sdk/mcp.handleSend` (19, 0); `github.com/modelcontextprotocol/go-sdk/mcp.AddTool` (17, 1) |
| `format:runs-code` | 261 | 88 | 102 | 6 |  |
| `convert:value` | 230 | 37 | 44 | 8 | `[]rune to string` (42, 23); `uintptr to int` (22, 0); `string to []rune` (19, 9) |
| `handover:unknown-code` | 221 | 45 | 68 | 9 |  |
| `iface-method:no-contract` | 212 | 34 | 72 | 9 | `(reflect.Type).Kind` (71, 9); `(reflect.Type).Elem` (56, 0); `(reflect.Type).Field` (18, 0) |
| `convert:iface-no-contract` | 210 | 25 | 101 | 2 | `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (50, 0); `(text/template/parse.Node).Position` (22, 11); `(go/types.Object).Exported` (21, 1) |
| `recursion:through-format` | 210 | 63 | 103 | 9 | `fmt.Errorf` (121, 27); `fmt.Sprintf` (75, 23); `log.Printf` (11, 8) |
| `type:unsafe-pointer` | 208 | 16 | 112 | 8 | `unsafe.Pointer` (208, 16) |
| `type:map-key` | 199 | 37 | 115 | 4 | `map[*github.com/spachava753/laas/cmd/vegocensus.fn]float64` (9, 2); `map[interface{}]interface{}` (9, 7); `map[*github.com/modelcontextprotocol/go-sdk/mcp.ServerSession]github.com/modelcontextprotocol/go-sdk/jsonrpc.ID` (8, 0) |
| `dyntype:switch` | 165 | 21 | 63 | 3 |  |
| `call:builtin` | 162 | 48 | 57 | 2 | `close` (41, 5); `clear` (37, 14); `imag` (30, 0) |
| `expr:index` | 132 | 8 | 27 | 4 | `[128]byte` (9, 0); `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (9, 2); `map[reflect.Type]bool` (8, 0) |
| `global:followed-code` | 127 | 0 | 18 | 1 |  |
| `type:array-in-struct` | 119 | 57 | 105 | 4 | `numbers: *image/jpeg.decoder` (30, 12); `numbers: *compress/flate.huffmanEncoder` (26, 13); `numbers: *image/jpeg.encoder` (12, 8) |
| `select:statement` | 114 | 4 | 34 | 3 |  |
| `scoped:kept` | 98 | 2 | 87 | 13 |  |
| `generic:method-call` | 97 | 27 | 47 | 2 |  |
| `goroutine:go` | 90 | 3 | 6 | 2 |  |
| `recursion:through-trusted` | 80 | 21 | 39 | 6 |  |
| `append:in-expression` | 79 | 21 | 39 | 2 |  |
| `type:array` | 74 | 21 | 31 | 0 | `numbers: [1]uintptr` (6, 0); `numbers: [50]uintptr` (6, 0); `structs: [16]unicode/utf8.acceptRange` (6, 4) |
| `error:sentinel` | 72 | 14 | 31 | 3 |  |
| `expr:value-shape` | 70 | 38 | 44 | 3 |  |
| `assign:multi-value` | 67 | 8 | 35 | 1 |  |
| `json:encode` | 66 | 27 | 45 | 1 |  |
| `format:slice-pack` | 59 | 22 | 46 | 0 |  |
| `generic:type-args` | 58 | 10 | 23 | 0 |  |
| `type:complex` | 56 | 8 | 38 | 4 | `complex128` (56, 8); `complex64` (1, 0) |
| `convert:multi-value` | 54 | 1 | 14 | 2 |  |
| `copy:elements` | 54 | 21 | 32 | 2 |  |
| `stmt:range-other` | 52 | 5 | 19 | 1 | `map[interface{}]struct{}` (9, 3); `map[*crypto/x509.policyGraphNode]bool` (3, 0); `map[interface{}]interface{}` (3, 2) |
| `recover:call` | 47 | 11 | 19 | 2 |  |
| `limit:paths` | 45 | 0 | 3 | 45 |  |
| `no-entry:other` | 45 | 6 | 19 | 0 | `(*golang.org/x/oauth2.Config).Exchange` (7, 0); `(*golang.org/x/oauth2.Token).Extra` (6, 1); `golang.org/x/oauth2.SetAuthURLParam` (6, 1) |
| `pointer:to-non-struct` | 45 | 3 | 16 | 3 | `*unsafe.Pointer` (13, 0); `*uintptr` (11, 0); `*github.com/google/go-cmp/cmp.pointerReferences` (8, 1) |
| `convert:unplaced` | 44 | 0 | 0 | 0 |  |
| `json:decode` | 44 | 11 | 31 | 0 |  |
| `stmt:goto` | 44 | 7 | 21 | 14 |  |
| `call:multi-value-args` | 43 | 33 | 39 | 0 |  |
| `contract:unusable` | 43 | 5 | 15 | 6 |  |
| `func-literal:signature` | 42 | 0 | 42 | 3 |  |
| `generic:iterator` | 41 | 9 | 15 | 2 |  |
| `address-of:other` | 38 | 0 | 0 | 0 | `elements` (12, 0); `claims` (2, 0); `mbe` (2, 0) |
| `stmt:expression` | 38 | 0 | 10 | 1 |  |
| `convert:iface-states` | 35 | 4 | 7 | 1 |  |
| `pointer:to-array` | 34 | 7 | 17 | 0 | `numbers: *hash/crc32.Table` (4, 0); `arrays: *hash/crc32.slicing8Table` (3, 0); `numbers: image/jpeg.block` (3, 0) |
| `convert:iface-by-contract` | 32 | 0 | 6 | 3 |  |
| `json:form` | 32 | 3 | 10 | 0 |  |
| `scoped:written` | 31 | 0 | 26 | 4 |  |
| `func-value:trusted-callee` | 30 | 0 | 6 | 4 |  |
| `func-value:made-from` | 27 | 2 | 8 | 1 |  |
| `global:type` | 21 | 1 | 10 | 0 |  |
| `global:assign` | 19 | 4 | 6 | 0 |  |
| `annotation:unreadable` | 16 | 1 | 1 | 14 |  |
| `call:initialiser-only` | 15 | 6 | 7 | 0 |  |
| `type:array-elem` | 15 | 3 | 5 | 0 | `numbers: [2]uint64` (4, 0); `numbers: [2]float64` (2, 0); `numbers: [2]int` (2, 1) |
| `type:iface-literal` | 15 | 3 | 6 | 2 | `net.Error` (12, 3); `github.com/modelcontextprotocol/go-sdk/mcp.binder[*github.com/modelcontextprotocol/go-sdk/mcp.ClientSession, *github.com/modelcontextprotocol/go-sdk/mcp.clientSessionState]` (1, 0); `github.com/modelcontextprotocol/go-sdk/mcp.binder[*github.com/modelcontextprotocol/go-sdk/mcp.ServerSession, *github.com/modelcontextprotocol/go-sdk/mcp.ServerSessionState]` (1, 0) |
| `convert:iface-foreign-impl` | 12 | 0 | 0 | 2 |  |
| `defer:in-loop` | 12 | 2 | 3 | 0 |  |
| `scoped:hidden` | 12 | 2 | 12 | 1 |  |
| `func-value:method-expr` | 11 | 1 | 4 | 3 |  |
| `convert:iface-wraps-writer` | 10 | 1 | 7 | 7 |  |
| `func-literal:captures` | 10 | 6 | 7 | 0 |  |
| `limit:internal` | 10 | 0 | 7 | 10 |  |
| `func-literal:value` | 9 | 1 | 8 | 0 |  |
| `iface-method:form` | 9 | 3 | 8 | 0 |  |
| `no-entry:impossible` | 9 | 0 | 4 | 1 | `io.Copy` (7, 0); `(*bytes.Buffer).ReadFrom` (1, 0); `io.CopyN` (1, 0) |
| `operator:nil-compare` | 9 | 0 | 0 | 0 | `<-chan struct{}` (4, 0); `*crypto/mldsa.PrivateKey` (2, 0); `<-chan time.Time` (1, 0) |
| `convert:iface-array` | 8 | 0 | 0 | 1 | `numbers: [1]unsafe.Pointer` (1, 0); `numbers: [4]byte` (1, 0); `numbers: [5]byte` (1, 0) |
| `defer:form` | 8 | 0 | 0 | 1 |  |
| `limit:facts` | 8 | 0 | 0 | 8 |  |
| `stmt:range-form` | 8 | 4 | 5 | 0 |  |
| `copy:value-with-state` | 7 | 3 | 7 | 0 |  |
| `exit:context` | 7 | 1 | 1 | 0 |  |
| `expr:other` | 7 | 0 | 5 | 0 |  |
| `func-value:method-value` | 7 | 0 | 1 | 0 |  |
| `closure:recursive` | 5 | 0 | 5 | 0 |  |
| `iface-method:no-contract-other` | 5 | 0 | 2 | 0 | `(golang.org/x/oauth2.TokenSource).Token` (4, 0); `(github.com/go-jose/go-jose/v4.Signer).Sign` (1, 0) |
| `convert:iface-optional` | 4 | 0 | 0 | 1 |  |
| `dyntype:errors-as` | 4 | 0 | 1 | 0 |  |
| `handover:sort` | 3 | 0 | 0 | 0 |  |
| `limit:attempts` | 3 | 0 | 0 | 3 |  |
| `generic:as-value` | 2 | 0 | 0 | 0 |  |
| `handover:footprint` | 2 | 0 | 0 | 0 |  |
| `limit:formula` | 2 | 0 | 0 | 2 |  |
| `assign:in-place` | 1 | 0 | 0 | 0 |  |
| `call:form` | 1 | 0 | 0 | 0 |  |
| `handover:apart` | 1 | 0 | 0 | 0 |  |
| `operator:pointer` | 1 | 0 | 1 | 0 |  |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion` | 5364 | 2836 | 3951 | 92 |  |
| `package` | 2127 | 0 | 2127 | 2127 |  |
| `func-value` | 1493 | 364 | 668 | 47 |  |
| `no-entry` | 939 | 324 | 668 | 18 |  |
| `type` | 920 | 251 | 691 | 21 |  |
| `convert` | 905 | 128 | 273 | 32 |  |
| `generic` | 753 | 119 | 538 | 327 |  |
| `dyntype` | 547 | 64 | 260 | 16 |  |
| `error` | 496 | 59 | 99 | 19 |  |
| `assign` | 454 | 120 | 222 | 11 |  |
| `global` | 441 | 80 | 186 | 18 |  |
| `format` | 320 | 110 | 148 | 6 |  |
| `channel` | 270 | 36 | 104 | 6 |  |
| `handover` | 227 | 45 | 68 | 9 |  |
| `iface-method` | 225 | 37 | 82 | 9 |  |
| `call` | 221 | 87 | 103 | 2 |  |
| `expr` | 205 | 46 | 76 | 7 |  |
| `stmt` | 142 | 16 | 55 | 16 |  |
| `scoped` | 130 | 4 | 125 | 16 |  |
| `json` | 129 | 46 | 86 | 1 |  |
| `select` | 114 | 4 | 34 | 3 |  |
| `goroutine` | 90 | 3 | 6 | 2 |  |
| `append` | 79 | 21 | 39 | 2 |  |
| `pointer` | 79 | 10 | 33 | 3 |  |
| `limit` | 67 | 0 | 10 | 67 |  |
| `copy` | 61 | 24 | 39 | 2 |  |
| `func-literal` | 61 | 7 | 57 | 3 |  |
| `recover` | 47 | 11 | 19 | 2 |  |
| `contract` | 43 | 5 | 15 | 6 |  |
| `address-of` | 38 | 0 | 0 | 0 |  |
| `defer` | 18 | 2 | 3 | 1 |  |
| `annotation` | 16 | 1 | 1 | 14 |  |
| `operator` | 10 | 0 | 1 | 0 |  |
| `exit` | 7 | 1 | 1 | 0 |  |
| `closure` | 5 | 0 | 5 | 0 |  |

### Greedy order of classes

Get through with nothing fixed: 7551.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1285 | 8836 |
| 2 | `recursion:through-method` | 1010 | 9846 |
| 3 | `func-value:calls-values` | 486 | 10332 |
| 4 | `recursion:through-value` | 436 | 10768 |
| 5 | `no-entry:std` | 399 | 11167 |
| 6 | `func-value:no-contract` | 207 | 11374 |
| 7 | `dyntype:assert` | 161 | 11535 |
| 8 | `error:unknown-origin` | 165 | 11700 |
| 9 | `assign:target` | 152 | 11852 |
| 10 | `global:read` | 155 | 12007 |
| 11 | `convert:to-error` | 157 | 12164 |
| 12 | `type:uintptr` | 199 | 12363 |
| 13 | `generic:called` | 165 | 12528 |
| 14 | `convert:iface-no-contract` | 149 | 12677 |
| 15 | `format:runs-code` | 141 | 12818 |
| 16 | `recursion:through-format` | 153 | 12971 |
| 17 | `iface-method:no-contract` | 140 | 13111 |
| 18 | `handover:unknown-code` | 121 | 13232 |
| 19 | `dyntype:switch` | 107 | 13339 |
| 20 | `call:builtin` | 85 | 13424 |

### Greedy order of groups

Get through with nothing fixed: 7551.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2836 | 10387 |
| 2 | `func-value` | 755 | 11142 |
| 3 | `no-entry` | 437 | 11579 |
| 4 | `convert` | 383 | 11962 |
| 5 | `type` | 558 | 12520 |
| 6 | `dyntype` | 268 | 12788 |
| 7 | `generic` | 275 | 13063 |
| 8 | `error` | 278 | 13341 |
| 9 | `global` | 285 | 13626 |
| 10 | `assign` | 284 | 13910 |
| 11 | `format` | 239 | 14149 |
| 12 | `call` | 183 | 14332 |
| 13 | `iface-method` | 178 | 14510 |
| 14 | `handover` | 157 | 14667 |
| 15 | `expr` | 153 | 14820 |
| 16 | `json` | 94 | 14914 |
| 17 | `channel` | 86 | 15000 |
| 18 | `stmt` | 102 | 15102 |
| 19 | `scoped` | 89 | 15191 |
| 20 | `select` | 75 | 15266 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 7562.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1288 | 8850 |
| 2 | `recursion:through-method` | 1011 | 9861 |
| 3 | `func-value:calls-values` | 487 | 10348 |
| 4 | `recursion:through-value` | 436 | 10784 |
| 5 | `no-entry:std` | 402 | 11186 |
| 6 | `func-value:no-contract` | 207 | 11393 |
| 7 | `error:unknown-origin` | 172 | 11565 |
| 8 | `dyntype:assert` | 168 | 11733 |
| 9 | `assign:target` | 152 | 11885 |
| 10 | `global:read` | 158 | 12043 |
| 11 | `convert:to-error` | 158 | 12201 |
| 12 | `type:uintptr` | 199 | 12400 |
| 13 | `generic:called` | 168 | 12568 |
| 14 | `convert:iface-no-contract` | 149 | 12717 |
| 15 | `format:runs-code` | 144 | 12861 |
| 16 | `recursion:through-format` | 153 | 13014 |
| 17 | `iface-method:no-contract` | 144 | 13158 |
| 18 | `handover:unknown-code` | 126 | 13284 |
| 19 | `dyntype:switch` | 107 | 13391 |
| 20 | `type:map-key` | 89 | 13480 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 7562.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2840 | 10402 |
| 2 | `func-value` | 758 | 11160 |
| 3 | `no-entry` | 431 | 11591 |
| 4 | `convert` | 383 | 11974 |
| 5 | `type` | 565 | 12539 |
| 6 | `dyntype` | 269 | 12808 |
| 7 | `generic` | 278 | 13086 |
| 8 | `error` | 285 | 13371 |
| 9 | `global` | 289 | 13660 |
| 10 | `assign` | 292 | 13952 |
| 11 | `format` | 241 | 14193 |
| 12 | `call` | 185 | 14378 |
| 13 | `iface-method` | 176 | 14554 |
| 14 | `handover` | 162 | 14716 |
| 15 | `expr` | 156 | 14872 |
| 16 | `json` | 121 | 14993 |
| 17 | `channel` | 88 | 15081 |
| 18 | `scoped` | 89 | 15170 |
| 19 | `select` | 77 | 15247 |
| 20 | `append` | 74 | 15321 |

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
| `(*sync/atomic.Bool).Load` | `no-entry:std` | 19 | 2 |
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
| `strconv.ParseFloat` | `no-entry:std` | 13 | 5 |
| `(*bytes.Reader).Read` | `no-entry:std` | 12 | 0 |
| `(*strings.Replacer).Replace` | `no-entry:std` | 12 | 7 |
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
| `error:compare-unproved` | 35 | 0 |  |
| `format:length-unknown` | 3 | 1 |  |
| `global:unreliable` | 30 | 11 |  |
| `handover:apart-unproved` | 1 | 1 |  |

### Panics of the verifier (limit:internal)

- `compress/flate.(*fastEncL1).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x12cf420?, 0x1f6b4b270a00}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL2).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x12cf420?, 0x1f6b4b732a00}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL3).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x12cf420?, 0x1f6b4b91f000}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL4).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x12cf420?, 0x1f6b4b9675c0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL5).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x12cf420?, 0x1f6b4bb03800}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL6).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x12cf420?, 0x1f6b45b7b440}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `crypto/tls.(*permanentError).Unwrap`: internal error: e.err at /home/spachava/.local/share/mise/installs/go/1.27.3/src/crypto/tls/conn.go:192:52 is checked as a conversion to error, which the list of conversions does not have there; at (*fnVerifier).evalConverted < (*fnVerifier).evalAs < (*fnVerifier).returnStmt < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).verify
- `os.Getwd`: runtime error: slice bounds out of range [58:57]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/coder/acp-go-sdk/example/gemini.main`: runtime error: slice bounds out of range [984:983]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/modelcontextprotocol/go-sdk/mcp.(*streamableServerConn).Write`: runtime error: slice bounds out of range [:-1]; at (*fnVerifier).rangeStmt.func8() < (*fnVerifier).unsupported < (*fnVerifier).branch < (*fnVerifier).appendTo < (*fnVerifier).assign < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt

## All corpora, each module weighted equally

- functions with a body: 36.0, of which not loaded: 1.1
- get through: 17.7 (49.1%), of which 0.0 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 1.4, with 10.0 statements not entered
- reach what only a declaration of the trust file allows: 0.4
- assume a callee, method, or function type of the module with the weakest contract: 17.6

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry:std` | 7.6 | 3.5 | 5.9 | 0.1 | `reflect.ValueOf` (1.0, 0.0); `(reflect.Value).Type` (0.9, 0.0); `(reflect.Value).Kind` (0.8, 0.0) |
| `recursion:through-call` | 3.8 | 1.0 | 1.7 | 0.1 | `reflect.ValueOf` (0.6, 0.0); `(reflect.Value).Kind` (0.4, 0.0); `io.ReadFull` (0.3, 0.2) |
| `iface-method:no-contract` | 1.7 | 0.2 | 0.4 | 0.1 | `(reflect.Type).Kind` (0.6, 0.1); `(reflect.Type).Elem` (0.5, 0.0); `(reflect.Type).Key` (0.2, 0.0) |
| `format:runs-code` | 1.4 | 0.4 | 0.4 | 0.1 |  |
| `recursion:through-value` | 1.3 | 0.7 | 0.9 | 0.0 | `cb` (0.5, 0.4); `fn` (0.1, 0.0); `apply` (0.1, 0.0) |
| `recursion:through-method` | 1.2 | 0.3 | 0.6 | 0.1 | `(github.com/go-sql-driver/mysql.Logger).Print` (0.3, 0.1); `(io.Closer).Close` (0.1, 0.0); `(io.Writer).Write` (0.1, 0.0) |
| `generic:declared` | 1.2 | 0.0 | 1.2 | 1.2 |  |
| `error:unknown-origin` | 1.2 | 0.2 | 0.3 | 0.0 | `formatted` (0.9, 0.1); `Error called` (0.2, 0.0); `errors.Is` (0.1, 0.0) |
| `package:not-loaded` | 1.1 | 0.0 | 1.1 | 1.1 |  |
| `func-value:calls-values` | 0.9 | 0.4 | 0.6 | 0.0 |  |
| `func-value:no-contract` | 0.8 | 0.1 | 0.3 | 0.0 | `func() time.Time` (0.1, 0.0); `func(github.com/felixge/httpsnoop.WriteHeaderFunc) github.com/felixge/httpsnoop.WriteHeaderFunc` (0.1, 0.0); `func()` (0.1, 0.0) |
| `assign:target` | 0.6 | 0.1 | 0.2 | 0.0 |  |
| `convert:value` | 0.6 | 0.4 | 0.5 | 0.0 | `[]rune to string` (0.3, 0.2); `string to []rune` (0.2, 0.1); `unsafe.Pointer to *string` (0.0, 0.0) |
| `channel:use` | 0.5 | 0.1 | 0.3 | 0.0 | `chan struct{}` (0.2, 0.0); `<-chan struct{}` (0.2, 0.0); `<-chan time.Time` (0.1, 0.0) |
| `handover:unknown-code` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `scoped:kept` | 0.4 | 0.0 | 0.4 | 0.0 |  |
| `recursion:through-format` | 0.4 | 0.1 | 0.2 | 0.0 | `fmt.Errorf` (0.2, 0.1); `fmt.Sprintf` (0.2, 0.0); `fmt.Fprintf` (0.0, 0.0) |
| `dyntype:assert` | 0.3 | 0.0 | 0.1 | 0.0 |  |
| `global:read` | 0.3 | 0.1 | 0.2 | 0.0 |  |
| `convert:to-error` | 0.3 | 0.1 | 0.1 | 0.0 |  |
| `generic:called` | 0.3 | 0.2 | 0.2 | 0.0 | `github.com/aymanbagabas/go-udiff/lcs.commonPrefixLen` (0.0, 0.0); `github.com/aymanbagabas/go-udiff/lcs.commonSuffixLen` (0.0, 0.0); `github.com/google/jsonschema-go/jsonschema.Ptr` (0.0, 0.0) |
| `expr:index` | 0.3 | 0.1 | 0.1 | 0.0 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (0.1, 0.0); `map[*go/ast.Ident]go/types.Object` (0.0, 0.0); `map[float64]string` (0.0, 0.0) |
| `type:map-key` | 0.3 | 0.0 | 0.2 | 0.0 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (0.1, 0.0); `map[reflect.Type]bool` (0.0, 0.0); `map[interface{}]interface{}` (0.0, 0.0) |
| `json:decode` | 0.3 | 0.1 | 0.1 | 0.0 |  |
| `convert:iface-no-contract` | 0.2 | 0.1 | 0.1 | 0.0 | `(go/ast.Visitor).Visit` (0.1, 0.0); `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (0.1, 0.0); `(encoding/json/v2.Marshaler).MarshalJSON` (0.0, 0.0) |
| `format:slice-pack` | 0.2 | 0.2 | 0.2 | 0.0 |  |
| `no-entry:other` | 0.2 | 0.0 | 0.1 | 0.0 | `(*golang.org/x/oauth2.Config).Exchange` (0.1, 0.0); `github.com/go-jose/go-jose/v4.ParseSigned` (0.1, 0.0); `(*golang.org/x/oauth2.Token).Extra` (0.0, 0.0) |
| `json:encode` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `call:multi-value-args` | 0.2 | 0.2 | 0.2 | 0.0 |  |
| `func-literal:value` | 0.2 | 0.0 | 0.2 | 0.0 |  |
| `convert:multi-value` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `select:statement` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `copy:elements` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `goroutine:go` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `convert:unplaced` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `call:initialiser-only` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `dyntype:switch` | 0.2 | 0.0 | 0.0 | 0.0 |  |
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
| `error:sentinel` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `expr:other` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `stmt:range-form` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `convert:iface-optional` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `type:iface-literal` | 0.0 | 0.0 | 0.0 | 0.0 | `net.Error` (0.0, 0.0); `github.com/modelcontextprotocol/go-sdk/mcp.binder[*github.com/modelcontextprotocol/go-sdk/mcp.ClientSession, *github.com/modelcontextprotocol/go-sdk/mcp.clientSessionState]` (0.0, 0.0); `github.com/modelcontextprotocol/go-sdk/mcp.binder[*github.com/modelcontextprotocol/go-sdk/mcp.ServerSession, *github.com/modelcontextprotocol/go-sdk/mcp.ServerSessionState]` (0.0, 0.0) |
| `global:assign` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `pointer:to-array` | 0.0 | 0.0 | 0.0 | 0.0 | `numbers: *github.com/google/uuid.UUID` (0.0, 0.0); `numbers: *hash/crc32.Table` (0.0, 0.0); `arrays: *hash/crc32.slicing8Table` (0.0, 0.0) |
| `exit:context` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `scoped:written` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `func-value:method-value` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `convert:iface-wraps-writer` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `global:followed-code` | 0.0 | 0.0 | 0.0 | 0.0 |  |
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
| `annotation:unreadable` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `dyntype:errors-as` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `generic:as-value` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `handover:footprint` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `scoped:hidden` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `func-value:method-expr` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `limit:facts` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `limit:formula` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `call:form` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `operator:pointer` | 0.0 | 0.0 | 0.0 | 0.0 |  |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry` | 7.7 | 3.6 | 6.0 | 0.1 |  |
| `recursion` | 5.9 | 2.4 | 3.4 | 0.1 |  |
| `generic` | 1.8 | 0.2 | 1.5 | 1.2 |  |
| `func-value` | 1.8 | 0.6 | 0.9 | 0.1 |  |
| `iface-method` | 1.7 | 0.2 | 0.4 | 0.1 |  |
| `format` | 1.6 | 0.6 | 0.6 | 0.1 |  |
| `convert` | 1.4 | 0.6 | 0.8 | 0.0 |  |
| `error` | 1.2 | 0.2 | 0.3 | 0.0 |  |
| `package` | 1.1 | 0.0 | 1.1 | 1.1 |  |
| `assign` | 0.7 | 0.2 | 0.3 | 0.0 |  |
| `json` | 0.6 | 0.2 | 0.3 | 0.0 |  |
| `type` | 0.5 | 0.1 | 0.3 | 0.0 |  |
| `call` | 0.5 | 0.3 | 0.4 | 0.0 |  |
| `channel` | 0.5 | 0.1 | 0.3 | 0.0 |  |
| `dyntype` | 0.5 | 0.0 | 0.1 | 0.0 |  |
| `handover` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `global` | 0.4 | 0.1 | 0.2 | 0.0 |  |
| `expr` | 0.4 | 0.1 | 0.2 | 0.0 |  |
| `scoped` | 0.4 | 0.0 | 0.4 | 0.0 |  |
| `func-literal` | 0.3 | 0.0 | 0.3 | 0.0 |  |
| `copy` | 0.3 | 0.2 | 0.2 | 0.0 |  |
| `stmt` | 0.2 | 0.0 | 0.1 | 0.0 |  |
| `select` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `goroutine` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `address-of` | 0.1 | 0.0 | 0.0 | 0.0 |  |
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

Get through with nothing fixed: 17.7.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 3.5 | 21.2 |
| 2 | `recursion:through-call` | 1.5 | 22.7 |
| 3 | `recursion:through-value` | 0.8 | 23.5 |
| 4 | `iface-method:no-contract` | 0.6 | 24.1 |
| 5 | `format:runs-code` | 0.7 | 24.8 |
| 6 | `recursion:through-method` | 0.6 | 25.5 |
| 7 | `func-value:calls-values` | 0.5 | 26.0 |
| 8 | `error:unknown-origin` | 0.6 | 26.6 |
| 9 | `convert:value` | 0.4 | 27.0 |
| 10 | `func-value:no-contract` | 0.3 | 27.3 |
| 11 | `recursion:through-format` | 0.3 | 27.6 |
| 12 | `scoped:kept` | 0.3 | 27.9 |
| 13 | `assign:target` | 0.2 | 28.1 |
| 14 | `generic:called` | 0.2 | 28.3 |
| 15 | `call:multi-value-args` | 0.2 | 28.5 |
| 16 | `format:slice-pack` | 0.2 | 28.8 |
| 17 | `convert:iface-no-contract` | 0.2 | 29.0 |
| 18 | `global:read` | 0.2 | 29.2 |
| 19 | `handover:unknown-code` | 0.2 | 29.4 |
| 20 | `channel:use` | 0.2 | 29.6 |

### Greedy order of groups

Get through with nothing fixed: 17.7.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 3.6 | 21.2 |
| 2 | `recursion` | 3.1 | 24.3 |
| 3 | `func-value` | 0.9 | 25.2 |
| 4 | `convert` | 0.9 | 26.1 |
| 5 | `format` | 0.8 | 27.0 |
| 6 | `iface-method` | 0.9 | 27.9 |
| 7 | `error` | 0.7 | 28.6 |
| 8 | `call` | 0.4 | 29.0 |
| 9 | `generic` | 0.3 | 29.3 |
| 10 | `assign` | 0.3 | 29.6 |
| 11 | `json` | 0.3 | 30.0 |
| 12 | `global` | 0.3 | 30.3 |
| 13 | `scoped` | 0.3 | 30.6 |
| 14 | `type` | 0.3 | 30.9 |
| 15 | `expr` | 0.3 | 31.2 |
| 16 | `func-literal` | 0.3 | 31.5 |
| 17 | `handover` | 0.3 | 31.8 |
| 18 | `dyntype` | 0.4 | 32.2 |
| 19 | `copy` | 0.3 | 32.4 |
| 20 | `channel` | 0.2 | 32.7 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 17.7.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 3.5 | 21.2 |
| 2 | `recursion:through-call` | 1.5 | 22.7 |
| 3 | `recursion:through-value` | 0.8 | 23.5 |
| 4 | `iface-method:no-contract` | 0.6 | 24.2 |
| 5 | `format:runs-code` | 0.7 | 24.9 |
| 6 | `recursion:through-method` | 0.6 | 25.5 |
| 7 | `error:unknown-origin` | 0.6 | 26.1 |
| 8 | `func-value:calls-values` | 0.6 | 26.7 |
| 9 | `convert:value` | 0.4 | 27.2 |
| 10 | `func-value:no-contract` | 0.3 | 27.5 |
| 11 | `recursion:through-format` | 0.3 | 27.8 |
| 12 | `scoped:kept` | 0.3 | 28.0 |
| 13 | `assign:target` | 0.2 | 28.3 |
| 14 | `generic:called` | 0.2 | 28.5 |
| 15 | `call:multi-value-args` | 0.2 | 28.7 |
| 16 | `format:slice-pack` | 0.2 | 28.9 |
| 17 | `convert:iface-no-contract` | 0.2 | 29.1 |
| 18 | `handover:unknown-code` | 0.2 | 29.4 |
| 19 | `global:read` | 0.2 | 29.6 |
| 20 | `channel:use` | 0.2 | 29.8 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 17.7.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 3.5 | 21.2 |
| 2 | `recursion` | 3.1 | 24.3 |
| 3 | `func-value` | 0.9 | 25.2 |
| 4 | `convert` | 0.9 | 26.1 |
| 5 | `format` | 0.8 | 27.0 |
| 6 | `iface-method` | 0.9 | 27.9 |
| 7 | `error` | 0.7 | 28.6 |
| 8 | `call` | 0.4 | 29.1 |
| 9 | `json` | 0.4 | 29.4 |
| 10 | `assign` | 0.4 | 29.8 |
| 11 | `generic` | 0.4 | 30.2 |
| 12 | `type` | 0.3 | 30.5 |
| 13 | `global` | 0.3 | 30.8 |
| 14 | `expr` | 0.3 | 31.1 |
| 15 | `scoped` | 0.3 | 31.4 |
| 16 | `func-literal` | 0.3 | 31.7 |
| 17 | `handover` | 0.3 | 32.0 |
| 18 | `dyntype` | 0.4 | 32.4 |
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

- `compress/flate.(*fastEncL1).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x12cf420?, 0x1f6b4b270a00}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL2).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x12cf420?, 0x1f6b4b732a00}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL3).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x12cf420?, 0x1f6b4b91f000}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL4).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x12cf420?, 0x1f6b4b9675c0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL5).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x12cf420?, 0x1f6b4bb03800}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL6).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x12cf420?, 0x1f6b45b7b440}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `crypto/tls.(*permanentError).Unwrap`: internal error: e.err at /home/spachava/.local/share/mise/installs/go/1.27.3/src/crypto/tls/conn.go:192:52 is checked as a conversion to error, which the list of conversions does not have there; at (*fnVerifier).evalConverted < (*fnVerifier).evalAs < (*fnVerifier).returnStmt < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).verify
- `os.Getwd`: runtime error: slice bounds out of range [58:57]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/coder/acp-go-sdk/example/gemini.main`: runtime error: slice bounds out of range [984:983]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/modelcontextprotocol/go-sdk/mcp.(*streamableServerConn).Write`: runtime error: slice bounds out of range [:-1]; at (*fnVerifier).rangeStmt.func8() < (*fnVerifier).unsupported < (*fnVerifier).branch < (*fnVerifier).appendTo < (*fnVerifier).assign < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt


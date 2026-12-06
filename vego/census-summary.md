A function that gets through met no refusal of vego on the weakest contract, `// @Ensures True`; it is not verified. The census ran as a project that declares `sizes` and `inputs` in its trust file, and proved nothing.

## Corpus laas

- functions with a body: 2425, of which not loaded: 2075
- get through: 204 (8.4%), of which 0 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 0, with 0 statements not entered
- reach what only a declaration of the trust file allows: 23
- assume a callee, method, or function type of the module with the weakest contract: 232

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `package:not-loaded` | 2075 | 0 | 2075 | 2075 |  |
| `no-entry:std` | 66 | 26 | 51 | 0 | `(*go/token.FileSet).Position` (5, 0); `(*os/exec.Cmd).Run` (4, 0); `os.MkdirTemp` (4, 0) |
| `recursion:through-call` | 25 | 4 | 9 | 0 | `(*sync/atomic.Pointer[github.com/spachava753/laas/vego/internal/solver.InternalError]).CompareAndSwap` (9, 0); `(*sync.Cond).Wait` (6, 0); `(*math/rand/v2.Rand).IntN` (3, 1) |
| `recursion:through-method` | 25 | 9 | 19 | 0 | `(github.com/spachava753/laas/vego/internal/logic.Env).Qualified` (23, 7); `(github.com/spachava753/laas/vego/internal/logic.Env).Path` (4, 0); `(github.com/spachava753/laas/vego/internal/logic.Typer).PathType` (3, 0) |
| `error:unknown-origin` | 23 | 4 | 6 | 0 | `formatted` (13, 3); `errors.Is` (6, 0); `Error called` (4, 1) |
| `recursion:through-value` | 14 | 0 | 4 | 0 | `paused` (10, 0); `match` (2, 0); `visit` (2, 0) |
| `type:map-key` | 14 | 2 | 11 | 0 | `map[*github.com/spachava753/laas/cmd/vegocensus.fn]float64` (9, 2); `map[*github.com/spachava753/laas/vego/internal/logic.Term]int` (1, 0); `map[[32]byte]bool` (1, 0) |
| `assign:target` | 13 | 0 | 2 | 0 |  |
| `func-value:no-contract` | 12 | 3 | 4 | 0 | `func(*golang.org/x/tools/go/analysis.Pass) (any, error)` (3, 0); `func()` (2, 1); `func() int64` (1, 1) |
| `handover:unknown-code` | 12 | 0 | 1 | 0 |  |
| `append:in-expression` | 11 | 1 | 3 | 0 |  |
| `expr:index` | 11 | 0 | 2 | 0 | `map[*go/ast.Ident]go/types.Object` (3, 0); `map[*github.com/spachava753/laas/vego/internal/logic.Term]int` (2, 0); `map[*go/ast.SelectorExpr]*go/types.Selection` (2, 0) |
| `channel:use` | 10 | 0 | 2 | 0 | `<-chan struct{}` (8, 0); `<-chan time.Time` (3, 0); `chan struct{}` (3, 0) |
| `dyntype:assert` | 8 | 0 | 3 | 0 |  |
| `generic:type-args` | 7 | 1 | 4 | 0 |  |
| `no-entry:other` | 6 | 0 | 2 | 0 | `(*golang.org/x/tools/go/analysis.Pass).ReportRangef` (4, 0); `github.com/fzipp/gocyclo.Complexity` (1, 0); `golang.org/x/tools/go/analysis/checker.Analyze` (1, 0) |
| `convert:to-error` | 5 | 0 | 1 | 0 |  |
| `select:statement` | 5 | 0 | 1 | 0 |  |
| `recover:call` | 4 | 1 | 2 | 0 |  |
| `type:array-elem` | 4 | 1 | 1 | 0 | `numbers: [2]float64` (2, 0); `numbers: [2]int` (2, 1) |
| `address-of:other` | 3 | 0 | 0 | 0 | `cache` (1, 0); `internal` (1, 0); `none` (1, 0) |
| `assign:multi-value` | 3 | 0 | 2 | 0 |  |
| `contract:unusable` | 3 | 1 | 3 | 0 |  |
| `dyntype:errors-as` | 3 | 0 | 1 | 0 |  |
| `iface-method:no-contract` | 3 | 0 | 1 | 0 | `(hash.Hash).Sum` (2, 0); `(go/ast.Node).End` (1, 0); `(go/ast.Node).Pos` (1, 0) |
| `json:decode` | 3 | 2 | 3 | 0 |  |
| `stmt:range-other` | 3 | 0 | 0 | 0 | `map[string][2]float64` (2, 0); `map[*go/ast.Ident]go/types.Object` (1, 0) |
| `call:builtin` | 2 | 0 | 0 | 0 | `close` (2, 0) |
| `call:initialiser-only` | 2 | 0 | 0 | 0 |  |
| `generic:iterator` | 2 | 0 | 0 | 0 |  |
| `global:read` | 2 | 0 | 0 | 0 |  |
| `goroutine:go` | 2 | 0 | 0 | 0 |  |
| `json:encode` | 2 | 0 | 2 | 0 |  |
| `json:form` | 2 | 1 | 1 | 0 |  |
| `stmt:expression` | 2 | 0 | 0 | 0 |  |
| `type:array` | 2 | 2 | 2 | 0 | `strings: [6]string` (2, 2) |
| `closure:recursive` | 1 | 0 | 1 | 0 |  |
| `convert:iface-no-contract` | 1 | 0 | 0 | 0 | `(go/types.Object).Exported` (1, 0) |
| `convert:value` | 1 | 1 | 1 | 0 | `[]rune to string` (1, 0); `string to []rune` (1, 0) |
| `format:runs-code` | 1 | 0 | 0 | 0 |  |
| `format:slice-pack` | 1 | 0 | 0 | 0 |  |
| `func-literal:signature` | 1 | 0 | 1 | 0 |  |
| `no-entry:impossible` | 1 | 0 | 0 | 0 | `io.Copy` (1, 0) |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `package` | 2075 | 0 | 2075 | 2075 |  |
| `no-entry` | 66 | 28 | 53 | 0 |  |
| `recursion` | 53 | 17 | 32 | 0 |  |
| `error` | 23 | 4 | 6 | 0 |  |
| `type` | 17 | 6 | 14 | 0 |  |
| `assign` | 13 | 1 | 4 | 0 |  |
| `func-value` | 12 | 3 | 4 | 0 |  |
| `handover` | 12 | 0 | 1 | 0 |  |
| `append` | 11 | 1 | 3 | 0 |  |
| `dyntype` | 11 | 0 | 4 | 0 |  |
| `expr` | 11 | 0 | 2 | 0 |  |
| `channel` | 10 | 0 | 2 | 0 |  |
| `generic` | 9 | 1 | 4 | 0 |  |
| `convert` | 7 | 1 | 2 | 0 |  |
| `json` | 6 | 4 | 6 | 0 |  |
| `select` | 5 | 0 | 1 | 0 |  |
| `stmt` | 5 | 0 | 0 | 0 |  |
| `call` | 4 | 0 | 0 | 0 |  |
| `recover` | 4 | 1 | 2 | 0 |  |
| `address-of` | 3 | 0 | 0 | 0 |  |
| `contract` | 3 | 1 | 3 | 0 |  |
| `iface-method` | 3 | 0 | 1 | 0 |  |
| `format` | 2 | 0 | 0 | 0 |  |
| `global` | 2 | 0 | 0 | 0 |  |
| `goroutine` | 2 | 0 | 0 | 0 |  |
| `closure` | 1 | 0 | 1 | 0 |  |
| `func-literal` | 1 | 0 | 1 | 0 |  |

### Greedy order of classes

Get through with nothing fixed: 204.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 26 | 230 |
| 2 | `error:unknown-origin` | 10 | 240 |
| 3 | `recursion:through-method` | 9 | 249 |
| 4 | `func-value:no-contract` | 6 | 255 |
| 5 | `type:map-key` | 5 | 260 |
| 6 | `recursion:through-call` | 4 | 264 |
| 7 | `recursion:through-value` | 5 | 269 |
| 8 | `append:in-expression` | 4 | 273 |
| 9 | `expr:index` | 4 | 277 |
| 10 | `assign:target` | 4 | 281 |
| 11 | `handover:unknown-code` | 4 | 285 |
| 12 | `dyntype:assert` | 7 | 292 |
| 13 | `contract:unusable` | 3 | 295 |
| 14 | `generic:type-args` | 3 | 298 |
| 15 | `no-entry:other` | 3 | 301 |
| 16 | `recover:call` | 3 | 304 |
| 17 | `address-of:other` | 2 | 306 |
| 18 | `json:decode` | 3 | 309 |
| 19 | `assign:multi-value` | 2 | 311 |
| 20 | `call:initialiser-only` | 2 | 313 |

### Greedy order of groups

Get through with nothing fixed: 204.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 28 | 232 |
| 2 | `recursion` | 18 | 250 |
| 3 | `error` | 10 | 260 |
| 4 | `type` | 9 | 269 |
| 5 | `func-value` | 7 | 276 |
| 6 | `append` | 4 | 280 |
| 7 | `json` | 5 | 285 |
| 8 | `expr` | 4 | 289 |
| 9 | `assign` | 6 | 295 |
| 10 | `generic` | 4 | 299 |
| 11 | `handover` | 5 | 304 |
| 12 | `dyntype` | 9 | 313 |
| 13 | `address-of` | 3 | 316 |
| 14 | `call` | 3 | 319 |
| 15 | `contract` | 3 | 322 |
| 16 | `convert` | 3 | 325 |
| 17 | `channel` | 3 | 328 |
| 18 | `stmt` | 4 | 332 |
| 19 | `iface-method` | 3 | 335 |
| 20 | `recover` | 3 | 338 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 204.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 28 | 232 |
| 2 | `error:unknown-origin` | 11 | 243 |
| 3 | `recursion:through-method` | 9 | 252 |
| 4 | `func-value:no-contract` | 6 | 258 |
| 5 | `recursion:through-call` | 5 | 263 |
| 6 | `type:map-key` | 5 | 268 |
| 7 | `recursion:through-value` | 5 | 273 |
| 8 | `append:in-expression` | 4 | 277 |
| 9 | `handover:unknown-code` | 5 | 282 |
| 10 | `dyntype:assert` | 7 | 289 |
| 11 | `expr:index` | 4 | 293 |
| 12 | `assign:target` | 4 | 297 |
| 13 | `type:array-elem` | 4 | 301 |
| 14 | `contract:unusable` | 3 | 304 |
| 15 | `generic:type-args` | 3 | 307 |
| 16 | `json:decode` | 3 | 310 |
| 17 | `recover:call` | 3 | 313 |
| 18 | `assign:multi-value` | 2 | 315 |
| 19 | `call:initialiser-only` | 2 | 317 |
| 20 | `convert:to-error` | 2 | 319 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 204.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 28 | 232 |
| 2 | `recursion` | 18 | 250 |
| 3 | `error` | 11 | 261 |
| 4 | `type` | 9 | 270 |
| 5 | `func-value` | 7 | 277 |
| 6 | `json` | 5 | 282 |
| 7 | `append` | 5 | 287 |
| 8 | `handover` | 5 | 292 |
| 9 | `dyntype` | 9 | 301 |
| 10 | `generic` | 5 | 306 |
| 11 | `expr` | 4 | 310 |
| 12 | `assign` | 8 | 318 |
| 13 | `convert` | 4 | 322 |
| 14 | `call` | 3 | 325 |
| 15 | `channel` | 3 | 328 |
| 16 | `contract` | 3 | 331 |
| 17 | `iface-method` | 3 | 334 |
| 18 | `recover` | 3 | 337 |
| 19 | `select` | 4 | 341 |
| 20 | `format` | 2 | 343 |

### Callees without an entry

| callee | class | functions stopped | stopped alone |
| --- | --- | --- | --- |
| `(*go/token.FileSet).Position` | `no-entry:std` | 5 | 0 |
| `(*golang.org/x/tools/go/analysis.Pass).ReportRangef` | `no-entry:other` | 4 | 0 |
| `(*os/exec.Cmd).Run` | `no-entry:std` | 4 | 0 |
| `os.MkdirTemp` | `no-entry:std` | 4 | 0 |
| `os.RemoveAll` | `no-entry:std` | 4 | 0 |
| `os/exec.CommandContext` | `no-entry:std` | 4 | 0 |
| `(*flag.FlagSet).Parse` | `no-entry:std` | 3 | 0 |
| `(*flag.FlagSet).String` | `no-entry:std` | 3 | 0 |
| `(*math/big.Int).String` | `no-entry:std` | 3 | 2 |
| `(*os.Process).Kill` | `no-entry:std` | 3 | 0 |
| `(*os/exec.Cmd).Output` | `no-entry:std` | 3 | 0 |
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
| `(*math/big.Int).SetString` | `no-entry:std` | 2 | 1 |
| `(*net/http.Client).Do` | `no-entry:std` | 2 | 0 |
| `(*sync/atomic.Pointer[T]).CompareAndSwap` | `no-entry:std` | 2 | 0 |
| `compress/gzip.NewReader` | `no-entry:std` | 2 | 0 |
| `crypto/sha256.New` | `no-entry:std` | 2 | 0 |
| `go/ast.Unparen` | `no-entry:std` | 2 | 0 |
| `go/parser.ParseFile` | `no-entry:std` | 2 | 0 |
| `go/token.NewFileSet` | `no-entry:std` | 2 | 0 |
| `net/http.NewRequestWithContext` | `no-entry:std` | 2 | 0 |
| `os.Chtimes` | `no-entry:std` | 2 | 0 |
| `os.CreateTemp` | `no-entry:std` | 2 | 0 |
| `slices.Sorted` | `no-entry:std` | 2 | 1 |
| `io.Copy` | `no-entry:impossible` | 1 | 0 |
| `github.com/fzipp/gocyclo.Complexity` | `no-entry:other` | 1 | 0 |
| `golang.org/x/tools/go/analysis/checker.Analyze` | `no-entry:other` | 1 | 0 |
| `golang.org/x/tools/go/analysis/multichecker.Main` | `no-entry:other` | 1 | 0 |
| `golang.org/x/tools/go/packages.Load` | `no-entry:other` | 1 | 0 |
| `golang.org/x/tools/go/packages.PrintErrors` | `no-entry:other` | 1 | 0 |
| `(*archive/tar.Reader).Next` | `no-entry:std` | 1 | 0 |
| `(*archive/tar.Reader).Read` | `no-entry:std` | 1 | 0 |
| `(*bufio.Scanner).Bytes` | `no-entry:std` | 1 | 0 |
| `(*compress/gzip.Reader).Close` | `no-entry:std` | 1 | 0 |

## Corpus trial

- functions with a body: 191, of which not loaded: 37
- get through: 134 (70.2%), of which 1 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 0, with 0 statements not entered
- reach what only a declaration of the trust file allows: 7
- assume a callee, method, or function type of the module with the weakest contract: 0

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `package:not-loaded` | 37 | 0 | 37 | 37 |  |
| `no-entry:std` | 9 | 2 | 4 | 0 | `flag.Parse` (2, 0); `(*bufio.Scanner).Buffer` (1, 0); `(*encoding/json.Decoder).DisallowUnknownFields` (1, 0) |
| `error:unknown-origin` | 7 | 1 | 1 | 0 | `formatted` (6, 1); `Error called` (1, 0) |
| `iface-method:no-contract` | 7 | 6 | 6 | 0 | `(sort.Interface).Len` (5, 2); `(sort.Interface).Swap` (4, 0); `(sort.Interface).Less` (2, 0) |
| `no-entry:other` | 3 | 0 | 2 | 0 | `(*github.com/modelcontextprotocol/go-sdk/mcp.Server).Run` (1, 0); `github.com/modelcontextprotocol/go-sdk/mcp.AddTool` (1, 0); `github.com/modelcontextprotocol/go-sdk/mcp.NewServer` (1, 0) |
| `json:encode` | 2 | 0 | 2 | 0 |  |
| `json:form` | 2 | 0 | 1 | 0 |  |
| `append:in-expression` | 1 | 0 | 0 | 0 |  |
| `call:initialiser-only` | 1 | 0 | 0 | 0 |  |
| `convert:iface-foreign-impl` | 1 | 0 | 0 | 0 |  |
| `format:runs-code` | 1 | 0 | 0 | 0 |  |
| `func-value:calls-values` | 1 | 0 | 0 | 0 |  |
| `func-value:no-contract` | 1 | 0 | 0 | 0 | `func(*golang.org/x/tools/go/analysis.Pass) (any, error)` (1, 0) |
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
| `error` | 7 | 1 | 1 | 0 |  |
| `iface-method` | 7 | 6 | 6 | 0 |  |
| `json` | 4 | 2 | 4 | 0 |  |
| `func-value` | 2 | 0 | 0 | 0 |  |
| `handover` | 2 | 0 | 1 | 0 |  |
| `append` | 1 | 0 | 0 | 0 |  |
| `call` | 1 | 0 | 0 | 0 |  |
| `convert` | 1 | 0 | 0 | 0 |  |
| `format` | 1 | 0 | 0 | 0 |  |
| `generic` | 1 | 0 | 0 | 0 |  |
| `global` | 1 | 0 | 1 | 0 |  |
| `scoped` | 1 | 0 | 1 | 0 |  |

### Greedy order of classes

Get through with nothing fixed: 134.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `iface-method:no-contract` | 6 | 140 |
| 2 | `no-entry:std` | 2 | 142 |
| 3 | `error:unknown-origin` | 2 | 144 |
| 4 | `handover:unknown-code` | 1 | 145 |
| 5 | `json:decode` | 1 | 146 |
| 6 | `json:form` | 1 | 147 |
| 7 | `json:encode` | 1 | 148 |
| 8 | `append:in-expression` | 1 | 149 |

### Greedy order of groups

Get through with nothing fixed: 134.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `iface-method` | 6 | 140 |
| 2 | `json` | 2 | 142 |
| 3 | `no-entry` | 2 | 144 |
| 4 | `error` | 3 | 147 |
| 5 | `append` | 1 | 148 |
| 6 | `func-value` | 1 | 149 |
| 7 | `generic` | 1 | 150 |
| 8 | `handover` | 1 | 151 |
| 9 | `global` | 1 | 152 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 134.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `iface-method:no-contract` | 6 | 140 |
| 2 | `no-entry:std` | 2 | 142 |
| 3 | `error:unknown-origin` | 2 | 144 |
| 4 | `func-value:no-contract` | 1 | 145 |
| 5 | `generic:iterator` | 1 | 146 |
| 6 | `handover:unknown-code` | 1 | 147 |
| 7 | `json:decode` | 1 | 148 |
| 8 | `json:form` | 1 | 149 |
| 9 | `json:encode` | 1 | 150 |
| 10 | `append:in-expression` | 1 | 151 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 134.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `iface-method` | 6 | 140 |
| 2 | `json` | 2 | 142 |
| 3 | `no-entry` | 2 | 144 |
| 4 | `error` | 3 | 147 |
| 5 | `append` | 1 | 148 |
| 6 | `func-value` | 1 | 149 |
| 7 | `generic` | 1 | 150 |
| 8 | `handover` | 1 | 151 |
| 9 | `global` | 1 | 152 |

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
| `flag.Args` | `no-entry:std` | 1 | 0 |
| `flag.PrintDefaults` | `no-entry:std` | 1 | 0 |
| `flag.Var` | `no-entry:std` | 1 | 0 |
| `go/parser.ParseFile` | `no-entry:std` | 1 | 0 |
| `go/token.NewFileSet` | `no-entry:std` | 1 | 0 |
| `net/http.ListenAndServe` | `no-entry:std` | 1 | 0 |
| `path/filepath.WalkDir` | `no-entry:std` | 1 | 1 |
| `reflect.Zero` | `no-entry:std` | 1 | 0 |

### Refusals made only when a proof fails

A census proves nothing, so it makes these wherever they are reached; the prover would often prove what they ask.

| class | functions met in | the only thing met | top details |
| --- | --- | --- | --- |
| `handover:apart-unproved` | 1 | 1 |  |

## Corpus std

- functions with a body: 10825, of which not loaded: 116
- get through: 4723 (43.6%), of which 10 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 176, with 2135 statements not entered
- reach what only a declaration of the trust file allows: 97
- assume a callee, method, or function type of the module with the weakest contract: 7077

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion:through-call` | 2708 | 1102 | 1784 | 59 | `(*sync.Pool).Get` (181, 38); `(*sync.Pool).Put` (177, 87); `(*sync.Once).Do` (141, 49) |
| `recursion:through-method` | 1994 | 736 | 1147 | 44 | `(io.Writer).Write` (178, 61); `(go/ast.Node).Pos` (143, 30); `(io.Reader).Read` (104, 48) |
| `func-value:calls-values` | 724 | 171 | 302 | 23 |  |
| `recursion:through-value` | 581 | 166 | 279 | 12 | `fn` (97, 29); `f` (77, 37); `state` (20, 4) |
| `type:uintptr` | 401 | 88 | 285 | 11 | `uintptr` (178, 38); `reflect.flag` (135, 36); `syscall.Errno` (117, 10) |
| `func-value:no-contract` | 396 | 104 | 187 | 16 | `func()` (54, 6); `encoding/json/v2.marshaler` (18, 0); `encoding/json/v2.unmarshaler` (17, 0) |
| `dyntype:assert` | 355 | 40 | 165 | 11 |  |
| `assign:target` | 304 | 77 | 141 | 7 |  |
| `convert:to-error` | 274 | 29 | 68 | 8 |  |
| `recursion:through-format` | 265 | 55 | 108 | 8 | `fmt.Errorf` (110, 17); `fmt.Sprintf` (46, 7); `fmt.Fprintf` (39, 3) |
| `global:read` | 232 | 55 | 129 | 12 |  |
| `type:unsafe-pointer` | 212 | 15 | 110 | 8 | `unsafe.Pointer` (212, 15) |
| `convert:value` | 190 | 6 | 6 | 7 | `uintptr to int` (20, 0); `unsafe.Pointer to *internal/unsafeheader.Slice` (17, 0); `unsafe.Pointer to *reflect.structType` (15, 0) |
| `error:unknown-origin` | 178 | 22 | 29 | 10 | `formatted` (83, 6); `Error called` (68, 15); `errors.Is` (22, 0) |
| `channel:use` | 146 | 16 | 60 | 5 | `<-chan struct{}` (55, 0); `chan struct{}` (45, 2); `chan bool` (20, 1) |
| `call:builtin` | 142 | 48 | 56 | 1 | `clear` (42, 17); `imag` (29, 0); `real` (28, 0) |
| `dyntype:switch` | 141 | 20 | 57 | 2 |  |
| `generic:called` | 129 | 36 | 64 | 4 | `reflect.TypeAssert` (13, 0); `(*sync/atomic.Pointer[T]).Store` (12, 5); `encoding/json/internal/jsonwire.NewInvalidCharacterError` (11, 0) |
| `convert:iface-no-contract` | 127 | 20 | 47 | 1 | `(text/template/parse.Node).Position` (22, 12); `(go/types.Object).Exported` (20, 1); `(sync.Locker).Lock` (12, 0) |
| `type:array-in-struct` | 126 | 59 | 108 | 4 | `numbers: *image/jpeg.decoder` (30, 12); `numbers: *compress/flate.huffmanEncoder` (26, 13); `numbers: *image/jpeg.encoder` (12, 8) |
| `type:map-key` | 119 | 17 | 67 | 3 | `go/ast.CommentMap` (6, 0); `map[*crypto/x509.policyGraphNode]bool` (5, 1); `map[*encoding/gob.typeInfo]bool` (5, 0) |
| `package:not-loaded` | 116 | 0 | 116 | 116 |  |
| `handover:unknown-code` | 109 | 21 | 31 | 5 |  |
| `recursion:through-trusted` | 94 | 27 | 49 | 6 |  |
| `expr:index` | 91 | 3 | 15 | 3 | `[128]byte` (9, 0); `[1]uintptr` (6, 0); `[50]uintptr` (6, 0) |
| `global:followed-code` | 88 | 0 | 16 | 1 |  |
| `error:sentinel` | 73 | 13 | 31 | 3 |  |
| `type:array` | 68 | 12 | 22 | 0 | `numbers: [1]uintptr` (6, 0); `numbers: [50]uintptr` (6, 0); `structs: [16]unicode/utf8.acceptRange` (6, 4) |
| `generic:type-args` | 65 | 10 | 26 | 1 |  |
| `select:statement` | 63 | 4 | 17 | 3 |  |
| `generic:constraint` | 60 | 0 | 60 | 60 |  |
| `expr:value-shape` | 55 | 31 | 37 | 3 |  |
| `goroutine:go` | 52 | 2 | 4 | 2 |  |
| `type:complex` | 52 | 10 | 40 | 3 | `complex128` (52, 10); `complex64` (1, 0) |
| `append:in-expression` | 48 | 15 | 29 | 2 |  |
| `contract:unusable` | 44 | 7 | 15 | 6 |  |
| `format:slice-pack` | 43 | 13 | 34 | 0 |  |
| `scoped:kept` | 40 | 1 | 32 | 12 |  |
| `recover:call` | 39 | 6 | 14 | 1 |  |
| `pointer:to-non-struct` | 38 | 4 | 11 | 2 | `*unsafe.Pointer` (15, 2); `*uintptr` (10, 0); `*encoding/json/v2.seenPointers` (7, 0) |
| `assign:multi-value` | 36 | 1 | 21 | 0 |  |
| `no-entry:module` | 36 | 9 | 17 | 1 | `Add` (5, 0); `isDigit` (4, 0); `parseRFC3339` (3, 0) |
| `stmt:goto` | 34 | 3 | 12 | 10 |  |
| `limit:paths` | 33 | 0 | 2 | 33 |  |
| `pointer:to-array` | 33 | 7 | 17 | 0 | `numbers: *hash/crc32.Table` (4, 0); `arrays: *hash/crc32.slicing8Table` (3, 0); `numbers: image/jpeg.block` (3, 0) |
| `convert:iface-by-contract` | 32 | 0 | 6 | 3 |  |
| `format:runs-code` | 32 | 10 | 10 | 1 |  |
| `convert:iface-states` | 30 | 4 | 7 | 1 |  |
| `copy:elements` | 29 | 6 | 12 | 2 |  |
| `func-value:trusted-callee` | 29 | 0 | 5 | 4 |  |
| `convert:multi-value` | 28 | 1 | 6 | 1 |  |
| `generic:iterator` | 28 | 10 | 12 | 1 |  |
| `scoped:written` | 27 | 0 | 22 | 3 |  |
| `stmt:expression` | 25 | 0 | 8 | 1 |  |
| `func-literal:signature` | 24 | 0 | 24 | 1 |  |
| `stmt:range-other` | 24 | 0 | 6 | 0 | `map[*crypto/x509.policyGraphNode]bool` (3, 0); `map[net.Conn]net/http.ConnState` (3, 0); `go/ast.CommentMap` (2, 0) |
| `convert:unplaced` | 20 | 0 | 0 | 0 |  |
| `annotation:unreadable` | 18 | 2 | 2 | 14 |  |
| `call:multi-value-args` | 17 | 4 | 8 | 0 |  |
| `global:assign` | 17 | 3 | 4 | 0 |  |
| `func-value:made-from` | 14 | 0 | 6 | 0 |  |
| `func-value:method-expr` | 12 | 2 | 5 | 3 |  |
| `scoped:hidden` | 12 | 2 | 12 | 1 |  |
| `type:iface-literal` | 11 | 2 | 5 | 0 | `net.Error` (10, 2); `testing.fuzzCrashError` (1, 0) |
| `generic:type-param` | 9 | 1 | 4 | 0 |  |
| `convert:iface-wraps-writer` | 8 | 1 | 7 | 6 |  |
| `defer:in-loop` | 8 | 1 | 2 | 0 |  |
| `global:type` | 8 | 1 | 5 | 0 |  |
| `limit:facts` | 8 | 0 | 0 | 8 |  |
| `limit:internal` | 8 | 0 | 7 | 8 |  |
| `type:array-elem` | 8 | 1 | 3 | 0 | `numbers: [2]uint64` (4, 0); `numbers: [2]uint16` (1, 1); `numbers: [32]byte` (1, 0) |
| `exit:context` | 7 | 0 | 0 | 0 |  |
| `generic:method-call` | 7 | 0 | 1 | 0 |  |
| `iface-method:form` | 7 | 2 | 7 | 0 |  |
| `json:form` | 7 | 3 | 6 | 0 |  |
| `copy:value-with-state` | 6 | 2 | 6 | 0 |  |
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
| `operator:pointer` | 2 | 1 | 2 | 0 |  |
| `call:form` | 1 | 0 | 0 | 0 |  |
| `call:initialiser-only` | 1 | 0 | 0 | 0 |  |
| `func-literal:captures` | 1 | 0 | 1 | 0 |  |
| `func-literal:value` | 1 | 0 | 0 | 0 |  |
| `handover:sort` | 1 | 0 | 0 | 0 |  |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion` | 4313 | 2493 | 3367 | 73 |  |
| `func-value` | 1079 | 286 | 506 | 33 |  |
| `type` | 828 | 222 | 640 | 17 |  |
| `convert` | 668 | 64 | 147 | 25 |  |
| `dyntype` | 456 | 62 | 222 | 13 |  |
| `global` | 329 | 61 | 154 | 13 |  |
| `assign` | 316 | 85 | 162 | 7 |  |
| `generic` | 284 | 58 | 167 | 66 |  |
| `error` | 243 | 35 | 60 | 12 |  |
| `call` | 161 | 52 | 64 | 1 |  |
| `channel` | 146 | 16 | 60 | 5 |  |
| `expr` | 145 | 34 | 52 | 6 |  |
| `package` | 116 | 0 | 116 | 116 |  |
| `handover` | 110 | 21 | 31 | 5 |  |
| `stmt` | 88 | 5 | 29 | 11 |  |
| `format` | 75 | 23 | 44 | 1 |  |
| `pointer` | 71 | 11 | 28 | 2 |  |
| `scoped` | 70 | 3 | 66 | 14 |  |
| `select` | 63 | 4 | 17 | 3 |  |
| `goroutine` | 52 | 2 | 4 | 2 |  |
| `limit` | 52 | 0 | 9 | 52 |  |
| `append` | 48 | 15 | 29 | 2 |  |
| `contract` | 44 | 7 | 15 | 6 |  |
| `recover` | 39 | 6 | 14 | 1 |  |
| `no-entry` | 36 | 9 | 17 | 1 |  |
| `copy` | 35 | 8 | 18 | 2 |  |
| `func-literal` | 26 | 0 | 25 | 1 |  |
| `annotation` | 18 | 2 | 2 | 14 |  |
| `json` | 12 | 5 | 10 | 0 |  |
| `defer` | 11 | 1 | 2 | 1 |  |
| `operator` | 8 | 1 | 2 | 0 |  |
| `exit` | 7 | 0 | 0 | 0 |  |
| `iface-method` | 7 | 2 | 7 | 0 |  |
| `closure` | 2 | 0 | 2 | 0 |  |

### Greedy order of classes

Get through with nothing fixed: 4723.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1102 | 5825 |
| 2 | `recursion:through-method` | 946 | 6771 |
| 3 | `func-value:calls-values` | 339 | 7110 |
| 4 | `recursion:through-value` | 294 | 7404 |
| 5 | `func-value:no-contract` | 191 | 7595 |
| 6 | `dyntype:assert` | 145 | 7740 |
| 7 | `recursion:through-format` | 144 | 7884 |
| 8 | `type:uintptr` | 137 | 8021 |
| 9 | `convert:to-error` | 180 | 8201 |
| 10 | `assign:target` | 129 | 8330 |
| 11 | `global:read` | 141 | 8471 |
| 12 | `error:unknown-origin` | 95 | 8566 |
| 13 | `convert:iface-no-contract` | 86 | 8652 |
| 14 | `dyntype:switch` | 86 | 8738 |
| 15 | `generic:called` | 82 | 8820 |
| 16 | `call:builtin` | 80 | 8900 |
| 17 | `type:array-in-struct` | 83 | 8983 |
| 18 | `recursion:through-trusted` | 71 | 9054 |
| 19 | `global:followed-code` | 54 | 9108 |
| 20 | `handover:unknown-code` | 54 | 9162 |

### Greedy order of groups

Get through with nothing fixed: 4723.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2493 | 7216 |
| 2 | `func-value` | 589 | 7805 |
| 3 | `type` | 322 | 8127 |
| 4 | `convert` | 450 | 8577 |
| 5 | `dyntype` | 263 | 8840 |
| 6 | `global` | 204 | 9044 |
| 7 | `assign` | 212 | 9256 |
| 8 | `error` | 166 | 9422 |
| 9 | `generic` | 180 | 9602 |
| 10 | `call` | 140 | 9742 |
| 11 | `expr` | 98 | 9840 |
| 12 | `handover` | 71 | 9911 |
| 13 | `pointer` | 66 | 9977 |
| 14 | `format` | 65 | 10042 |
| 15 | `stmt` | 48 | 10090 |
| 16 | `channel` | 60 | 10150 |
| 17 | `append` | 44 | 10194 |
| 18 | `scoped` | 42 | 10236 |
| 19 | `select` | 39 | 10275 |
| 20 | `goroutine` | 44 | 10319 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 4723.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1102 | 5825 |
| 2 | `recursion:through-method` | 947 | 6772 |
| 3 | `func-value:calls-values` | 339 | 7111 |
| 4 | `recursion:through-value` | 294 | 7405 |
| 5 | `func-value:no-contract` | 191 | 7596 |
| 6 | `dyntype:assert` | 145 | 7741 |
| 7 | `recursion:through-format` | 144 | 7885 |
| 8 | `type:uintptr` | 137 | 8022 |
| 9 | `convert:to-error` | 180 | 8202 |
| 10 | `global:read` | 130 | 8332 |
| 11 | `assign:target` | 141 | 8473 |
| 12 | `error:unknown-origin` | 95 | 8568 |
| 13 | `convert:iface-no-contract` | 86 | 8654 |
| 14 | `dyntype:switch` | 86 | 8740 |
| 15 | `generic:called` | 82 | 8822 |
| 16 | `call:builtin` | 80 | 8902 |
| 17 | `type:array-in-struct` | 83 | 8985 |
| 18 | `recursion:through-trusted` | 71 | 9056 |
| 19 | `global:followed-code` | 54 | 9110 |
| 20 | `handover:unknown-code` | 54 | 9164 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 4723.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2494 | 7217 |
| 2 | `func-value` | 589 | 7806 |
| 3 | `type` | 327 | 8133 |
| 4 | `convert` | 451 | 8584 |
| 5 | `dyntype` | 264 | 8848 |
| 6 | `global` | 206 | 9054 |
| 7 | `assign` | 214 | 9268 |
| 8 | `generic` | 168 | 9436 |
| 9 | `error` | 180 | 9616 |
| 10 | `call` | 140 | 9756 |
| 11 | `expr` | 102 | 9858 |
| 12 | `handover` | 71 | 9929 |
| 13 | `format` | 67 | 9996 |
| 14 | `pointer` | 66 | 10062 |
| 15 | `channel` | 46 | 10108 |
| 16 | `append` | 44 | 10152 |
| 17 | `scoped` | 42 | 10194 |
| 18 | `stmt` | 42 | 10236 |
| 19 | `select` | 39 | 10275 |
| 20 | `goroutine` | 44 | 10319 |

### Callees without an entry

| callee | class | functions stopped | stopped alone |
| --- | --- | --- | --- |
| `Add` | `no-entry:module` | 5 | 0 |
| `isDigit` | `no-entry:module` | 4 | 0 |
| `parseRFC3339` | `no-entry:module` | 3 | 0 |
| `bsearch` | `no-entry:module` | 2 | 2 |
| `leadingInt` | `no-entry:module` | 2 | 1 |
| `len64` | `no-entry:module` | 2 | 0 |
| `loadLE32` | `no-entry:module` | 2 | 2 |
| `search` | `no-entry:module` | 2 | 2 |
| `sortAndPrune` | `no-entry:module` | 2 | 0 |
| `atoi` | `no-entry:module` | 1 | 0 |
| `checkConstraints` | `no-entry:module` | 1 | 1 |
| `generateFIPS` | `no-entry:module` | 1 | 0 |
| `loadLE64` | `no-entry:module` | 1 | 1 |
| `parseNanoseconds` | `no-entry:module` | 1 | 0 |
| `parseRawPrivateKey` | `no-entry:module` | 1 | 0 |
| `parseUncompressedPublicKey` | `no-entry:module` | 1 | 0 |
| `privateKeyBytes` | `no-entry:module` | 1 | 0 |
| `publicKeyBytes` | `no-entry:module` | 1 | 0 |
| `rangeNum` | `no-entry:module` | 1 | 0 |
| `signFIPS` | `no-entry:module` | 1 | 0 |
| `signFIPSDeterministic` | `no-entry:module` | 1 | 0 |
| `verifyFIPS` | `no-entry:module` | 1 | 0 |
| `walkList` | `no-entry:module` | 1 | 0 |

### Refusals made only when a proof fails

A census proves nothing, so it makes these wherever they are reached; the prover would often prove what they ask.

| class | functions met in | the only thing met | top details |
| --- | --- | --- | --- |
| `error:compare-unproved` | 35 | 0 |  |
| `format:length-unknown` | 9 | 0 |  |
| `global:unreliable` | 24 | 10 |  |

### Panics of the verifier (limit:internal)

- `compress/flate.(*fastEncL1).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x133e188?, 0x170e2695f6c0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL2).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x133e188?, 0x170e26a84280}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL3).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x133e188?, 0x170e26a8ee80}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL4).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x133e188?, 0x170e26b14580}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL5).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x133e188?, 0x170e26a9dcc0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL6).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x133e188?, 0x170e26b2b700}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `crypto/tls.(*permanentError).Unwrap`: internal error: e.err at /home/spachava/.local/share/mise/installs/go/1.27.3/src/crypto/tls/conn.go:192:52 is checked as a conversion to error, which the list of conversions does not have there; at (*fnVerifier).evalConverted < (*fnVerifier).evalAs < (*fnVerifier).returnStmt < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).verify
- `os.Getwd`: runtime error: slice bounds out of range [60:59]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1

Functions of generated files, left out of every count above: 802.

## Corpus modules

- functions with a body: 5015, of which not loaded: 0
- get through: 2786 (55.6%), of which 2 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 76, with 572 statements not entered
- reach what only a declaration of the trust file allows: 65
- assume a callee, method, or function type of the module with the weakest contract: 2847

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry:std` | 591 | 151 | 379 | 15 | `reflect.ValueOf` (90, 0); `(reflect.Value).Type` (85, 0); `(reflect.Value).Kind` (69, 1) |
| `recursion:through-call` | 585 | 160 | 283 | 11 | `fmt.Errorf` (54, 0); `reflect.ValueOf` (51, 14); `github.com/modelcontextprotocol/go-sdk/internal/json.Unmarshal` (50, 24) |
| `recursion:through-method` | 311 | 73 | 128 | 10 | `(github.com/go-sql-driver/mysql.Logger).Print` (53, 27); `(io.Closer).Close` (32, 3); `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (26, 1) |
| `recursion:through-value` | 265 | 137 | 186 | 2 | `cb` (62, 54); `tree.Comparator` (31, 24); `f` (17, 2) |
| `func-value:calls-values` | 235 | 78 | 113 | 6 |  |
| `error:unknown-origin` | 209 | 13 | 25 | 7 | `formatted` (166, 6); `Error called` (28, 5); `errors.Is` (20, 0) |
| `iface-method:no-contract` | 194 | 27 | 66 | 9 | `(reflect.Type).Kind` (72, 9); `(reflect.Type).Elem` (57, 0); `(reflect.Type).Field` (18, 0) |
| `func-value:no-contract` | 188 | 33 | 75 | 8 | `func()` (15, 1); `func() *github.com/dlclark/regexp2/syntax.CharSet` (10, 9); `context.CancelCauseFunc` (7, 0) |
| `format:runs-code` | 129 | 52 | 60 | 4 |  |
| `assign:target` | 118 | 28 | 52 | 3 |  |
| `channel:use` | 117 | 20 | 45 | 1 | `chan struct{}` (49, 2); `<-chan struct{}` (41, 3); `<-chan time.Time` (11, 0) |
| `handover:unknown-code` | 97 | 27 | 40 | 4 |  |
| `convert:iface-no-contract` | 82 | 6 | 55 | 1 | `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (50, 0); `(net/http.Handler).ServeHTTP` (5, 0); `(context.Context).Deadline` (3, 1) |
| `global:read` | 73 | 30 | 38 | 5 |  |
| `type:map-key` | 67 | 18 | 38 | 1 | `map[interface{}]interface{}` (9, 7); `map[*github.com/modelcontextprotocol/go-sdk/mcp.ServerSession]github.com/modelcontextprotocol/go-sdk/jsonrpc.ID` (8, 0); `map[interface{}]struct{}` (8, 6) |
| `convert:to-error` | 63 | 19 | 27 | 1 |  |
| `dyntype:assert` | 62 | 4 | 30 | 2 |  |
| `json:encode` | 61 | 29 | 42 | 1 |  |
| `scoped:kept` | 57 | 1 | 54 | 1 |  |
| `no-entry:module` | 54 | 20 | 34 | 2 | `GetExtra` (31, 0); `handleSend` (19, 0); `newClientRequest` (17, 0) |
| `recursion:through-format` | 51 | 14 | 23 | 1 | `(*github.com/BurntSushi/toml.parser).bug` (14, 3); `fmt.Errorf` (12, 0); `(*github.com/pelletier/go-toml.tomlParser).raiseError` (8, 1) |
| `select:statement` | 48 | 0 | 19 | 0 |  |
| `convert:value` | 47 | 34 | 38 | 1 | `[]rune to string` (30, 20); `string to []rune` (15, 9); `unsafe.Pointer to *string` (3, 0) |
| `generic:constraint` | 44 | 0 | 44 | 44 |  |
| `json:decode` | 40 | 6 | 27 | 0 |  |
| `goroutine:go` | 38 | 2 | 3 | 0 |  |
| `address-of:other` | 37 | 0 | 0 | 0 | `elements` (12, 0); `claims` (2, 0); `m` (2, 0) |
| `no-entry:other` | 37 | 6 | 16 | 0 | `(*golang.org/x/oauth2.Config).Exchange` (7, 0); `(*golang.org/x/oauth2.Token).Extra` (6, 1); `golang.org/x/oauth2.SetAuthURLParam` (6, 1) |
| `call:multi-value-args` | 30 | 28 | 30 | 0 |  |
| `expr:index` | 30 | 7 | 12 | 1 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (9, 2); `map[reflect.Type]bool` (4, 0); `github.com/google/go-cmp/cmp/cmpopts.typesFilter` (2, 0) |
| `assign:multi-value` | 28 | 7 | 12 | 1 |  |
| `convert:multi-value` | 26 | 0 | 9 | 1 |  |
| `copy:elements` | 25 | 15 | 20 | 0 |  |
| `stmt:range-other` | 25 | 5 | 13 | 1 | `map[interface{}]struct{}` (9, 3); `map[interface{}]interface{}` (3, 2); `map[float64]string` (2, 0) |
| `call:builtin` | 24 | 4 | 6 | 1 | `close` (19, 3); `copy` (4, 1); `imag` (1, 0) |
| `convert:unplaced` | 24 | 0 | 0 | 0 |  |
| `dyntype:switch` | 24 | 0 | 5 | 1 |  |
| `format:slice-pack` | 24 | 14 | 18 | 0 |  |
| `json:form` | 21 | 1 | 3 | 0 |  |
| `append:in-expression` | 20 | 7 | 9 | 0 |  |
| `func-literal:signature` | 20 | 0 | 20 | 2 |  |
| `generic:type-args` | 20 | 3 | 6 | 0 |  |
| `func-value:made-from` | 17 | 2 | 2 | 1 |  |
| `expr:value-shape` | 16 | 6 | 8 | 0 |  |
| `type:iface-literal` | 16 | 10 | 13 | 3 | `github.com/hashicorp/golang-lru/v2/simplelru.LRUCache[K, V]` (12, 6); `github.com/hashicorp/golang-lru/v2/simplelru.LRUCache[K, struct{}]` (5, 0); `net.Error` (2, 1) |
| `generic:iterator` | 13 | 1 | 7 | 1 |  |
| `global:type` | 12 | 0 | 4 | 0 |  |
| `limit:paths` | 12 | 0 | 1 | 12 |  |
| `call:initialiser-only` | 11 | 7 | 7 | 0 |  |
| `convert:iface-foreign-impl` | 11 | 0 | 0 | 2 |  |
| `stmt:expression` | 11 | 0 | 2 | 0 |  |
| `stmt:goto` | 10 | 4 | 9 | 4 |  |
| `type:uintptr` | 10 | 1 | 4 | 0 | `uintptr` (10, 1); `syscall.Errno` (1, 0) |
| `generic:called` | 9 | 1 | 4 | 0 | `(*github.com/modelcontextprotocol/go-sdk/mcp.ServerRequest[P]).ClientCapabilities` (2, 0); `github.com/modelcontextprotocol/go-sdk/mcp.AddReceivingCustomMethod` (1, 0); `github.com/modelcontextprotocol/go-sdk/mcp.AddSendingCustomMethod` (1, 0) |
| `pointer:to-non-struct` | 9 | 1 | 7 | 1 | `*github.com/google/go-cmp/cmp.pointerReferences` (8, 1); `*uintptr` (1, 0) |
| `func-literal:value` | 8 | 1 | 8 | 0 |  |
| `generic:type-param` | 8 | 1 | 3 | 0 |  |
| `no-entry:impossible` | 8 | 0 | 4 | 1 | `io.Copy` (6, 0); `(*bytes.Buffer).ReadFrom` (1, 0); `io.CopyN` (1, 0) |
| `recover:call` | 8 | 0 | 2 | 1 |  |
| `type:array` | 8 | 7 | 7 | 0 | `arrays: [6][2]float64` (3, 2); `arrays: [3][3]float64` (1, 0); `references, N > 8: [25]reflect.Type` (1, 1) |
| `expr:other` | 7 | 0 | 5 | 0 |  |
| `type:unsafe-pointer` | 7 | 1 | 6 | 0 | `unsafe.Pointer` (7, 1) |
| `convert:iface-states` | 5 | 0 | 0 | 0 |  |
| `iface-method:no-contract-other` | 5 | 0 | 2 | 0 | `(golang.org/x/oauth2.TokenSource).Token` (4, 0); `(github.com/go-jose/go-jose/v4.Signer).Sign` (1, 0) |
| `convert:iface-optional` | 4 | 0 | 0 | 1 |  |
| `defer:in-loop` | 4 | 1 | 1 | 0 |  |
| `func-value:method-value` | 4 | 0 | 0 | 0 |  |
| `scoped:written` | 4 | 0 | 4 | 1 |  |
| `type:complex` | 4 | 0 | 0 | 1 | `complex128` (4, 0) |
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
| `global:assign` | 2 | 0 | 2 | 0 |  |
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
| `recursion` | 1028 | 422 | 620 | 13 |  |
| `no-entry` | 663 | 179 | 433 | 17 |  |
| `func-value` | 397 | 123 | 190 | 12 |  |
| `convert` | 239 | 66 | 129 | 7 |  |
| `error` | 211 | 15 | 27 | 7 |  |
| `iface-method` | 200 | 28 | 69 | 9 |  |
| `format` | 153 | 66 | 78 | 4 |  |
| `assign` | 134 | 37 | 64 | 4 |  |
| `channel` | 117 | 20 | 45 | 1 |  |
| `json` | 111 | 41 | 72 | 1 |  |
| `type` | 111 | 38 | 69 | 5 |  |
| `handover` | 101 | 27 | 40 | 4 |  |
| `generic` | 90 | 6 | 64 | 45 |  |
| `global` | 87 | 30 | 44 | 5 |  |
| `dyntype` | 81 | 4 | 35 | 3 |  |
| `call` | 65 | 39 | 43 | 1 |  |
| `scoped` | 59 | 1 | 58 | 2 |  |
| `expr` | 50 | 13 | 25 | 1 |  |
| `stmt` | 49 | 11 | 26 | 5 |  |
| `select` | 48 | 0 | 19 | 0 |  |
| `goroutine` | 38 | 2 | 3 | 0 |  |
| `address-of` | 37 | 0 | 0 | 0 |  |
| `func-literal` | 30 | 1 | 28 | 2 |  |
| `copy` | 26 | 16 | 21 | 0 |  |
| `append` | 20 | 7 | 9 | 0 |  |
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

Get through with nothing fixed: 2786.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 160 | 2946 |
| 2 | `no-entry:std` | 192 | 3138 |
| 3 | `recursion:through-value` | 152 | 3290 |
| 4 | `func-value:calls-values` | 102 | 3392 |
| 5 | `recursion:through-method` | 117 | 3509 |
| 6 | `iface-method:no-contract` | 89 | 3598 |
| 7 | `format:runs-code` | 75 | 3673 |
| 8 | `convert:iface-no-contract` | 64 | 3737 |
| 9 | `func-value:no-contract` | 67 | 3804 |
| 10 | `error:unknown-origin` | 66 | 3870 |
| 11 | `handover:unknown-code` | 50 | 3920 |
| 12 | `assign:target` | 52 | 3972 |
| 13 | `global:read` | 47 | 4019 |
| 14 | `json:encode` | 38 | 4057 |
| 15 | `convert:to-error` | 40 | 4097 |
| 16 | `recursion:through-format` | 39 | 4136 |
| 17 | `convert:value` | 37 | 4173 |
| 18 | `no-entry:module` | 38 | 4211 |
| 19 | `dyntype:assert` | 37 | 4248 |
| 20 | `scoped:kept` | 36 | 4284 |

### Greedy order of groups

Get through with nothing fixed: 2786.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 422 | 3208 |
| 2 | `no-entry` | 251 | 3459 |
| 3 | `func-value` | 193 | 3652 |
| 4 | `convert` | 157 | 3809 |
| 5 | `iface-method` | 100 | 3909 |
| 6 | `format` | 99 | 4008 |
| 7 | `error` | 91 | 4099 |
| 8 | `json` | 65 | 4164 |
| 9 | `assign` | 67 | 4231 |
| 10 | `global` | 64 | 4295 |
| 11 | `handover` | 66 | 4361 |
| 12 | `type` | 64 | 4425 |
| 13 | `dyntype` | 62 | 4487 |
| 14 | `call` | 54 | 4541 |
| 15 | `expr` | 41 | 4582 |
| 16 | `scoped` | 41 | 4623 |
| 17 | `channel` | 44 | 4667 |
| 18 | `generic` | 32 | 4699 |
| 19 | `stmt` | 34 | 4733 |
| 20 | `address-of` | 33 | 4766 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 2797.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 163 | 2960 |
| 2 | `no-entry:std` | 193 | 3153 |
| 3 | `recursion:through-value` | 153 | 3306 |
| 4 | `func-value:calls-values` | 103 | 3409 |
| 5 | `recursion:through-method` | 117 | 3526 |
| 6 | `iface-method:no-contract` | 90 | 3616 |
| 7 | `format:runs-code` | 76 | 3692 |
| 8 | `error:unknown-origin` | 72 | 3764 |
| 9 | `func-value:no-contract` | 74 | 3838 |
| 10 | `convert:iface-no-contract` | 67 | 3905 |
| 11 | `handover:unknown-code` | 53 | 3958 |
| 12 | `assign:target` | 52 | 4010 |
| 13 | `global:read` | 50 | 4060 |
| 14 | `json:encode` | 42 | 4102 |
| 15 | `convert:to-error` | 41 | 4143 |
| 16 | `recursion:through-format` | 39 | 4182 |
| 17 | `no-entry:module` | 38 | 4220 |
| 18 | `convert:value` | 38 | 4258 |
| 19 | `dyntype:assert` | 38 | 4296 |
| 20 | `scoped:kept` | 36 | 4332 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 2797.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 426 | 3223 |
| 2 | `no-entry` | 244 | 3467 |
| 3 | `func-value` | 196 | 3663 |
| 4 | `convert` | 157 | 3820 |
| 5 | `iface-method` | 99 | 3919 |
| 6 | `format` | 100 | 4019 |
| 7 | `error` | 95 | 4114 |
| 8 | `json` | 88 | 4202 |
| 9 | `assign` | 72 | 4274 |
| 10 | `type` | 69 | 4343 |
| 11 | `handover` | 67 | 4410 |
| 12 | `global` | 66 | 4476 |
| 13 | `dyntype` | 65 | 4541 |
| 14 | `call` | 56 | 4597 |
| 15 | `scoped` | 41 | 4638 |
| 16 | `channel` | 44 | 4682 |
| 17 | `expr` | 35 | 4717 |
| 18 | `generic` | 37 | 4754 |
| 19 | `select` | 34 | 4788 |
| 20 | `goroutine` | 28 | 4816 |

### Callees without an entry

| callee | class | functions stopped | stopped alone |
| --- | --- | --- | --- |
| `reflect.ValueOf` | `no-entry:std` | 90 | 0 |
| `(reflect.Value).Type` | `no-entry:std` | 85 | 0 |
| `(reflect.Value).Kind` | `no-entry:std` | 69 | 1 |
| `(reflect.Value).Interface` | `no-entry:std` | 59 | 0 |
| `(reflect.Value).Elem` | `no-entry:std` | 46 | 0 |
| `(reflect.Value).Len` | `no-entry:std` | 44 | 0 |
| `(reflect.Value).IsNil` | `no-entry:std` | 42 | 0 |
| `(reflect.Value).Set` | `no-entry:std` | 42 | 1 |
| `(reflect.Value).IsValid` | `no-entry:std` | 36 | 1 |
| `GetExtra` | `no-entry:module` | 31 | 0 |
| `(reflect.Value).Index` | `no-entry:std` | 30 | 0 |
| `flag.Parse` | `no-entry:std` | 28 | 1 |
| `reflect.Indirect` | `no-entry:std` | 25 | 0 |
| `reflect.New` | `no-entry:std` | 24 | 0 |
| `reflect.TypeOf` | `no-entry:std` | 24 | 3 |
| `(reflect.Value).String` | `no-entry:std` | 23 | 0 |
| `(reflect.Value).Bool` | `no-entry:std` | 20 | 0 |
| `handleSend` | `no-entry:module` | 19 | 0 |
| `newClientRequest` | `no-entry:module` | 17 | 0 |
| `(*log/slog.Logger).Error` | `no-entry:std` | 14 | 0 |
| `(*net/url.URL).String` | `no-entry:std` | 14 | 3 |
| `(reflect.Value).Int` | `no-entry:std` | 14 | 0 |
| `(reflect.Value).MapIndex` | `no-entry:std` | 14 | 0 |
| `context.WithValue` | `no-entry:std` | 14 | 2 |
| `(reflect.Value).Field` | `no-entry:std` | 13 | 0 |
| `(reflect.Value).Float` | `no-entry:std` | 12 | 0 |
| `(*log/slog.Logger).Info` | `no-entry:std` | 11 | 1 |
| `(*strings.Replacer).Replace` | `no-entry:std` | 11 | 9 |
| `(reflect.Value).FieldByIndex` | `no-entry:std` | 11 | 0 |
| `context.WithTimeout` | `no-entry:std` | 11 | 0 |
| `(*net/http.Client).Do` | `no-entry:std` | 10 | 0 |
| `(reflect.Value).MapKeys` | `no-entry:std` | 10 | 0 |
| `(reflect.Value).Uint` | `no-entry:std` | 10 | 0 |
| `flag.Args` | `no-entry:std` | 10 | 0 |
| `injectRequestMeta` | `no-entry:module` | 9 | 0 |
| `newServerRequest` | `no-entry:module` | 9 | 0 |
| `(reflect.Value).CanSet` | `no-entry:std` | 9 | 0 |
| `(reflect.Value).SetMapIndex` | `no-entry:std` | 9 | 0 |
| `bytes.NewReader` | `no-entry:std` | 9 | 1 |
| `net/http.ListenAndServe` | `no-entry:std` | 9 | 0 |
| `net/http.NewRequestWithContext` | `no-entry:std` | 9 | 0 |
| `reflect.MakeSlice` | `no-entry:std` | 9 | 0 |
| `(crypto.Hash).Available` | `no-entry:std` | 8 | 0 |
| `(reflect.Value).CanAddr` | `no-entry:std` | 8 | 0 |
| `(reflect.Value).FieldByName` | `no-entry:std` | 8 | 0 |
| `context.WithCancel` | `no-entry:std` | 8 | 0 |
| `crypto/rand.Text` | `no-entry:std` | 8 | 0 |
| `encoding/pem.Decode` | `no-entry:std` | 8 | 0 |
| `flag.PrintDefaults` | `no-entry:std` | 8 | 4 |
| `reflect.MakeMap` | `no-entry:std` | 8 | 0 |

### Refusals made only when a proof fails

A census proves nothing, so it makes these wherever they are reached; the prover would often prove what they ask.

| class | functions met in | the only thing met | top details |
| --- | --- | --- | --- |
| `error:compare-unproved` | 1 | 0 |  |
| `format:length-unknown` | 1 | 1 |  |
| `global:unreliable` | 6 | 1 |  |

### Panics of the verifier (limit:internal)

- `github.com/coder/acp-go-sdk/example/gemini.main`: runtime error: slice bounds out of range [990:989]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/modelcontextprotocol/go-sdk/mcp.(*streamableServerConn).Write`: runtime error: slice bounds out of range [:-1]; at (*fnVerifier).rangeStmt.func8() < (*fnVerifier).unsupported < (*fnVerifier).branch < (*fnVerifier).appendTo < (*fnVerifier).assign < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt

Functions of generated files, left out of every count above: 4853.

### Modules of modules

| module | functions | get through | not looked at in full | first three classes (functions stopped) |
| --- | --- | --- | --- | --- |
| `github.com/BurntSushi/toml` | 271 | 144 | 3 | `no-entry:std` (61), `recursion:through-call` (42), `recursion:through-format` (32) |
| `github.com/Masterminds/semver/v3` | 61 | 57 | 0 | `call:initialiser-only` (2), `no-entry:std` (2) |
| `github.com/anmitsu/go-shlex` | 11 | 8 | 0 | `recursion:through-call` (2), `no-entry:std` (1) |
| `github.com/aymanbagabas/go-udiff` | 79 | 64 | 2 | `recursion:through-value` (5), `no-entry:std` (3), `convert:value` (2) |
| `github.com/buger/jsonparser` | 137 | 69 | 0 | `recursion:through-value` (62), `convert:value` (4), `func-value:no-contract` (4) |
| `github.com/coder/acp-go-sdk` | 151 | 75 | 1 | `no-entry:std` (21), `convert:to-error` (20), `recursion:through-call` (18) |
| `github.com/coreos/go-oidc/v3` | 59 | 19 | 0 | `no-entry:std` (16), `error:unknown-origin` (12), `no-entry:other` (10) |
| `github.com/dlclark/regexp2` | 300 | 254 | 2 | `convert:value` (12), `global:read` (12), `func-value:no-contract` (10) |
| `github.com/dustin/go-humanize` | 36 | 25 | 0 | `no-entry:std` (6), `stmt:range-other` (2), `call:initialiser-only` (1) |
| `github.com/emirpasic/gods` | 739 | 538 | 0 | `recursion:through-call` (45), `recursion:through-value` (44), `format:runs-code` (31) |
| `github.com/fatih/structtag` | 16 | 16 | 0 |  |
| `github.com/felixge/httpsnoop` | 18 | 11 | 0 | `scoped:kept` (3), `format:slice-pack` (2), `recursion:through-value` (2) |
| `github.com/fzipp/gocyclo` | 29 | 16 | 0 | `no-entry:std` (7), `recursion:through-call` (6), `format:runs-code` (2) |
| `github.com/go-openapi/jsonpointer` | 39 | 17 | 0 | `no-entry:std` (15), `recursion:through-call` (12), `recursion:through-value` (5) |
| `github.com/go-sql-driver/mysql` | 192 | 88 | 4 | `recursion:through-method` (61), `no-entry:std` (22), `recursion:through-call` (14) |
| `github.com/golang-jwt/jwt/v5` | 124 | 70 | 1 | `no-entry:std` (22), `func-value:calls-values` (11), `iface-method:no-contract` (9) |
| `github.com/google/go-cmp` | 339 | 194 | 4 | `no-entry:std` (53), `recursion:through-call` (52), `iface-method:no-contract` (40) |
| `github.com/google/jsonschema-go` | 65 | 15 | 2 | `no-entry:std` (31), `recursion:through-call` (23), `expr:index` (10) |
| `github.com/google/shlex` | 10 | 8 | 0 | `convert:value` (1), `copy:value-with-state` (1) |
| `github.com/google/uuid` | 71 | 54 | 0 | `no-entry:std` (6), `global:read` (4), `call:multi-value-args` (2) |
| `github.com/gorilla/websocket` | 132 | 42 | 3 | `recursion:through-call` (38), `no-entry:std` (32), `recursion:through-method` (28) |
| `github.com/hashicorp/go-version` | 53 | 48 | 0 | `call:initialiser-only` (3), `call:multi-value-args` (1), `copy:elements` (1) |
| `github.com/hashicorp/golang-lru/v2` | 77 | 39 | 1 | `func-value:no-contract` (12), `type:iface-literal` (12), `recursion:through-value` (11) |
| `github.com/hashicorp/hcl` | 181 | 123 | 0 | `recursion:through-call` (22), `no-entry:std` (20), `convert:to-error` (15) |
| `github.com/jpillora/backoff` | 5 | 2 | 0 | `no-entry:std` (3) |
| `github.com/kevinburke/ssh_config` | 80 | 49 | 1 | `func-value:calls-values` (9), `channel:use` (4), `global:read` (4) |
| `github.com/kisielk/errcheck` | 48 | 12 | 0 | `no-entry:std` (27), `recursion:through-call` (14), `iface-method:no-contract` (5) |
| `github.com/lucasb-eyer/go-colorful` | 169 | 119 | 1 | `call:multi-value-args` (21), `assign:target` (11), `no-entry:std` (8) |
| `github.com/magiconair/properties` | 141 | 83 | 0 | `global:read` (17), `no-entry:std` (13), `iface-method:no-contract` (12) |
| `github.com/mitchellh/mapstructure` | 42 | 2 | 1 | `no-entry:std` (33), `recursion:through-call` (23), `iface-method:no-contract` (21) |
| `github.com/modelcontextprotocol/go-sdk` | 955 | 321 | 46 | `recursion:through-call` (218), `recursion:through-method` (146), `no-entry:std` (131) |
| `github.com/pelletier/go-toml` | 322 | 166 | 4 | `no-entry:std` (39), `func-value:calls-values` (36), `recursion:through-call` (33) |
| `github.com/sergi/go-diff` | 63 | 38 | 0 | `convert:value` (16), `no-entry:std` (3), `append:in-expression` (2) |

## Corpus modules, each module weighted equally

- functions with a body: 33.0, of which not loaded: 0.0
- get through: 19.0 (57.7%), of which 0.0 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 0.3, with 2.3 statements not entered
- reach what only a declaration of the trust file allows: 0.5
- assume a callee, method, or function type of the module with the weakest contract: 17.7

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry:std` | 5.5 | 2.1 | 4.0 | 0.1 | `reflect.ValueOf` (1.0, 0.0); `(reflect.Value).Type` (0.9, 0.0); `(reflect.Value).Kind` (0.8, 0.0) |
| `recursion:through-call` | 3.5 | 0.9 | 1.6 | 0.1 | `reflect.ValueOf` (0.6, 0.1); `(reflect.Value).Kind` (0.4, 0.0); `(*bufio.Reader).UnreadRune` (0.2, 0.2) |
| `iface-method:no-contract` | 1.6 | 0.2 | 0.3 | 0.1 | `(reflect.Type).Kind` (0.6, 0.1); `(reflect.Type).Elem` (0.5, 0.0); `(reflect.Type).Key` (0.2, 0.0) |
| `recursion:through-value` | 1.4 | 0.8 | 1.0 | 0.0 | `cb` (0.5, 0.4); `c.onEvict` (0.1, 0.1); `apply` (0.1, 0.0) |
| `format:runs-code` | 1.1 | 0.2 | 0.3 | 0.1 |  |
| `recursion:through-method` | 1.1 | 0.3 | 0.5 | 0.0 | `(github.com/go-sql-driver/mysql.Logger).Print` (0.3, 0.1); `(io.Closer).Close` (0.1, 0.0); `(github.com/go-openapi/jsonpointer.JSONSetable).JSONSet` (0.1, 0.0) |
| `error:unknown-origin` | 1.0 | 0.1 | 0.2 | 0.0 | `formatted` (0.8, 0.1); `Error called` (0.2, 0.0); `errors.Is` (0.1, 0.0) |
| `func-value:no-contract` | 1.0 | 0.2 | 0.4 | 0.0 | `func(k K, v V)` (0.1, 0.0); `func() time.Time` (0.1, 0.0); `func(github.com/felixge/httpsnoop.WriteHeaderFunc) github.com/felixge/httpsnoop.WriteHeaderFunc` (0.1, 0.0) |
| `func-value:calls-values` | 0.7 | 0.3 | 0.4 | 0.0 |  |
| `assign:target` | 0.7 | 0.1 | 0.3 | 0.0 |  |
| `convert:value` | 0.5 | 0.4 | 0.5 | 0.0 | `[]rune to string` (0.3, 0.2); `string to []rune` (0.2, 0.1); `unsafe.Pointer to *string` (0.0, 0.0) |
| `channel:use` | 0.5 | 0.1 | 0.3 | 0.0 | `chan struct{}` (0.2, 0.0); `<-chan struct{}` (0.2, 0.0); `<-chan time.Time` (0.1, 0.0) |
| `global:read` | 0.4 | 0.2 | 0.2 | 0.0 |  |
| `handover:unknown-code` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `scoped:kept` | 0.4 | 0.0 | 0.4 | 0.0 |  |
| `convert:to-error` | 0.3 | 0.1 | 0.1 | 0.0 |  |
| `dyntype:assert` | 0.3 | 0.0 | 0.1 | 0.0 |  |
| `type:map-key` | 0.3 | 0.0 | 0.2 | 0.0 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (0.1, 0.0); `map[reflect.Type]bool` (0.1, 0.0); `map[reflect.Type]*github.com/google/jsonschema-go/jsonschema.Schema` (0.0, 0.0) |
| `json:decode` | 0.3 | 0.1 | 0.2 | 0.0 |  |
| `expr:index` | 0.3 | 0.1 | 0.2 | 0.0 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (0.1, 0.0); `map[*go/ast.Ident]go/types.Object` (0.0, 0.0); `map[float64]string` (0.0, 0.0) |
| `format:slice-pack` | 0.3 | 0.2 | 0.2 | 0.0 |  |
| `convert:iface-no-contract` | 0.2 | 0.1 | 0.1 | 0.0 | `(go/ast.Visitor).Visit` (0.1, 0.0); `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (0.1, 0.0); `(encoding/json/v2.Marshaler).MarshalJSON` (0.0, 0.0) |
| `no-entry:other` | 0.2 | 0.0 | 0.1 | 0.0 | `(*golang.org/x/oauth2.Config).Exchange` (0.1, 0.0); `github.com/go-jose/go-jose/v4.ParseSigned` (0.1, 0.0); `(*golang.org/x/oauth2.Token).Extra` (0.0, 0.0) |
| `json:encode` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `call:multi-value-args` | 0.2 | 0.2 | 0.2 | 0.0 |  |
| `func-literal:value` | 0.2 | 0.0 | 0.2 | 0.0 |  |
| `select:statement` | 0.2 | 0.0 | 0.1 | 0.0 |  |
| `goroutine:go` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `type:iface-literal` | 0.2 | 0.1 | 0.2 | 0.0 | `github.com/hashicorp/golang-lru/v2/simplelru.LRUCache[K, V]` (0.2, 0.1); `github.com/hashicorp/golang-lru/v2/simplelru.LRUCache[K, struct{}]` (0.1, 0.0); `net.Error` (0.0, 0.0) |
| `convert:multi-value` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `recursion:through-format` | 0.2 | 0.0 | 0.1 | 0.0 | `(*github.com/BurntSushi/toml.parser).bug` (0.1, 0.0); `fmt.Errorf` (0.0, 0.0); `(*github.com/pelletier/go-toml.tomlParser).raiseError` (0.0, 0.0) |
| `convert:unplaced` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `copy:elements` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `call:initialiser-only` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `address-of:other` | 0.1 | 0.0 | 0.0 | 0.0 | `v` (0.0, 0.0); `m` (0.0, 0.0); `elements` (0.0, 0.0) |
| `dyntype:switch` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `stmt:range-other` | 0.1 | 0.0 | 0.0 | 0.0 | `map[float64]string` (0.1, 0.0); `map[interface{}]struct{}` (0.0, 0.0); `map[reflect.Value]struct{}` (0.0, 0.0) |
| `call:builtin` | 0.1 | 0.0 | 0.0 | 0.0 | `close` (0.1, 0.0); `copy` (0.0, 0.0); `imag` (0.0, 0.0) |
| `assign:multi-value` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `append:in-expression` | 0.1 | 0.1 | 0.1 | 0.0 |  |
| `generic:type-args` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `copy:value-with-state` | 0.1 | 0.1 | 0.1 | 0.0 |  |
| `generic:iterator` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `json:form` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `func-value:made-from` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `expr:value-shape` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `no-entry:module` | 0.1 | 0.0 | 0.1 | 0.0 | `GetExtra` (0.0, 0.0); `isASCII` (0.0, 0.0); `handleSend` (0.0, 0.0) |
| `limit:paths` | 0.1 | 0.0 | 0.0 | 0.1 |  |
| `global:type` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `generic:called` | 0.1 | 0.0 | 0.0 | 0.0 | `(*github.com/modelcontextprotocol/go-sdk/mcp.ServerRequest[P]).ClientCapabilities` (0.0, 0.0); `github.com/modelcontextprotocol/go-sdk/mcp.AddReceivingCustomMethod` (0.0, 0.0); `github.com/modelcontextprotocol/go-sdk/mcp.AddSendingCustomMethod` (0.0, 0.0) |
| `convert:iface-foreign-impl` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `func-literal:signature` | 0.1 | 0.0 | 0.1 | 0.0 |  |
| `func-literal:captures` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `generic:constraint` | 0.1 | 0.0 | 0.1 | 0.1 |  |
| `type:unsafe-pointer` | 0.1 | 0.0 | 0.0 | 0.0 | `unsafe.Pointer` (0.1, 0.0) |
| `recover:call` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `generic:type-param` | 0.0 | 0.0 | 0.0 | 0.0 |  |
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
| `no-entry:impossible` | 0.0 | 0.0 | 0.0 | 0.0 | `io.Copy` (0.0, 0.0); `io.CopyN` (0.0, 0.0); `(*bytes.Buffer).ReadFrom` (0.0, 0.0) |
| `type:complex` | 0.0 | 0.0 | 0.0 | 0.0 | `complex128` (0.0, 0.0) |
| `type:array-elem` | 0.0 | 0.0 | 0.0 | 0.0 | `numbers: github.com/google/uuid.UUID` (0.0, 0.0); `numbers: github.com/lucasb-eyer/go-colorful.edgeIdxs` (0.0, 0.0); `structs: [2]github.com/google/go-cmp/cmp/internal/value.Pointer` (0.0, 0.0) |
| `convert:iface-array` | 0.0 | 0.0 | 0.0 | 0.0 | `numbers: github.com/google/uuid.UUID` (0.0, 0.0); `numbers: [5]byte` (0.0, 0.0); `structs: github.com/google/go-cmp/cmp.trunkReferences` (0.0, 0.0) |
| `expr:other` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `stmt:range-form` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `convert:iface-optional` | 0.0 | 0.0 | 0.0 | 0.0 |  |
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
| `no-entry` | 5.7 | 2.2 | 4.2 | 0.1 |  |
| `recursion` | 5.5 | 2.3 | 3.2 | 0.1 |  |
| `func-value` | 1.7 | 0.6 | 0.9 | 0.1 |  |
| `iface-method` | 1.6 | 0.2 | 0.4 | 0.1 |  |
| `convert` | 1.4 | 0.6 | 0.8 | 0.0 |  |
| `format` | 1.3 | 0.4 | 0.5 | 0.1 |  |
| `error` | 1.0 | 0.2 | 0.3 | 0.0 |  |
| `assign` | 0.7 | 0.2 | 0.3 | 0.0 |  |
| `type` | 0.6 | 0.2 | 0.5 | 0.0 |  |
| `json` | 0.6 | 0.2 | 0.3 | 0.0 |  |
| `channel` | 0.5 | 0.1 | 0.3 | 0.0 |  |
| `global` | 0.5 | 0.2 | 0.3 | 0.0 |  |
| `call` | 0.5 | 0.3 | 0.4 | 0.0 |  |
| `dyntype` | 0.4 | 0.0 | 0.1 | 0.0 |  |
| `handover` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `expr` | 0.4 | 0.1 | 0.2 | 0.0 |  |
| `scoped` | 0.4 | 0.0 | 0.4 | 0.0 |  |
| `generic` | 0.3 | 0.0 | 0.1 | 0.1 |  |
| `func-literal` | 0.3 | 0.0 | 0.3 | 0.0 |  |
| `copy` | 0.3 | 0.2 | 0.2 | 0.0 |  |
| `stmt` | 0.2 | 0.0 | 0.1 | 0.0 |  |
| `select` | 0.2 | 0.0 | 0.1 | 0.0 |  |
| `goroutine` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `address-of` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `append` | 0.1 | 0.1 | 0.1 | 0.0 |  |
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

Get through with nothing fixed: 19.0.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 2.1 | 21.1 |
| 2 | `recursion:through-call` | 1.3 | 22.4 |
| 3 | `recursion:through-value` | 0.9 | 23.4 |
| 4 | `iface-method:no-contract` | 0.6 | 24.0 |
| 5 | `format:runs-code` | 0.6 | 24.6 |
| 6 | `recursion:through-method` | 0.5 | 25.1 |
| 7 | `convert:value` | 0.4 | 25.5 |
| 8 | `func-value:calls-values` | 0.4 | 26.0 |
| 9 | `func-value:no-contract` | 0.4 | 26.4 |
| 10 | `error:unknown-origin` | 0.4 | 26.8 |
| 11 | `global:read` | 0.3 | 27.1 |
| 12 | `assign:target` | 0.3 | 27.4 |
| 13 | `scoped:kept` | 0.3 | 27.6 |
| 14 | `format:slice-pack` | 0.2 | 27.8 |
| 15 | `call:multi-value-args` | 0.2 | 28.1 |
| 16 | `convert:iface-no-contract` | 0.2 | 28.3 |
| 17 | `handover:unknown-code` | 0.2 | 28.5 |
| 18 | `channel:use` | 0.2 | 28.7 |
| 19 | `dyntype:assert` | 0.2 | 28.8 |
| 20 | `convert:to-error` | 0.2 | 29.0 |

### Greedy order of groups

Get through with nothing fixed: 19.0.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2.3 | 21.4 |
| 2 | `no-entry` | 2.7 | 24.0 |
| 3 | `func-value` | 0.9 | 25.0 |
| 4 | `convert` | 0.9 | 25.9 |
| 5 | `iface-method` | 0.7 | 26.6 |
| 6 | `format` | 0.8 | 27.4 |
| 7 | `error` | 0.5 | 28.0 |
| 8 | `call` | 0.4 | 28.3 |
| 9 | `assign` | 0.4 | 28.7 |
| 10 | `global` | 0.4 | 29.1 |
| 11 | `json` | 0.4 | 29.4 |
| 12 | `type` | 0.3 | 29.8 |
| 13 | `expr` | 0.3 | 30.1 |
| 14 | `scoped` | 0.3 | 30.3 |
| 15 | `func-literal` | 0.3 | 30.6 |
| 16 | `handover` | 0.3 | 30.9 |
| 17 | `dyntype` | 0.4 | 31.2 |
| 18 | `copy` | 0.3 | 31.5 |
| 19 | `channel` | 0.2 | 31.7 |
| 20 | `generic` | 0.2 | 31.9 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 19.1.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 2.1 | 21.2 |
| 2 | `recursion:through-call` | 1.3 | 22.5 |
| 3 | `recursion:through-value` | 0.9 | 23.4 |
| 4 | `iface-method:no-contract` | 0.6 | 24.0 |
| 5 | `format:runs-code` | 0.6 | 24.6 |
| 6 | `recursion:through-method` | 0.5 | 25.2 |
| 7 | `convert:value` | 0.4 | 25.6 |
| 8 | `func-value:calls-values` | 0.4 | 26.0 |
| 9 | `error:unknown-origin` | 0.5 | 26.5 |
| 10 | `func-value:no-contract` | 0.5 | 27.0 |
| 11 | `global:read` | 0.3 | 27.3 |
| 12 | `assign:target` | 0.3 | 27.5 |
| 13 | `scoped:kept` | 0.3 | 27.8 |
| 14 | `format:slice-pack` | 0.2 | 28.0 |
| 15 | `handover:unknown-code` | 0.2 | 28.2 |
| 16 | `call:multi-value-args` | 0.2 | 28.4 |
| 17 | `convert:iface-no-contract` | 0.2 | 28.7 |
| 18 | `channel:use` | 0.2 | 28.9 |
| 19 | `dyntype:assert` | 0.2 | 29.0 |
| 20 | `convert:to-error` | 0.2 | 29.2 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 19.1.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2.3 | 21.4 |
| 2 | `no-entry` | 2.6 | 24.1 |
| 3 | `func-value` | 0.9 | 25.0 |
| 4 | `convert` | 0.9 | 25.9 |
| 5 | `iface-method` | 0.7 | 26.6 |
| 6 | `format` | 0.8 | 27.4 |
| 7 | `error` | 0.6 | 28.0 |
| 8 | `call` | 0.4 | 28.4 |
| 9 | `json` | 0.4 | 28.8 |
| 10 | `assign` | 0.4 | 29.2 |
| 11 | `type` | 0.4 | 29.6 |
| 12 | `global` | 0.4 | 30.0 |
| 13 | `scoped` | 0.3 | 30.3 |
| 14 | `func-literal` | 0.3 | 30.5 |
| 15 | `expr` | 0.3 | 30.8 |
| 16 | `handover` | 0.3 | 31.1 |
| 17 | `dyntype` | 0.4 | 31.4 |
| 18 | `copy` | 0.3 | 31.7 |
| 19 | `channel` | 0.2 | 31.9 |
| 20 | `generic` | 0.2 | 32.1 |

### Callees without an entry

| callee | class | functions stopped | stopped alone |
| --- | --- | --- | --- |
| `reflect.ValueOf` | `no-entry:std` | 1.0 | 0.0 |
| `(reflect.Value).Type` | `no-entry:std` | 0.9 | 0.0 |
| `(reflect.Value).Kind` | `no-entry:std` | 0.8 | 0.0 |
| `(reflect.Value).Interface` | `no-entry:std` | 0.6 | 0.0 |
| `reflect.Indirect` | `no-entry:std` | 0.5 | 0.0 |
| `(reflect.Value).Set` | `no-entry:std` | 0.5 | 0.0 |
| `(reflect.Value).Elem` | `no-entry:std` | 0.5 | 0.0 |
| `(reflect.Value).Len` | `no-entry:std` | 0.4 | 0.0 |
| `(reflect.Value).IsValid` | `no-entry:std` | 0.3 | 0.0 |
| `(reflect.Value).IsNil` | `no-entry:std` | 0.3 | 0.0 |
| `(reflect.Value).Index` | `no-entry:std` | 0.3 | 0.0 |
| `(reflect.Value).String` | `no-entry:std` | 0.3 | 0.0 |
| `reflect.New` | `no-entry:std` | 0.2 | 0.0 |
| `reflect.TypeOf` | `no-entry:std` | 0.2 | 0.0 |
| `(reflect.Value).Bool` | `no-entry:std` | 0.2 | 0.0 |
| `sync/atomic.AddUint64` | `no-entry:std` | 0.2 | 0.2 |
| `sync/atomic.LoadUint64` | `no-entry:std` | 0.2 | 0.2 |
| `sync/atomic.StoreUint64` | `no-entry:std` | 0.2 | 0.2 |
| `(reflect.Value).MapIndex` | `no-entry:std` | 0.2 | 0.0 |
| `(reflect.Value).FieldByIndex` | `no-entry:std` | 0.2 | 0.0 |
| `(reflect.Value).FieldByName` | `no-entry:std` | 0.1 | 0.0 |
| `flag.Parse` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).SetMapIndex` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).CanAddr` | `no-entry:std` | 0.1 | 0.0 |
| `(*strings.Replacer).Replace` | `no-entry:std` | 0.1 | 0.1 |
| `(reflect.Value).Float` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).CanSet` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).Int` | `no-entry:std` | 0.1 | 0.0 |
| `reflect.MakeMap` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).MapKeys` | `no-entry:std` | 0.1 | 0.0 |
| `(*encoding/json.Decoder).Token` | `no-entry:std` | 0.1 | 0.0 |
| `(*net/url.URL).String` | `no-entry:std` | 0.1 | 0.0 |
| `(*bufio.Reader).UnreadRune` | `no-entry:std` | 0.1 | 0.1 |
| `(reflect.StructTag).Get` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).Field` | `no-entry:std` | 0.1 | 0.0 |
| `reflect.Zero` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).Uint` | `no-entry:std` | 0.1 | 0.0 |
| `(*math/big.Int).DivMod` | `no-entry:std` | 0.1 | 0.1 |
| `(reflect.Value).IsZero` | `no-entry:std` | 0.1 | 0.0 |
| `net/http.HandleFunc` | `no-entry:std` | 0.1 | 0.0 |
| `(*encoding/json.Decoder).More` | `no-entry:std` | 0.1 | 0.0 |
| `go/ast.Walk` | `no-entry:std` | 0.1 | 0.1 |
| `flag.Args` | `no-entry:std` | 0.1 | 0.0 |
| `net/http.NewRequest` | `no-entry:std` | 0.1 | 0.0 |
| `reflect.Append` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).Addr` | `no-entry:std` | 0.1 | 0.0 |
| `sort.Stable` | `no-entry:std` | 0.1 | 0.0 |
| `(crypto.Hash).Available` | `no-entry:std` | 0.1 | 0.0 |
| `reflect.TypeFor` | `no-entry:std` | 0.1 | 0.0 |
| `(*go/types.Named).Underlying` | `no-entry:std` | 0.1 | 0.0 |

### Refusals made only when a proof fails

A census proves nothing, so it makes these wherever they are reached; the prover would often prove what they ask.

| class | functions met in | the only thing met | top details |
| --- | --- | --- | --- |
| `error:compare-unproved` | 0.0 | 0.0 |  |
| `format:length-unknown` | 0.0 | 0.0 |  |
| `global:unreliable` | 0.0 | 0.0 |  |

### Panics of the verifier (limit:internal)

- `github.com/coder/acp-go-sdk/example/gemini.main`: runtime error: slice bounds out of range [990:989]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/modelcontextprotocol/go-sdk/mcp.(*streamableServerConn).Write`: runtime error: slice bounds out of range [:-1]; at (*fnVerifier).rangeStmt.func8() < (*fnVerifier).unsupported < (*fnVerifier).branch < (*fnVerifier).appendTo < (*fnVerifier).assign < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt

## All corpora

- functions with a body: 18456, of which not loaded: 2228
- get through: 7847 (42.5%), of which 13 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 252, with 2707 statements not entered
- reach what only a declaration of the trust file allows: 192
- assume a callee, method, or function type of the module with the weakest contract: 10156

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion:through-call` | 3318 | 1266 | 2076 | 70 | `(*sync.Pool).Get` (186, 39); `(*sync.Pool).Put` (178, 87); `(*sync.Once).Do` (149, 49) |
| `recursion:through-method` | 2330 | 818 | 1294 | 54 | `(io.Writer).Write` (190, 64); `(go/ast.Node).Pos` (143, 30); `(io.Reader).Read` (111, 52) |
| `package:not-loaded` | 2228 | 0 | 2228 | 2228 |  |
| `func-value:calls-values` | 960 | 249 | 415 | 29 |  |
| `recursion:through-value` | 860 | 303 | 469 | 14 | `fn` (101, 30); `f` (94, 39); `cb` (62, 54) |
| `no-entry:std` | 666 | 179 | 434 | 15 | `reflect.ValueOf` (90, 0); `(reflect.Value).Type` (85, 0); `(reflect.Value).Kind` (69, 1) |
| `func-value:no-contract` | 597 | 140 | 266 | 24 | `func()` (71, 8); `encoding/json/v2.marshaler` (18, 0); `encoding/json/v2.unmarshaler` (17, 0) |
| `assign:target` | 435 | 105 | 195 | 10 |  |
| `dyntype:assert` | 425 | 44 | 198 | 13 |  |
| `error:unknown-origin` | 417 | 40 | 61 | 17 | `formatted` (268, 16); `Error called` (101, 21); `errors.Is` (48, 0) |
| `type:uintptr` | 411 | 89 | 289 | 11 | `uintptr` (188, 39); `reflect.flag` (135, 36); `syscall.Errno` (118, 10) |
| `convert:to-error` | 342 | 48 | 96 | 9 |  |
| `recursion:through-format` | 316 | 69 | 131 | 9 | `fmt.Errorf` (122, 17); `fmt.Sprintf` (54, 12); `fmt.Fprintf` (39, 3) |
| `global:read` | 307 | 85 | 167 | 17 |  |
| `channel:use` | 273 | 36 | 107 | 6 | `<-chan struct{}` (104, 3); `chan struct{}` (97, 4); `<-chan time.Time` (32, 1) |
| `convert:value` | 238 | 41 | 45 | 8 | `[]rune to string` (42, 25); `uintptr to int` (22, 0); `string to []rune` (19, 10) |
| `handover:unknown-code` | 219 | 48 | 73 | 9 |  |
| `type:unsafe-pointer` | 219 | 16 | 116 | 8 | `unsafe.Pointer` (219, 16) |
| `convert:iface-no-contract` | 210 | 26 | 102 | 2 | `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (50, 0); `(text/template/parse.Node).Position` (22, 12); `(go/types.Object).Exported` (21, 1) |
| `iface-method:no-contract` | 204 | 33 | 73 | 9 | `(reflect.Type).Kind` (72, 9); `(reflect.Type).Elem` (57, 0); `(reflect.Type).Field` (18, 0) |
| `type:map-key` | 200 | 37 | 116 | 4 | `map[*github.com/spachava753/laas/cmd/vegocensus.fn]float64` (9, 2); `map[interface{}]interface{}` (9, 7); `map[reflect.Type]bool` (9, 0) |
| `call:builtin` | 168 | 52 | 62 | 2 | `clear` (42, 17); `close` (41, 5); `imag` (30, 0) |
| `dyntype:switch` | 165 | 20 | 62 | 3 |  |
| `format:runs-code` | 163 | 62 | 70 | 5 |  |
| `generic:called` | 138 | 37 | 68 | 4 | `reflect.TypeAssert` (13, 0); `(*sync/atomic.Pointer[T]).Store` (12, 5); `encoding/json/internal/jsonwire.NewInvalidCharacterError` (11, 0) |
| `expr:index` | 132 | 10 | 29 | 4 | `[128]byte` (9, 0); `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (9, 2); `map[reflect.Type]bool` (8, 0) |
| `type:array-in-struct` | 126 | 59 | 108 | 4 | `numbers: *image/jpeg.decoder` (30, 12); `numbers: *compress/flate.huffmanEncoder` (26, 13); `numbers: *image/jpeg.encoder` (12, 8) |
| `select:statement` | 116 | 4 | 37 | 3 |  |
| `generic:constraint` | 104 | 0 | 104 | 104 |  |
| `scoped:kept` | 98 | 2 | 87 | 13 |  |
| `recursion:through-trusted` | 94 | 27 | 49 | 6 |  |
| `generic:type-args` | 92 | 14 | 36 | 1 |  |
| `goroutine:go` | 92 | 4 | 7 | 2 |  |
| `no-entry:module` | 90 | 29 | 51 | 3 | `GetExtra` (31, 0); `handleSend` (19, 0); `newClientRequest` (17, 0) |
| `global:followed-code` | 88 | 0 | 16 | 1 |  |
| `append:in-expression` | 80 | 23 | 41 | 2 |  |
| `type:array` | 78 | 21 | 31 | 0 | `numbers: [1]uintptr` (6, 0); `numbers: [50]uintptr` (6, 0); `structs: [16]unicode/utf8.acceptRange` (6, 4) |
| `error:sentinel` | 75 | 15 | 33 | 3 |  |
| `expr:value-shape` | 71 | 37 | 45 | 3 |  |
| `format:slice-pack` | 68 | 27 | 52 | 0 |  |
| `json:encode` | 68 | 29 | 48 | 1 |  |
| `assign:multi-value` | 67 | 8 | 35 | 1 |  |
| `type:complex` | 56 | 10 | 40 | 4 | `complex128` (56, 10); `complex64` (1, 0) |
| `convert:multi-value` | 54 | 1 | 15 | 2 |  |
| `copy:elements` | 54 | 21 | 32 | 2 |  |
| `stmt:range-other` | 52 | 5 | 19 | 1 | `map[interface{}]struct{}` (9, 3); `map[*crypto/x509.policyGraphNode]bool` (3, 0); `map[interface{}]interface{}` (3, 2) |
| `recover:call` | 51 | 7 | 18 | 2 |  |
| `contract:unusable` | 49 | 8 | 18 | 6 |  |
| `call:multi-value-args` | 47 | 32 | 38 | 0 |  |
| `pointer:to-non-struct` | 47 | 5 | 18 | 3 | `*unsafe.Pointer` (15, 2); `*uintptr` (11, 0); `*github.com/google/go-cmp/cmp.pointerReferences` (8, 1) |
| `json:decode` | 46 | 11 | 33 | 0 |  |
| `no-entry:other` | 46 | 6 | 20 | 0 | `(*golang.org/x/oauth2.Config).Exchange` (7, 0); `(*golang.org/x/oauth2.Token).Extra` (6, 1); `golang.org/x/oauth2.SetAuthURLParam` (6, 1) |
| `func-literal:signature` | 45 | 0 | 45 | 3 |  |
| `limit:paths` | 45 | 0 | 3 | 45 |  |
| `convert:unplaced` | 44 | 0 | 0 | 0 |  |
| `generic:iterator` | 44 | 11 | 19 | 2 |  |
| `stmt:goto` | 44 | 7 | 21 | 14 |  |
| `address-of:other` | 40 | 0 | 0 | 0 | `elements` (12, 0); `claims` (2, 0); `m` (2, 0) |
| `stmt:expression` | 38 | 0 | 10 | 1 |  |
| `convert:iface-states` | 35 | 4 | 7 | 1 |  |
| `pointer:to-array` | 34 | 7 | 17 | 0 | `numbers: *hash/crc32.Table` (4, 0); `arrays: *hash/crc32.slicing8Table` (3, 0); `numbers: image/jpeg.block` (3, 0) |
| `convert:iface-by-contract` | 32 | 0 | 6 | 3 |  |
| `json:form` | 32 | 5 | 11 | 0 |  |
| `func-value:made-from` | 31 | 2 | 8 | 1 |  |
| `scoped:written` | 31 | 0 | 26 | 4 |  |
| `func-value:trusted-callee` | 29 | 0 | 5 | 4 |  |
| `type:iface-literal` | 27 | 12 | 18 | 3 | `github.com/hashicorp/golang-lru/v2/simplelru.LRUCache[K, V]` (12, 6); `net.Error` (12, 3); `github.com/hashicorp/golang-lru/v2/simplelru.LRUCache[K, struct{}]` (5, 0) |
| `global:type` | 21 | 1 | 10 | 0 |  |
| `annotation:unreadable` | 19 | 3 | 3 | 14 |  |
| `global:assign` | 19 | 3 | 6 | 0 |  |
| `generic:type-param` | 17 | 2 | 7 | 0 |  |
| `call:initialiser-only` | 15 | 7 | 7 | 0 |  |
| `type:array-elem` | 15 | 3 | 5 | 0 | `numbers: [2]uint64` (4, 0); `numbers: [2]float64` (2, 0); `numbers: [2]int` (2, 1) |
| `convert:iface-foreign-impl` | 12 | 0 | 0 | 2 |  |
| `defer:in-loop` | 12 | 2 | 3 | 0 |  |
| `func-value:method-expr` | 12 | 2 | 5 | 3 |  |
| `scoped:hidden` | 12 | 2 | 12 | 1 |  |
| `convert:iface-wraps-writer` | 10 | 1 | 7 | 7 |  |
| `limit:internal` | 10 | 0 | 7 | 10 |  |
| `func-literal:value` | 9 | 1 | 8 | 0 |  |
| `iface-method:form` | 9 | 3 | 8 | 0 |  |
| `no-entry:impossible` | 9 | 0 | 4 | 1 | `io.Copy` (7, 0); `(*bytes.Buffer).ReadFrom` (1, 0); `io.CopyN` (1, 0) |
| `operator:nil-compare` | 9 | 0 | 0 | 0 | `<-chan struct{}` (4, 0); `*crypto/mldsa.PrivateKey` (2, 0); `<-chan time.Time` (1, 0) |
| `convert:iface-array` | 8 | 0 | 0 | 1 | `numbers: [1]unsafe.Pointer` (1, 0); `numbers: [4]byte` (1, 0); `numbers: [5]byte` (1, 0) |
| `defer:form` | 8 | 0 | 0 | 1 |  |
| `exit:context` | 8 | 1 | 1 | 0 |  |
| `limit:facts` | 8 | 0 | 0 | 8 |  |
| `stmt:range-form` | 8 | 4 | 5 | 0 |  |
| `copy:value-with-state` | 7 | 3 | 7 | 0 |  |
| `expr:other` | 7 | 0 | 5 | 0 |  |
| `func-value:method-value` | 7 | 0 | 1 | 0 |  |
| `generic:method-call` | 7 | 0 | 1 | 0 |  |
| `closure:recursive` | 5 | 0 | 5 | 0 |  |
| `iface-method:no-contract-other` | 5 | 0 | 2 | 0 | `(golang.org/x/oauth2.TokenSource).Token` (4, 0); `(github.com/go-jose/go-jose/v4.Signer).Sign` (1, 0) |
| `convert:iface-optional` | 4 | 0 | 0 | 1 |  |
| `dyntype:errors-as` | 4 | 0 | 1 | 0 |  |
| `func-literal:captures` | 3 | 0 | 1 | 0 |  |
| `handover:sort` | 3 | 0 | 0 | 0 |  |
| `limit:attempts` | 3 | 0 | 0 | 3 |  |
| `generic:as-value` | 2 | 0 | 0 | 0 |  |
| `handover:footprint` | 2 | 0 | 0 | 0 |  |
| `limit:formula` | 2 | 0 | 0 | 2 |  |
| `operator:pointer` | 2 | 1 | 2 | 0 |  |
| `assign:in-place` | 1 | 0 | 0 | 0 |  |
| `call:form` | 1 | 0 | 0 | 0 |  |
| `handover:apart` | 1 | 0 | 0 | 0 |  |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion` | 5394 | 2932 | 4019 | 86 |  |
| `package` | 2228 | 0 | 2228 | 2228 |  |
| `func-value` | 1490 | 412 | 700 | 45 |  |
| `type` | 956 | 266 | 723 | 22 |  |
| `convert` | 915 | 131 | 278 | 32 |  |
| `no-entry` | 774 | 218 | 509 | 18 |  |
| `dyntype` | 548 | 66 | 261 | 16 |  |
| `error` | 484 | 55 | 94 | 19 |  |
| `assign` | 463 | 123 | 230 | 11 |  |
| `global` | 419 | 91 | 199 | 18 |  |
| `generic` | 384 | 65 | 235 | 111 |  |
| `channel` | 273 | 36 | 107 | 6 |  |
| `call` | 231 | 91 | 107 | 2 |  |
| `format` | 231 | 89 | 122 | 5 |  |
| `handover` | 225 | 48 | 73 | 9 |  |
| `iface-method` | 217 | 36 | 83 | 9 |  |
| `expr` | 206 | 47 | 79 | 7 |  |
| `stmt` | 142 | 16 | 55 | 16 |  |
| `json` | 133 | 52 | 92 | 1 |  |
| `scoped` | 130 | 4 | 125 | 16 |  |
| `select` | 116 | 4 | 37 | 3 |  |
| `goroutine` | 92 | 4 | 7 | 2 |  |
| `pointer` | 81 | 12 | 35 | 3 |  |
| `append` | 80 | 23 | 41 | 2 |  |
| `limit` | 67 | 0 | 10 | 67 |  |
| `copy` | 61 | 24 | 39 | 2 |  |
| `func-literal` | 57 | 1 | 54 | 3 |  |
| `recover` | 51 | 7 | 18 | 2 |  |
| `contract` | 49 | 8 | 18 | 6 |  |
| `address-of` | 40 | 0 | 0 | 0 |  |
| `annotation` | 19 | 3 | 3 | 14 |  |
| `defer` | 18 | 2 | 3 | 1 |  |
| `operator` | 11 | 1 | 2 | 0 |  |
| `exit` | 8 | 1 | 1 | 0 |  |
| `closure` | 5 | 0 | 5 | 0 |  |

### Greedy order of classes

Get through with nothing fixed: 7847.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1266 | 9113 |
| 2 | `recursion:through-method` | 1043 | 10156 |
| 3 | `func-value:calls-values` | 449 | 10605 |
| 4 | `recursion:through-value` | 456 | 11061 |
| 5 | `func-value:no-contract` | 249 | 11310 |
| 6 | `no-entry:std` | 246 | 11556 |
| 7 | `assign:target` | 161 | 11717 |
| 8 | `recursion:through-format` | 162 | 11879 |
| 9 | `dyntype:assert` | 173 | 12052 |
| 10 | `convert:to-error` | 165 | 12217 |
| 11 | `type:uintptr` | 199 | 12416 |
| 12 | `global:read` | 175 | 12591 |
| 13 | `error:unknown-origin` | 176 | 12767 |
| 14 | `convert:iface-no-contract` | 152 | 12919 |
| 15 | `iface-method:no-contract` | 121 | 13040 |
| 16 | `handover:unknown-code` | 119 | 13159 |
| 17 | `format:runs-code` | 111 | 13270 |
| 18 | `dyntype:switch` | 104 | 13374 |
| 19 | `call:builtin` | 88 | 13462 |
| 20 | `generic:called` | 91 | 13553 |

### Greedy order of groups

Get through with nothing fixed: 7847.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2932 | 10779 |
| 2 | `func-value` | 772 | 11551 |
| 3 | `convert` | 390 | 11941 |
| 4 | `type` | 575 | 12516 |
| 5 | `no-entry` | 343 | 12859 |
| 6 | `dyntype` | 291 | 13150 |
| 7 | `global` | 262 | 13412 |
| 8 | `assign` | 280 | 13692 |
| 9 | `error` | 270 | 13962 |
| 10 | `generic` | 213 | 14175 |
| 11 | `call` | 191 | 14366 |
| 12 | `format` | 169 | 14535 |
| 13 | `iface-method` | 171 | 14706 |
| 14 | `handover` | 155 | 14861 |
| 15 | `expr` | 154 | 15015 |
| 16 | `json` | 95 | 15110 |
| 17 | `channel` | 86 | 15196 |
| 18 | `stmt` | 102 | 15298 |
| 19 | `scoped` | 89 | 15387 |
| 20 | `pointer` | 75 | 15462 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 7858.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1269 | 9127 |
| 2 | `recursion:through-method` | 1044 | 10171 |
| 3 | `func-value:calls-values` | 450 | 10621 |
| 4 | `recursion:through-value` | 457 | 11078 |
| 5 | `func-value:no-contract` | 249 | 11327 |
| 6 | `no-entry:std` | 251 | 11578 |
| 7 | `assign:target` | 161 | 11739 |
| 8 | `recursion:through-format` | 162 | 11901 |
| 9 | `dyntype:assert` | 173 | 12074 |
| 10 | `error:unknown-origin` | 179 | 12253 |
| 11 | `convert:to-error` | 174 | 12427 |
| 12 | `type:uintptr` | 200 | 12627 |
| 13 | `global:read` | 184 | 12811 |
| 14 | `convert:iface-no-contract` | 152 | 12963 |
| 15 | `iface-method:no-contract` | 123 | 13086 |
| 16 | `handover:unknown-code` | 123 | 13209 |
| 17 | `format:runs-code` | 113 | 13322 |
| 18 | `dyntype:switch` | 104 | 13426 |
| 19 | `generic:called` | 89 | 13515 |
| 20 | `call:builtin` | 91 | 13606 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 7858.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2937 | 10795 |
| 2 | `func-value` | 775 | 11570 |
| 3 | `convert` | 390 | 11960 |
| 4 | `type` | 583 | 12543 |
| 5 | `no-entry` | 337 | 12880 |
| 6 | `dyntype` | 292 | 13172 |
| 7 | `assign` | 265 | 13437 |
| 8 | `global` | 286 | 13723 |
| 9 | `error` | 278 | 14001 |
| 10 | `generic` | 216 | 14217 |
| 11 | `call` | 193 | 14410 |
| 12 | `format` | 171 | 14581 |
| 13 | `iface-method` | 169 | 14750 |
| 14 | `handover` | 160 | 14910 |
| 15 | `expr` | 157 | 15067 |
| 16 | `json` | 123 | 15190 |
| 17 | `channel` | 89 | 15279 |
| 18 | `scoped` | 89 | 15368 |
| 19 | `select` | 76 | 15444 |
| 20 | `append` | 75 | 15519 |

### Callees without an entry

| callee | class | functions stopped | stopped alone |
| --- | --- | --- | --- |
| `reflect.ValueOf` | `no-entry:std` | 90 | 0 |
| `(reflect.Value).Type` | `no-entry:std` | 85 | 0 |
| `(reflect.Value).Kind` | `no-entry:std` | 69 | 1 |
| `(reflect.Value).Interface` | `no-entry:std` | 61 | 0 |
| `(reflect.Value).Elem` | `no-entry:std` | 46 | 0 |
| `(reflect.Value).Len` | `no-entry:std` | 44 | 0 |
| `(reflect.Value).IsNil` | `no-entry:std` | 42 | 0 |
| `(reflect.Value).Set` | `no-entry:std` | 42 | 1 |
| `(reflect.Value).IsValid` | `no-entry:std` | 36 | 1 |
| `GetExtra` | `no-entry:module` | 31 | 0 |
| `(reflect.Value).Index` | `no-entry:std` | 30 | 0 |
| `flag.Parse` | `no-entry:std` | 30 | 1 |
| `reflect.Indirect` | `no-entry:std` | 25 | 0 |
| `reflect.New` | `no-entry:std` | 24 | 0 |
| `reflect.TypeOf` | `no-entry:std` | 24 | 3 |
| `(reflect.Value).String` | `no-entry:std` | 23 | 0 |
| `(reflect.Value).Bool` | `no-entry:std` | 20 | 0 |
| `handleSend` | `no-entry:module` | 19 | 0 |
| `newClientRequest` | `no-entry:module` | 17 | 0 |
| `(*log/slog.Logger).Error` | `no-entry:std` | 14 | 0 |
| `(*net/url.URL).String` | `no-entry:std` | 14 | 3 |
| `(reflect.Value).Int` | `no-entry:std` | 14 | 0 |
| `(reflect.Value).MapIndex` | `no-entry:std` | 14 | 0 |
| `context.WithValue` | `no-entry:std` | 14 | 2 |
| `(reflect.Value).Field` | `no-entry:std` | 13 | 0 |
| `(*net/http.Client).Do` | `no-entry:std` | 12 | 0 |
| `(*strings.Replacer).Replace` | `no-entry:std` | 12 | 10 |
| `(reflect.Value).Float` | `no-entry:std` | 12 | 0 |
| `bytes.NewReader` | `no-entry:std` | 12 | 1 |
| `(*log/slog.Logger).Info` | `no-entry:std` | 11 | 1 |
| `(reflect.Value).FieldByIndex` | `no-entry:std` | 11 | 0 |
| `context.WithTimeout` | `no-entry:std` | 11 | 0 |
| `flag.Args` | `no-entry:std` | 11 | 0 |
| `net/http.NewRequestWithContext` | `no-entry:std` | 11 | 0 |
| `(reflect.Value).MapKeys` | `no-entry:std` | 10 | 0 |
| `(reflect.Value).Uint` | `no-entry:std` | 10 | 0 |
| `net/http.ListenAndServe` | `no-entry:std` | 10 | 0 |
| `os/exec.CommandContext` | `no-entry:std` | 10 | 0 |
| `reflect.Zero` | `no-entry:std` | 10 | 0 |
| `injectRequestMeta` | `no-entry:module` | 9 | 0 |
| `newServerRequest` | `no-entry:module` | 9 | 0 |
| `(reflect.Value).CanSet` | `no-entry:std` | 9 | 0 |
| `(reflect.Value).SetMapIndex` | `no-entry:std` | 9 | 0 |
| `flag.PrintDefaults` | `no-entry:std` | 9 | 4 |
| `reflect.MakeSlice` | `no-entry:std` | 9 | 0 |
| `(*go/token.FileSet).Position` | `no-entry:std` | 8 | 0 |
| `(*os.Process).Kill` | `no-entry:std` | 8 | 0 |
| `(crypto.Hash).Available` | `no-entry:std` | 8 | 0 |
| `(reflect.Value).CanAddr` | `no-entry:std` | 8 | 0 |
| `(reflect.Value).FieldByName` | `no-entry:std` | 8 | 0 |

### Refusals made only when a proof fails

A census proves nothing, so it makes these wherever they are reached; the prover would often prove what they ask.

| class | functions met in | the only thing met | top details |
| --- | --- | --- | --- |
| `error:compare-unproved` | 36 | 0 |  |
| `format:length-unknown` | 10 | 1 |  |
| `global:unreliable` | 30 | 11 |  |
| `handover:apart-unproved` | 1 | 1 |  |

### Panics of the verifier (limit:internal)

- `compress/flate.(*fastEncL1).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x133e188?, 0x170e2695f6c0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL2).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x133e188?, 0x170e26a84280}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL3).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x133e188?, 0x170e26a8ee80}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL4).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x133e188?, 0x170e26b14580}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL5).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x133e188?, 0x170e26a9dcc0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL6).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x133e188?, 0x170e26b2b700}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `crypto/tls.(*permanentError).Unwrap`: internal error: e.err at /home/spachava/.local/share/mise/installs/go/1.27.3/src/crypto/tls/conn.go:192:52 is checked as a conversion to error, which the list of conversions does not have there; at (*fnVerifier).evalConverted < (*fnVerifier).evalAs < (*fnVerifier).returnStmt < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).verify
- `os.Getwd`: runtime error: slice bounds out of range [60:59]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/coder/acp-go-sdk/example/gemini.main`: runtime error: slice bounds out of range [990:989]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/modelcontextprotocol/go-sdk/mcp.(*streamableServerConn).Write`: runtime error: slice bounds out of range [:-1]; at (*fnVerifier).rangeStmt.func8() < (*fnVerifier).unsupported < (*fnVerifier).branch < (*fnVerifier).appendTo < (*fnVerifier).assign < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt

## All corpora, each module weighted equally

- functions with a body: 36.0, of which not loaded: 1.1
- get through: 20.3 (56.3%), of which 0.0 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 0.3, with 2.5 statements not entered
- reach what only a declaration of the trust file allows: 0.5
- assume a callee, method, or function type of the module with the weakest contract: 18.5

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry:std` | 5.6 | 2.1 | 4.0 | 0.1 | `reflect.ValueOf` (1.0, 0.0); `(reflect.Value).Type` (0.9, 0.0); `(reflect.Value).Kind` (0.8, 0.0) |
| `recursion:through-call` | 3.8 | 1.0 | 1.7 | 0.1 | `reflect.ValueOf` (0.6, 0.1); `(reflect.Value).Kind` (0.4, 0.0); `(*bufio.Reader).UnreadRune` (0.2, 0.2) |
| `iface-method:no-contract` | 1.6 | 0.2 | 0.4 | 0.1 | `(reflect.Type).Kind` (0.6, 0.1); `(reflect.Type).Elem` (0.5, 0.0); `(reflect.Type).Key` (0.2, 0.0) |
| `recursion:through-value` | 1.5 | 0.8 | 1.1 | 0.0 | `cb` (0.5, 0.4); `c.onEvict` (0.1, 0.1); `fn` (0.1, 0.0) |
| `recursion:through-method` | 1.2 | 0.4 | 0.6 | 0.1 | `(github.com/go-sql-driver/mysql.Logger).Print` (0.3, 0.1); `(io.Closer).Close` (0.1, 0.0); `(io.Writer).Write` (0.1, 0.0) |
| `format:runs-code` | 1.1 | 0.2 | 0.3 | 0.1 |  |
| `error:unknown-origin` | 1.1 | 0.1 | 0.3 | 0.0 | `formatted` (0.8, 0.1); `Error called` (0.2, 0.0); `errors.Is` (0.1, 0.0) |
| `package:not-loaded` | 1.1 | 0.0 | 1.1 | 1.1 |  |
| `func-value:no-contract` | 1.0 | 0.2 | 0.4 | 0.0 | `func(k K, v V)` (0.1, 0.0); `func() time.Time` (0.1, 0.0); `func(github.com/felixge/httpsnoop.WriteHeaderFunc) github.com/felixge/httpsnoop.WriteHeaderFunc` (0.1, 0.0) |
| `func-value:calls-values` | 0.8 | 0.3 | 0.5 | 0.0 |  |
| `assign:target` | 0.7 | 0.1 | 0.3 | 0.0 |  |
| `convert:value` | 0.6 | 0.4 | 0.5 | 0.0 | `[]rune to string` (0.3, 0.2); `string to []rune` (0.2, 0.1); `unsafe.Pointer to *string` (0.0, 0.0) |
| `channel:use` | 0.5 | 0.1 | 0.3 | 0.0 | `chan struct{}` (0.2, 0.0); `<-chan struct{}` (0.2, 0.0); `<-chan time.Time` (0.1, 0.0) |
| `global:read` | 0.4 | 0.2 | 0.3 | 0.0 |  |
| `handover:unknown-code` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `scoped:kept` | 0.4 | 0.0 | 0.4 | 0.0 |  |
| `dyntype:assert` | 0.3 | 0.0 | 0.1 | 0.0 |  |
| `convert:to-error` | 0.3 | 0.1 | 0.1 | 0.0 |  |
| `type:map-key` | 0.3 | 0.0 | 0.2 | 0.0 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (0.1, 0.0); `map[reflect.Type]bool` (0.1, 0.0); `map[reflect.Type]*github.com/google/jsonschema-go/jsonschema.Schema` (0.0, 0.0) |
| `expr:index` | 0.3 | 0.1 | 0.2 | 0.0 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (0.1, 0.0); `map[*go/ast.Ident]go/types.Object` (0.0, 0.0); `map[float64]string` (0.0, 0.0) |
| `json:decode` | 0.3 | 0.1 | 0.2 | 0.0 |  |
| `format:slice-pack` | 0.3 | 0.2 | 0.2 | 0.0 |  |
| `convert:iface-no-contract` | 0.2 | 0.1 | 0.1 | 0.0 | `(go/ast.Visitor).Visit` (0.1, 0.0); `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (0.1, 0.0); `(encoding/json/v2.Marshaler).MarshalJSON` (0.0, 0.0) |
| `no-entry:other` | 0.2 | 0.0 | 0.1 | 0.0 | `(*golang.org/x/oauth2.Config).Exchange` (0.1, 0.0); `github.com/go-jose/go-jose/v4.ParseSigned` (0.1, 0.0); `(*golang.org/x/oauth2.Token).Extra` (0.0, 0.0) |
| `json:encode` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `call:multi-value-args` | 0.2 | 0.2 | 0.2 | 0.0 |  |
| `recursion:through-format` | 0.2 | 0.0 | 0.1 | 0.0 | `(*github.com/BurntSushi/toml.parser).bug` (0.1, 0.0); `fmt.Errorf` (0.1, 0.0); `(*github.com/pelletier/go-toml.tomlParser).raiseError` (0.0, 0.0) |
| `func-literal:value` | 0.2 | 0.0 | 0.2 | 0.0 |  |
| `select:statement` | 0.2 | 0.0 | 0.1 | 0.0 |  |
| `goroutine:go` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `convert:multi-value` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `type:iface-literal` | 0.2 | 0.1 | 0.2 | 0.0 | `github.com/hashicorp/golang-lru/v2/simplelru.LRUCache[K, V]` (0.2, 0.1); `github.com/hashicorp/golang-lru/v2/simplelru.LRUCache[K, struct{}]` (0.1, 0.0); `net.Error` (0.0, 0.0) |
| `copy:elements` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `convert:unplaced` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `call:initialiser-only` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `dyntype:switch` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `address-of:other` | 0.1 | 0.0 | 0.0 | 0.0 | `v` (0.0, 0.0); `m` (0.0, 0.0); `elements` (0.0, 0.0) |
| `stmt:range-other` | 0.1 | 0.0 | 0.0 | 0.0 | `map[float64]string` (0.1, 0.0); `map[interface{}]struct{}` (0.0, 0.0); `map[reflect.Value]struct{}` (0.0, 0.0) |
| `call:builtin` | 0.1 | 0.0 | 0.0 | 0.0 | `close` (0.1, 0.0); `copy` (0.0, 0.0); `imag` (0.0, 0.0) |
| `assign:multi-value` | 0.1 | 0.0 | 0.1 | 0.0 |  |
| `append:in-expression` | 0.1 | 0.1 | 0.1 | 0.0 |  |
| `generic:type-args` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `generic:iterator` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `json:form` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `copy:value-with-state` | 0.1 | 0.1 | 0.1 | 0.0 |  |
| `expr:value-shape` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `no-entry:module` | 0.1 | 0.0 | 0.1 | 0.0 | `GetExtra` (0.0, 0.0); `isASCII` (0.0, 0.0); `handleSend` (0.0, 0.0) |
| `func-value:made-from` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `limit:paths` | 0.1 | 0.0 | 0.0 | 0.1 |  |
| `generic:called` | 0.1 | 0.0 | 0.0 | 0.0 | `(*github.com/modelcontextprotocol/go-sdk/mcp.ServerRequest[P]).ClientCapabilities` (0.0, 0.0); `reflect.TypeAssert` (0.0, 0.0); `(*sync/atomic.Pointer[T]).Store` (0.0, 0.0) |
| `global:type` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `type:uintptr` | 0.1 | 0.0 | 0.0 | 0.0 | `uintptr` (0.1, 0.0); `syscall.Errno` (0.0, 0.0); `reflect.flag` (0.0, 0.0) |
| `type:unsafe-pointer` | 0.1 | 0.0 | 0.0 | 0.0 | `unsafe.Pointer` (0.1, 0.0) |
| `convert:iface-foreign-impl` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `generic:constraint` | 0.1 | 0.0 | 0.1 | 0.1 |  |
| `func-literal:signature` | 0.1 | 0.0 | 0.1 | 0.0 |  |
| `func-literal:captures` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `type:array` | 0.0 | 0.0 | 0.0 | 0.0 | `arrays: [6][2]float64` (0.0, 0.0); `structs: [12]sync.Pool` (0.0, 0.0); `arrays: [3][3]float64` (0.0, 0.0) |
| `recover:call` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `generic:type-param` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `stmt:expression` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `stmt:goto` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `iface-method:no-contract-other` | 0.0 | 0.0 | 0.0 | 0.0 | `(golang.org/x/oauth2.TokenSource).Token` (0.0, 0.0); `(github.com/go-jose/go-jose/v4.Signer).Sign` (0.0, 0.0) |
| `contract:unusable` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `pointer:to-non-struct` | 0.0 | 0.0 | 0.0 | 0.0 | `*github.com/google/go-cmp/cmp.pointerReferences` (0.0, 0.0); `*uintptr` (0.0, 0.0); `*unsafe.Pointer` (0.0, 0.0) |
| `convert:iface-states` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `closure:recursive` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `defer:form` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `type:complex` | 0.0 | 0.0 | 0.0 | 0.0 | `complex128` (0.0, 0.0); `complex64` (0.0, 0.0) |
| `no-entry:impossible` | 0.0 | 0.0 | 0.0 | 0.0 | `io.Copy` (0.0, 0.0); `io.CopyN` (0.0, 0.0); `(*bytes.Buffer).ReadFrom` (0.0, 0.0) |
| `type:array-elem` | 0.0 | 0.0 | 0.0 | 0.0 | `numbers: github.com/google/uuid.UUID` (0.0, 0.0); `numbers: github.com/lucasb-eyer/go-colorful.edgeIdxs` (0.0, 0.0); `structs: [2]github.com/google/go-cmp/cmp/internal/value.Pointer` (0.0, 0.0) |
| `error:sentinel` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `convert:iface-array` | 0.0 | 0.0 | 0.0 | 0.0 | `numbers: github.com/google/uuid.UUID` (0.0, 0.0); `numbers: [5]byte` (0.0, 0.0); `structs: github.com/google/go-cmp/cmp.trunkReferences` (0.0, 0.0) |
| `expr:other` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `stmt:range-form` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `convert:iface-optional` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `global:assign` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `pointer:to-array` | 0.0 | 0.0 | 0.0 | 0.0 | `numbers: *github.com/google/uuid.UUID` (0.0, 0.0); `numbers: *hash/crc32.Table` (0.0, 0.0); `arrays: *hash/crc32.slicing8Table` (0.0, 0.0) |
| `exit:context` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `scoped:written` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `func-value:method-value` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `convert:iface-wraps-writer` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `type:array-in-struct` | 0.0 | 0.0 | 0.0 | 0.0 | `numbers: *image/jpeg.decoder` (0.0, 0.0); `numbers: *compress/flate.huffmanEncoder` (0.0, 0.0); `numbers: *image/jpeg.encoder` (0.0, 0.0) |
| `defer:in-loop` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `recursion:through-trusted` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `limit:internal` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `global:followed-code` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `iface-method:form` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `handover:sort` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `handover:apart` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `operator:nil-compare` | 0.0 | 0.0 | 0.0 | 0.0 | `<-chan struct{}` (0.0, 0.0); `chan struct{}` (0.0, 0.0); `*crypto/mldsa.PrivateKey` (0.0, 0.0) |
| `assign:in-place` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `limit:attempts` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `convert:iface-by-contract` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `annotation:unreadable` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `func-value:trusted-callee` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `dyntype:errors-as` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `generic:as-value` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `handover:footprint` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `func-value:method-expr` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `scoped:hidden` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `limit:facts` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `generic:method-call` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `limit:formula` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `operator:pointer` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `call:form` | 0.0 | 0.0 | 0.0 | 0.0 |  |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion` | 5.9 | 2.6 | 3.5 | 0.1 |  |
| `no-entry` | 5.8 | 2.2 | 4.2 | 0.1 |  |
| `func-value` | 1.8 | 0.6 | 0.9 | 0.1 |  |
| `iface-method` | 1.6 | 0.2 | 0.4 | 0.1 |  |
| `convert` | 1.4 | 0.7 | 0.8 | 0.0 |  |
| `format` | 1.3 | 0.4 | 0.5 | 0.1 |  |
| `error` | 1.1 | 0.2 | 0.3 | 0.0 |  |
| `package` | 1.1 | 0.0 | 1.1 | 1.1 |  |
| `assign` | 0.8 | 0.2 | 0.3 | 0.0 |  |
| `type` | 0.7 | 0.2 | 0.5 | 0.0 |  |
| `json` | 0.6 | 0.2 | 0.3 | 0.0 |  |
| `global` | 0.5 | 0.2 | 0.3 | 0.0 |  |
| `channel` | 0.5 | 0.1 | 0.3 | 0.0 |  |
| `call` | 0.5 | 0.3 | 0.4 | 0.0 |  |
| `dyntype` | 0.5 | 0.0 | 0.1 | 0.0 |  |
| `handover` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `expr` | 0.4 | 0.1 | 0.2 | 0.0 |  |
| `scoped` | 0.4 | 0.0 | 0.4 | 0.0 |  |
| `generic` | 0.4 | 0.0 | 0.1 | 0.1 |  |
| `func-literal` | 0.3 | 0.0 | 0.3 | 0.0 |  |
| `copy` | 0.3 | 0.2 | 0.2 | 0.0 |  |
| `stmt` | 0.2 | 0.0 | 0.1 | 0.0 |  |
| `select` | 0.2 | 0.0 | 0.1 | 0.0 |  |
| `goroutine` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `address-of` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `append` | 0.1 | 0.1 | 0.1 | 0.0 |  |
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

Get through with nothing fixed: 20.3.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 2.1 | 22.4 |
| 2 | `recursion:through-call` | 1.4 | 23.8 |
| 3 | `recursion:through-value` | 0.9 | 24.7 |
| 4 | `iface-method:no-contract` | 0.6 | 25.4 |
| 5 | `recursion:through-method` | 0.6 | 26.0 |
| 6 | `format:runs-code` | 0.6 | 26.6 |
| 7 | `func-value:calls-values` | 0.5 | 27.1 |
| 8 | `convert:value` | 0.4 | 27.5 |
| 9 | `func-value:no-contract` | 0.4 | 28.0 |
| 10 | `error:unknown-origin` | 0.4 | 28.4 |
| 11 | `global:read` | 0.3 | 28.7 |
| 12 | `assign:target` | 0.3 | 29.0 |
| 13 | `scoped:kept` | 0.3 | 29.2 |
| 14 | `format:slice-pack` | 0.2 | 29.4 |
| 15 | `call:multi-value-args` | 0.2 | 29.7 |
| 16 | `convert:iface-no-contract` | 0.2 | 29.9 |
| 17 | `handover:unknown-code` | 0.2 | 30.1 |
| 18 | `channel:use` | 0.2 | 30.3 |
| 19 | `dyntype:assert` | 0.2 | 30.5 |
| 20 | `convert:to-error` | 0.2 | 30.7 |

### Greedy order of groups

Get through with nothing fixed: 20.3.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2.6 | 22.8 |
| 2 | `no-entry` | 2.7 | 25.5 |
| 3 | `func-value` | 1.0 | 26.5 |
| 4 | `convert` | 1.0 | 27.5 |
| 5 | `iface-method` | 0.7 | 28.2 |
| 6 | `format` | 0.8 | 29.0 |
| 7 | `error` | 0.6 | 29.6 |
| 8 | `call` | 0.4 | 30.0 |
| 9 | `global` | 0.4 | 30.4 |
| 10 | `assign` | 0.4 | 30.8 |
| 11 | `type` | 0.4 | 31.2 |
| 12 | `json` | 0.4 | 31.5 |
| 13 | `expr` | 0.3 | 31.8 |
| 14 | `scoped` | 0.3 | 32.1 |
| 15 | `func-literal` | 0.3 | 32.4 |
| 16 | `handover` | 0.3 | 32.7 |
| 17 | `dyntype` | 0.4 | 33.1 |
| 18 | `copy` | 0.3 | 33.3 |
| 19 | `channel` | 0.2 | 33.6 |
| 20 | `generic` | 0.2 | 33.8 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 20.3.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 2.1 | 22.4 |
| 2 | `recursion:through-call` | 1.4 | 23.9 |
| 3 | `recursion:through-value` | 0.9 | 24.8 |
| 4 | `iface-method:no-contract` | 0.6 | 25.4 |
| 5 | `recursion:through-method` | 0.6 | 26.1 |
| 6 | `format:runs-code` | 0.6 | 26.7 |
| 7 | `func-value:calls-values` | 0.5 | 27.1 |
| 8 | `error:unknown-origin` | 0.5 | 27.6 |
| 9 | `func-value:no-contract` | 0.5 | 28.1 |
| 10 | `convert:value` | 0.4 | 28.6 |
| 11 | `global:read` | 0.3 | 28.8 |
| 12 | `assign:target` | 0.3 | 29.1 |
| 13 | `scoped:kept` | 0.3 | 29.4 |
| 14 | `format:slice-pack` | 0.2 | 29.6 |
| 15 | `handover:unknown-code` | 0.2 | 29.9 |
| 16 | `call:multi-value-args` | 0.2 | 30.1 |
| 17 | `convert:iface-no-contract` | 0.2 | 30.3 |
| 18 | `channel:use` | 0.2 | 30.5 |
| 19 | `dyntype:assert` | 0.2 | 30.7 |
| 20 | `convert:to-error` | 0.2 | 30.9 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 20.3.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2.6 | 22.9 |
| 2 | `no-entry` | 2.7 | 25.5 |
| 3 | `func-value` | 1.0 | 26.5 |
| 4 | `convert` | 1.0 | 27.5 |
| 5 | `iface-method` | 0.7 | 28.2 |
| 6 | `format` | 0.8 | 29.0 |
| 7 | `error` | 0.6 | 29.6 |
| 8 | `call` | 0.4 | 30.1 |
| 9 | `type` | 0.4 | 30.5 |
| 10 | `assign` | 0.4 | 30.9 |
| 11 | `json` | 0.4 | 31.3 |
| 12 | `global` | 0.4 | 31.8 |
| 13 | `scoped` | 0.3 | 32.0 |
| 14 | `expr` | 0.3 | 32.3 |
| 15 | `func-literal` | 0.3 | 32.6 |
| 16 | `handover` | 0.3 | 32.9 |
| 17 | `dyntype` | 0.4 | 33.3 |
| 18 | `copy` | 0.3 | 33.5 |
| 19 | `generic` | 0.2 | 33.8 |
| 20 | `channel` | 0.2 | 34.0 |

### Callees without an entry

| callee | class | functions stopped | stopped alone |
| --- | --- | --- | --- |
| `reflect.ValueOf` | `no-entry:std` | 1.0 | 0.0 |
| `(reflect.Value).Type` | `no-entry:std` | 0.9 | 0.0 |
| `(reflect.Value).Kind` | `no-entry:std` | 0.8 | 0.0 |
| `(reflect.Value).Interface` | `no-entry:std` | 0.6 | 0.0 |
| `reflect.Indirect` | `no-entry:std` | 0.5 | 0.0 |
| `(reflect.Value).Set` | `no-entry:std` | 0.5 | 0.0 |
| `(reflect.Value).Elem` | `no-entry:std` | 0.5 | 0.0 |
| `(reflect.Value).Len` | `no-entry:std` | 0.4 | 0.0 |
| `(reflect.Value).IsValid` | `no-entry:std` | 0.3 | 0.0 |
| `(reflect.Value).IsNil` | `no-entry:std` | 0.3 | 0.0 |
| `(reflect.Value).Index` | `no-entry:std` | 0.3 | 0.0 |
| `(reflect.Value).String` | `no-entry:std` | 0.3 | 0.0 |
| `reflect.New` | `no-entry:std` | 0.2 | 0.0 |
| `reflect.TypeOf` | `no-entry:std` | 0.2 | 0.0 |
| `(reflect.Value).Bool` | `no-entry:std` | 0.2 | 0.0 |
| `sync/atomic.AddUint64` | `no-entry:std` | 0.2 | 0.2 |
| `sync/atomic.LoadUint64` | `no-entry:std` | 0.2 | 0.2 |
| `sync/atomic.StoreUint64` | `no-entry:std` | 0.2 | 0.2 |
| `(reflect.Value).MapIndex` | `no-entry:std` | 0.2 | 0.0 |
| `(reflect.Value).FieldByIndex` | `no-entry:std` | 0.2 | 0.0 |
| `flag.Parse` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).FieldByName` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).SetMapIndex` | `no-entry:std` | 0.1 | 0.0 |
| `(*strings.Replacer).Replace` | `no-entry:std` | 0.1 | 0.1 |
| `(reflect.Value).CanAddr` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).Float` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).CanSet` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).Int` | `no-entry:std` | 0.1 | 0.0 |
| `reflect.MakeMap` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).MapKeys` | `no-entry:std` | 0.1 | 0.0 |
| `(*encoding/json.Decoder).Token` | `no-entry:std` | 0.1 | 0.0 |
| `(*net/url.URL).String` | `no-entry:std` | 0.1 | 0.0 |
| `reflect.Zero` | `no-entry:std` | 0.1 | 0.0 |
| `(*bufio.Reader).UnreadRune` | `no-entry:std` | 0.1 | 0.1 |
| `(reflect.StructTag).Get` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).Field` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).Uint` | `no-entry:std` | 0.1 | 0.0 |
| `(*math/big.Int).DivMod` | `no-entry:std` | 0.1 | 0.1 |
| `(reflect.Value).IsZero` | `no-entry:std` | 0.1 | 0.0 |
| `net/http.HandleFunc` | `no-entry:std` | 0.1 | 0.0 |
| `flag.Args` | `no-entry:std` | 0.1 | 0.0 |
| `(*encoding/json.Decoder).More` | `no-entry:std` | 0.1 | 0.0 |
| `go/ast.Walk` | `no-entry:std` | 0.1 | 0.1 |
| `net/http.NewRequest` | `no-entry:std` | 0.1 | 0.0 |
| `reflect.Append` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).Addr` | `no-entry:std` | 0.1 | 0.0 |
| `sort.Stable` | `no-entry:std` | 0.1 | 0.0 |
| `(crypto.Hash).Available` | `no-entry:std` | 0.1 | 0.0 |
| `(*go/token.FileSet).Position` | `no-entry:std` | 0.1 | 0.0 |
| `reflect.TypeFor` | `no-entry:std` | 0.1 | 0.0 |

### Refusals made only when a proof fails

A census proves nothing, so it makes these wherever they are reached; the prover would often prove what they ask.

| class | functions met in | the only thing met | top details |
| --- | --- | --- | --- |
| `error:compare-unproved` | 0.0 | 0.0 |  |
| `format:length-unknown` | 0.0 | 0.0 |  |
| `global:unreliable` | 0.0 | 0.0 |  |
| `handover:apart-unproved` | 0.0 | 0.0 |  |

### Panics of the verifier (limit:internal)

- `compress/flate.(*fastEncL1).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x133e188?, 0x170e2695f6c0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL2).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x133e188?, 0x170e26a84280}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL3).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x133e188?, 0x170e26a8ee80}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL4).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x133e188?, 0x170e26b14580}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL5).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x133e188?, 0x170e26a9dcc0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL6).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x133e188?, 0x170e26b2b700}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `crypto/tls.(*permanentError).Unwrap`: internal error: e.err at /home/spachava/.local/share/mise/installs/go/1.27.3/src/crypto/tls/conn.go:192:52 is checked as a conversion to error, which the list of conversions does not have there; at (*fnVerifier).evalConverted < (*fnVerifier).evalAs < (*fnVerifier).returnStmt < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).verify
- `os.Getwd`: runtime error: slice bounds out of range [60:59]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/coder/acp-go-sdk/example/gemini.main`: runtime error: slice bounds out of range [990:989]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/modelcontextprotocol/go-sdk/mcp.(*streamableServerConn).Write`: runtime error: slice bounds out of range [:-1]; at (*fnVerifier).rangeStmt.func8() < (*fnVerifier).unsupported < (*fnVerifier).branch < (*fnVerifier).appendTo < (*fnVerifier).assign < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt


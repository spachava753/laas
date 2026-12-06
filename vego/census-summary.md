A function that gets through met no refusal of vego on the weakest contract, `// @Ensures True`; it is not verified. The census ran as a project that declares `sizes` and `inputs` in its trust file, and proved nothing.

## Corpus laas

- functions with a body: 2462, of which not loaded: 2112
- get through: 206 (8.4%), of which 0 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 0, with 0 statements not entered
- reach what only a declaration of the trust file allows: 23
- assume a callee, method, or function type of the module with the weakest contract: 232

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `package:not-loaded` | 2112 | 0 | 2112 | 2112 |  |
| `no-entry:std` | 66 | 27 | 51 | 0 | `(*go/token.FileSet).Position` (5, 0); `(*os/exec.Cmd).Run` (4, 0); `os.MkdirTemp` (4, 0) |
| `recursion:through-call` | 25 | 5 | 10 | 0 | `(*sync/atomic.Pointer[github.com/spachava753/laas/vego/internal/solver.InternalError]).CompareAndSwap` (9, 0); `(*sync.Cond).Wait` (6, 0); `(*math/rand/v2.Rand).IntN` (3, 2) |
| `recursion:through-method` | 25 | 10 | 20 | 0 | `(github.com/spachava753/laas/vego/internal/logic.Env).Qualified` (23, 8); `(github.com/spachava753/laas/vego/internal/logic.Env).Path` (4, 0); `(github.com/spachava753/laas/vego/internal/logic.Typer).PathType` (3, 0) |
| `error:unknown-origin` | 23 | 4 | 6 | 0 | `formatted` (13, 3); `errors.Is` (6, 0); `Error called` (4, 1) |
| `type:map-key` | 18 | 4 | 14 | 0 | `map[*github.com/spachava753/laas/cmd/vegocensus.fn]float64` (9, 3); `map[*github.com/spachava753/laas/vego/internal/logic.Term]int` (2, 0); `map[github.com/spachava753/laas/vego/internal/solver.fileKey]string` (2, 0) |
| `recursion:through-value` | 14 | 0 | 4 | 0 | `paused` (10, 0); `match` (2, 0); `visit` (2, 0) |
| `func-value:no-contract` | 12 | 3 | 4 | 0 | `func(*golang.org/x/tools/go/analysis.Pass) (any, error)` (3, 0); `func()` (2, 1); `func() int64` (1, 1) |
| `handover:unknown-code` | 12 | 0 | 1 | 0 |  |
| `expr:index` | 11 | 0 | 2 | 0 | `map[*go/ast.Ident]go/types.Object` (3, 0); `map[*github.com/spachava753/laas/vego/internal/logic.Term]int` (2, 0); `map[*go/ast.SelectorExpr]*go/types.Selection` (2, 0) |
| `channel:use` | 10 | 0 | 3 | 0 | `<-chan struct{}` (8, 0); `<-chan time.Time` (3, 0); `chan struct{}` (3, 0) |
| `dyntype:assert` | 8 | 0 | 3 | 0 |  |
| `generic:type-args` | 7 | 1 | 4 | 0 |  |
| `no-entry:other` | 6 | 0 | 2 | 0 | `(*golang.org/x/tools/go/analysis.Pass).ReportRangef` (4, 0); `github.com/fzipp/gocyclo.Complexity` (1, 0); `golang.org/x/tools/go/analysis/checker.Analyze` (1, 0) |
| `convert:to-error` | 5 | 0 | 1 | 0 |  |
| `select:statement` | 5 | 0 | 1 | 0 |  |
| `recover:call` | 4 | 1 | 2 | 0 |  |
| `type:array-elem` | 4 | 1 | 1 | 0 | `numbers: [2]float64` (2, 0); `numbers: [2]int` (2, 1) |
| `address-of:other` | 3 | 0 | 0 | 0 | `cache` (1, 0); `internal` (1, 0); `none` (1, 0) |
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
| `json:encode` | 2 | 1 | 2 | 0 |  |
| `json:form` | 2 | 1 | 1 | 0 |  |
| `stmt:expression` | 2 | 0 | 0 | 0 |  |
| `type:array` | 2 | 2 | 2 | 0 | `strings: [6]string` (2, 2) |
| `closure:recursive` | 1 | 0 | 1 | 0 |  |
| `convert:iface-no-contract` | 1 | 0 | 0 | 0 | `(go/types.Object).Exported` (1, 0) |
| `format:runs-code` | 1 | 0 | 0 | 0 |  |
| `format:slice-pack` | 1 | 0 | 0 | 0 |  |
| `func-literal:signature` | 1 | 0 | 1 | 0 |  |
| `no-entry:impossible` | 1 | 0 | 0 | 0 | `io.Copy` (1, 0) |
| `order:unordered-write` | 1 | 0 | 0 | 0 |  |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `package` | 2112 | 0 | 2112 | 2112 |  |
| `no-entry` | 66 | 29 | 53 | 0 |  |
| `recursion` | 53 | 19 | 34 | 0 |  |
| `error` | 23 | 4 | 6 | 0 |  |
| `type` | 21 | 8 | 17 | 0 |  |
| `func-value` | 12 | 3 | 4 | 0 |  |
| `handover` | 12 | 0 | 1 | 0 |  |
| `dyntype` | 11 | 0 | 4 | 0 |  |
| `expr` | 11 | 0 | 2 | 0 |  |
| `channel` | 10 | 0 | 3 | 0 |  |
| `generic` | 9 | 1 | 4 | 0 |  |
| `convert` | 6 | 0 | 1 | 0 |  |
| `json` | 6 | 5 | 6 | 0 |  |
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
| `order` | 1 | 0 | 0 | 0 |  |

### Greedy order of classes

Get through with nothing fixed: 206.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 27 | 233 |
| 2 | `error:unknown-origin` | 10 | 243 |
| 3 | `recursion:through-method` | 10 | 253 |
| 4 | `func-value:no-contract` | 6 | 259 |
| 5 | `type:map-key` | 7 | 266 |
| 6 | `recursion:through-call` | 6 | 272 |
| 7 | `expr:index` | 7 | 279 |
| 8 | `recursion:through-value` | 5 | 284 |
| 9 | `handover:unknown-code` | 4 | 288 |
| 10 | `dyntype:assert` | 6 | 294 |
| 11 | `contract:unusable` | 3 | 297 |
| 12 | `generic:type-args` | 3 | 300 |
| 13 | `no-entry:other` | 3 | 303 |
| 14 | `recover:call` | 3 | 306 |
| 15 | `address-of:other` | 2 | 308 |
| 16 | `json:decode` | 3 | 311 |
| 17 | `call:initialiser-only` | 2 | 313 |
| 18 | `convert:to-error` | 2 | 315 |
| 19 | `channel:use` | 2 | 317 |
| 20 | `select:statement` | 4 | 321 |

### Greedy order of groups

Get through with nothing fixed: 206.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 29 | 235 |
| 2 | `recursion` | 20 | 255 |
| 3 | `type` | 11 | 266 |
| 4 | `error` | 11 | 277 |
| 5 | `expr` | 7 | 284 |
| 6 | `func-value` | 7 | 291 |
| 7 | `json` | 5 | 296 |
| 8 | `generic` | 4 | 300 |
| 9 | `handover` | 5 | 305 |
| 10 | `dyntype` | 8 | 313 |
| 11 | `address-of` | 3 | 316 |
| 12 | `call` | 3 | 319 |
| 13 | `contract` | 3 | 322 |
| 14 | `iface-method` | 3 | 325 |
| 15 | `recover` | 3 | 328 |
| 16 | `convert` | 2 | 330 |
| 17 | `channel` | 3 | 333 |
| 18 | `select` | 4 | 337 |
| 19 | `stmt` | 4 | 341 |
| 20 | `format` | 2 | 343 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 206.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 29 | 235 |
| 2 | `error:unknown-origin` | 11 | 246 |
| 3 | `recursion:through-method` | 10 | 256 |
| 4 | `func-value:no-contract` | 6 | 262 |
| 5 | `type:map-key` | 7 | 269 |
| 6 | `recursion:through-call` | 7 | 276 |
| 7 | `expr:index` | 7 | 283 |
| 8 | `handover:unknown-code` | 5 | 288 |
| 9 | `dyntype:assert` | 6 | 294 |
| 10 | `recursion:through-value` | 5 | 299 |
| 11 | `type:array-elem` | 4 | 303 |
| 12 | `contract:unusable` | 3 | 306 |
| 13 | `generic:type-args` | 3 | 309 |
| 14 | `json:decode` | 3 | 312 |
| 15 | `recover:call` | 3 | 315 |
| 16 | `call:initialiser-only` | 2 | 317 |
| 17 | `convert:to-error` | 2 | 319 |
| 18 | `channel:use` | 2 | 321 |
| 19 | `select:statement` | 4 | 325 |
| 20 | `dyntype:errors-as` | 3 | 328 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 206.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 29 | 235 |
| 2 | `recursion` | 20 | 255 |
| 3 | `error` | 11 | 266 |
| 4 | `type` | 12 | 278 |
| 5 | `expr` | 9 | 287 |
| 6 | `func-value` | 7 | 294 |
| 7 | `json` | 6 | 300 |
| 8 | `handover` | 5 | 305 |
| 9 | `dyntype` | 8 | 313 |
| 10 | `generic` | 5 | 318 |
| 11 | `call` | 3 | 321 |
| 12 | `contract` | 3 | 324 |
| 13 | `convert` | 3 | 327 |
| 14 | `channel` | 3 | 330 |
| 15 | `iface-method` | 3 | 333 |
| 16 | `recover` | 3 | 336 |
| 17 | `select` | 4 | 340 |
| 18 | `format` | 2 | 342 |
| 19 | `global` | 2 | 344 |
| 20 | `closure` | 1 | 345 |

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
| `(*math/big.Int).SetString` | `no-entry:std` | 2 | 2 |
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
| `json:encode` | 2 | 1 | 2 | 0 |  |
| `json:form` | 2 | 0 | 1 | 0 |  |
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
| `json` | 4 | 3 | 4 | 0 |  |
| `func-value` | 2 | 0 | 0 | 0 |  |
| `handover` | 2 | 0 | 1 | 0 |  |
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
| 6 | `json:encode` | 1 | 147 |
| 7 | `json:form` | 2 | 149 |

### Greedy order of groups

Get through with nothing fixed: 134.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `iface-method` | 6 | 140 |
| 2 | `json` | 3 | 143 |
| 3 | `no-entry` | 2 | 145 |
| 4 | `error` | 3 | 148 |
| 5 | `func-value` | 1 | 149 |
| 6 | `generic` | 1 | 150 |
| 7 | `handover` | 1 | 151 |
| 8 | `global` | 1 | 152 |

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
| 8 | `json:encode` | 1 | 149 |
| 9 | `json:form` | 2 | 151 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 134.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `iface-method` | 6 | 140 |
| 2 | `json` | 3 | 143 |
| 3 | `no-entry` | 2 | 145 |
| 4 | `error` | 3 | 148 |
| 5 | `func-value` | 1 | 149 |
| 6 | `generic` | 1 | 150 |
| 7 | `handover` | 1 | 151 |
| 8 | `global` | 1 | 152 |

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
- get through: 4879 (45.1%), of which 11 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 177, with 2146 statements not entered
- reach what only a declaration of the trust file allows: 97
- assume a callee, method, or function type of the module with the weakest contract: 7079

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion:through-call` | 2753 | 1164 | 1842 | 59 | `(*sync.Pool).Get` (181, 41); `(*sync.Pool).Put` (177, 88); `(*sync.Once).Do` (141, 49) |
| `recursion:through-method` | 1995 | 744 | 1153 | 45 | `(io.Writer).Write` (178, 61); `(go/ast.Node).Pos` (143, 30); `(io.Reader).Read` (104, 49) |
| `func-value:calls-values` | 724 | 173 | 304 | 23 |  |
| `recursion:through-value` | 581 | 167 | 281 | 12 | `fn` (97, 29); `f` (77, 37); `state` (20, 4) |
| `type:uintptr` | 401 | 88 | 285 | 11 | `uintptr` (178, 38); `reflect.flag` (135, 36); `syscall.Errno` (117, 10) |
| `func-value:no-contract` | 396 | 107 | 188 | 16 | `func()` (54, 6); `encoding/json/v2.marshaler` (18, 0); `encoding/json/v2.unmarshaler` (17, 0) |
| `dyntype:assert` | 355 | 40 | 167 | 12 |  |
| `convert:to-error` | 274 | 31 | 70 | 8 |  |
| `recursion:through-format` | 270 | 51 | 111 | 8 | `fmt.Errorf` (110, 17); `fmt.Sprintf` (48, 7); `fmt.Fprintf` (39, 3) |
| `global:read` | 231 | 56 | 139 | 12 |  |
| `type:unsafe-pointer` | 212 | 15 | 110 | 8 | `unsafe.Pointer` (212, 15) |
| `error:unknown-origin` | 178 | 23 | 29 | 10 | `formatted` (83, 6); `Error called` (68, 16); `errors.Is` (22, 0) |
| `convert:value` | 177 | 0 | 0 | 6 | `uintptr to int` (20, 0); `unsafe.Pointer to *internal/unsafeheader.Slice` (17, 0); `unsafe.Pointer to *reflect.structType` (15, 0) |
| `channel:use` | 149 | 16 | 62 | 5 | `<-chan struct{}` (55, 0); `chan struct{}` (45, 2); `chan bool` (20, 1) |
| `type:map-key` | 147 | 36 | 90 | 3 | `go/ast.CommentMap` (6, 0); `map[*net/http.Request]uint` (6, 0); `map[go/types.Object]*go/types.declInfo` (6, 2) |
| `dyntype:switch` | 141 | 22 | 70 | 3 |  |
| `generic:called` | 129 | 39 | 65 | 4 | `reflect.TypeAssert` (13, 0); `(*sync/atomic.Pointer[T]).Store` (12, 5); `encoding/json/internal/jsonwire.NewInvalidCharacterError` (11, 0) |
| `convert:iface-no-contract` | 127 | 23 | 50 | 2 | `(text/template/parse.Node).Position` (22, 15); `(go/types.Object).Exported` (20, 1); `(sync.Locker).Lock` (12, 0) |
| `type:array-in-struct` | 126 | 61 | 108 | 4 | `numbers: *image/jpeg.decoder` (30, 12); `numbers: *compress/flate.huffmanEncoder` (26, 14); `numbers: *image/jpeg.encoder` (12, 8) |
| `package:not-loaded` | 116 | 0 | 116 | 116 |  |
| `handover:unknown-code` | 109 | 21 | 31 | 5 |  |
| `recursion:through-trusted` | 94 | 27 | 49 | 6 |  |
| `global:followed-code` | 93 | 0 | 19 | 1 |  |
| `expr:index` | 91 | 3 | 15 | 3 | `[128]byte` (9, 0); `[1]uintptr` (6, 0); `[50]uintptr` (6, 0) |
| `call:builtin` | 78 | 15 | 17 | 1 | `imag` (29, 0); `real` (28, 0); `close` (20, 2) |
| `error:sentinel` | 73 | 13 | 31 | 3 |  |
| `type:array` | 69 | 12 | 22 | 0 | `numbers: [1]uintptr` (6, 0); `numbers: [50]uintptr` (6, 0); `structs: [16]unicode/utf8.acceptRange` (6, 4) |
| `generic:type-args` | 65 | 12 | 28 | 1 |  |
| `select:statement` | 63 | 4 | 17 | 3 |  |
| `generic:constraint` | 60 | 0 | 60 | 60 |  |
| `goroutine:go` | 52 | 2 | 4 | 2 |  |
| `type:complex` | 52 | 10 | 40 | 3 | `complex128` (52, 10); `complex64` (1, 0) |
| `contract:unusable` | 44 | 7 | 15 | 6 |  |
| `format:slice-pack` | 43 | 13 | 36 | 0 |  |
| `scoped:kept` | 40 | 1 | 32 | 12 |  |
| `recover:call` | 39 | 6 | 14 | 1 |  |
| `pointer:to-non-struct` | 38 | 4 | 11 | 2 | `*unsafe.Pointer` (15, 2); `*uintptr` (10, 0); `*encoding/json/v2.seenPointers` (7, 0) |
| `no-entry:module` | 36 | 9 | 17 | 1 | `Add` (5, 0); `isDigit` (4, 0); `parseRFC3339` (3, 0) |
| `limit:paths` | 34 | 0 | 2 | 34 |  |
| `stmt:goto` | 34 | 4 | 13 | 11 |  |
| `pointer:to-array` | 33 | 7 | 17 | 0 | `numbers: *hash/crc32.Table` (4, 0); `arrays: *hash/crc32.slicing8Table` (3, 0); `numbers: image/jpeg.block` (3, 0) |
| `convert:iface-by-contract` | 32 | 0 | 6 | 3 |  |
| `format:runs-code` | 32 | 10 | 10 | 1 |  |
| `convert:iface-states` | 30 | 4 | 7 | 1 |  |
| `func-value:trusted-callee` | 29 | 0 | 5 | 4 |  |
| `convert:multi-value` | 28 | 1 | 6 | 1 |  |
| `generic:iterator` | 27 | 10 | 11 | 1 |  |
| `scoped:written` | 27 | 0 | 22 | 3 |  |
| `stmt:expression` | 25 | 0 | 8 | 1 |  |
| `func-literal:signature` | 24 | 0 | 24 | 1 |  |
| `stmt:range-other` | 24 | 0 | 6 | 0 | `map[*crypto/x509.policyGraphNode]bool` (3, 0); `map[net.Conn]net/http.ConnState` (3, 0); `go/ast.CommentMap` (2, 0) |
| `convert:unplaced` | 20 | 0 | 0 | 0 |  |
| `annotation:unreadable` | 18 | 2 | 2 | 14 |  |
| `global:assign` | 17 | 3 | 4 | 0 |  |
| `func-value:made-from` | 14 | 0 | 6 | 0 |  |
| `func-value:method-expr` | 12 | 2 | 5 | 3 |  |
| `scoped:hidden` | 12 | 3 | 12 | 1 |  |
| `type:iface-literal` | 11 | 2 | 5 | 0 | `net.Error` (10, 2); `testing.fuzzCrashError` (1, 0) |
| `generic:type-param` | 9 | 1 | 4 | 0 |  |
| `convert:iface-wraps-writer` | 8 | 1 | 7 | 6 |  |
| `defer:in-loop` | 8 | 1 | 2 | 0 |  |
| `global:type` | 8 | 1 | 5 | 0 |  |
| `limit:facts` | 8 | 0 | 0 | 8 |  |
| `limit:internal` | 8 | 0 | 7 | 8 |  |
| `type:array-elem` | 8 | 1 | 3 | 0 | `numbers: [2]uint64` (4, 0); `numbers: [2]uint16` (1, 1); `numbers: [32]byte` (1, 0) |
| `exit:context` | 7 | 0 | 0 | 0 |  |
| `generic:method-call` | 7 | 1 | 2 | 0 |  |
| `iface-method:form` | 7 | 2 | 7 | 0 |  |
| `json:form` | 7 | 3 | 6 | 0 |  |
| `copy:value-with-state` | 6 | 2 | 6 | 0 |  |
| `operator:nil-compare` | 6 | 0 | 0 | 0 | `*crypto/mldsa.PrivateKey` (2, 0); `<-chan struct{}` (2, 0); `<-chan time.Time` (1, 0) |
| `convert:iface-array` | 5 | 0 | 0 | 1 | `numbers: [1]unsafe.Pointer` (1, 0); `numbers: [4]byte` (1, 0); `numbers: reflect.layoutType` (1, 0) |
| `defer:form` | 5 | 0 | 0 | 1 |  |
| `stmt:range-form` | 5 | 2 | 3 | 0 |  |
| `func-value:method-value` | 3 | 0 | 1 | 0 |  |
| `json:encode` | 3 | 0 | 2 | 0 |  |
| `address-of:element` | 2 | 0 | 0 | 0 | `newIndirect.children[ni]` (1, 0); `newIndirect.children[oi]` (1, 0); `parent.children[(hash >> hashShift) & nChildrenMask]` (1, 0) |
| `address-of:field` | 2 | 0 | 0 | 0 | `i.dead` (2, 0); `i.mu` (2, 0); `parent.mu` (1, 0) |
| `assign:target` | 2 | 0 | 0 | 0 |  |
| `closure:recursive` | 2 | 0 | 2 | 0 |  |
| `json:decode` | 2 | 2 | 2 | 0 |  |
| `limit:attempts` | 2 | 0 | 0 | 2 |  |
| `limit:formula` | 2 | 0 | 0 | 2 |  |
| `operator:pointer` | 2 | 1 | 2 | 0 |  |
| `order:unordered-write` | 2 | 1 | 1 | 1 |  |
| `call:form` | 1 | 0 | 0 | 0 |  |
| `call:initialiser-only` | 1 | 0 | 0 | 0 |  |
| `func-literal:captures` | 1 | 0 | 1 | 0 |  |
| `func-literal:value` | 1 | 0 | 0 | 0 |  |
| `handover:sort` | 1 | 0 | 0 | 0 |  |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion` | 4341 | 2590 | 3436 | 74 |  |
| `func-value` | 1079 | 291 | 509 | 33 |  |
| `type` | 855 | 244 | 663 | 17 |  |
| `convert` | 655 | 63 | 146 | 25 |  |
| `dyntype` | 456 | 64 | 237 | 14 |  |
| `global` | 333 | 62 | 167 | 13 |  |
| `generic` | 283 | 64 | 170 | 66 |  |
| `error` | 243 | 36 | 60 | 12 |  |
| `channel` | 149 | 16 | 62 | 5 |  |
| `package` | 116 | 0 | 116 | 116 |  |
| `handover` | 110 | 21 | 31 | 5 |  |
| `expr` | 91 | 3 | 15 | 3 |  |
| `stmt` | 88 | 6 | 30 | 12 |  |
| `call` | 80 | 15 | 17 | 1 |  |
| `format` | 75 | 23 | 46 | 1 |  |
| `pointer` | 71 | 11 | 28 | 2 |  |
| `scoped` | 70 | 4 | 66 | 14 |  |
| `select` | 63 | 4 | 17 | 3 |  |
| `limit` | 53 | 0 | 9 | 53 |  |
| `goroutine` | 52 | 2 | 4 | 2 |  |
| `contract` | 44 | 7 | 15 | 6 |  |
| `recover` | 39 | 6 | 14 | 1 |  |
| `no-entry` | 36 | 9 | 17 | 1 |  |
| `func-literal` | 26 | 0 | 25 | 1 |  |
| `annotation` | 18 | 2 | 2 | 14 |  |
| `json` | 12 | 5 | 10 | 0 |  |
| `defer` | 11 | 1 | 2 | 1 |  |
| `operator` | 8 | 1 | 2 | 0 |  |
| `exit` | 7 | 0 | 0 | 0 |  |
| `iface-method` | 7 | 2 | 7 | 0 |  |
| `copy` | 6 | 2 | 6 | 0 |  |
| `address-of` | 3 | 0 | 0 | 0 |  |
| `assign` | 2 | 0 | 0 | 0 |  |
| `closure` | 2 | 0 | 2 | 0 |  |
| `order` | 2 | 1 | 1 | 1 |  |

### Greedy order of classes

Get through with nothing fixed: 4879.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1164 | 6043 |
| 2 | `recursion:through-method` | 970 | 7013 |
| 3 | `func-value:calls-values` | 343 | 7356 |
| 4 | `recursion:through-value` | 299 | 7655 |
| 5 | `func-value:no-contract` | 198 | 7853 |
| 6 | `dyntype:assert` | 147 | 8000 |
| 7 | `recursion:through-format` | 150 | 8150 |
| 8 | `type:uintptr` | 144 | 8294 |
| 9 | `convert:to-error` | 190 | 8484 |
| 10 | `global:read` | 143 | 8627 |
| 11 | `error:unknown-origin` | 99 | 8726 |
| 12 | `convert:iface-no-contract` | 89 | 8815 |
| 13 | `dyntype:switch` | 89 | 8904 |
| 14 | `generic:called` | 87 | 8991 |
| 15 | `type:array-in-struct` | 82 | 9073 |
| 16 | `recursion:through-trusted` | 72 | 9145 |
| 17 | `type:map-key` | 66 | 9211 |
| 18 | `global:followed-code` | 64 | 9275 |
| 19 | `handover:unknown-code` | 55 | 9330 |
| 20 | `error:sentinel` | 56 | 9386 |

### Greedy order of groups

Get through with nothing fixed: 4879.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2590 | 7469 |
| 2 | `func-value` | 605 | 8074 |
| 3 | `type` | 367 | 8441 |
| 4 | `convert` | 463 | 8904 |
| 5 | `dyntype` | 287 | 9191 |
| 6 | `global` | 232 | 9423 |
| 7 | `error` | 172 | 9595 |
| 8 | `generic` | 186 | 9781 |
| 9 | `handover` | 69 | 9850 |
| 10 | `call` | 64 | 9914 |
| 11 | `format` | 64 | 9978 |
| 12 | `expr` | 59 | 10037 |
| 13 | `pointer` | 65 | 10102 |
| 14 | `stmt` | 48 | 10150 |
| 15 | `channel` | 62 | 10212 |
| 16 | `scoped` | 44 | 10256 |
| 17 | `select` | 39 | 10295 |
| 18 | `goroutine` | 44 | 10339 |
| 19 | `contract` | 36 | 10375 |
| 20 | `recover` | 36 | 10411 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 4879.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1164 | 6043 |
| 2 | `recursion:through-method` | 971 | 7014 |
| 3 | `func-value:calls-values` | 343 | 7357 |
| 4 | `recursion:through-value` | 299 | 7656 |
| 5 | `func-value:no-contract` | 198 | 7854 |
| 6 | `dyntype:assert` | 147 | 8001 |
| 7 | `recursion:through-format` | 150 | 8151 |
| 8 | `type:uintptr` | 144 | 8295 |
| 9 | `convert:to-error` | 190 | 8485 |
| 10 | `global:read` | 144 | 8629 |
| 11 | `error:unknown-origin` | 99 | 8728 |
| 12 | `convert:iface-no-contract` | 89 | 8817 |
| 13 | `dyntype:switch` | 89 | 8906 |
| 14 | `generic:called` | 87 | 8993 |
| 15 | `type:array-in-struct` | 82 | 9075 |
| 16 | `type:map-key` | 76 | 9151 |
| 17 | `recursion:through-trusted` | 72 | 9223 |
| 18 | `global:followed-code` | 64 | 9287 |
| 19 | `handover:unknown-code` | 55 | 9342 |
| 20 | `error:sentinel` | 56 | 9398 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 4879.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2591 | 7470 |
| 2 | `func-value` | 605 | 8075 |
| 3 | `type` | 374 | 8449 |
| 4 | `convert` | 464 | 8913 |
| 5 | `dyntype` | 288 | 9201 |
| 6 | `global` | 234 | 9435 |
| 7 | `generic` | 174 | 9609 |
| 8 | `error` | 186 | 9795 |
| 9 | `handover` | 69 | 9864 |
| 10 | `format` | 65 | 9929 |
| 11 | `call` | 64 | 9993 |
| 12 | `expr` | 64 | 10057 |
| 13 | `pointer` | 65 | 10122 |
| 14 | `channel` | 48 | 10170 |
| 15 | `scoped` | 44 | 10214 |
| 16 | `stmt` | 42 | 10256 |
| 17 | `select` | 39 | 10295 |
| 18 | `goroutine` | 44 | 10339 |
| 19 | `contract` | 36 | 10375 |
| 20 | `recover` | 36 | 10411 |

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
| `global:unreliable` | 24 | 11 |  |

### Panics of the verifier (limit:internal)

- `compress/flate.(*fastEncL1).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x136c1b0?, 0x3d51120b800}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL2).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x136c1b0?, 0x3d5112363c0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL3).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x136c1b0?, 0x3d51123efc0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL4).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x136c1b0?, 0x3d51124fe00}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL5).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x136c1b0?, 0x3d511263080}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL6).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x136c1b0?, 0x3d51127dc80}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `crypto/tls.(*permanentError).Unwrap`: internal error: e.err at /home/spachava/.local/share/mise/installs/go/1.27.3/src/crypto/tls/conn.go:192:52 is checked as a conversion to error, which the list of conversions does not have there; at (*fnVerifier).evalConverted < (*fnVerifier).evalAs < (*fnVerifier).returnStmt < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).verify
- `os.Getwd`: runtime error: slice bounds out of range [60:59]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1

Functions of generated files, left out of every count above: 802.

## Corpus modules

- functions with a body: 5015, of which not loaded: 0
- get through: 2896 (57.7%), of which 2 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 76, with 572 statements not entered
- reach what only a declaration of the trust file allows: 65
- assume a callee, method, or function type of the module with the weakest contract: 2847

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry:std` | 591 | 159 | 385 | 15 | `reflect.ValueOf` (90, 0); `(reflect.Value).Type` (85, 0); `(reflect.Value).Kind` (69, 1) |
| `recursion:through-call` | 590 | 168 | 294 | 11 | `fmt.Errorf` (54, 0); `reflect.ValueOf` (51, 16); `github.com/modelcontextprotocol/go-sdk/internal/json.Unmarshal` (50, 23) |
| `recursion:through-method` | 311 | 76 | 129 | 10 | `(github.com/go-sql-driver/mysql.Logger).Print` (53, 29); `(io.Closer).Close` (32, 3); `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (26, 1) |
| `recursion:through-value` | 271 | 148 | 194 | 2 | `cb` (62, 57); `tree.Comparator` (31, 26); `f` (17, 2) |
| `func-value:calls-values` | 236 | 78 | 114 | 6 |  |
| `error:unknown-origin` | 209 | 13 | 25 | 7 | `formatted` (166, 6); `Error called` (28, 5); `errors.Is` (20, 0) |
| `iface-method:no-contract` | 194 | 29 | 67 | 9 | `(reflect.Type).Kind` (72, 9); `(reflect.Type).Elem` (57, 0); `(reflect.Type).Field` (18, 0) |
| `func-value:no-contract` | 188 | 35 | 76 | 8 | `func()` (15, 1); `func() *github.com/dlclark/regexp2/syntax.CharSet` (10, 9); `context.CancelCauseFunc` (7, 0) |
| `format:runs-code` | 129 | 53 | 61 | 4 |  |
| `channel:use` | 121 | 25 | 50 | 1 | `chan struct{}` (49, 2); `<-chan struct{}` (41, 3); `<-chan time.Time` (11, 0) |
| `handover:unknown-code` | 97 | 27 | 41 | 4 |  |
| `type:map-key` | 84 | 31 | 52 | 1 | `map[interface{}]struct{}` (16, 11); `map[interface{}]interface{}` (13, 11); `map[*github.com/modelcontextprotocol/go-sdk/mcp.ServerSession]github.com/modelcontextprotocol/go-sdk/jsonrpc.ID` (8, 0) |
| `convert:iface-no-contract` | 82 | 6 | 55 | 1 | `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (50, 0); `(net/http.Handler).ServeHTTP` (5, 0); `(context.Context).Deadline` (3, 1) |
| `global:read` | 73 | 32 | 39 | 5 |  |
| `convert:to-error` | 63 | 19 | 27 | 1 |  |
| `dyntype:assert` | 62 | 4 | 29 | 2 |  |
| `json:encode` | 61 | 29 | 43 | 1 |  |
| `scoped:kept` | 57 | 1 | 54 | 1 |  |
| `no-entry:module` | 54 | 21 | 34 | 2 | `GetExtra` (31, 0); `handleSend` (19, 0); `newClientRequest` (17, 0) |
| `recursion:through-format` | 52 | 18 | 26 | 1 | `(*github.com/BurntSushi/toml.parser).bug` (14, 3); `fmt.Errorf` (12, 0); `fmt.Sprintf` (9, 6) |
| `select:statement` | 48 | 0 | 19 | 0 |  |
| `generic:constraint` | 44 | 0 | 44 | 44 |  |
| `json:decode` | 40 | 6 | 27 | 0 |  |
| `goroutine:go` | 38 | 2 | 3 | 0 |  |
| `address-of:other` | 37 | 0 | 0 | 0 | `elements` (12, 0); `claims` (2, 0); `m` (2, 0) |
| `no-entry:other` | 37 | 6 | 16 | 0 | `(*golang.org/x/oauth2.Config).Exchange` (7, 0); `(*golang.org/x/oauth2.Token).Extra` (6, 1); `golang.org/x/oauth2.SetAuthURLParam` (6, 1) |
| `expr:index` | 30 | 7 | 12 | 1 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (9, 2); `map[reflect.Type]bool` (4, 0); `github.com/google/go-cmp/cmp/cmpopts.typesFilter` (2, 0) |
| `convert:multi-value` | 26 | 0 | 9 | 1 |  |
| `stmt:range-other` | 25 | 5 | 13 | 1 | `map[interface{}]struct{}` (9, 3); `map[interface{}]interface{}` (3, 2); `map[float64]string` (2, 0) |
| `convert:unplaced` | 24 | 0 | 0 | 0 |  |
| `dyntype:switch` | 24 | 2 | 9 | 1 |  |
| `format:slice-pack` | 24 | 14 | 18 | 0 |  |
| `json:form` | 21 | 1 | 3 | 0 |  |
| `call:builtin` | 20 | 3 | 5 | 0 | `close` (19, 3); `imag` (1, 0); `real` (1, 0) |
| `func-literal:signature` | 20 | 0 | 20 | 2 |  |
| `generic:type-args` | 20 | 3 | 6 | 0 |  |
| `func-value:made-from` | 17 | 2 | 2 | 1 |  |
| `type:iface-literal` | 16 | 10 | 13 | 3 | `github.com/hashicorp/golang-lru/v2/simplelru.LRUCache[K, V]` (12, 6); `github.com/hashicorp/golang-lru/v2/simplelru.LRUCache[K, struct{}]` (5, 0); `net.Error` (2, 1) |
| `generic:iterator` | 13 | 1 | 7 | 1 |  |
| `global:type` | 12 | 0 | 4 | 0 |  |
| `limit:paths` | 12 | 0 | 1 | 12 |  |
| `call:initialiser-only` | 11 | 7 | 7 | 0 |  |
| `convert:iface-foreign-impl` | 11 | 0 | 0 | 2 |  |
| `stmt:expression` | 11 | 0 | 2 | 0 |  |
| `stmt:goto` | 10 | 4 | 10 | 4 |  |
| `type:uintptr` | 10 | 1 | 4 | 0 | `uintptr` (10, 1); `syscall.Errno` (1, 0) |
| `generic:called` | 9 | 1 | 4 | 0 | `(*github.com/modelcontextprotocol/go-sdk/mcp.ServerRequest[P]).ClientCapabilities` (2, 0); `github.com/modelcontextprotocol/go-sdk/mcp.AddReceivingCustomMethod` (1, 0); `github.com/modelcontextprotocol/go-sdk/mcp.AddSendingCustomMethod` (1, 0) |
| `pointer:to-non-struct` | 9 | 1 | 7 | 1 | `*github.com/google/go-cmp/cmp.pointerReferences` (8, 1); `*uintptr` (1, 0) |
| `func-literal:value` | 8 | 1 | 8 | 0 |  |
| `generic:type-param` | 8 | 1 | 3 | 0 |  |
| `no-entry:impossible` | 8 | 0 | 4 | 1 | `io.Copy` (6, 0); `(*bytes.Buffer).ReadFrom` (1, 0); `io.CopyN` (1, 0) |
| `recover:call` | 8 | 0 | 2 | 1 |  |
| `type:array` | 8 | 7 | 7 | 0 | `arrays: [6][2]float64` (3, 2); `arrays: [3][3]float64` (1, 0); `references, N > 8: [25]reflect.Type` (1, 1) |
| `convert:value` | 7 | 0 | 0 | 0 | `unsafe.Pointer to *string` (3, 0); `uintptr to int` (2, 0); `uintptr to uint64` (1, 0) |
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
| `assign:target` | 1 | 1 | 1 | 0 |  |
| `copy:value-with-state` | 1 | 1 | 1 | 0 |  |
| `dyntype:errors-as` | 1 | 0 | 0 | 0 |  |
| `exit:context` | 1 | 1 | 1 | 0 |  |
| `limit:attempts` | 1 | 0 | 0 | 1 |  |
| `pointer:to-array` | 1 | 0 | 0 | 0 | `numbers: *github.com/google/uuid.UUID` (1, 0) |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion` | 1039 | 452 | 643 | 13 |  |
| `no-entry` | 663 | 188 | 439 | 17 |  |
| `func-value` | 398 | 125 | 192 | 12 |  |
| `error` | 211 | 15 | 27 | 7 |  |
| `iface-method` | 200 | 30 | 70 | 9 |  |
| `convert` | 199 | 32 | 91 | 6 |  |
| `format` | 153 | 67 | 79 | 4 |  |
| `type` | 128 | 51 | 83 | 5 |  |
| `channel` | 121 | 25 | 50 | 1 |  |
| `json` | 111 | 42 | 73 | 1 |  |
| `handover` | 101 | 27 | 41 | 4 |  |
| `generic` | 90 | 6 | 64 | 45 |  |
| `global` | 87 | 32 | 45 | 5 |  |
| `dyntype` | 81 | 6 | 38 | 3 |  |
| `scoped` | 59 | 1 | 58 | 2 |  |
| `stmt` | 49 | 11 | 27 | 5 |  |
| `select` | 48 | 0 | 19 | 0 |  |
| `goroutine` | 38 | 2 | 3 | 0 |  |
| `address-of` | 37 | 0 | 0 | 0 |  |
| `expr` | 36 | 7 | 17 | 1 |  |
| `call` | 31 | 10 | 12 | 0 |  |
| `func-literal` | 30 | 1 | 28 | 2 |  |
| `limit` | 15 | 0 | 1 | 15 |  |
| `pointer` | 10 | 1 | 7 | 1 |  |
| `recover` | 8 | 0 | 2 | 1 |  |
| `defer` | 7 | 1 | 1 | 0 |  |
| `operator` | 3 | 0 | 0 | 0 |  |
| `closure` | 2 | 0 | 2 | 0 |  |
| `contract` | 2 | 0 | 0 | 0 |  |
| `annotation` | 1 | 1 | 1 | 0 |  |
| `assign` | 1 | 1 | 1 | 0 |  |
| `copy` | 1 | 1 | 1 | 0 |  |
| `exit` | 1 | 1 | 1 | 0 |  |

### Greedy order of classes

Get through with nothing fixed: 2896.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 168 | 3064 |
| 2 | `no-entry:std` | 200 | 3264 |
| 3 | `recursion:through-value` | 163 | 3427 |
| 4 | `recursion:through-method` | 109 | 3536 |
| 5 | `func-value:calls-values` | 117 | 3653 |
| 6 | `iface-method:no-contract` | 95 | 3748 |
| 7 | `format:runs-code` | 76 | 3824 |
| 8 | `func-value:no-contract` | 67 | 3891 |
| 9 | `convert:iface-no-contract` | 68 | 3959 |
| 10 | `error:unknown-origin` | 67 | 4026 |
| 11 | `handover:unknown-code` | 53 | 4079 |
| 12 | `global:read` | 49 | 4128 |
| 13 | `recursion:through-format` | 42 | 4170 |
| 14 | `convert:to-error` | 39 | 4209 |
| 15 | `json:encode` | 41 | 4250 |
| 16 | `no-entry:module` | 39 | 4289 |
| 17 | `type:map-key` | 41 | 4330 |
| 18 | `channel:use` | 39 | 4369 |
| 19 | `scoped:kept` | 40 | 4409 |
| 20 | `dyntype:assert` | 38 | 4447 |

### Greedy order of groups

Get through with nothing fixed: 2896.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 452 | 3348 |
| 2 | `no-entry` | 262 | 3610 |
| 3 | `func-value` | 195 | 3805 |
| 4 | `convert` | 125 | 3930 |
| 5 | `iface-method` | 108 | 4038 |
| 6 | `format` | 101 | 4139 |
| 7 | `error` | 93 | 4232 |
| 8 | `type` | 74 | 4306 |
| 9 | `json` | 68 | 4374 |
| 10 | `global` | 64 | 4438 |
| 11 | `handover` | 66 | 4504 |
| 12 | `dyntype` | 65 | 4569 |
| 13 | `channel` | 42 | 4611 |
| 14 | `scoped` | 44 | 4655 |
| 15 | `generic` | 31 | 4686 |
| 16 | `address-of` | 33 | 4719 |
| 17 | `stmt` | 32 | 4751 |
| 18 | `select` | 32 | 4783 |
| 19 | `goroutine` | 32 | 4815 |
| 20 | `expr` | 32 | 4847 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 2907.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 171 | 3078 |
| 2 | `no-entry:std` | 201 | 3279 |
| 3 | `recursion:through-value` | 164 | 3443 |
| 4 | `recursion:through-method` | 109 | 3552 |
| 5 | `func-value:calls-values` | 118 | 3670 |
| 6 | `iface-method:no-contract` | 97 | 3767 |
| 7 | `format:runs-code` | 77 | 3844 |
| 8 | `error:unknown-origin` | 73 | 3917 |
| 9 | `func-value:no-contract` | 77 | 3994 |
| 10 | `convert:iface-no-contract` | 68 | 4062 |
| 11 | `handover:unknown-code` | 56 | 4118 |
| 12 | `global:read` | 52 | 4170 |
| 13 | `type:map-key` | 48 | 4218 |
| 14 | `json:encode` | 42 | 4260 |
| 15 | `recursion:through-format` | 42 | 4302 |
| 16 | `convert:to-error` | 43 | 4345 |
| 17 | `no-entry:module` | 43 | 4388 |
| 18 | `channel:use` | 39 | 4427 |
| 19 | `scoped:kept` | 40 | 4467 |
| 20 | `dyntype:assert` | 39 | 4506 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 2907.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 456 | 3363 |
| 2 | `no-entry` | 255 | 3618 |
| 3 | `func-value` | 198 | 3816 |
| 4 | `convert` | 125 | 3941 |
| 5 | `iface-method` | 107 | 4048 |
| 6 | `format` | 102 | 4150 |
| 7 | `error` | 97 | 4247 |
| 8 | `json` | 91 | 4338 |
| 9 | `type` | 84 | 4422 |
| 10 | `handover` | 67 | 4489 |
| 11 | `global` | 66 | 4555 |
| 12 | `dyntype` | 68 | 4623 |
| 13 | `channel` | 42 | 4665 |
| 14 | `scoped` | 44 | 4709 |
| 15 | `generic` | 35 | 4744 |
| 16 | `select` | 32 | 4776 |
| 17 | `call` | 29 | 4805 |
| 18 | `func-literal` | 27 | 4832 |
| 19 | `goroutine` | 28 | 4860 |
| 20 | `expr` | 27 | 4887 |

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
| `github.com/BurntSushi/toml` | 271 | 146 | 3 | `no-entry:std` (61), `recursion:through-call` (42), `recursion:through-format` (33) |
| `github.com/Masterminds/semver/v3` | 61 | 57 | 0 | `call:initialiser-only` (2), `no-entry:std` (2) |
| `github.com/anmitsu/go-shlex` | 11 | 8 | 0 | `recursion:through-call` (2), `no-entry:std` (1) |
| `github.com/aymanbagabas/go-udiff` | 79 | 66 | 2 | `recursion:through-value` (5), `no-entry:std` (3), `no-entry:module` (2) |
| `github.com/buger/jsonparser` | 137 | 71 | 0 | `recursion:through-value` (62), `convert:value` (4), `func-value:no-contract` (4) |
| `github.com/coder/acp-go-sdk` | 151 | 75 | 1 | `no-entry:std` (21), `convert:to-error` (20), `recursion:through-call` (18) |
| `github.com/coreos/go-oidc/v3` | 59 | 19 | 0 | `no-entry:std` (16), `error:unknown-origin` (12), `no-entry:other` (10) |
| `github.com/dlclark/regexp2` | 300 | 268 | 2 | `global:read` (12), `func-value:no-contract` (10), `no-entry:std` (4) |
| `github.com/dustin/go-humanize` | 36 | 26 | 0 | `no-entry:std` (6), `stmt:range-other` (2), `call:initialiser-only` (1) |
| `github.com/emirpasic/gods` | 739 | 545 | 0 | `recursion:through-call` (45), `recursion:through-value` (44), `format:runs-code` (31) |
| `github.com/fatih/structtag` | 16 | 16 | 0 |  |
| `github.com/felixge/httpsnoop` | 18 | 11 | 0 | `scoped:kept` (3), `format:slice-pack` (2), `recursion:through-value` (2) |
| `github.com/fzipp/gocyclo` | 29 | 16 | 0 | `no-entry:std` (7), `recursion:through-call` (6), `format:runs-code` (2) |
| `github.com/go-openapi/jsonpointer` | 39 | 17 | 0 | `no-entry:std` (15), `recursion:through-call` (12), `recursion:through-value` (5) |
| `github.com/go-sql-driver/mysql` | 192 | 89 | 4 | `recursion:through-method` (61), `no-entry:std` (22), `recursion:through-call` (16) |
| `github.com/golang-jwt/jwt/v5` | 124 | 69 | 1 | `no-entry:std` (22), `func-value:calls-values` (11), `iface-method:no-contract` (9) |
| `github.com/google/go-cmp` | 339 | 199 | 4 | `no-entry:std` (53), `recursion:through-call` (52), `iface-method:no-contract` (40) |
| `github.com/google/jsonschema-go` | 65 | 15 | 2 | `no-entry:std` (31), `recursion:through-call` (23), `expr:index` (10) |
| `github.com/google/shlex` | 10 | 9 | 0 | `copy:value-with-state` (1) |
| `github.com/google/uuid` | 71 | 56 | 0 | `no-entry:std` (6), `global:read` (4), `func-value:no-contract` (2) |
| `github.com/gorilla/websocket` | 132 | 42 | 3 | `recursion:through-call` (38), `no-entry:std` (32), `recursion:through-method` (28) |
| `github.com/hashicorp/go-version` | 53 | 49 | 0 | `call:initialiser-only` (3), `no-entry:std` (1) |
| `github.com/hashicorp/golang-lru/v2` | 77 | 41 | 1 | `func-value:no-contract` (12), `type:iface-literal` (12), `recursion:through-value` (11) |
| `github.com/hashicorp/hcl` | 181 | 127 | 0 | `recursion:through-call` (22), `no-entry:std` (20), `convert:to-error` (15) |
| `github.com/jpillora/backoff` | 5 | 2 | 0 | `no-entry:std` (3) |
| `github.com/kevinburke/ssh_config` | 80 | 50 | 1 | `func-value:calls-values` (9), `channel:use` (6), `global:read` (4) |
| `github.com/kisielk/errcheck` | 48 | 12 | 0 | `no-entry:std` (27), `recursion:through-call` (14), `iface-method:no-contract` (5) |
| `github.com/lucasb-eyer/go-colorful` | 169 | 147 | 1 | `no-entry:std` (8), `type:map-key` (5), `func-value:no-contract` (4) |
| `github.com/magiconair/properties` | 141 | 86 | 0 | `global:read` (17), `no-entry:std` (13), `iface-method:no-contract` (12) |
| `github.com/mitchellh/mapstructure` | 42 | 2 | 1 | `no-entry:std` (33), `recursion:through-call` (23), `iface-method:no-contract` (21) |
| `github.com/modelcontextprotocol/go-sdk` | 955 | 321 | 46 | `recursion:through-call` (220), `recursion:through-method` (146), `no-entry:std` (131) |
| `github.com/pelletier/go-toml` | 322 | 181 | 4 | `no-entry:std` (39), `func-value:calls-values` (36), `recursion:through-call` (33) |
| `github.com/sergi/go-diff` | 63 | 58 | 0 | `no-entry:std` (3), `call:initialiser-only` (1), `stmt:range-form` (1) |

## Corpus modules, each module weighted equally

- functions with a body: 33.0, of which not loaded: 0.0
- get through: 19.9 (60.5%), of which 0.0 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 0.3, with 2.3 statements not entered
- reach what only a declaration of the trust file allows: 0.5
- assume a callee, method, or function type of the module with the weakest contract: 17.7

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry:std` | 5.5 | 2.2 | 4.1 | 0.1 | `reflect.ValueOf` (1.0, 0.0); `(reflect.Value).Type` (0.9, 0.0); `(reflect.Value).Kind` (0.8, 0.0) |
| `recursion:through-call` | 3.5 | 0.9 | 1.6 | 0.1 | `reflect.ValueOf` (0.6, 0.1); `(reflect.Value).Kind` (0.4, 0.0); `(*bufio.Reader).UnreadRune` (0.2, 0.2) |
| `iface-method:no-contract` | 1.6 | 0.2 | 0.4 | 0.1 | `(reflect.Type).Kind` (0.6, 0.1); `(reflect.Type).Elem` (0.5, 0.0); `(reflect.Type).Key` (0.2, 0.0) |
| `recursion:through-value` | 1.4 | 0.9 | 1.1 | 0.0 | `cb` (0.5, 0.4); `c.onEvict` (0.1, 0.1); `apply` (0.1, 0.0) |
| `format:runs-code` | 1.1 | 0.2 | 0.3 | 0.1 |  |
| `recursion:through-method` | 1.1 | 0.4 | 0.5 | 0.0 | `(github.com/go-sql-driver/mysql.Logger).Print` (0.3, 0.2); `(io.Closer).Close` (0.1, 0.0); `(github.com/go-openapi/jsonpointer.JSONSetable).JSONSet` (0.1, 0.0) |
| `error:unknown-origin` | 1.0 | 0.1 | 0.2 | 0.0 | `formatted` (0.8, 0.1); `Error called` (0.2, 0.0); `errors.Is` (0.1, 0.0) |
| `func-value:no-contract` | 1.0 | 0.2 | 0.4 | 0.0 | `func(k K, v V)` (0.1, 0.0); `func() time.Time` (0.1, 0.0); `func(github.com/felixge/httpsnoop.WriteHeaderFunc) github.com/felixge/httpsnoop.WriteHeaderFunc` (0.1, 0.0) |
| `func-value:calls-values` | 0.7 | 0.3 | 0.4 | 0.0 |  |
| `channel:use` | 0.5 | 0.2 | 0.3 | 0.0 | `chan struct{}` (0.2, 0.0); `<-chan struct{}` (0.2, 0.0); `<-chan time.Time` (0.1, 0.0) |
| `global:read` | 0.4 | 0.2 | 0.2 | 0.0 |  |
| `handover:unknown-code` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `type:map-key` | 0.4 | 0.1 | 0.2 | 0.0 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (0.1, 0.0); `map[reflect.Type]*github.com/google/jsonschema-go/jsonschema.Schema` (0.1, 0.0); `map[reflect.Type]bool` (0.1, 0.0) |
| `scoped:kept` | 0.4 | 0.0 | 0.4 | 0.0 |  |
| `convert:to-error` | 0.3 | 0.1 | 0.1 | 0.0 |  |
| `dyntype:assert` | 0.3 | 0.0 | 0.1 | 0.0 |  |
| `json:decode` | 0.3 | 0.1 | 0.2 | 0.0 |  |
| `expr:index` | 0.3 | 0.1 | 0.2 | 0.0 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (0.1, 0.0); `map[*go/ast.Ident]go/types.Object` (0.0, 0.0); `map[float64]string` (0.0, 0.0) |
| `format:slice-pack` | 0.3 | 0.2 | 0.2 | 0.0 |  |
| `convert:iface-no-contract` | 0.2 | 0.1 | 0.1 | 0.0 | `(go/ast.Visitor).Visit` (0.1, 0.0); `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (0.1, 0.0); `(encoding/json/v2.Marshaler).MarshalJSON` (0.0, 0.0) |
| `no-entry:other` | 0.2 | 0.0 | 0.1 | 0.0 | `(*golang.org/x/oauth2.Config).Exchange` (0.1, 0.0); `github.com/go-jose/go-jose/v4.ParseSigned` (0.1, 0.0); `(*golang.org/x/oauth2.Token).Extra` (0.0, 0.0) |
| `json:encode` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `func-literal:value` | 0.2 | 0.0 | 0.2 | 0.0 |  |
| `select:statement` | 0.2 | 0.0 | 0.1 | 0.0 |  |
| `goroutine:go` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `type:iface-literal` | 0.2 | 0.1 | 0.2 | 0.0 | `github.com/hashicorp/golang-lru/v2/simplelru.LRUCache[K, V]` (0.2, 0.1); `github.com/hashicorp/golang-lru/v2/simplelru.LRUCache[K, struct{}]` (0.1, 0.0); `net.Error` (0.0, 0.0) |
| `convert:multi-value` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `recursion:through-format` | 0.2 | 0.1 | 0.1 | 0.0 | `(*github.com/BurntSushi/toml.parser).bug` (0.1, 0.0); `fmt.Errorf` (0.0, 0.0); `(*github.com/pelletier/go-toml.tomlParser).raiseError` (0.0, 0.0) |
| `convert:unplaced` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `call:initialiser-only` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `address-of:other` | 0.1 | 0.0 | 0.0 | 0.0 | `v` (0.0, 0.0); `m` (0.0, 0.0); `elements` (0.0, 0.0) |
| `dyntype:switch` | 0.1 | 0.0 | 0.1 | 0.0 |  |
| `stmt:range-other` | 0.1 | 0.0 | 0.0 | 0.0 | `map[float64]string` (0.1, 0.0); `map[interface{}]struct{}` (0.0, 0.0); `map[reflect.Value]struct{}` (0.0, 0.0) |
| `generic:type-args` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `copy:value-with-state` | 0.1 | 0.1 | 0.1 | 0.0 |  |
| `generic:iterator` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `json:form` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `call:builtin` | 0.1 | 0.0 | 0.0 | 0.0 | `close` (0.1, 0.0); `imag` (0.0, 0.0); `real` (0.0, 0.0) |
| `func-value:made-from` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `no-entry:module` | 0.1 | 0.0 | 0.1 | 0.0 | `GetExtra` (0.0, 0.0); `isASCII` (0.0, 0.0); `handleSend` (0.0, 0.0) |
| `limit:paths` | 0.1 | 0.0 | 0.0 | 0.1 |  |
| `global:type` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `generic:called` | 0.1 | 0.0 | 0.0 | 0.0 | `(*github.com/modelcontextprotocol/go-sdk/mcp.ServerRequest[P]).ClientCapabilities` (0.0, 0.0); `github.com/modelcontextprotocol/go-sdk/mcp.AddReceivingCustomMethod` (0.0, 0.0); `github.com/modelcontextprotocol/go-sdk/mcp.AddSendingCustomMethod` (0.0, 0.0) |
| `convert:iface-foreign-impl` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `func-literal:signature` | 0.1 | 0.0 | 0.1 | 0.0 |  |
| `func-literal:captures` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `generic:constraint` | 0.1 | 0.0 | 0.1 | 0.1 |  |
| `type:unsafe-pointer` | 0.1 | 0.0 | 0.0 | 0.0 | `unsafe.Pointer` (0.1, 0.0) |
| `convert:value` | 0.0 | 0.0 | 0.0 | 0.0 | `unsafe.Pointer to *string` (0.0, 0.0); `uintptr to int` (0.0, 0.0); `unsafe.Pointer to *reflect.SliceHeader` (0.0, 0.0) |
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
| `operator:nil-compare` | 0.0 | 0.0 | 0.0 | 0.0 | `<-chan struct{}` (0.0, 0.0); `chan struct{}` (0.0, 0.0) |
| `assign:target` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `limit:attempts` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `generic:as-value` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `handover:footprint` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `annotation:unreadable` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `dyntype:errors-as` | 0.0 | 0.0 | 0.0 | 0.0 |  |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry` | 5.7 | 2.3 | 4.3 | 0.1 |  |
| `recursion` | 5.5 | 2.5 | 3.3 | 0.1 |  |
| `func-value` | 1.7 | 0.6 | 0.9 | 0.1 |  |
| `iface-method` | 1.6 | 0.2 | 0.4 | 0.1 |  |
| `format` | 1.3 | 0.4 | 0.5 | 0.1 |  |
| `error` | 1.0 | 0.2 | 0.3 | 0.0 |  |
| `convert` | 0.9 | 0.2 | 0.3 | 0.0 |  |
| `type` | 0.7 | 0.3 | 0.5 | 0.0 |  |
| `json` | 0.6 | 0.2 | 0.3 | 0.0 |  |
| `channel` | 0.5 | 0.2 | 0.3 | 0.0 |  |
| `global` | 0.5 | 0.2 | 0.3 | 0.0 |  |
| `dyntype` | 0.4 | 0.0 | 0.2 | 0.0 |  |
| `handover` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `scoped` | 0.4 | 0.0 | 0.4 | 0.0 |  |
| `generic` | 0.3 | 0.0 | 0.1 | 0.1 |  |
| `expr` | 0.3 | 0.1 | 0.2 | 0.0 |  |
| `func-literal` | 0.3 | 0.0 | 0.3 | 0.0 |  |
| `call` | 0.3 | 0.1 | 0.1 | 0.0 |  |
| `stmt` | 0.2 | 0.0 | 0.1 | 0.0 |  |
| `select` | 0.2 | 0.0 | 0.1 | 0.0 |  |
| `goroutine` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `address-of` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `copy` | 0.1 | 0.1 | 0.1 | 0.0 |  |
| `limit` | 0.1 | 0.0 | 0.0 | 0.1 |  |
| `pointer` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `recover` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `defer` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `closure` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `contract` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `exit` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `operator` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `assign` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `annotation` | 0.0 | 0.0 | 0.0 | 0.0 |  |

### Greedy order of classes

Get through with nothing fixed: 19.9.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 2.2 | 22.1 |
| 2 | `recursion:through-call` | 1.4 | 23.5 |
| 3 | `recursion:through-value` | 1.0 | 24.5 |
| 4 | `iface-method:no-contract` | 0.6 | 25.1 |
| 5 | `format:runs-code` | 0.6 | 25.7 |
| 6 | `recursion:through-method` | 0.6 | 26.3 |
| 7 | `func-value:calls-values` | 0.4 | 26.7 |
| 8 | `func-value:no-contract` | 0.4 | 27.2 |
| 9 | `error:unknown-origin` | 0.4 | 27.6 |
| 10 | `global:read` | 0.3 | 27.8 |
| 11 | `scoped:kept` | 0.3 | 28.1 |
| 12 | `format:slice-pack` | 0.2 | 28.3 |
| 13 | `channel:use` | 0.2 | 28.6 |
| 14 | `convert:iface-no-contract` | 0.2 | 28.8 |
| 15 | `handover:unknown-code` | 0.2 | 29.0 |
| 16 | `dyntype:assert` | 0.2 | 29.1 |
| 17 | `convert:to-error` | 0.2 | 29.3 |
| 18 | `type:iface-literal` | 0.2 | 29.5 |
| 19 | `no-entry:other` | 0.2 | 29.6 |
| 20 | `json:encode` | 0.2 | 29.8 |

### Greedy order of groups

Get through with nothing fixed: 19.9.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2.5 | 22.4 |
| 2 | `no-entry` | 2.8 | 25.2 |
| 3 | `func-value` | 0.9 | 26.2 |
| 4 | `iface-method` | 0.7 | 26.9 |
| 5 | `format` | 0.8 | 27.7 |
| 6 | `error` | 0.5 | 28.2 |
| 7 | `convert` | 0.5 | 28.8 |
| 8 | `type` | 0.4 | 29.1 |
| 9 | `global` | 0.4 | 29.5 |
| 10 | `json` | 0.4 | 29.9 |
| 11 | `scoped` | 0.3 | 30.1 |
| 12 | `func-literal` | 0.3 | 30.4 |
| 13 | `handover` | 0.3 | 30.7 |
| 14 | `dyntype` | 0.4 | 31.0 |
| 15 | `expr` | 0.2 | 31.3 |
| 16 | `channel` | 0.2 | 31.5 |
| 17 | `call` | 0.2 | 31.7 |
| 18 | `generic` | 0.2 | 31.9 |
| 19 | `stmt` | 0.2 | 32.0 |
| 20 | `address-of` | 0.1 | 32.2 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 20.0.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 2.2 | 22.2 |
| 2 | `recursion:through-call` | 1.4 | 23.6 |
| 3 | `recursion:through-value` | 1.0 | 24.5 |
| 4 | `iface-method:no-contract` | 0.6 | 25.2 |
| 5 | `format:runs-code` | 0.6 | 25.8 |
| 6 | `recursion:through-method` | 0.6 | 26.3 |
| 7 | `func-value:calls-values` | 0.4 | 26.8 |
| 8 | `error:unknown-origin` | 0.5 | 27.2 |
| 9 | `func-value:no-contract` | 0.5 | 27.7 |
| 10 | `global:read` | 0.3 | 28.0 |
| 11 | `scoped:kept` | 0.3 | 28.3 |
| 12 | `format:slice-pack` | 0.2 | 28.5 |
| 13 | `channel:use` | 0.2 | 28.7 |
| 14 | `handover:unknown-code` | 0.2 | 28.9 |
| 15 | `convert:iface-no-contract` | 0.2 | 29.2 |
| 16 | `type:map-key` | 0.2 | 29.4 |
| 17 | `expr:index` | 0.2 | 29.5 |
| 18 | `json:decode` | 0.2 | 29.7 |
| 19 | `convert:to-error` | 0.2 | 29.9 |
| 20 | `dyntype:assert` | 0.2 | 30.1 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 20.0.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2.5 | 22.5 |
| 2 | `no-entry` | 2.8 | 25.2 |
| 3 | `func-value` | 0.9 | 26.2 |
| 4 | `iface-method` | 0.7 | 26.9 |
| 5 | `format` | 0.8 | 27.7 |
| 6 | `error` | 0.5 | 28.2 |
| 7 | `convert` | 0.5 | 28.8 |
| 8 | `type` | 0.5 | 29.2 |
| 9 | `json` | 0.4 | 29.7 |
| 10 | `global` | 0.4 | 30.0 |
| 11 | `scoped` | 0.3 | 30.3 |
| 12 | `func-literal` | 0.3 | 30.6 |
| 13 | `handover` | 0.3 | 30.9 |
| 14 | `dyntype` | 0.4 | 31.2 |
| 15 | `channel` | 0.2 | 31.5 |
| 16 | `expr` | 0.2 | 31.7 |
| 17 | `call` | 0.2 | 31.9 |
| 18 | `generic` | 0.2 | 32.1 |
| 19 | `select` | 0.1 | 32.2 |
| 20 | `goroutine` | 0.1 | 32.4 |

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
| `sort.Stable` | `no-entry:std` | 0.1 | 0.1 |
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

- functions with a body: 18493, of which not loaded: 2265
- get through: 8115 (43.9%), of which 14 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 253, with 2718 statements not entered
- reach what only a declaration of the trust file allows: 192
- assume a callee, method, or function type of the module with the weakest contract: 10158

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion:through-call` | 3368 | 1337 | 2146 | 70 | `(*sync.Pool).Get` (186, 42); `(*sync.Pool).Put` (178, 88); `(*sync.Once).Do` (149, 49) |
| `recursion:through-method` | 2331 | 830 | 1302 | 55 | `(io.Writer).Write` (190, 64); `(go/ast.Node).Pos` (143, 30); `(io.Reader).Read` (111, 53) |
| `package:not-loaded` | 2265 | 0 | 2265 | 2265 |  |
| `func-value:calls-values` | 961 | 251 | 418 | 29 |  |
| `recursion:through-value` | 866 | 315 | 479 | 14 | `fn` (101, 30); `f` (94, 39); `cb` (62, 57) |
| `no-entry:std` | 666 | 188 | 440 | 15 | `reflect.ValueOf` (90, 0); `(reflect.Value).Type` (85, 0); `(reflect.Value).Kind` (69, 1) |
| `func-value:no-contract` | 597 | 145 | 268 | 24 | `func()` (71, 8); `encoding/json/v2.marshaler` (18, 0); `encoding/json/v2.unmarshaler` (17, 0) |
| `dyntype:assert` | 425 | 44 | 199 | 14 |  |
| `error:unknown-origin` | 417 | 41 | 61 | 17 | `formatted` (268, 16); `Error called` (101, 22); `errors.Is` (48, 0) |
| `type:uintptr` | 411 | 89 | 289 | 11 | `uintptr` (188, 39); `reflect.flag` (135, 36); `syscall.Errno` (118, 10) |
| `convert:to-error` | 342 | 50 | 98 | 9 |  |
| `recursion:through-format` | 322 | 69 | 137 | 9 | `fmt.Errorf` (122, 17); `fmt.Sprintf` (57, 13); `fmt.Fprintf` (39, 3) |
| `global:read` | 306 | 88 | 178 | 17 |  |
| `channel:use` | 280 | 41 | 115 | 6 | `<-chan struct{}` (104, 3); `chan struct{}` (97, 4); `<-chan time.Time` (32, 1) |
| `type:map-key` | 249 | 71 | 156 | 4 | `map[interface{}]struct{}` (16, 11); `map[interface{}]interface{}` (13, 11); `map[*github.com/spachava753/laas/cmd/vegocensus.fn]float64` (9, 3) |
| `handover:unknown-code` | 219 | 48 | 74 | 9 |  |
| `type:unsafe-pointer` | 219 | 16 | 116 | 8 | `unsafe.Pointer` (219, 16) |
| `convert:iface-no-contract` | 210 | 29 | 105 | 3 | `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (50, 0); `(text/template/parse.Node).Position` (22, 15); `(go/types.Object).Exported` (21, 1) |
| `iface-method:no-contract` | 204 | 35 | 74 | 9 | `(reflect.Type).Kind` (72, 9); `(reflect.Type).Elem` (57, 0); `(reflect.Type).Field` (18, 0) |
| `convert:value` | 184 | 0 | 0 | 6 | `uintptr to int` (22, 0); `unsafe.Pointer to *internal/unsafeheader.Slice` (17, 0); `unsafe.Pointer to *reflect.structType` (15, 0) |
| `dyntype:switch` | 165 | 24 | 79 | 4 |  |
| `format:runs-code` | 163 | 63 | 71 | 5 |  |
| `generic:called` | 138 | 40 | 69 | 4 | `reflect.TypeAssert` (13, 0); `(*sync/atomic.Pointer[T]).Store` (12, 5); `encoding/json/internal/jsonwire.NewInvalidCharacterError` (11, 0) |
| `expr:index` | 132 | 10 | 29 | 4 | `[128]byte` (9, 0); `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (9, 2); `map[reflect.Type]bool` (8, 0) |
| `type:array-in-struct` | 126 | 61 | 108 | 4 | `numbers: *image/jpeg.decoder` (30, 12); `numbers: *compress/flate.huffmanEncoder` (26, 14); `numbers: *image/jpeg.encoder` (12, 8) |
| `select:statement` | 116 | 4 | 37 | 3 |  |
| `generic:constraint` | 104 | 0 | 104 | 104 |  |
| `call:builtin` | 100 | 18 | 22 | 1 | `close` (41, 5); `imag` (30, 0); `real` (29, 0) |
| `scoped:kept` | 98 | 2 | 87 | 13 |  |
| `recursion:through-trusted` | 94 | 27 | 49 | 6 |  |
| `global:followed-code` | 93 | 0 | 19 | 1 |  |
| `generic:type-args` | 92 | 16 | 38 | 1 |  |
| `goroutine:go` | 92 | 4 | 7 | 2 |  |
| `no-entry:module` | 90 | 30 | 51 | 3 | `GetExtra` (31, 0); `handleSend` (19, 0); `newClientRequest` (17, 0) |
| `type:array` | 79 | 21 | 31 | 0 | `numbers: [1]uintptr` (6, 0); `numbers: [50]uintptr` (6, 0); `structs: [16]unicode/utf8.acceptRange` (6, 4) |
| `error:sentinel` | 75 | 15 | 33 | 3 |  |
| `format:slice-pack` | 68 | 27 | 54 | 0 |  |
| `json:encode` | 68 | 31 | 49 | 1 |  |
| `type:complex` | 56 | 10 | 40 | 4 | `complex128` (56, 10); `complex64` (1, 0) |
| `convert:multi-value` | 54 | 1 | 15 | 2 |  |
| `stmt:range-other` | 52 | 5 | 19 | 1 | `map[interface{}]struct{}` (9, 3); `map[*crypto/x509.policyGraphNode]bool` (3, 0); `map[interface{}]interface{}` (3, 2) |
| `recover:call` | 51 | 7 | 18 | 2 |  |
| `contract:unusable` | 49 | 8 | 18 | 6 |  |
| `pointer:to-non-struct` | 47 | 5 | 18 | 3 | `*unsafe.Pointer` (15, 2); `*uintptr` (11, 0); `*github.com/google/go-cmp/cmp.pointerReferences` (8, 1) |
| `json:decode` | 46 | 11 | 33 | 0 |  |
| `limit:paths` | 46 | 0 | 3 | 46 |  |
| `no-entry:other` | 46 | 6 | 20 | 0 | `(*golang.org/x/oauth2.Config).Exchange` (7, 0); `(*golang.org/x/oauth2.Token).Extra` (6, 1); `golang.org/x/oauth2.SetAuthURLParam` (6, 1) |
| `func-literal:signature` | 45 | 0 | 45 | 3 |  |
| `convert:unplaced` | 44 | 0 | 0 | 0 |  |
| `stmt:goto` | 44 | 8 | 23 | 15 |  |
| `generic:iterator` | 43 | 11 | 18 | 2 |  |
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
| `scoped:hidden` | 12 | 3 | 12 | 1 |  |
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
| `generic:method-call` | 7 | 1 | 2 | 0 |  |
| `closure:recursive` | 5 | 0 | 5 | 0 |  |
| `iface-method:no-contract-other` | 5 | 0 | 2 | 0 | `(golang.org/x/oauth2.TokenSource).Token` (4, 0); `(github.com/go-jose/go-jose/v4.Signer).Sign` (1, 0) |
| `convert:iface-optional` | 4 | 0 | 0 | 1 |  |
| `dyntype:errors-as` | 4 | 0 | 1 | 0 |  |
| `assign:target` | 3 | 1 | 1 | 0 |  |
| `func-literal:captures` | 3 | 0 | 1 | 0 |  |
| `handover:sort` | 3 | 0 | 0 | 0 |  |
| `limit:attempts` | 3 | 0 | 0 | 3 |  |
| `order:unordered-write` | 3 | 1 | 1 | 1 |  |
| `address-of:element` | 2 | 0 | 0 | 0 | `newIndirect.children[ni]` (1, 0); `newIndirect.children[oi]` (1, 0); `parent.children[(hash >> hashShift) & nChildrenMask]` (1, 0) |
| `address-of:field` | 2 | 0 | 0 | 0 | `i.dead` (2, 0); `i.mu` (2, 0); `parent.mu` (1, 0) |
| `generic:as-value` | 2 | 0 | 0 | 0 |  |
| `handover:footprint` | 2 | 0 | 0 | 0 |  |
| `limit:formula` | 2 | 0 | 0 | 2 |  |
| `operator:pointer` | 2 | 1 | 2 | 0 |  |
| `call:form` | 1 | 0 | 0 | 0 |  |
| `handover:apart` | 1 | 0 | 0 | 0 |  |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion` | 5433 | 3061 | 4113 | 87 |  |
| `package` | 2265 | 0 | 2265 | 2265 |  |
| `func-value` | 1491 | 419 | 705 | 45 |  |
| `type` | 1004 | 303 | 763 | 22 |  |
| `convert` | 861 | 95 | 238 | 31 |  |
| `no-entry` | 774 | 228 | 515 | 18 |  |
| `dyntype` | 548 | 70 | 279 | 17 |  |
| `error` | 484 | 56 | 94 | 19 |  |
| `global` | 423 | 94 | 213 | 18 |  |
| `generic` | 383 | 71 | 238 | 111 |  |
| `channel` | 280 | 41 | 115 | 6 |  |
| `format` | 231 | 90 | 125 | 5 |  |
| `handover` | 225 | 48 | 74 | 9 |  |
| `iface-method` | 217 | 38 | 84 | 9 |  |
| `stmt` | 142 | 17 | 57 | 17 |  |
| `expr` | 138 | 10 | 34 | 4 |  |
| `json` | 133 | 55 | 93 | 1 |  |
| `scoped` | 130 | 5 | 125 | 16 |  |
| `call` | 116 | 25 | 29 | 1 |  |
| `select` | 116 | 4 | 37 | 3 |  |
| `goroutine` | 92 | 4 | 7 | 2 |  |
| `pointer` | 81 | 12 | 35 | 3 |  |
| `limit` | 68 | 0 | 10 | 68 |  |
| `func-literal` | 57 | 1 | 54 | 3 |  |
| `recover` | 51 | 7 | 18 | 2 |  |
| `contract` | 49 | 8 | 18 | 6 |  |
| `address-of` | 43 | 0 | 0 | 0 |  |
| `annotation` | 19 | 3 | 3 | 14 |  |
| `defer` | 18 | 2 | 3 | 1 |  |
| `operator` | 11 | 1 | 2 | 0 |  |
| `exit` | 8 | 1 | 1 | 0 |  |
| `copy` | 7 | 3 | 7 | 0 |  |
| `closure` | 5 | 0 | 5 | 0 |  |
| `assign` | 3 | 1 | 1 | 0 |  |
| `order` | 3 | 1 | 1 | 1 |  |

### Greedy order of classes

Get through with nothing fixed: 8115.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1337 | 9452 |
| 2 | `recursion:through-method` | 1073 | 10525 |
| 3 | `func-value:calls-values` | 453 | 10978 |
| 4 | `recursion:through-value` | 472 | 11450 |
| 5 | `func-value:no-contract` | 258 | 11708 |
| 6 | `no-entry:std` | 257 | 11965 |
| 7 | `recursion:through-format` | 171 | 12136 |
| 8 | `dyntype:assert` | 175 | 12311 |
| 9 | `convert:to-error` | 170 | 12481 |
| 10 | `type:uintptr` | 202 | 12683 |
| 11 | `global:read` | 179 | 12862 |
| 12 | `error:unknown-origin` | 180 | 13042 |
| 13 | `convert:iface-no-contract` | 155 | 13197 |
| 14 | `iface-method:no-contract` | 124 | 13321 |
| 15 | `handover:unknown-code` | 124 | 13445 |
| 16 | `type:map-key` | 115 | 13560 |
| 17 | `format:runs-code` | 113 | 13673 |
| 18 | `dyntype:switch` | 109 | 13782 |
| 19 | `generic:called` | 93 | 13875 |
| 20 | `type:array-in-struct` | 82 | 13957 |

### Greedy order of groups

Get through with nothing fixed: 8115.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 3061 | 11176 |
| 2 | `func-value` | 790 | 11966 |
| 3 | `type` | 431 | 12397 |
| 4 | `convert` | 575 | 12972 |
| 5 | `no-entry` | 361 | 13333 |
| 6 | `dyntype` | 319 | 13652 |
| 7 | `global` | 290 | 13942 |
| 8 | `error` | 276 | 14218 |
| 9 | `generic` | 219 | 14437 |
| 10 | `format` | 167 | 14604 |
| 11 | `iface-method` | 175 | 14779 |
| 12 | `handover` | 159 | 14938 |
| 13 | `json` | 96 | 15034 |
| 14 | `expr` | 96 | 15130 |
| 15 | `call` | 90 | 15220 |
| 16 | `channel` | 92 | 15312 |
| 17 | `stmt` | 102 | 15414 |
| 18 | `scoped` | 91 | 15505 |
| 19 | `select` | 75 | 15580 |
| 20 | `goroutine` | 80 | 15660 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 8126.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1340 | 9466 |
| 2 | `recursion:through-method` | 1074 | 10540 |
| 3 | `func-value:calls-values` | 454 | 10994 |
| 4 | `recursion:through-value` | 473 | 11467 |
| 5 | `func-value:no-contract` | 258 | 11725 |
| 6 | `no-entry:std` | 262 | 11987 |
| 7 | `recursion:through-format` | 171 | 12158 |
| 8 | `dyntype:assert` | 175 | 12333 |
| 9 | `error:unknown-origin` | 183 | 12516 |
| 10 | `convert:to-error` | 179 | 12695 |
| 11 | `type:uintptr` | 203 | 12898 |
| 12 | `global:read` | 188 | 13086 |
| 13 | `convert:iface-no-contract` | 155 | 13241 |
| 14 | `type:map-key` | 128 | 13369 |
| 15 | `iface-method:no-contract` | 130 | 13499 |
| 16 | `handover:unknown-code` | 130 | 13629 |
| 17 | `format:runs-code` | 116 | 13745 |
| 18 | `dyntype:switch` | 110 | 13855 |
| 19 | `generic:called` | 94 | 13949 |
| 20 | `type:array-in-struct` | 82 | 14031 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 8126.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 3066 | 11192 |
| 2 | `func-value` | 793 | 11985 |
| 3 | `type` | 444 | 12429 |
| 4 | `convert` | 576 | 13005 |
| 5 | `no-entry` | 355 | 13360 |
| 6 | `dyntype` | 321 | 13681 |
| 7 | `global` | 292 | 13973 |
| 8 | `error` | 284 | 14257 |
| 9 | `generic` | 222 | 14479 |
| 10 | `format` | 169 | 14648 |
| 11 | `iface-method` | 173 | 14821 |
| 12 | `handover` | 164 | 14985 |
| 13 | `json` | 124 | 15109 |
| 14 | `expr` | 100 | 15209 |
| 15 | `call` | 91 | 15300 |
| 16 | `channel` | 95 | 15395 |
| 17 | `scoped` | 91 | 15486 |
| 18 | `select` | 77 | 15563 |
| 19 | `pointer` | 74 | 15637 |
| 20 | `goroutine` | 66 | 15703 |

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
| `global:unreliable` | 30 | 12 |  |
| `handover:apart-unproved` | 1 | 1 |  |

### Panics of the verifier (limit:internal)

- `compress/flate.(*fastEncL1).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x136c1b0?, 0x3d51120b800}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL2).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x136c1b0?, 0x3d5112363c0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL3).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x136c1b0?, 0x3d51123efc0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL4).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x136c1b0?, 0x3d51124fe00}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL5).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x136c1b0?, 0x3d511263080}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL6).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x136c1b0?, 0x3d51127dc80}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `crypto/tls.(*permanentError).Unwrap`: internal error: e.err at /home/spachava/.local/share/mise/installs/go/1.27.3/src/crypto/tls/conn.go:192:52 is checked as a conversion to error, which the list of conversions does not have there; at (*fnVerifier).evalConverted < (*fnVerifier).evalAs < (*fnVerifier).returnStmt < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).verify
- `os.Getwd`: runtime error: slice bounds out of range [60:59]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/coder/acp-go-sdk/example/gemini.main`: runtime error: slice bounds out of range [990:989]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/modelcontextprotocol/go-sdk/mcp.(*streamableServerConn).Write`: runtime error: slice bounds out of range [:-1]; at (*fnVerifier).rangeStmt.func8() < (*fnVerifier).unsupported < (*fnVerifier).branch < (*fnVerifier).appendTo < (*fnVerifier).assign < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt

## All corpora, each module weighted equally

- functions with a body: 36.0, of which not loaded: 1.1
- get through: 21.2 (58.8%), of which 0.0 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 0.3, with 2.5 statements not entered
- reach what only a declaration of the trust file allows: 0.5
- assume a callee, method, or function type of the module with the weakest contract: 18.5

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry:std` | 5.6 | 2.2 | 4.1 | 0.1 | `reflect.ValueOf` (1.0, 0.0); `(reflect.Value).Type` (0.9, 0.0); `(reflect.Value).Kind` (0.8, 0.0) |
| `recursion:through-call` | 3.8 | 1.1 | 1.8 | 0.1 | `reflect.ValueOf` (0.6, 0.1); `(reflect.Value).Kind` (0.4, 0.0); `(*bufio.Reader).UnreadRune` (0.2, 0.2) |
| `iface-method:no-contract` | 1.6 | 0.2 | 0.4 | 0.1 | `(reflect.Type).Kind` (0.6, 0.1); `(reflect.Type).Elem` (0.5, 0.0); `(reflect.Type).Key` (0.2, 0.0) |
| `recursion:through-value` | 1.5 | 0.9 | 1.1 | 0.0 | `cb` (0.5, 0.4); `c.onEvict` (0.1, 0.1); `fn` (0.1, 0.0) |
| `recursion:through-method` | 1.2 | 0.4 | 0.7 | 0.1 | `(github.com/go-sql-driver/mysql.Logger).Print` (0.3, 0.2); `(io.Closer).Close` (0.1, 0.0); `(io.Writer).Write` (0.1, 0.0) |
| `format:runs-code` | 1.1 | 0.2 | 0.3 | 0.1 |  |
| `error:unknown-origin` | 1.1 | 0.1 | 0.3 | 0.0 | `formatted` (0.8, 0.1); `Error called` (0.2, 0.0); `errors.Is` (0.1, 0.0) |
| `package:not-loaded` | 1.1 | 0.0 | 1.1 | 1.1 |  |
| `func-value:no-contract` | 1.0 | 0.2 | 0.4 | 0.0 | `func(k K, v V)` (0.1, 0.0); `func() time.Time` (0.1, 0.0); `func(github.com/felixge/httpsnoop.WriteHeaderFunc) github.com/felixge/httpsnoop.WriteHeaderFunc` (0.1, 0.0) |
| `func-value:calls-values` | 0.8 | 0.3 | 0.5 | 0.0 |  |
| `channel:use` | 0.6 | 0.2 | 0.3 | 0.0 | `chan struct{}` (0.2, 0.0); `<-chan struct{}` (0.2, 0.0); `<-chan time.Time` (0.1, 0.0) |
| `global:read` | 0.4 | 0.2 | 0.3 | 0.0 |  |
| `handover:unknown-code` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `type:map-key` | 0.4 | 0.1 | 0.3 | 0.0 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (0.1, 0.0); `map[reflect.Type]*github.com/google/jsonschema-go/jsonschema.Schema` (0.1, 0.0); `map[reflect.Type]bool` (0.1, 0.0) |
| `scoped:kept` | 0.4 | 0.0 | 0.4 | 0.0 |  |
| `dyntype:assert` | 0.3 | 0.0 | 0.1 | 0.0 |  |
| `convert:to-error` | 0.3 | 0.1 | 0.1 | 0.0 |  |
| `expr:index` | 0.3 | 0.1 | 0.2 | 0.0 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (0.1, 0.0); `map[*go/ast.Ident]go/types.Object` (0.0, 0.0); `map[float64]string` (0.0, 0.0) |
| `json:decode` | 0.3 | 0.1 | 0.2 | 0.0 |  |
| `format:slice-pack` | 0.3 | 0.2 | 0.2 | 0.0 |  |
| `convert:iface-no-contract` | 0.2 | 0.1 | 0.1 | 0.0 | `(go/ast.Visitor).Visit` (0.1, 0.0); `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (0.1, 0.0); `(encoding/json/v2.Marshaler).MarshalJSON` (0.0, 0.0) |
| `no-entry:other` | 0.2 | 0.0 | 0.1 | 0.0 | `(*golang.org/x/oauth2.Config).Exchange` (0.1, 0.0); `github.com/go-jose/go-jose/v4.ParseSigned` (0.1, 0.0); `(*golang.org/x/oauth2.Token).Extra` (0.0, 0.0) |
| `json:encode` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `recursion:through-format` | 0.2 | 0.1 | 0.1 | 0.0 | `(*github.com/BurntSushi/toml.parser).bug` (0.1, 0.0); `fmt.Errorf` (0.1, 0.0); `fmt.Sprintf` (0.0, 0.0) |
| `func-literal:value` | 0.2 | 0.0 | 0.2 | 0.0 |  |
| `select:statement` | 0.2 | 0.0 | 0.1 | 0.0 |  |
| `goroutine:go` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `convert:multi-value` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `type:iface-literal` | 0.2 | 0.1 | 0.2 | 0.0 | `github.com/hashicorp/golang-lru/v2/simplelru.LRUCache[K, V]` (0.2, 0.1); `github.com/hashicorp/golang-lru/v2/simplelru.LRUCache[K, struct{}]` (0.1, 0.0); `net.Error` (0.0, 0.0) |
| `convert:unplaced` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `call:initialiser-only` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `dyntype:switch` | 0.2 | 0.0 | 0.1 | 0.0 |  |
| `address-of:other` | 0.1 | 0.0 | 0.0 | 0.0 | `v` (0.0, 0.0); `m` (0.0, 0.0); `elements` (0.0, 0.0) |
| `stmt:range-other` | 0.1 | 0.0 | 0.0 | 0.0 | `map[float64]string` (0.1, 0.0); `map[interface{}]struct{}` (0.0, 0.0); `map[reflect.Value]struct{}` (0.0, 0.0) |
| `generic:type-args` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `generic:iterator` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `json:form` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `call:builtin` | 0.1 | 0.0 | 0.0 | 0.0 | `close` (0.1, 0.0); `imag` (0.0, 0.0); `real` (0.0, 0.0) |
| `copy:value-with-state` | 0.1 | 0.1 | 0.1 | 0.0 |  |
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
| `convert:value` | 0.1 | 0.0 | 0.0 | 0.0 | `unsafe.Pointer to *string` (0.0, 0.0); `uintptr to int` (0.0, 0.0); `unsafe.Pointer to *reflect.SliceHeader` (0.0, 0.0) |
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
| `global:followed-code` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `limit:internal` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `iface-method:form` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `handover:sort` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `handover:apart` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `operator:nil-compare` | 0.0 | 0.0 | 0.0 | 0.0 | `<-chan struct{}` (0.0, 0.0); `chan struct{}` (0.0, 0.0); `*crypto/mldsa.PrivateKey` (0.0, 0.0) |
| `assign:target` | 0.0 | 0.0 | 0.0 | 0.0 |  |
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
| `order:unordered-write` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `address-of:element` | 0.0 | 0.0 | 0.0 | 0.0 | `newIndirect.children[ni]` (0.0, 0.0); `newIndirect.children[oi]` (0.0, 0.0); `parent.children[(hash >> hashShift) & nChildrenMask]` (0.0, 0.0) |
| `address-of:field` | 0.0 | 0.0 | 0.0 | 0.0 | `i.dead` (0.0, 0.0); `i.mu` (0.0, 0.0); `parent.mu` (0.0, 0.0) |
| `limit:formula` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `operator:pointer` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `call:form` | 0.0 | 0.0 | 0.0 | 0.0 |  |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion` | 6.0 | 2.7 | 3.7 | 0.1 |  |
| `no-entry` | 5.8 | 2.3 | 4.3 | 0.1 |  |
| `func-value` | 1.8 | 0.6 | 0.9 | 0.1 |  |
| `iface-method` | 1.6 | 0.2 | 0.4 | 0.1 |  |
| `format` | 1.3 | 0.4 | 0.5 | 0.1 |  |
| `error` | 1.1 | 0.2 | 0.3 | 0.0 |  |
| `package` | 1.1 | 0.0 | 1.1 | 1.1 |  |
| `convert` | 0.9 | 0.2 | 0.3 | 0.0 |  |
| `type` | 0.8 | 0.3 | 0.6 | 0.0 |  |
| `json` | 0.6 | 0.2 | 0.3 | 0.0 |  |
| `channel` | 0.6 | 0.2 | 0.3 | 0.0 |  |
| `global` | 0.5 | 0.2 | 0.3 | 0.0 |  |
| `dyntype` | 0.5 | 0.0 | 0.2 | 0.0 |  |
| `handover` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `scoped` | 0.4 | 0.0 | 0.4 | 0.0 |  |
| `generic` | 0.4 | 0.0 | 0.1 | 0.1 |  |
| `expr` | 0.3 | 0.1 | 0.2 | 0.0 |  |
| `func-literal` | 0.3 | 0.0 | 0.3 | 0.0 |  |
| `call` | 0.3 | 0.1 | 0.1 | 0.0 |  |
| `stmt` | 0.2 | 0.0 | 0.1 | 0.0 |  |
| `select` | 0.2 | 0.0 | 0.1 | 0.0 |  |
| `goroutine` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `address-of` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `copy` | 0.1 | 0.1 | 0.1 | 0.0 |  |
| `limit` | 0.1 | 0.0 | 0.0 | 0.1 |  |
| `pointer` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `recover` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `defer` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `contract` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `closure` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `exit` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `operator` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `assign` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `annotation` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `order` | 0.0 | 0.0 | 0.0 | 0.0 |  |

### Greedy order of classes

Get through with nothing fixed: 21.2.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 2.2 | 23.4 |
| 2 | `recursion:through-call` | 1.5 | 24.9 |
| 3 | `recursion:through-value` | 1.0 | 25.9 |
| 4 | `recursion:through-method` | 0.7 | 26.5 |
| 5 | `iface-method:no-contract` | 0.7 | 27.2 |
| 6 | `format:runs-code` | 0.6 | 27.8 |
| 7 | `func-value:calls-values` | 0.5 | 28.3 |
| 8 | `func-value:no-contract` | 0.5 | 28.7 |
| 9 | `error:unknown-origin` | 0.4 | 29.2 |
| 10 | `global:read` | 0.3 | 29.4 |
| 11 | `scoped:kept` | 0.3 | 29.7 |
| 12 | `format:slice-pack` | 0.2 | 29.9 |
| 13 | `channel:use` | 0.2 | 30.2 |
| 14 | `convert:iface-no-contract` | 0.2 | 30.4 |
| 15 | `handover:unknown-code` | 0.2 | 30.6 |
| 16 | `dyntype:assert` | 0.2 | 30.8 |
| 17 | `convert:to-error` | 0.2 | 31.0 |
| 18 | `recursion:through-format` | 0.2 | 31.2 |
| 19 | `type:iface-literal` | 0.2 | 31.3 |
| 20 | `no-entry:other` | 0.2 | 31.5 |

### Greedy order of groups

Get through with nothing fixed: 21.2.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2.7 | 23.9 |
| 2 | `no-entry` | 2.8 | 26.7 |
| 3 | `func-value` | 1.0 | 27.7 |
| 4 | `iface-method` | 0.7 | 28.5 |
| 5 | `format` | 0.8 | 29.3 |
| 6 | `error` | 0.6 | 29.8 |
| 7 | `convert` | 0.6 | 30.4 |
| 8 | `type` | 0.5 | 30.9 |
| 9 | `global` | 0.4 | 31.2 |
| 10 | `json` | 0.4 | 31.6 |
| 11 | `scoped` | 0.3 | 31.9 |
| 12 | `func-literal` | 0.3 | 32.2 |
| 13 | `handover` | 0.3 | 32.5 |
| 14 | `dyntype` | 0.4 | 32.9 |
| 15 | `expr` | 0.3 | 33.1 |
| 16 | `channel` | 0.2 | 33.4 |
| 17 | `call` | 0.2 | 33.6 |
| 18 | `generic` | 0.2 | 33.8 |
| 19 | `stmt` | 0.2 | 33.9 |
| 20 | `address-of` | 0.1 | 34.1 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 21.2.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 2.2 | 23.5 |
| 2 | `recursion:through-call` | 1.5 | 24.9 |
| 3 | `recursion:through-value` | 1.0 | 25.9 |
| 4 | `recursion:through-method` | 0.7 | 26.6 |
| 5 | `iface-method:no-contract` | 0.7 | 27.3 |
| 6 | `format:runs-code` | 0.6 | 27.9 |
| 7 | `func-value:calls-values` | 0.5 | 28.3 |
| 8 | `error:unknown-origin` | 0.5 | 28.8 |
| 9 | `func-value:no-contract` | 0.5 | 29.3 |
| 10 | `global:read` | 0.3 | 29.6 |
| 11 | `scoped:kept` | 0.3 | 29.9 |
| 12 | `format:slice-pack` | 0.2 | 30.1 |
| 13 | `channel:use` | 0.2 | 30.4 |
| 14 | `handover:unknown-code` | 0.2 | 30.6 |
| 15 | `convert:iface-no-contract` | 0.2 | 30.8 |
| 16 | `type:map-key` | 0.2 | 31.0 |
| 17 | `dyntype:assert` | 0.2 | 31.2 |
| 18 | `convert:to-error` | 0.2 | 31.4 |
| 19 | `json:decode` | 0.2 | 31.6 |
| 20 | `expr:index` | 0.2 | 31.8 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 21.2.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2.7 | 24.0 |
| 2 | `no-entry` | 2.8 | 26.8 |
| 3 | `func-value` | 1.0 | 27.8 |
| 4 | `iface-method` | 0.7 | 28.5 |
| 5 | `format` | 0.8 | 29.3 |
| 6 | `error` | 0.6 | 29.9 |
| 7 | `convert` | 0.6 | 30.4 |
| 8 | `type` | 0.5 | 31.0 |
| 9 | `json` | 0.4 | 31.4 |
| 10 | `global` | 0.4 | 31.8 |
| 11 | `scoped` | 0.3 | 32.1 |
| 12 | `func-literal` | 0.3 | 32.4 |
| 13 | `handover` | 0.3 | 32.7 |
| 14 | `dyntype` | 0.4 | 33.1 |
| 15 | `channel` | 0.2 | 33.3 |
| 16 | `expr` | 0.2 | 33.6 |
| 17 | `generic` | 0.2 | 33.8 |
| 18 | `call` | 0.2 | 34.0 |
| 19 | `select` | 0.1 | 34.1 |
| 20 | `goroutine` | 0.1 | 34.3 |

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
| `sort.Stable` | `no-entry:std` | 0.1 | 0.1 |
| `(crypto.Hash).Available` | `no-entry:std` | 0.1 | 0.0 |
| `reflect.TypeFor` | `no-entry:std` | 0.1 | 0.0 |
| `(*go/token.FileSet).Position` | `no-entry:std` | 0.1 | 0.0 |

### Refusals made only when a proof fails

A census proves nothing, so it makes these wherever they are reached; the prover would often prove what they ask.

| class | functions met in | the only thing met | top details |
| --- | --- | --- | --- |
| `error:compare-unproved` | 0.0 | 0.0 |  |
| `format:length-unknown` | 0.0 | 0.0 |  |
| `global:unreliable` | 0.0 | 0.0 |  |
| `handover:apart-unproved` | 0.0 | 0.0 |  |

### Panics of the verifier (limit:internal)

- `compress/flate.(*fastEncL1).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x136c1b0?, 0x3d51120b800}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL2).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x136c1b0?, 0x3d5112363c0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL3).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x136c1b0?, 0x3d51123efc0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL4).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x136c1b0?, 0x3d51124fe00}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL5).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x136c1b0?, 0x3d511263080}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL6).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x136c1b0?, 0x3d51127dc80}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `crypto/tls.(*permanentError).Unwrap`: internal error: e.err at /home/spachava/.local/share/mise/installs/go/1.27.3/src/crypto/tls/conn.go:192:52 is checked as a conversion to error, which the list of conversions does not have there; at (*fnVerifier).evalConverted < (*fnVerifier).evalAs < (*fnVerifier).returnStmt < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).verify
- `os.Getwd`: runtime error: slice bounds out of range [60:59]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/coder/acp-go-sdk/example/gemini.main`: runtime error: slice bounds out of range [990:989]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/modelcontextprotocol/go-sdk/mcp.(*streamableServerConn).Write`: runtime error: slice bounds out of range [:-1]; at (*fnVerifier).rangeStmt.func8() < (*fnVerifier).unsupported < (*fnVerifier).branch < (*fnVerifier).appendTo < (*fnVerifier).assign < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt


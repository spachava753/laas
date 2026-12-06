A function that gets through met no refusal of vego on the weakest contract, `// @Ensures True`; it is not verified. The census ran as a project that declares `sizes` and `inputs` in its trust file, and proved nothing.

## Corpus laas

- functions with a body: 2362, of which not loaded: 2012
- get through: 203 (8.6%), of which 0 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 1, with 5 statements not entered
- reach what only a declaration of the trust file allows: 23
- assume a callee, method, or function type of the module with the weakest contract: 231

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `package:not-loaded` | 2012 | 0 | 2012 | 2012 |  |
| `no-entry:std` | 64 | 26 | 51 | 0 | `(*go/token.FileSet).Position` (5, 0); `(*os/exec.Cmd).Run` (4, 0); `os.MkdirTemp` (4, 0) |
| `recursion:through-call` | 25 | 4 | 10 | 0 | `(*sync/atomic.Pointer[T]).CompareAndSwap` (9, 0); `(*sync/atomic.Pointer[T]).Load` (8, 1); `(*compress/gzip.Writer).Write` (2, 0) |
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
| `no-entry:other` | 6 | 0 | 2 | 0 | `(*golang.org/x/tools/go/analysis.Pass).ReportRangef` (4, 0); `github.com/fzipp/gocyclo.Complexity` (1, 0); `golang.org/x/tools/go/analysis/checker.Analyze` (1, 0) |
| `convert:to-error` | 5 | 0 | 1 | 0 |  |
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
| `iface-method:no-contract` | 3 | 0 | 1 | 0 | `(hash.Hash).Sum` (2, 0); `(go/ast.Node).End` (1, 0); `(go/ast.Node).Pos` (1, 0) |
| `json:decode` | 3 | 2 | 3 | 0 |  |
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
| `format:runs-code` | 1 | 0 | 0 | 0 |  |
| `format:slice-pack` | 1 | 0 | 0 | 0 |  |
| `func-literal:signature` | 1 | 0 | 1 | 0 |  |
| `generic:declared` | 1 | 0 | 1 | 1 |  |
| `no-entry:impossible` | 1 | 0 | 0 | 0 | `io.Copy` (1, 0) |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `package` | 2012 | 0 | 2012 | 2012 |  |
| `no-entry` | 64 | 28 | 53 | 0 |  |
| `recursion` | 53 | 17 | 33 | 0 |  |
| `error` | 23 | 4 | 6 | 0 |  |
| `type` | 17 | 6 | 14 | 0 |  |
| `generic` | 14 | 1 | 6 | 1 |  |
| `assign` | 13 | 1 | 4 | 0 |  |
| `func-value` | 12 | 3 | 4 | 0 |  |
| `handover` | 12 | 0 | 1 | 0 |  |
| `append` | 11 | 1 | 3 | 0 |  |
| `dyntype` | 11 | 0 | 4 | 0 |  |
| `expr` | 11 | 0 | 2 | 0 |  |
| `channel` | 10 | 0 | 2 | 0 |  |
| `convert` | 7 | 1 | 2 | 0 |  |
| `json` | 6 | 2 | 5 | 0 |  |
| `select` | 5 | 0 | 1 | 0 |  |
| `stmt` | 5 | 0 | 0 | 0 |  |
| `call` | 4 | 0 | 0 | 0 |  |
| `recover` | 4 | 1 | 1 | 0 |  |
| `address-of` | 3 | 0 | 0 | 0 |  |
| `contract` | 3 | 1 | 3 | 0 |  |
| `iface-method` | 3 | 0 | 1 | 0 |  |
| `format` | 2 | 0 | 0 | 0 |  |
| `global` | 2 | 0 | 0 | 0 |  |
| `goroutine` | 2 | 0 | 0 | 0 |  |
| `closure` | 1 | 0 | 1 | 0 |  |
| `func-literal` | 1 | 0 | 1 | 0 |  |

### Greedy order of classes

Get through with nothing fixed: 203.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 26 | 229 |
| 2 | `error:unknown-origin` | 10 | 239 |
| 3 | `recursion:through-method` | 9 | 248 |
| 4 | `func-value:no-contract` | 6 | 254 |
| 5 | `type:map-key` | 5 | 259 |
| 6 | `recursion:through-call` | 4 | 263 |
| 7 | `recursion:through-value` | 5 | 268 |
| 8 | `append:in-expression` | 4 | 272 |
| 9 | `expr:index` | 4 | 276 |
| 10 | `assign:target` | 4 | 280 |
| 11 | `handover:unknown-code` | 4 | 284 |
| 12 | `dyntype:assert` | 7 | 291 |
| 13 | `contract:unusable` | 3 | 294 |
| 14 | `generic:type-args` | 3 | 297 |
| 15 | `no-entry:other` | 3 | 300 |
| 16 | `recover:call` | 3 | 303 |
| 17 | `assign:multi-value` | 2 | 305 |
| 18 | `call:initialiser-only` | 2 | 307 |
| 19 | `dyntype:errors-as` | 2 | 309 |
| 20 | `generic:iterator` | 2 | 311 |

### Greedy order of groups

Get through with nothing fixed: 203.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 28 | 231 |
| 2 | `recursion` | 18 | 249 |
| 3 | `error` | 10 | 259 |
| 4 | `type` | 9 | 268 |
| 5 | `func-value` | 7 | 275 |
| 6 | `append` | 4 | 279 |
| 7 | `expr` | 4 | 283 |
| 8 | `assign` | 6 | 289 |
| 9 | `generic` | 4 | 293 |
| 10 | `handover` | 5 | 298 |
| 11 | `dyntype` | 9 | 307 |
| 12 | `json` | 5 | 312 |
| 13 | `address-of` | 3 | 315 |
| 14 | `call` | 3 | 318 |
| 15 | `contract` | 3 | 321 |
| 16 | `convert` | 3 | 324 |
| 17 | `channel` | 3 | 327 |
| 18 | `stmt` | 4 | 331 |
| 19 | `iface-method` | 3 | 334 |
| 20 | `recover` | 3 | 337 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 203.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 28 | 231 |
| 2 | `error:unknown-origin` | 10 | 241 |
| 3 | `recursion:through-method` | 9 | 250 |
| 4 | `func-value:no-contract` | 6 | 256 |
| 5 | `recursion:through-call` | 5 | 261 |
| 6 | `type:map-key` | 5 | 266 |
| 7 | `recursion:through-value` | 5 | 271 |
| 8 | `append:in-expression` | 4 | 275 |
| 9 | `handover:unknown-code` | 5 | 280 |
| 10 | `dyntype:assert` | 7 | 287 |
| 11 | `expr:index` | 4 | 291 |
| 12 | `assign:target` | 4 | 295 |
| 13 | `type:array-elem` | 4 | 299 |
| 14 | `contract:unusable` | 3 | 302 |
| 15 | `generic:type-args` | 3 | 305 |
| 16 | `json:decode` | 3 | 308 |
| 17 | `recover:call` | 3 | 311 |
| 18 | `assign:multi-value` | 2 | 313 |
| 19 | `call:initialiser-only` | 2 | 315 |
| 20 | `dyntype:errors-as` | 2 | 317 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 203.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 28 | 231 |
| 2 | `recursion` | 18 | 249 |
| 3 | `error` | 10 | 259 |
| 4 | `type` | 9 | 268 |
| 5 | `func-value` | 7 | 275 |
| 6 | `generic` | 5 | 280 |
| 7 | `json` | 5 | 285 |
| 8 | `append` | 5 | 290 |
| 9 | `handover` | 6 | 296 |
| 10 | `dyntype` | 9 | 305 |
| 11 | `expr` | 4 | 309 |
| 12 | `assign` | 8 | 317 |
| 13 | `convert` | 4 | 321 |
| 14 | `call` | 3 | 324 |
| 15 | `channel` | 3 | 327 |
| 16 | `contract` | 3 | 330 |
| 17 | `iface-method` | 3 | 333 |
| 18 | `recover` | 3 | 336 |
| 19 | `select` | 4 | 340 |
| 20 | `format` | 2 | 342 |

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
| `(*compress/gzip.Writer).Close` | `no-entry:std` | 1 | 0 |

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
| `error` | 7 | 1 | 1 | 0 |  |
| `iface-method` | 7 | 6 | 6 | 0 |  |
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
- get through: 4720 (43.6%), of which 10 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 279, with 3089 statements not entered
- reach what only a declaration of the trust file allows: 97
- assume a callee, method, or function type of the module with the weakest contract: 7003

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion:through-call` | 2635 | 1050 | 1709 | 59 | `(*sync.Pool).Get` (181, 38); `(*sync.Pool).Put` (177, 87); `(*sync.Once).Do` (141, 49) |
| `recursion:through-method` | 1991 | 727 | 1146 | 44 | `(io.Writer).Write` (178, 61); `(go/ast.Node).Pos` (143, 30); `(io.Reader).Read` (104, 48) |
| `func-value:calls-values` | 754 | 187 | 329 | 23 |  |
| `recursion:through-value` | 569 | 160 | 270 | 12 | `fn` (95, 29); `f` (76, 36); `state` (20, 4) |
| `type:uintptr` | 388 | 86 | 276 | 11 | `uintptr` (168, 37); `reflect.flag` (134, 36); `syscall.Errno` (115, 9) |
| `dyntype:assert` | 354 | 40 | 165 | 11 |  |
| `func-value:no-contract` | 339 | 66 | 137 | 16 | `func()` (52, 6); `encoding/json/v2.marshaler` (18, 0); `encoding/json/v2.unmarshaler` (17, 0) |
| `assign:target` | 301 | 77 | 141 | 7 |  |
| `convert:to-error` | 272 | 32 | 71 | 8 |  |
| `recursion:through-format` | 268 | 58 | 114 | 8 | `fmt.Errorf` (113, 19); `fmt.Sprintf` (46, 7); `fmt.Fprintf` (39, 3) |
| `global:read` | 230 | 55 | 129 | 12 |  |
| `type:unsafe-pointer` | 201 | 15 | 106 | 8 | `unsafe.Pointer` (201, 15) |
| `convert:value` | 182 | 6 | 6 | 7 | `uintptr to int` (20, 0); `unsafe.Pointer to *internal/unsafeheader.Slice` (17, 0); `unsafe.Pointer to *reflect.structType` (15, 0) |
| `error:unknown-origin` | 175 | 22 | 29 | 10 | `formatted` (83, 6); `Error called` (68, 15); `errors.Is` (19, 0) |
| `generic:called` | 165 | 39 | 82 | 6 | `os.doInRoot` (15, 0); `reflect.TypeAssert` (14, 0); `encoding/json/internal/jsonwire.NewInvalidCharacterError` (11, 0) |
| `generic:declared` | 163 | 0 | 163 | 163 |  |
| `channel:use` | 145 | 16 | 60 | 5 | `<-chan struct{}` (54, 0); `chan struct{}` (45, 2); `chan bool` (20, 1) |
| `dyntype:switch` | 141 | 20 | 57 | 2 |  |
| `call:builtin` | 136 | 44 | 52 | 1 | `clear` (37, 14); `imag` (29, 0); `real` (28, 0) |
| `convert:iface-no-contract` | 127 | 20 | 47 | 1 | `(text/template/parse.Node).Position` (22, 12); `(go/types.Object).Exported` (20, 1); `(sync.Locker).Lock` (12, 0) |
| `global:followed-code` | 127 | 0 | 17 | 1 |  |
| `type:array-in-struct` | 119 | 57 | 105 | 4 | `numbers: *image/jpeg.decoder` (30, 12); `numbers: *compress/flate.huffmanEncoder` (26, 13); `numbers: *image/jpeg.encoder` (12, 8) |
| `type:map-key` | 119 | 17 | 67 | 3 | `go/ast.CommentMap` (6, 0); `map[*crypto/x509.policyGraphNode]bool` (5, 1); `map[*encoding/gob.typeInfo]bool` (5, 0) |
| `package:not-loaded` | 116 | 0 | 116 | 116 |  |
| `handover:unknown-code` | 111 | 21 | 31 | 5 |  |
| `recursion:through-trusted` | 94 | 27 | 49 | 6 |  |
| `expr:index` | 91 | 3 | 15 | 3 | `[128]byte` (9, 0); `[1]uintptr` (6, 0); `[50]uintptr` (6, 0) |
| `error:sentinel` | 70 | 13 | 31 | 3 |  |
| `generic:method-call` | 65 | 25 | 39 | 2 |  |
| `type:array` | 64 | 12 | 22 | 0 | `numbers: [1]uintptr` (6, 0); `numbers: [50]uintptr` (6, 0); `structs: [16]unicode/utf8.acceptRange` (6, 4) |
| `select:statement` | 62 | 4 | 16 | 3 |  |
| `expr:value-shape` | 54 | 32 | 37 | 3 |  |
| `type:complex` | 52 | 10 | 40 | 3 | `complex128` (52, 10); `complex64` (1, 0) |
| `goroutine:go` | 51 | 2 | 4 | 2 |  |
| `append:in-expression` | 47 | 14 | 28 | 2 |  |
| `contract:unusable` | 44 | 7 | 15 | 6 |  |
| `format:slice-pack` | 43 | 13 | 34 | 0 |  |
| `scoped:kept` | 40 | 1 | 32 | 12 |  |
| `assign:multi-value` | 36 | 1 | 21 | 0 |  |
| `generic:type-args` | 36 | 8 | 14 | 0 |  |
| `pointer:to-non-struct` | 36 | 2 | 9 | 2 | `*unsafe.Pointer` (13, 0); `*uintptr` (10, 0); `*encoding/json/v2.seenPointers` (7, 0) |
| `recover:call` | 35 | 6 | 14 | 1 |  |
| `stmt:goto` | 34 | 3 | 12 | 10 |  |
| `limit:paths` | 33 | 0 | 2 | 33 |  |
| `pointer:to-array` | 33 | 7 | 17 | 0 | `numbers: *hash/crc32.Table` (4, 0); `arrays: *hash/crc32.slicing8Table` (3, 0); `numbers: image/jpeg.block` (3, 0) |
| `convert:iface-by-contract` | 32 | 0 | 6 | 3 |  |
| `format:runs-code` | 32 | 10 | 10 | 1 |  |
| `convert:iface-states` | 30 | 4 | 7 | 1 |  |
| `copy:elements` | 29 | 6 | 12 | 2 |  |
| `func-value:trusted-callee` | 29 | 0 | 5 | 4 |  |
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
| `exit:context` | 7 | 0 | 0 | 0 |  |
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
| `call:form` | 1 | 0 | 0 | 0 |  |
| `call:initialiser-only` | 1 | 0 | 0 | 0 |  |
| `func-literal:value` | 1 | 0 | 0 | 0 |  |
| `handover:sort` | 1 | 0 | 0 | 0 |  |
| `operator:pointer` | 1 | 0 | 1 | 0 |  |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion` | 4227 | 2437 | 3288 | 73 |  |
| `func-value` | 1050 | 264 | 482 | 33 |  |
| `type` | 805 | 218 | 624 | 17 |  |
| `convert` | 658 | 67 | 150 | 25 |  |
| `dyntype` | 455 | 62 | 222 | 13 |  |
| `generic` | 445 | 80 | 308 | 172 |  |
| `global` | 364 | 61 | 155 | 13 |  |
| `assign` | 313 | 85 | 162 | 7 |  |
| `error` | 239 | 35 | 60 | 12 |  |
| `call` | 151 | 49 | 61 | 1 |  |
| `channel` | 145 | 16 | 60 | 5 |  |
| `expr` | 144 | 35 | 52 | 6 |  |
| `package` | 116 | 0 | 116 | 116 |  |
| `handover` | 112 | 21 | 31 | 5 |  |
| `stmt` | 88 | 5 | 29 | 11 |  |
| `format` | 75 | 23 | 44 | 1 |  |
| `scoped` | 70 | 3 | 66 | 14 |  |
| `pointer` | 69 | 9 | 26 | 2 |  |
| `select` | 62 | 4 | 16 | 3 |  |
| `limit` | 52 | 0 | 9 | 52 |  |
| `goroutine` | 51 | 2 | 4 | 2 |  |
| `append` | 47 | 14 | 28 | 2 |  |
| `contract` | 44 | 7 | 15 | 6 |  |
| `copy` | 35 | 8 | 18 | 2 |  |
| `recover` | 35 | 6 | 14 | 1 |  |
| `func-literal` | 31 | 6 | 29 | 1 |  |
| `annotation` | 15 | 0 | 0 | 14 |  |
| `json` | 12 | 5 | 10 | 0 |  |
| `defer` | 11 | 1 | 2 | 1 |  |
| `exit` | 7 | 0 | 0 | 0 |  |
| `iface-method` | 7 | 2 | 7 | 0 |  |
| `operator` | 7 | 0 | 1 | 0 |  |
| `closure` | 2 | 0 | 2 | 0 |  |

### Greedy order of classes

Get through with nothing fixed: 4720.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1050 | 5770 |
| 2 | `recursion:through-method` | 946 | 6716 |
| 3 | `func-value:calls-values` | 354 | 7070 |
| 4 | `recursion:through-value` | 288 | 7358 |
| 5 | `func-value:no-contract` | 152 | 7510 |
| 6 | `dyntype:assert` | 141 | 7651 |
| 7 | `recursion:through-format` | 146 | 7797 |
| 8 | `type:uintptr` | 131 | 7928 |
| 9 | `convert:to-error` | 165 | 8093 |
| 10 | `global:read` | 130 | 8223 |
| 11 | `assign:target` | 139 | 8362 |
| 12 | `generic:called` | 109 | 8471 |
| 13 | `error:unknown-origin` | 99 | 8570 |
| 14 | `dyntype:switch` | 88 | 8658 |
| 15 | `convert:iface-no-contract` | 83 | 8741 |
| 16 | `type:array-in-struct` | 77 | 8818 |
| 17 | `call:builtin` | 77 | 8895 |
| 18 | `recursion:through-trusted` | 72 | 8967 |
| 19 | `global:followed-code` | 70 | 9037 |
| 20 | `handover:unknown-code` | 56 | 9093 |

### Greedy order of groups

Get through with nothing fixed: 4720.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2437 | 7157 |
| 2 | `func-value` | 564 | 7721 |
| 3 | `type` | 313 | 8034 |
| 4 | `convert` | 429 | 8463 |
| 5 | `dyntype` | 258 | 8721 |
| 6 | `global` | 219 | 8940 |
| 7 | `assign` | 209 | 9149 |
| 8 | `generic` | 216 | 9365 |
| 9 | `error` | 178 | 9543 |
| 10 | `call` | 130 | 9673 |
| 11 | `expr` | 101 | 9774 |
| 12 | `handover` | 73 | 9847 |
| 13 | `format` | 65 | 9912 |
| 14 | `pointer` | 64 | 9976 |
| 15 | `stmt` | 48 | 10024 |
| 16 | `channel` | 60 | 10084 |
| 17 | `append` | 43 | 10127 |
| 18 | `scoped` | 42 | 10169 |
| 19 | `select` | 39 | 10208 |
| 20 | `goroutine` | 43 | 10251 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 4720.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1050 | 5770 |
| 2 | `recursion:through-method` | 947 | 6717 |
| 3 | `func-value:calls-values` | 354 | 7071 |
| 4 | `recursion:through-value` | 288 | 7359 |
| 5 | `func-value:no-contract` | 152 | 7511 |
| 6 | `dyntype:assert` | 141 | 7652 |
| 7 | `recursion:through-format` | 146 | 7798 |
| 8 | `type:uintptr` | 131 | 7929 |
| 9 | `convert:to-error` | 165 | 8094 |
| 10 | `global:read` | 131 | 8225 |
| 11 | `assign:target` | 139 | 8364 |
| 12 | `generic:called` | 109 | 8473 |
| 13 | `error:unknown-origin` | 99 | 8572 |
| 14 | `dyntype:switch` | 88 | 8660 |
| 15 | `convert:iface-no-contract` | 83 | 8743 |
| 16 | `type:array-in-struct` | 77 | 8820 |
| 17 | `call:builtin` | 77 | 8897 |
| 18 | `recursion:through-trusted` | 72 | 8969 |
| 19 | `global:followed-code` | 70 | 9039 |
| 20 | `handover:unknown-code` | 56 | 9095 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 4720.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2438 | 7158 |
| 2 | `func-value` | 564 | 7722 |
| 3 | `type` | 318 | 8040 |
| 4 | `convert` | 429 | 8469 |
| 5 | `dyntype` | 259 | 8728 |
| 6 | `global` | 222 | 8950 |
| 7 | `assign` | 211 | 9161 |
| 8 | `generic` | 218 | 9379 |
| 9 | `error` | 178 | 9557 |
| 10 | `call` | 130 | 9687 |
| 11 | `expr` | 105 | 9792 |
| 12 | `handover` | 73 | 9865 |
| 13 | `format` | 67 | 9932 |
| 14 | `pointer` | 64 | 9996 |
| 15 | `channel` | 46 | 10042 |
| 16 | `append` | 43 | 10085 |
| 17 | `scoped` | 42 | 10127 |
| 18 | `stmt` | 42 | 10169 |
| 19 | `select` | 39 | 10208 |
| 20 | `goroutine` | 43 | 10251 |

### Callees without an entry

| callee | class | functions stopped | stopped alone |
| --- | --- | --- | --- |

### Refusals made only when a proof fails

A census proves nothing, so it makes these wherever they are reached; the prover would often prove what they ask.

| class | functions met in | the only thing met | top details |
| --- | --- | --- | --- |
| `error:compare-unproved` | 34 | 0 |  |
| `format:length-unknown` | 9 | 0 |  |
| `global:unreliable` | 24 | 10 |  |

### Panics of the verifier (limit:internal)

- `compress/flate.(*fastEncL1).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x13067a8?, 0x138fb77bdbc0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL2).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x13067a8?, 0x138fb77da780}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL3).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x13067a8?, 0x138fb77ef380}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL4).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x13067a8?, 0x138fb79082c0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL5).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x13067a8?, 0x138fb7911440}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL6).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x13067a8?, 0x138fb7936140}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `crypto/tls.(*permanentError).Unwrap`: internal error: e.err at /home/spachava/.local/share/mise/installs/go/1.27.3/src/crypto/tls/conn.go:192:52 is checked as a conversion to error, which the list of conversions does not have there; at (*fnVerifier).evalConverted < (*fnVerifier).evalAs < (*fnVerifier).returnStmt < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).verify
- `os.Getwd`: runtime error: slice bounds out of range [58:57]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1

Functions of generated files, left out of every count above: 802.

## Corpus modules

- functions with a body: 5015, of which not loaded: 0
- get through: 2723 (54.3%), of which 2 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 181, with 1311 statements not entered
- reach what only a declaration of the trust file allows: 65
- assume a callee, method, or function type of the module with the weakest contract: 2756

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry:std` | 585 | 151 | 377 | 15 | `reflect.ValueOf` (89, 0); `(reflect.Value).Type` (85, 0); `(reflect.Value).Kind` (69, 1) |
| `recursion:through-call` | 555 | 150 | 263 | 11 | `fmt.Errorf` (51, 0); `reflect.ValueOf` (51, 14); `github.com/modelcontextprotocol/go-sdk/internal/json.Unmarshal` (43, 21) |
| `recursion:through-method` | 309 | 73 | 128 | 10 | `(github.com/go-sql-driver/mysql.Logger).Print` (53, 27); `(io.Closer).Close` (32, 3); `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (26, 1) |
| `recursion:through-value` | 254 | 120 | 175 | 2 | `cb` (62, 54); `tree.Comparator` (31, 24); `f` (17, 2) |
| `func-value:calls-values` | 249 | 79 | 115 | 6 |  |
| `error:unknown-origin` | 204 | 13 | 25 | 7 | `formatted` (162, 6); `Error called` (27, 5); `errors.Is` (20, 0) |
| `iface-method:no-contract` | 193 | 27 | 66 | 9 | `(reflect.Type).Kind` (71, 9); `(reflect.Type).Elem` (56, 0); `(reflect.Type).Field` (18, 0) |
| `func-value:no-contract` | 157 | 27 | 61 | 8 | `func()` (15, 1); `func() *github.com/dlclark/regexp2/syntax.CharSet` (10, 9); `context.CancelCauseFunc` (7, 0) |
| `generic:declared` | 150 | 0 | 150 | 150 |  |
| `format:runs-code` | 127 | 52 | 60 | 4 |  |
| `assign:target` | 116 | 25 | 49 | 3 |  |
| `channel:use` | 115 | 20 | 43 | 1 | `chan struct{}` (48, 2); `<-chan struct{}` (40, 3); `<-chan time.Time` (10, 0) |
| `handover:unknown-code` | 97 | 27 | 40 | 4 |  |
| `generic:called` | 96 | 28 | 59 | 2 | `github.com/modelcontextprotocol/go-sdk/mcp.orZero` (23, 0); `github.com/modelcontextprotocol/go-sdk/mcp.handleSend` (19, 0); `github.com/modelcontextprotocol/go-sdk/mcp.AddTool` (17, 1) |
| `convert:iface-no-contract` | 82 | 6 | 55 | 1 | `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (50, 0); `(net/http.Handler).ServeHTTP` (5, 0); `(context.Context).Deadline` (3, 1) |
| `global:read` | 73 | 30 | 38 | 5 |  |
| `type:map-key` | 66 | 18 | 37 | 1 | `map[interface{}]interface{}` (9, 7); `map[*github.com/modelcontextprotocol/go-sdk/mcp.ServerSession]github.com/modelcontextprotocol/go-sdk/jsonrpc.ID` (8, 0); `map[interface{}]struct{}` (8, 6) |
| `dyntype:assert` | 62 | 4 | 30 | 2 |  |
| `convert:to-error` | 61 | 19 | 26 | 1 |  |
| `json:encode` | 59 | 29 | 42 | 1 |  |
| `scoped:kept` | 57 | 1 | 54 | 1 |  |
| `recursion:through-format` | 51 | 14 | 23 | 1 | `(*github.com/BurntSushi/toml.parser).bug` (14, 3); `fmt.Errorf` (12, 0); `(*github.com/pelletier/go-toml.tomlParser).raiseError` (8, 1) |
| `convert:value` | 47 | 34 | 38 | 1 | `[]rune to string` (30, 20); `string to []rune` (15, 9); `unsafe.Pointer to *string` (3, 0) |
| `select:statement` | 47 | 0 | 19 | 0 |  |
| `json:decode` | 38 | 6 | 26 | 0 |  |
| `goroutine:go` | 37 | 2 | 3 | 0 |  |
| `no-entry:other` | 36 | 6 | 16 | 0 | `(*golang.org/x/oauth2.Config).Exchange` (7, 0); `(*golang.org/x/oauth2.Token).Extra` (6, 1); `golang.org/x/oauth2.SetAuthURLParam` (6, 1) |
| `address-of:other` | 35 | 0 | 0 | 0 | `elements` (12, 0); `claims` (2, 0); `mbe` (2, 0) |
| `call:multi-value-args` | 30 | 28 | 30 | 0 |  |
| `expr:index` | 30 | 7 | 12 | 1 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (9, 2); `map[reflect.Type]bool` (4, 0); `github.com/google/go-cmp/cmp/cmpopts.typesFilter` (2, 0) |
| `assign:multi-value` | 28 | 7 | 12 | 1 |  |
| `generic:method-call` | 27 | 2 | 7 | 0 |  |
| `convert:multi-value` | 26 | 0 | 9 | 1 |  |
| `copy:elements` | 25 | 15 | 20 | 0 |  |
| `stmt:range-other` | 25 | 5 | 13 | 1 | `map[interface{}]struct{}` (9, 3); `map[interface{}]interface{}` (3, 2); `map[float64]string` (2, 0) |
| `call:builtin` | 24 | 4 | 6 | 1 | `close` (19, 3); `copy` (4, 1); `imag` (1, 0) |
| `convert:unplaced` | 24 | 0 | 0 | 0 |  |
| `dyntype:switch` | 24 | 0 | 5 | 1 |  |
| `format:slice-pack` | 24 | 14 | 18 | 0 |  |
| `json:form` | 21 | 1 | 3 | 0 |  |
| `append:in-expression` | 20 | 7 | 9 | 0 |  |
| `func-literal:signature` | 19 | 0 | 19 | 2 |  |
| `generic:type-args` | 18 | 1 | 6 | 0 |  |
| `expr:value-shape` | 16 | 6 | 8 | 0 |  |
| `func-value:made-from` | 13 | 2 | 2 | 1 |  |
| `generic:iterator` | 12 | 1 | 5 | 1 |  |
| `global:type` | 12 | 0 | 4 | 0 |  |
| `limit:paths` | 12 | 0 | 1 | 12 |  |
| `call:initialiser-only` | 11 | 7 | 7 | 0 |  |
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
| `type:unsafe-pointer` | 7 | 1 | 6 | 0 | `unsafe.Pointer` (7, 1) |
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
| `recursion` | 986 | 395 | 589 | 13 |  |
| `no-entry` | 610 | 158 | 397 | 16 |  |
| `func-value` | 390 | 115 | 178 | 12 |  |
| `generic` | 291 | 40 | 227 | 153 |  |
| `convert` | 237 | 66 | 128 | 7 |  |
| `error` | 206 | 15 | 27 | 7 |  |
| `iface-method` | 199 | 28 | 69 | 9 |  |
| `format` | 151 | 66 | 78 | 4 |  |
| `assign` | 132 | 34 | 61 | 4 |  |
| `channel` | 115 | 20 | 43 | 1 |  |
| `json` | 107 | 41 | 71 | 1 |  |
| `handover` | 101 | 27 | 40 | 4 |  |
| `type` | 98 | 29 | 56 | 4 |  |
| `global` | 87 | 30 | 44 | 5 |  |
| `dyntype` | 81 | 4 | 35 | 3 |  |
| `call` | 65 | 39 | 43 | 1 |  |
| `scoped` | 59 | 1 | 58 | 2 |  |
| `expr` | 50 | 13 | 25 | 1 |  |
| `stmt` | 49 | 11 | 26 | 5 |  |
| `select` | 47 | 0 | 19 | 0 |  |
| `goroutine` | 37 | 2 | 3 | 0 |  |
| `address-of` | 35 | 0 | 0 | 0 |  |
| `func-literal` | 29 | 1 | 27 | 2 |  |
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

Get through with nothing fixed: 2723.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 151 | 2874 |
| 2 | `recursion:through-call` | 191 | 3065 |
| 3 | `recursion:through-value` | 134 | 3199 |
| 4 | `func-value:calls-values` | 103 | 3302 |
| 5 | `recursion:through-method` | 117 | 3419 |
| 6 | `iface-method:no-contract` | 89 | 3508 |
| 7 | `format:runs-code` | 75 | 3583 |
| 8 | `convert:iface-no-contract` | 63 | 3646 |
| 9 | `error:unknown-origin` | 56 | 3702 |
| 10 | `func-value:no-contract` | 55 | 3757 |
| 11 | `generic:called` | 55 | 3812 |
| 12 | `handover:unknown-code` | 51 | 3863 |
| 13 | `assign:target` | 50 | 3913 |
| 14 | `global:read` | 47 | 3960 |
| 15 | `convert:value` | 38 | 3998 |
| 16 | `json:encode` | 38 | 4036 |
| 17 | `convert:to-error` | 40 | 4076 |
| 18 | `recursion:through-format` | 39 | 4115 |
| 19 | `scoped:kept` | 36 | 4151 |
| 20 | `channel:use` | 35 | 4186 |

### Greedy order of groups

Get through with nothing fixed: 2723.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 395 | 3118 |
| 2 | `no-entry` | 216 | 3334 |
| 3 | `func-value` | 177 | 3511 |
| 4 | `convert` | 153 | 3664 |
| 5 | `iface-method` | 100 | 3764 |
| 6 | `format` | 98 | 3862 |
| 7 | `error` | 83 | 3945 |
| 8 | `generic` | 92 | 4037 |
| 9 | `json` | 66 | 4103 |
| 10 | `global` | 66 | 4169 |
| 11 | `assign` | 65 | 4234 |
| 12 | `handover` | 66 | 4300 |
| 13 | `dyntype` | 60 | 4360 |
| 14 | `type` | 57 | 4417 |
| 15 | `call` | 54 | 4471 |
| 16 | `expr` | 42 | 4513 |
| 17 | `scoped` | 41 | 4554 |
| 18 | `channel` | 44 | 4598 |
| 19 | `stmt` | 34 | 4632 |
| 20 | `select` | 32 | 4664 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 2734.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 153 | 2887 |
| 2 | `no-entry:std` | 193 | 3080 |
| 3 | `recursion:through-value` | 134 | 3214 |
| 4 | `func-value:calls-values` | 104 | 3318 |
| 5 | `recursion:through-method` | 117 | 3435 |
| 6 | `iface-method:no-contract` | 90 | 3525 |
| 7 | `format:runs-code` | 76 | 3601 |
| 8 | `error:unknown-origin` | 70 | 3671 |
| 9 | `convert:iface-no-contract` | 63 | 3734 |
| 10 | `func-value:no-contract` | 56 | 3790 |
| 11 | `generic:called` | 57 | 3847 |
| 12 | `handover:unknown-code` | 54 | 3901 |
| 13 | `assign:target` | 50 | 3951 |
| 14 | `global:read` | 50 | 4001 |
| 15 | `json:encode` | 42 | 4043 |
| 16 | `convert:to-error` | 41 | 4084 |
| 17 | `recursion:through-format` | 39 | 4123 |
| 18 | `convert:value` | 38 | 4161 |
| 19 | `scoped:kept` | 36 | 4197 |
| 20 | `channel:use` | 35 | 4232 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 2734.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 398 | 3132 |
| 2 | `no-entry` | 210 | 3342 |
| 3 | `func-value` | 180 | 3522 |
| 4 | `convert` | 153 | 3675 |
| 5 | `iface-method` | 99 | 3774 |
| 6 | `format` | 99 | 3873 |
| 7 | `error` | 86 | 3959 |
| 8 | `generic` | 93 | 4052 |
| 9 | `json` | 90 | 4142 |
| 10 | `assign` | 70 | 4212 |
| 11 | `global` | 66 | 4278 |
| 12 | `handover` | 68 | 4346 |
| 13 | `dyntype` | 62 | 4408 |
| 14 | `type` | 65 | 4473 |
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
| `(reflect.Value).IsValid` | `no-entry:std` | 36 | 1 |
| `(reflect.Value).Index` | `no-entry:std` | 30 | 0 |
| `flag.Parse` | `no-entry:std` | 28 | 1 |
| `reflect.Indirect` | `no-entry:std` | 25 | 0 |
| `reflect.New` | `no-entry:std` | 24 | 0 |
| `reflect.TypeOf` | `no-entry:std` | 24 | 3 |
| `(reflect.Value).String` | `no-entry:std` | 23 | 0 |
| `(reflect.Value).Bool` | `no-entry:std` | 20 | 0 |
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
| `(reflect.Value).MapKeys` | `no-entry:std` | 10 | 0 |
| `(reflect.Value).Uint` | `no-entry:std` | 10 | 0 |
| `flag.Args` | `no-entry:std` | 10 | 0 |
| `(*net/http.Client).Do` | `no-entry:std` | 9 | 0 |
| `(reflect.Value).CanSet` | `no-entry:std` | 9 | 0 |
| `(reflect.Value).SetMapIndex` | `no-entry:std` | 9 | 0 |
| `bytes.NewReader` | `no-entry:std` | 9 | 1 |
| `net/http.ListenAndServe` | `no-entry:std` | 9 | 0 |
| `reflect.MakeSlice` | `no-entry:std` | 9 | 0 |
| `(crypto.Hash).Available` | `no-entry:std` | 8 | 0 |
| `(reflect.Value).CanAddr` | `no-entry:std` | 8 | 0 |
| `context.WithCancel` | `no-entry:std` | 8 | 0 |
| `crypto/rand.Text` | `no-entry:std` | 8 | 0 |
| `encoding/pem.Decode` | `no-entry:std` | 8 | 0 |
| `flag.PrintDefaults` | `no-entry:std` | 8 | 4 |
| `net/http.NewRequestWithContext` | `no-entry:std` | 8 | 0 |
| `reflect.MakeMap` | `no-entry:std` | 8 | 0 |
| `(*golang.org/x/oauth2.Config).Exchange` | `no-entry:other` | 7 | 0 |
| `(*log/slog.Logger).Warn` | `no-entry:std` | 7 | 0 |
| `(reflect.StructTag).Get` | `no-entry:std` | 7 | 1 |
| `(reflect.Value).Addr` | `no-entry:std` | 7 | 0 |
| `(reflect.Value).Call` | `no-entry:std` | 7 | 0 |
| `(reflect.Value).FieldByName` | `no-entry:std` | 7 | 0 |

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
| `github.com/BurntSushi/toml` | 271 | 143 | 4 | `no-entry:std` (61), `recursion:through-call` (42), `recursion:through-format` (32) |
| `github.com/Masterminds/semver/v3` | 61 | 57 | 0 | `call:initialiser-only` (2), `no-entry:std` (2) |
| `github.com/anmitsu/go-shlex` | 11 | 8 | 0 | `recursion:through-call` (2), `no-entry:std` (1) |
| `github.com/aymanbagabas/go-udiff` | 79 | 56 | 4 | `generic:called` (8), `recursion:through-value` (5), `generic:declared` (3) |
| `github.com/buger/jsonparser` | 137 | 69 | 0 | `recursion:through-value` (62), `convert:value` (4), `func-value:no-contract` (4) |
| `github.com/coder/acp-go-sdk` | 151 | 71 | 3 | `no-entry:std` (21), `convert:to-error` (19), `format:runs-code` (16) |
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
| `github.com/google/jsonschema-go` | 65 | 13 | 7 | `no-entry:std` (30), `recursion:through-call` (17), `expr:index` (10) |
| `github.com/google/shlex` | 10 | 8 | 0 | `convert:value` (1), `copy:value-with-state` (1) |
| `github.com/google/uuid` | 71 | 54 | 0 | `no-entry:std` (6), `global:read` (4), `call:multi-value-args` (2) |
| `github.com/gorilla/websocket` | 132 | 42 | 3 | `recursion:through-call` (38), `no-entry:std` (32), `recursion:through-method` (28) |
| `github.com/hashicorp/go-version` | 53 | 48 | 0 | `call:initialiser-only` (3), `call:multi-value-args` (1), `copy:elements` (1) |
| `github.com/hashicorp/golang-lru/v2` | 77 | 0 | 77 | `generic:declared` (77) |
| `github.com/hashicorp/hcl` | 181 | 123 | 0 | `recursion:through-call` (22), `no-entry:std` (20), `convert:to-error` (15) |
| `github.com/jpillora/backoff` | 5 | 2 | 0 | `no-entry:std` (3) |
| `github.com/kevinburke/ssh_config` | 80 | 49 | 1 | `func-value:calls-values` (9), `channel:use` (4), `global:read` (4) |
| `github.com/kisielk/errcheck` | 48 | 12 | 0 | `no-entry:std` (27), `recursion:through-call` (14), `iface-method:no-contract` (5) |
| `github.com/lucasb-eyer/go-colorful` | 169 | 119 | 1 | `call:multi-value-args` (21), `assign:target` (11), `no-entry:std` (8) |
| `github.com/magiconair/properties` | 141 | 83 | 0 | `global:read` (17), `no-entry:std` (13), `iface-method:no-contract` (12) |
| `github.com/mitchellh/mapstructure` | 42 | 2 | 1 | `no-entry:std` (33), `recursion:through-call` (23), `iface-method:no-contract` (21) |
| `github.com/modelcontextprotocol/go-sdk` | 955 | 312 | 65 | `recursion:through-call` (204), `recursion:through-method` (146), `func-value:calls-values` (131) |
| `github.com/pelletier/go-toml` | 322 | 166 | 4 | `no-entry:std` (39), `func-value:calls-values` (36), `recursion:through-call` (33) |
| `github.com/sergi/go-diff` | 63 | 38 | 0 | `convert:value` (16), `no-entry:std` (3), `append:in-expression` (2) |

## Corpus modules, each module weighted equally

- functions with a body: 33.0, of which not loaded: 0.0
- get through: 18.4 (55.7%), of which 0.0 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 1.4, with 9.7 statements not entered
- reach what only a declaration of the trust file allows: 0.5
- assume a callee, method, or function type of the module with the weakest contract: 16.8

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry:std` | 5.5 | 2.1 | 4.0 | 0.1 | `reflect.ValueOf` (1.0, 0.0); `(reflect.Value).Type` (0.9, 0.0); `(reflect.Value).Kind` (0.8, 0.0) |
| `recursion:through-call` | 3.3 | 0.8 | 1.4 | 0.1 | `reflect.ValueOf` (0.6, 0.1); `(reflect.Value).Kind` (0.4, 0.0); `(*bufio.Reader).UnreadRune` (0.2, 0.2) |
| `iface-method:no-contract` | 1.6 | 0.2 | 0.3 | 0.1 | `(reflect.Type).Kind` (0.6, 0.1); `(reflect.Type).Elem` (0.5, 0.0); `(reflect.Type).Key` (0.2, 0.0) |
| `recursion:through-value` | 1.3 | 0.6 | 0.9 | 0.0 | `cb` (0.5, 0.4); `apply` (0.1, 0.0); `fn` (0.1, 0.0) |
| `generic:declared` | 1.2 | 0.0 | 1.2 | 1.2 |  |
| `format:runs-code` | 1.0 | 0.2 | 0.3 | 0.1 |  |
| `recursion:through-method` | 1.0 | 0.3 | 0.5 | 0.0 | `(github.com/go-sql-driver/mysql.Logger).Print` (0.3, 0.1); `(io.Closer).Close` (0.1, 0.0); `(github.com/go-openapi/jsonpointer.JSONSetable).JSONSet` (0.1, 0.0) |
| `error:unknown-origin` | 1.0 | 0.1 | 0.2 | 0.0 | `formatted` (0.8, 0.1); `Error called` (0.2, 0.0); `errors.Is` (0.1, 0.0) |
| `func-value:no-contract` | 0.8 | 0.2 | 0.3 | 0.0 | `func() time.Time` (0.1, 0.0); `func(github.com/felixge/httpsnoop.WriteHeaderFunc) github.com/felixge/httpsnoop.WriteHeaderFunc` (0.1, 0.0); `func(mapKey string, fieldName string) bool` (0.0, 0.0) |
| `func-value:calls-values` | 0.8 | 0.3 | 0.4 | 0.0 |  |
| `assign:target` | 0.6 | 0.1 | 0.3 | 0.0 |  |
| `convert:value` | 0.5 | 0.4 | 0.5 | 0.0 | `[]rune to string` (0.3, 0.2); `string to []rune` (0.2, 0.1); `unsafe.Pointer to *string` (0.0, 0.0) |
| `channel:use` | 0.5 | 0.1 | 0.3 | 0.0 | `chan struct{}` (0.2, 0.0); `<-chan struct{}` (0.2, 0.0); `<-chan time.Time` (0.0, 0.0) |
| `global:read` | 0.4 | 0.2 | 0.2 | 0.0 |  |
| `handover:unknown-code` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `scoped:kept` | 0.4 | 0.0 | 0.4 | 0.0 |  |
| `generic:called` | 0.3 | 0.2 | 0.2 | 0.0 | `github.com/aymanbagabas/go-udiff/lcs.commonPrefixLen` (0.0, 0.0); `github.com/aymanbagabas/go-udiff/lcs.commonSuffixLen` (0.0, 0.0); `github.com/google/jsonschema-go/jsonschema.Ptr` (0.0, 0.0) |
| `dyntype:assert` | 0.3 | 0.0 | 0.1 | 0.0 |  |
| `convert:to-error` | 0.3 | 0.1 | 0.1 | 0.0 |  |
| `expr:index` | 0.3 | 0.1 | 0.2 | 0.0 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (0.1, 0.0); `map[*go/ast.Ident]go/types.Object` (0.0, 0.0); `map[float64]string` (0.0, 0.0) |
| `type:map-key` | 0.3 | 0.0 | 0.2 | 0.0 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (0.1, 0.0); `map[reflect.Type]bool` (0.0, 0.0); `map[interface{}]interface{}` (0.0, 0.0) |
| `json:decode` | 0.3 | 0.1 | 0.1 | 0.0 |  |
| `format:slice-pack` | 0.3 | 0.2 | 0.2 | 0.0 |  |
| `convert:iface-no-contract` | 0.2 | 0.1 | 0.1 | 0.0 | `(go/ast.Visitor).Visit` (0.1, 0.0); `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (0.1, 0.0); `(encoding/json/v2.Marshaler).MarshalJSON` (0.0, 0.0) |
| `no-entry:other` | 0.2 | 0.0 | 0.1 | 0.0 | `(*golang.org/x/oauth2.Config).Exchange` (0.1, 0.0); `github.com/go-jose/go-jose/v4.ParseSigned` (0.1, 0.0); `(*golang.org/x/oauth2.Token).Extra` (0.0, 0.0) |
| `call:multi-value-args` | 0.2 | 0.2 | 0.2 | 0.0 |  |
| `json:encode` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `func-literal:value` | 0.2 | 0.0 | 0.2 | 0.0 |  |
| `convert:multi-value` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `recursion:through-format` | 0.2 | 0.0 | 0.1 | 0.0 | `(*github.com/BurntSushi/toml.parser).bug` (0.1, 0.0); `fmt.Errorf` (0.0, 0.0); `(*github.com/pelletier/go-toml.tomlParser).raiseError` (0.0, 0.0) |
| `convert:unplaced` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `select:statement` | 0.2 | 0.0 | 0.1 | 0.0 |  |
| `copy:elements` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `goroutine:go` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `call:initialiser-only` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `dyntype:switch` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `stmt:range-other` | 0.1 | 0.0 | 0.0 | 0.0 | `map[float64]string` (0.1, 0.0); `map[interface{}]struct{}` (0.0, 0.0); `map[reflect.Value]struct{}` (0.0, 0.0) |
| `address-of:other` | 0.1 | 0.0 | 0.0 | 0.0 | `v` (0.0, 0.0); `elements` (0.0, 0.0); `claims` (0.0, 0.0) |
| `call:builtin` | 0.1 | 0.0 | 0.0 | 0.0 | `close` (0.1, 0.0); `copy` (0.0, 0.0); `imag` (0.0, 0.0) |
| `assign:multi-value` | 0.1 | 0.0 | 0.0 | 0.0 |  |
| `append:in-expression` | 0.1 | 0.1 | 0.1 | 0.0 |  |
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
| `no-entry` | 5.6 | 2.2 | 4.1 | 0.1 |  |
| `recursion` | 5.1 | 2.1 | 2.9 | 0.1 |  |
| `generic` | 1.7 | 0.2 | 1.5 | 1.2 |  |
| `iface-method` | 1.6 | 0.2 | 0.4 | 0.1 |  |
| `func-value` | 1.5 | 0.5 | 0.8 | 0.1 |  |
| `convert` | 1.4 | 0.6 | 0.8 | 0.0 |  |
| `format` | 1.3 | 0.4 | 0.5 | 0.1 |  |
| `error` | 1.0 | 0.2 | 0.3 | 0.0 |  |
| `assign` | 0.7 | 0.1 | 0.3 | 0.0 |  |
| `json` | 0.5 | 0.2 | 0.3 | 0.0 |  |
| `global` | 0.5 | 0.2 | 0.3 | 0.0 |  |
| `call` | 0.5 | 0.3 | 0.4 | 0.0 |  |
| `channel` | 0.5 | 0.1 | 0.3 | 0.0 |  |
| `type` | 0.5 | 0.1 | 0.3 | 0.0 |  |
| `dyntype` | 0.4 | 0.0 | 0.1 | 0.0 |  |
| `handover` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `expr` | 0.4 | 0.1 | 0.2 | 0.0 |  |
| `scoped` | 0.4 | 0.0 | 0.4 | 0.0 |  |
| `func-literal` | 0.3 | 0.0 | 0.2 | 0.0 |  |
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

Get through with nothing fixed: 18.4.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 2.1 | 20.5 |
| 2 | `recursion:through-call` | 1.3 | 21.7 |
| 3 | `recursion:through-value` | 0.8 | 22.5 |
| 4 | `iface-method:no-contract` | 0.6 | 23.1 |
| 5 | `format:runs-code` | 0.6 | 23.7 |
| 6 | `recursion:through-method` | 0.5 | 24.2 |
| 7 | `convert:value` | 0.4 | 24.7 |
| 8 | `func-value:calls-values` | 0.4 | 25.1 |
| 9 | `error:unknown-origin` | 0.4 | 25.5 |
| 10 | `func-value:no-contract` | 0.3 | 25.8 |
| 11 | `global:read` | 0.3 | 26.1 |
| 12 | `scoped:kept` | 0.3 | 26.3 |
| 13 | `assign:target` | 0.2 | 26.6 |
| 14 | `format:slice-pack` | 0.2 | 26.8 |
| 15 | `generic:called` | 0.2 | 27.0 |
| 16 | `call:multi-value-args` | 0.2 | 27.2 |
| 17 | `convert:iface-no-contract` | 0.2 | 27.4 |
| 18 | `handover:unknown-code` | 0.2 | 27.6 |
| 19 | `channel:use` | 0.2 | 27.8 |
| 20 | `dyntype:assert` | 0.2 | 28.0 |

### Greedy order of groups

Get through with nothing fixed: 18.4.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 2.2 | 20.5 |
| 2 | `recursion` | 2.6 | 23.1 |
| 3 | `convert` | 0.9 | 24.0 |
| 4 | `func-value` | 0.8 | 24.8 |
| 5 | `iface-method` | 0.7 | 25.5 |
| 6 | `format` | 0.8 | 26.3 |
| 7 | `error` | 0.5 | 26.8 |
| 8 | `call` | 0.4 | 27.2 |
| 9 | `global` | 0.4 | 27.6 |
| 10 | `assign` | 0.3 | 27.9 |
| 11 | `json` | 0.4 | 28.3 |
| 12 | `generic` | 0.3 | 28.6 |
| 13 | `scoped` | 0.3 | 28.9 |
| 14 | `func-literal` | 0.3 | 29.2 |
| 15 | `handover` | 0.3 | 29.4 |
| 16 | `dyntype` | 0.3 | 29.7 |
| 17 | `expr` | 0.3 | 30.0 |
| 18 | `type` | 0.3 | 30.3 |
| 19 | `copy` | 0.3 | 30.6 |
| 20 | `channel` | 0.2 | 30.8 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 18.4.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 2.1 | 20.5 |
| 2 | `recursion:through-call` | 1.3 | 21.8 |
| 3 | `recursion:through-value` | 0.8 | 22.6 |
| 4 | `iface-method:no-contract` | 0.6 | 23.2 |
| 5 | `format:runs-code` | 0.6 | 23.8 |
| 6 | `recursion:through-method` | 0.5 | 24.3 |
| 7 | `convert:value` | 0.4 | 24.7 |
| 8 | `func-value:calls-values` | 0.4 | 25.2 |
| 9 | `error:unknown-origin` | 0.5 | 25.6 |
| 10 | `func-value:no-contract` | 0.3 | 25.9 |
| 11 | `global:read` | 0.3 | 26.2 |
| 12 | `scoped:kept` | 0.3 | 26.5 |
| 13 | `assign:target` | 0.2 | 26.7 |
| 14 | `format:slice-pack` | 0.2 | 27.0 |
| 15 | `generic:called` | 0.2 | 27.2 |
| 16 | `handover:unknown-code` | 0.2 | 27.4 |
| 17 | `call:multi-value-args` | 0.2 | 27.6 |
| 18 | `convert:iface-no-contract` | 0.2 | 27.8 |
| 19 | `channel:use` | 0.2 | 28.0 |
| 20 | `dyntype:assert` | 0.2 | 28.2 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 18.4.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2.1 | 20.5 |
| 2 | `no-entry` | 2.6 | 23.1 |
| 3 | `convert` | 0.9 | 24.0 |
| 4 | `func-value` | 0.8 | 24.8 |
| 5 | `iface-method` | 0.7 | 25.5 |
| 6 | `format` | 0.8 | 26.3 |
| 7 | `error` | 0.5 | 26.9 |
| 8 | `call` | 0.4 | 27.3 |
| 9 | `global` | 0.4 | 27.6 |
| 10 | `json` | 0.4 | 28.0 |
| 11 | `assign` | 0.4 | 28.4 |
| 12 | `generic` | 0.4 | 28.8 |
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
| `reflect.TypeOf` | `no-entry:std` | 0.2 | 0.0 |
| `(reflect.Value).Bool` | `no-entry:std` | 0.2 | 0.0 |
| `sync/atomic.AddUint64` | `no-entry:std` | 0.2 | 0.2 |
| `sync/atomic.LoadUint64` | `no-entry:std` | 0.2 | 0.2 |
| `sync/atomic.StoreUint64` | `no-entry:std` | 0.2 | 0.2 |
| `(reflect.Value).MapIndex` | `no-entry:std` | 0.2 | 0.0 |
| `(reflect.Value).FieldByIndex` | `no-entry:std` | 0.2 | 0.0 |
| `flag.Parse` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).SetMapIndex` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).CanAddr` | `no-entry:std` | 0.1 | 0.0 |
| `(*strings.Replacer).Replace` | `no-entry:std` | 0.1 | 0.1 |
| `(reflect.Value).FieldByName` | `no-entry:std` | 0.1 | 0.0 |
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
| `(*go/types.Named).Underlying` | `no-entry:std` | 0.1 | 0.0 |
| `context.WithValue` | `no-entry:std` | 0.1 | 0.0 |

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

- functions with a body: 18393, of which not loaded: 2165
- get through: 7779 (42.3%), of which 13 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 462, with 4410 statements not entered
- reach what only a declaration of the trust file allows: 192
- assume a callee, method, or function type of the module with the weakest contract: 9990

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion:through-call` | 3215 | 1204 | 1982 | 70 | `(*sync.Pool).Get` (186, 39); `(*sync.Pool).Put` (178, 87); `(*sync.Once).Do` (149, 49) |
| `recursion:through-method` | 2325 | 809 | 1293 | 54 | `(io.Writer).Write` (190, 64); `(go/ast.Node).Pos` (143, 30); `(io.Reader).Read` (111, 52) |
| `package:not-loaded` | 2165 | 0 | 2165 | 2165 |  |
| `func-value:calls-values` | 1004 | 266 | 444 | 29 |  |
| `recursion:through-value` | 837 | 280 | 449 | 14 | `fn` (99, 30); `f` (93, 38); `cb` (62, 54) |
| `no-entry:std` | 658 | 179 | 432 | 15 | `reflect.ValueOf` (89, 0); `(reflect.Value).Type` (85, 0); `(reflect.Value).Kind` (69, 1) |
| `func-value:no-contract` | 509 | 96 | 202 | 24 | `func()` (69, 8); `encoding/json/v2.marshaler` (18, 0); `encoding/json/v2.unmarshaler` (17, 0) |
| `assign:target` | 430 | 102 | 192 | 10 |  |
| `dyntype:assert` | 424 | 44 | 198 | 13 |  |
| `error:unknown-origin` | 409 | 40 | 61 | 17 | `formatted` (264, 16); `Error called` (100, 21); `errors.Is` (45, 0) |
| `type:uintptr` | 398 | 87 | 280 | 11 | `uintptr` (178, 38); `reflect.flag` (134, 36); `syscall.Errno` (116, 9) |
| `convert:to-error` | 338 | 51 | 98 | 9 |  |
| `recursion:through-format` | 319 | 72 | 137 | 9 | `fmt.Errorf` (125, 19); `fmt.Sprintf` (54, 12); `fmt.Fprintf` (39, 3) |
| `generic:declared` | 315 | 0 | 315 | 315 |  |
| `global:read` | 305 | 85 | 167 | 17 |  |
| `channel:use` | 270 | 36 | 105 | 6 | `<-chan struct{}` (102, 3); `chan struct{}` (96, 4); `<-chan time.Time` (31, 1) |
| `generic:called` | 265 | 67 | 142 | 8 | `github.com/modelcontextprotocol/go-sdk/mcp.orZero` (23, 0); `github.com/modelcontextprotocol/go-sdk/mcp.handleSend` (19, 0); `github.com/modelcontextprotocol/go-sdk/mcp.AddTool` (17, 1) |
| `convert:value` | 230 | 41 | 45 | 8 | `[]rune to string` (42, 25); `uintptr to int` (22, 0); `string to []rune` (19, 10) |
| `handover:unknown-code` | 221 | 48 | 73 | 9 |  |
| `convert:iface-no-contract` | 210 | 26 | 102 | 2 | `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (50, 0); `(text/template/parse.Node).Position` (22, 12); `(go/types.Object).Exported` (21, 1) |
| `type:unsafe-pointer` | 208 | 16 | 112 | 8 | `unsafe.Pointer` (208, 16) |
| `iface-method:no-contract` | 203 | 33 | 73 | 9 | `(reflect.Type).Kind` (71, 9); `(reflect.Type).Elem` (56, 0); `(reflect.Type).Field` (18, 0) |
| `type:map-key` | 199 | 37 | 115 | 4 | `map[*github.com/spachava753/laas/cmd/vegocensus.fn]float64` (9, 2); `map[interface{}]interface{}` (9, 7); `map[*github.com/modelcontextprotocol/go-sdk/mcp.ServerSession]github.com/modelcontextprotocol/go-sdk/jsonrpc.ID` (8, 0) |
| `dyntype:switch` | 165 | 20 | 62 | 3 |  |
| `call:builtin` | 162 | 48 | 58 | 2 | `close` (41, 5); `clear` (37, 14); `imag` (30, 0) |
| `format:runs-code` | 161 | 62 | 70 | 5 |  |
| `expr:index` | 132 | 10 | 29 | 4 | `[128]byte` (9, 0); `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (9, 2); `map[reflect.Type]bool` (8, 0) |
| `global:followed-code` | 127 | 0 | 17 | 1 |  |
| `type:array-in-struct` | 119 | 57 | 105 | 4 | `numbers: *image/jpeg.decoder` (30, 12); `numbers: *compress/flate.huffmanEncoder` (26, 13); `numbers: *image/jpeg.encoder` (12, 8) |
| `select:statement` | 114 | 4 | 36 | 3 |  |
| `scoped:kept` | 98 | 2 | 87 | 13 |  |
| `generic:method-call` | 97 | 27 | 47 | 2 |  |
| `recursion:through-trusted` | 94 | 27 | 49 | 6 |  |
| `goroutine:go` | 90 | 4 | 7 | 2 |  |
| `append:in-expression` | 79 | 22 | 40 | 2 |  |
| `type:array` | 74 | 21 | 31 | 0 | `numbers: [1]uintptr` (6, 0); `numbers: [50]uintptr` (6, 0); `structs: [16]unicode/utf8.acceptRange` (6, 4) |
| `error:sentinel` | 72 | 15 | 33 | 3 |  |
| `expr:value-shape` | 70 | 38 | 45 | 3 |  |
| `format:slice-pack` | 68 | 27 | 52 | 0 |  |
| `assign:multi-value` | 67 | 8 | 35 | 1 |  |
| `json:encode` | 66 | 29 | 48 | 1 |  |
| `generic:type-args` | 58 | 10 | 23 | 0 |  |
| `type:complex` | 56 | 10 | 40 | 4 | `complex128` (56, 10); `complex64` (1, 0) |
| `convert:multi-value` | 54 | 1 | 15 | 2 |  |
| `copy:elements` | 54 | 21 | 32 | 2 |  |
| `stmt:range-other` | 52 | 5 | 19 | 1 | `map[interface{}]struct{}` (9, 3); `map[*crypto/x509.policyGraphNode]bool` (3, 0); `map[interface{}]interface{}` (3, 2) |
| `contract:unusable` | 49 | 8 | 18 | 6 |  |
| `recover:call` | 47 | 7 | 17 | 2 |  |
| `limit:paths` | 45 | 0 | 3 | 45 |  |
| `no-entry:other` | 45 | 6 | 20 | 0 | `(*golang.org/x/oauth2.Config).Exchange` (7, 0); `(*golang.org/x/oauth2.Token).Extra` (6, 1); `golang.org/x/oauth2.SetAuthURLParam` (6, 1) |
| `pointer:to-non-struct` | 45 | 3 | 16 | 3 | `*unsafe.Pointer` (13, 0); `*uintptr` (11, 0); `*github.com/google/go-cmp/cmp.pointerReferences` (8, 1) |
| `convert:unplaced` | 44 | 0 | 0 | 0 |  |
| `json:decode` | 44 | 11 | 32 | 0 |  |
| `stmt:goto` | 44 | 7 | 21 | 14 |  |
| `call:multi-value-args` | 43 | 33 | 39 | 0 |  |
| `func-literal:signature` | 42 | 0 | 42 | 3 |  |
| `generic:iterator` | 41 | 9 | 15 | 2 |  |
| `address-of:other` | 38 | 0 | 0 | 0 | `elements` (12, 0); `claims` (2, 0); `mbe` (2, 0) |
| `stmt:expression` | 38 | 0 | 10 | 1 |  |
| `convert:iface-states` | 35 | 4 | 7 | 1 |  |
| `pointer:to-array` | 34 | 7 | 17 | 0 | `numbers: *hash/crc32.Table` (4, 0); `arrays: *hash/crc32.slicing8Table` (3, 0); `numbers: image/jpeg.block` (3, 0) |
| `convert:iface-by-contract` | 32 | 0 | 6 | 3 |  |
| `json:form` | 32 | 4 | 10 | 0 |  |
| `scoped:written` | 31 | 0 | 26 | 4 |  |
| `func-value:trusted-callee` | 29 | 0 | 5 | 4 |  |
| `func-value:made-from` | 27 | 2 | 8 | 1 |  |
| `global:type` | 21 | 1 | 10 | 0 |  |
| `global:assign` | 19 | 3 | 6 | 0 |  |
| `annotation:unreadable` | 16 | 1 | 1 | 14 |  |
| `call:initialiser-only` | 15 | 7 | 7 | 0 |  |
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
| `exit:context` | 8 | 1 | 1 | 0 |  |
| `limit:facts` | 8 | 0 | 0 | 8 |  |
| `stmt:range-form` | 8 | 4 | 5 | 0 |  |
| `copy:value-with-state` | 7 | 3 | 7 | 0 |  |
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
| `recursion` | 5266 | 2849 | 3910 | 86 |  |
| `package` | 2165 | 0 | 2165 | 2165 |  |
| `func-value` | 1454 | 382 | 664 | 45 |  |
| `type` | 920 | 253 | 694 | 21 |  |
| `convert` | 903 | 134 | 280 | 32 |  |
| `generic` | 753 | 121 | 542 | 327 |  |
| `no-entry` | 683 | 188 | 456 | 16 |  |
| `dyntype` | 547 | 66 | 261 | 16 |  |
| `error` | 475 | 55 | 94 | 19 |  |
| `assign` | 458 | 120 | 227 | 11 |  |
| `global` | 454 | 91 | 200 | 18 |  |
| `channel` | 270 | 36 | 105 | 6 |  |
| `format` | 229 | 89 | 122 | 5 |  |
| `handover` | 227 | 48 | 73 | 9 |  |
| `call` | 221 | 88 | 104 | 2 |  |
| `iface-method` | 216 | 36 | 83 | 9 |  |
| `expr` | 205 | 48 | 79 | 7 |  |
| `stmt` | 142 | 16 | 55 | 16 |  |
| `scoped` | 130 | 4 | 125 | 16 |  |
| `json` | 129 | 49 | 90 | 1 |  |
| `select` | 114 | 4 | 36 | 3 |  |
| `goroutine` | 90 | 4 | 7 | 2 |  |
| `append` | 79 | 22 | 40 | 2 |  |
| `pointer` | 79 | 10 | 33 | 3 |  |
| `limit` | 67 | 0 | 10 | 67 |  |
| `copy` | 61 | 24 | 39 | 2 |  |
| `func-literal` | 61 | 7 | 57 | 3 |  |
| `contract` | 49 | 8 | 18 | 6 |  |
| `recover` | 47 | 7 | 17 | 2 |  |
| `address-of` | 38 | 0 | 0 | 0 |  |
| `defer` | 18 | 2 | 3 | 1 |  |
| `annotation` | 16 | 1 | 1 | 14 |  |
| `operator` | 10 | 0 | 1 | 0 |  |
| `exit` | 8 | 1 | 1 | 0 |  |
| `closure` | 5 | 0 | 5 | 0 |  |

### Greedy order of classes

Get through with nothing fixed: 7779.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1204 | 8983 |
| 2 | `recursion:through-method` | 1043 | 10026 |
| 3 | `func-value:calls-values` | 465 | 10491 |
| 4 | `recursion:through-value` | 433 | 10924 |
| 5 | `no-entry:std` | 234 | 11158 |
| 6 | `func-value:no-contract` | 205 | 11363 |
| 7 | `recursion:through-format` | 161 | 11524 |
| 8 | `dyntype:assert` | 169 | 11693 |
| 9 | `assign:target` | 160 | 11853 |
| 10 | `global:read` | 164 | 12017 |
| 11 | `error:unknown-origin` | 162 | 12179 |
| 12 | `convert:to-error` | 164 | 12343 |
| 13 | `type:uintptr` | 197 | 12540 |
| 14 | `generic:called` | 169 | 12709 |
| 15 | `convert:iface-no-contract` | 149 | 12858 |
| 16 | `iface-method:no-contract` | 121 | 12979 |
| 17 | `handover:unknown-code` | 119 | 13098 |
| 18 | `format:runs-code` | 113 | 13211 |
| 19 | `dyntype:switch` | 107 | 13318 |
| 20 | `call:builtin` | 85 | 13403 |

### Greedy order of groups

Get through with nothing fixed: 7779.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2849 | 10628 |
| 2 | `func-value` | 731 | 11359 |
| 3 | `convert` | 374 | 11733 |
| 4 | `type` | 548 | 12281 |
| 5 | `no-entry` | 288 | 12569 |
| 6 | `dyntype` | 279 | 12848 |
| 7 | `generic` | 280 | 13128 |
| 8 | `global` | 283 | 13411 |
| 9 | `assign` | 287 | 13698 |
| 10 | `error` | 287 | 13985 |
| 11 | `call` | 181 | 14166 |
| 12 | `format` | 169 | 14335 |
| 13 | `iface-method` | 170 | 14505 |
| 14 | `handover` | 157 | 14662 |
| 15 | `expr` | 153 | 14815 |
| 16 | `json` | 94 | 14909 |
| 17 | `channel` | 86 | 14995 |
| 18 | `stmt` | 102 | 15097 |
| 19 | `scoped` | 89 | 15186 |
| 20 | `select` | 74 | 15260 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 7790.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1207 | 8997 |
| 2 | `recursion:through-method` | 1044 | 10041 |
| 3 | `func-value:calls-values` | 466 | 10507 |
| 4 | `recursion:through-value` | 433 | 10940 |
| 5 | `no-entry:std` | 238 | 11178 |
| 6 | `func-value:no-contract` | 206 | 11384 |
| 7 | `recursion:through-format` | 161 | 11545 |
| 8 | `dyntype:assert` | 169 | 11714 |
| 9 | `error:unknown-origin` | 171 | 11885 |
| 10 | `assign:target` | 161 | 12046 |
| 11 | `global:read` | 172 | 12218 |
| 12 | `convert:to-error` | 165 | 12383 |
| 13 | `type:uintptr` | 197 | 12580 |
| 14 | `generic:called` | 172 | 12752 |
| 15 | `convert:iface-no-contract` | 149 | 12901 |
| 16 | `iface-method:no-contract` | 123 | 13024 |
| 17 | `handover:unknown-code` | 124 | 13148 |
| 18 | `format:runs-code` | 115 | 13263 |
| 19 | `dyntype:switch` | 107 | 13370 |
| 20 | `type:map-key` | 89 | 13459 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 7790.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2853 | 10643 |
| 2 | `func-value` | 734 | 11377 |
| 3 | `convert` | 374 | 11751 |
| 4 | `type` | 555 | 12306 |
| 5 | `no-entry` | 282 | 12588 |
| 6 | `dyntype` | 280 | 12868 |
| 7 | `generic` | 283 | 13151 |
| 8 | `global` | 287 | 13438 |
| 9 | `assign` | 294 | 13732 |
| 10 | `error` | 295 | 14027 |
| 11 | `call` | 183 | 14210 |
| 12 | `format` | 171 | 14381 |
| 13 | `iface-method` | 168 | 14549 |
| 14 | `handover` | 162 | 14711 |
| 15 | `expr` | 156 | 14867 |
| 16 | `json` | 121 | 14988 |
| 17 | `channel` | 88 | 15076 |
| 18 | `scoped` | 89 | 15165 |
| 19 | `select` | 76 | 15241 |
| 20 | `append` | 74 | 15315 |

### Callees without an entry

| callee | class | functions stopped | stopped alone |
| --- | --- | --- | --- |
| `reflect.ValueOf` | `no-entry:std` | 89 | 0 |
| `(reflect.Value).Type` | `no-entry:std` | 85 | 0 |
| `(reflect.Value).Kind` | `no-entry:std` | 69 | 1 |
| `(reflect.Value).Interface` | `no-entry:std` | 59 | 0 |
| `(reflect.Value).Elem` | `no-entry:std` | 45 | 0 |
| `(reflect.Value).Len` | `no-entry:std` | 44 | 0 |
| `(reflect.Value).IsNil` | `no-entry:std` | 42 | 0 |
| `(reflect.Value).Set` | `no-entry:std` | 41 | 1 |
| `(reflect.Value).IsValid` | `no-entry:std` | 36 | 1 |
| `(reflect.Value).Index` | `no-entry:std` | 30 | 0 |
| `flag.Parse` | `no-entry:std` | 30 | 1 |
| `reflect.Indirect` | `no-entry:std` | 25 | 0 |
| `reflect.New` | `no-entry:std` | 24 | 0 |
| `reflect.TypeOf` | `no-entry:std` | 24 | 3 |
| `(reflect.Value).String` | `no-entry:std` | 23 | 0 |
| `(reflect.Value).Bool` | `no-entry:std` | 20 | 0 |
| `(*log/slog.Logger).Error` | `no-entry:std` | 14 | 0 |
| `(*net/url.URL).String` | `no-entry:std` | 14 | 3 |
| `(reflect.Value).Int` | `no-entry:std` | 14 | 0 |
| `(reflect.Value).MapIndex` | `no-entry:std` | 14 | 0 |
| `context.WithValue` | `no-entry:std` | 14 | 2 |
| `(reflect.Value).Field` | `no-entry:std` | 13 | 0 |
| `(*strings.Replacer).Replace` | `no-entry:std` | 12 | 10 |
| `(reflect.Value).Float` | `no-entry:std` | 12 | 0 |
| `bytes.NewReader` | `no-entry:std` | 12 | 1 |
| `(*log/slog.Logger).Info` | `no-entry:std` | 11 | 1 |
| `(*net/http.Client).Do` | `no-entry:std` | 11 | 0 |
| `(reflect.Value).FieldByIndex` | `no-entry:std` | 11 | 0 |
| `context.WithTimeout` | `no-entry:std` | 11 | 0 |
| `flag.Args` | `no-entry:std` | 11 | 0 |
| `(reflect.Value).MapKeys` | `no-entry:std` | 10 | 0 |
| `(reflect.Value).Uint` | `no-entry:std` | 10 | 0 |
| `net/http.ListenAndServe` | `no-entry:std` | 10 | 0 |
| `net/http.NewRequestWithContext` | `no-entry:std` | 10 | 0 |
| `os/exec.CommandContext` | `no-entry:std` | 10 | 0 |
| `(reflect.Value).CanSet` | `no-entry:std` | 9 | 0 |
| `(reflect.Value).SetMapIndex` | `no-entry:std` | 9 | 0 |
| `flag.PrintDefaults` | `no-entry:std` | 9 | 4 |
| `reflect.MakeSlice` | `no-entry:std` | 9 | 0 |
| `reflect.Zero` | `no-entry:std` | 9 | 0 |
| `(*go/token.FileSet).Position` | `no-entry:std` | 8 | 0 |
| `(*os.Process).Kill` | `no-entry:std` | 8 | 0 |
| `(crypto.Hash).Available` | `no-entry:std` | 8 | 0 |
| `(reflect.Value).CanAddr` | `no-entry:std` | 8 | 0 |
| `context.WithCancel` | `no-entry:std` | 8 | 0 |
| `crypto/rand.Text` | `no-entry:std` | 8 | 0 |
| `encoding/pem.Decode` | `no-entry:std` | 8 | 0 |
| `reflect.MakeMap` | `no-entry:std` | 8 | 0 |
| `io.Copy` | `no-entry:impossible` | 7 | 0 |
| `(*golang.org/x/oauth2.Config).Exchange` | `no-entry:other` | 7 | 0 |

### Refusals made only when a proof fails

A census proves nothing, so it makes these wherever they are reached; the prover would often prove what they ask.

| class | functions met in | the only thing met | top details |
| --- | --- | --- | --- |
| `error:compare-unproved` | 35 | 0 |  |
| `format:length-unknown` | 10 | 1 |  |
| `global:unreliable` | 30 | 11 |  |
| `handover:apart-unproved` | 1 | 1 |  |

### Panics of the verifier (limit:internal)

- `compress/flate.(*fastEncL1).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x13067a8?, 0x138fb77bdbc0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL2).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x13067a8?, 0x138fb77da780}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL3).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x13067a8?, 0x138fb77ef380}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL4).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x13067a8?, 0x138fb79082c0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL5).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x13067a8?, 0x138fb7911440}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL6).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x13067a8?, 0x138fb7936140}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `crypto/tls.(*permanentError).Unwrap`: internal error: e.err at /home/spachava/.local/share/mise/installs/go/1.27.3/src/crypto/tls/conn.go:192:52 is checked as a conversion to error, which the list of conversions does not have there; at (*fnVerifier).evalConverted < (*fnVerifier).evalAs < (*fnVerifier).returnStmt < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).verify
- `os.Getwd`: runtime error: slice bounds out of range [58:57]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/coder/acp-go-sdk/example/gemini.main`: runtime error: slice bounds out of range [990:989]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/modelcontextprotocol/go-sdk/mcp.(*streamableServerConn).Write`: runtime error: slice bounds out of range [:-1]; at (*fnVerifier).rangeStmt.func8() < (*fnVerifier).unsupported < (*fnVerifier).branch < (*fnVerifier).appendTo < (*fnVerifier).assign < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt

## All corpora, each module weighted equally

- functions with a body: 36.0, of which not loaded: 1.1
- get through: 19.6 (54.4%), of which 0.0 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 1.4, with 10.0 statements not entered
- reach what only a declaration of the trust file allows: 0.5
- assume a callee, method, or function type of the module with the weakest contract: 17.6

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry:std` | 5.5 | 2.1 | 4.0 | 0.1 | `reflect.ValueOf` (1.0, 0.0); `(reflect.Value).Type` (0.9, 0.0); `(reflect.Value).Kind` (0.8, 0.0) |
| `recursion:through-call` | 3.5 | 0.9 | 1.6 | 0.1 | `reflect.ValueOf` (0.6, 0.1); `(reflect.Value).Kind` (0.4, 0.0); `(*bufio.Reader).UnreadRune` (0.2, 0.2) |
| `iface-method:no-contract` | 1.6 | 0.2 | 0.4 | 0.1 | `(reflect.Type).Kind` (0.6, 0.1); `(reflect.Type).Elem` (0.5, 0.0); `(reflect.Type).Key` (0.2, 0.0) |
| `recursion:through-value` | 1.3 | 0.7 | 0.9 | 0.0 | `cb` (0.5, 0.4); `fn` (0.1, 0.0); `apply` (0.1, 0.0) |
| `recursion:through-method` | 1.2 | 0.4 | 0.6 | 0.1 | `(github.com/go-sql-driver/mysql.Logger).Print` (0.3, 0.1); `(io.Closer).Close` (0.1, 0.0); `(io.Writer).Write` (0.1, 0.0) |
| `generic:declared` | 1.2 | 0.0 | 1.2 | 1.2 |  |
| `package:not-loaded` | 1.1 | 0.0 | 1.1 | 1.1 |  |
| `format:runs-code` | 1.1 | 0.2 | 0.3 | 0.1 |  |
| `error:unknown-origin` | 1.0 | 0.1 | 0.3 | 0.0 | `formatted` (0.8, 0.1); `Error called` (0.2, 0.0); `errors.Is` (0.1, 0.0) |
| `func-value:calls-values` | 0.8 | 0.3 | 0.5 | 0.0 |  |
| `func-value:no-contract` | 0.8 | 0.2 | 0.3 | 0.0 | `func() time.Time` (0.1, 0.0); `func(github.com/felixge/httpsnoop.WriteHeaderFunc) github.com/felixge/httpsnoop.WriteHeaderFunc` (0.1, 0.0); `func()` (0.1, 0.0) |
| `assign:target` | 0.7 | 0.1 | 0.3 | 0.0 |  |
| `convert:value` | 0.6 | 0.4 | 0.5 | 0.0 | `[]rune to string` (0.3, 0.2); `string to []rune` (0.2, 0.1); `unsafe.Pointer to *string` (0.0, 0.0) |
| `channel:use` | 0.5 | 0.1 | 0.3 | 0.0 | `chan struct{}` (0.2, 0.0); `<-chan struct{}` (0.2, 0.0); `<-chan time.Time` (0.1, 0.0) |
| `global:read` | 0.4 | 0.2 | 0.3 | 0.0 |  |
| `handover:unknown-code` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `scoped:kept` | 0.4 | 0.0 | 0.4 | 0.0 |  |
| `dyntype:assert` | 0.3 | 0.0 | 0.1 | 0.0 |  |
| `convert:to-error` | 0.3 | 0.1 | 0.1 | 0.0 |  |
| `generic:called` | 0.3 | 0.2 | 0.2 | 0.0 | `github.com/aymanbagabas/go-udiff/lcs.commonPrefixLen` (0.0, 0.0); `github.com/aymanbagabas/go-udiff/lcs.commonSuffixLen` (0.0, 0.0); `github.com/google/jsonschema-go/jsonschema.Ptr` (0.0, 0.0) |
| `expr:index` | 0.3 | 0.1 | 0.2 | 0.0 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (0.1, 0.0); `map[*go/ast.Ident]go/types.Object` (0.0, 0.0); `map[float64]string` (0.0, 0.0) |
| `type:map-key` | 0.3 | 0.0 | 0.2 | 0.0 | `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (0.1, 0.0); `map[reflect.Type]bool` (0.0, 0.0); `map[interface{}]interface{}` (0.0, 0.0) |
| `json:decode` | 0.3 | 0.1 | 0.1 | 0.0 |  |
| `format:slice-pack` | 0.3 | 0.2 | 0.2 | 0.0 |  |
| `convert:iface-no-contract` | 0.2 | 0.1 | 0.1 | 0.0 | `(go/ast.Visitor).Visit` (0.1, 0.0); `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (0.1, 0.0); `(encoding/json/v2.Marshaler).MarshalJSON` (0.0, 0.0) |
| `no-entry:other` | 0.2 | 0.0 | 0.1 | 0.0 | `(*golang.org/x/oauth2.Config).Exchange` (0.1, 0.0); `github.com/go-jose/go-jose/v4.ParseSigned` (0.1, 0.0); `(*golang.org/x/oauth2.Token).Extra` (0.0, 0.0) |
| `json:encode` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `call:multi-value-args` | 0.2 | 0.2 | 0.2 | 0.0 |  |
| `recursion:through-format` | 0.2 | 0.0 | 0.1 | 0.0 | `(*github.com/BurntSushi/toml.parser).bug` (0.1, 0.0); `fmt.Errorf` (0.1, 0.0); `(*github.com/pelletier/go-toml.tomlParser).raiseError` (0.0, 0.0) |
| `func-literal:value` | 0.2 | 0.0 | 0.2 | 0.0 |  |
| `convert:multi-value` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `select:statement` | 0.2 | 0.0 | 0.1 | 0.0 |  |
| `copy:elements` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `goroutine:go` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `convert:unplaced` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `call:initialiser-only` | 0.2 | 0.1 | 0.1 | 0.0 |  |
| `dyntype:switch` | 0.2 | 0.0 | 0.0 | 0.0 |  |
| `stmt:range-other` | 0.1 | 0.0 | 0.0 | 0.0 | `map[float64]string` (0.1, 0.0); `map[interface{}]struct{}` (0.0, 0.0); `map[reflect.Value]struct{}` (0.0, 0.0) |
| `call:builtin` | 0.1 | 0.0 | 0.0 | 0.0 | `close` (0.1, 0.0); `copy` (0.0, 0.0); `imag` (0.0, 0.0) |
| `address-of:other` | 0.1 | 0.0 | 0.0 | 0.0 | `v` (0.0, 0.0); `elements` (0.0, 0.0); `claims` (0.0, 0.0) |
| `assign:multi-value` | 0.1 | 0.0 | 0.1 | 0.0 |  |
| `append:in-expression` | 0.1 | 0.1 | 0.1 | 0.0 |  |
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
| `recursion:through-trusted` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `limit:internal` | 0.0 | 0.0 | 0.0 | 0.0 |  |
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
| `no-entry` | 5.7 | 2.2 | 4.2 | 0.1 |  |
| `recursion` | 5.5 | 2.3 | 3.2 | 0.1 |  |
| `generic` | 1.8 | 0.2 | 1.5 | 1.2 |  |
| `func-value` | 1.6 | 0.5 | 0.8 | 0.1 |  |
| `iface-method` | 1.6 | 0.2 | 0.4 | 0.1 |  |
| `convert` | 1.4 | 0.7 | 0.8 | 0.0 |  |
| `format` | 1.3 | 0.4 | 0.5 | 0.1 |  |
| `error` | 1.1 | 0.2 | 0.3 | 0.0 |  |
| `package` | 1.1 | 0.0 | 1.1 | 1.1 |  |
| `assign` | 0.7 | 0.2 | 0.3 | 0.0 |  |
| `json` | 0.6 | 0.2 | 0.3 | 0.0 |  |
| `global` | 0.5 | 0.2 | 0.3 | 0.0 |  |
| `type` | 0.5 | 0.1 | 0.4 | 0.0 |  |
| `call` | 0.5 | 0.3 | 0.4 | 0.0 |  |
| `channel` | 0.5 | 0.1 | 0.3 | 0.0 |  |
| `dyntype` | 0.5 | 0.0 | 0.1 | 0.0 |  |
| `handover` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `expr` | 0.4 | 0.1 | 0.2 | 0.0 |  |
| `scoped` | 0.4 | 0.0 | 0.4 | 0.0 |  |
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

Get through with nothing fixed: 19.6.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 2.1 | 21.7 |
| 2 | `recursion:through-call` | 1.4 | 23.1 |
| 3 | `recursion:through-value` | 0.8 | 23.9 |
| 4 | `iface-method:no-contract` | 0.6 | 24.5 |
| 5 | `recursion:through-method` | 0.6 | 25.1 |
| 6 | `format:runs-code` | 0.6 | 25.7 |
| 7 | `func-value:calls-values` | 0.5 | 26.2 |
| 8 | `convert:value` | 0.4 | 26.6 |
| 9 | `error:unknown-origin` | 0.4 | 27.0 |
| 10 | `func-value:no-contract` | 0.3 | 27.3 |
| 11 | `global:read` | 0.3 | 27.6 |
| 12 | `scoped:kept` | 0.3 | 27.9 |
| 13 | `assign:target` | 0.3 | 28.2 |
| 14 | `format:slice-pack` | 0.2 | 28.4 |
| 15 | `generic:called` | 0.2 | 28.6 |
| 16 | `call:multi-value-args` | 0.2 | 28.8 |
| 17 | `convert:iface-no-contract` | 0.2 | 29.0 |
| 18 | `handover:unknown-code` | 0.2 | 29.2 |
| 19 | `channel:use` | 0.2 | 29.4 |
| 20 | `dyntype:assert` | 0.2 | 29.6 |

### Greedy order of groups

Get through with nothing fixed: 19.6.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2.3 | 21.9 |
| 2 | `no-entry` | 2.7 | 24.6 |
| 3 | `convert` | 0.9 | 25.5 |
| 4 | `func-value` | 0.9 | 26.3 |
| 5 | `iface-method` | 0.7 | 27.0 |
| 6 | `format` | 0.8 | 27.9 |
| 7 | `error` | 0.6 | 28.5 |
| 8 | `call` | 0.4 | 28.9 |
| 9 | `global` | 0.4 | 29.2 |
| 10 | `assign` | 0.3 | 29.6 |
| 11 | `json` | 0.4 | 30.0 |
| 12 | `generic` | 0.4 | 30.3 |
| 13 | `scoped` | 0.3 | 30.6 |
| 14 | `type` | 0.3 | 30.9 |
| 15 | `expr` | 0.3 | 31.2 |
| 16 | `func-literal` | 0.3 | 31.5 |
| 17 | `handover` | 0.3 | 31.8 |
| 18 | `dyntype` | 0.4 | 32.2 |
| 19 | `copy` | 0.3 | 32.4 |
| 20 | `channel` | 0.2 | 32.7 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 19.6.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 2.1 | 21.8 |
| 2 | `recursion:through-call` | 1.4 | 23.1 |
| 3 | `recursion:through-value` | 0.8 | 23.9 |
| 4 | `iface-method:no-contract` | 0.6 | 24.5 |
| 5 | `recursion:through-method` | 0.6 | 25.2 |
| 6 | `format:runs-code` | 0.6 | 25.8 |
| 7 | `func-value:calls-values` | 0.5 | 26.3 |
| 8 | `error:unknown-origin` | 0.5 | 26.7 |
| 9 | `convert:value` | 0.4 | 27.2 |
| 10 | `func-value:no-contract` | 0.3 | 27.5 |
| 11 | `global:read` | 0.3 | 27.8 |
| 12 | `scoped:kept` | 0.3 | 28.1 |
| 13 | `assign:target` | 0.3 | 28.3 |
| 14 | `format:slice-pack` | 0.2 | 28.6 |
| 15 | `generic:called` | 0.2 | 28.8 |
| 16 | `handover:unknown-code` | 0.2 | 29.0 |
| 17 | `call:multi-value-args` | 0.2 | 29.2 |
| 18 | `convert:iface-no-contract` | 0.2 | 29.4 |
| 19 | `channel:use` | 0.2 | 29.6 |
| 20 | `dyntype:assert` | 0.2 | 29.8 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 19.6.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2.3 | 22.0 |
| 2 | `no-entry` | 2.6 | 24.6 |
| 3 | `convert` | 0.9 | 25.5 |
| 4 | `func-value` | 0.9 | 26.4 |
| 5 | `iface-method` | 0.7 | 27.1 |
| 6 | `format` | 0.8 | 27.9 |
| 7 | `error` | 0.6 | 28.5 |
| 8 | `call` | 0.4 | 28.9 |
| 9 | `global` | 0.4 | 29.3 |
| 10 | `json` | 0.4 | 29.7 |
| 11 | `assign` | 0.4 | 30.1 |
| 12 | `generic` | 0.4 | 30.5 |
| 13 | `type` | 0.3 | 30.8 |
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
| `reflect.TypeOf` | `no-entry:std` | 0.2 | 0.0 |
| `(reflect.Value).Bool` | `no-entry:std` | 0.2 | 0.0 |
| `sync/atomic.AddUint64` | `no-entry:std` | 0.2 | 0.2 |
| `sync/atomic.LoadUint64` | `no-entry:std` | 0.2 | 0.2 |
| `sync/atomic.StoreUint64` | `no-entry:std` | 0.2 | 0.2 |
| `(reflect.Value).MapIndex` | `no-entry:std` | 0.2 | 0.0 |
| `(reflect.Value).FieldByIndex` | `no-entry:std` | 0.2 | 0.0 |
| `flag.Parse` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).SetMapIndex` | `no-entry:std` | 0.1 | 0.0 |
| `(*strings.Replacer).Replace` | `no-entry:std` | 0.1 | 0.1 |
| `(reflect.Value).CanAddr` | `no-entry:std` | 0.1 | 0.0 |
| `(reflect.Value).FieldByName` | `no-entry:std` | 0.1 | 0.0 |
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
| `(*go/types.Named).Underlying` | `no-entry:std` | 0.1 | 0.0 |

### Refusals made only when a proof fails

A census proves nothing, so it makes these wherever they are reached; the prover would often prove what they ask.

| class | functions met in | the only thing met | top details |
| --- | --- | --- | --- |
| `error:compare-unproved` | 0.0 | 0.0 |  |
| `format:length-unknown` | 0.0 | 0.0 |  |
| `global:unreliable` | 0.0 | 0.0 |  |
| `handover:apart-unproved` | 0.0 | 0.0 |  |

### Panics of the verifier (limit:internal)

- `compress/flate.(*fastEncL1).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x13067a8?, 0x138fb77bdbc0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL2).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x13067a8?, 0x138fb77da780}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL3).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x13067a8?, 0x138fb77ef380}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL4).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x13067a8?, 0x138fb79082c0}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL5).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x13067a8?, 0x138fb7911440}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL6).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x13067a8?, 0x138fb7936140}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `crypto/tls.(*permanentError).Unwrap`: internal error: e.err at /home/spachava/.local/share/mise/installs/go/1.27.3/src/crypto/tls/conn.go:192:52 is checked as a conversion to error, which the list of conversions does not have there; at (*fnVerifier).evalConverted < (*fnVerifier).evalAs < (*fnVerifier).returnStmt < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).verify
- `os.Getwd`: runtime error: slice bounds out of range [58:57]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/coder/acp-go-sdk/example/gemini.main`: runtime error: slice bounds out of range [990:989]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/modelcontextprotocol/go-sdk/mcp.(*streamableServerConn).Write`: runtime error: slice bounds out of range [:-1]; at (*fnVerifier).rangeStmt.func8() < (*fnVerifier).unsupported < (*fnVerifier).branch < (*fnVerifier).appendTo < (*fnVerifier).assign < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt


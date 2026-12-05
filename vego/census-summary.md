A function that gets through met no refusal of vego on the weakest contract, `// @Ensures True`; it is not verified. The census ran as a project that declares `sizes` and `inputs` in its trust file, and proved nothing.

## Corpus laas without vego

- functions with a body: 2184, of which not loaded: 1834
- get through: 186 (8.5%), of which 0 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 1, with 5 statements not entered
- reach what only a declaration of the trust file allows: 23
- assume a callee, method, or function type of the module with the weakest contract: 231

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `package:not-loaded` | 1834 | 0 | 1834 | 1834 |  |
| `no-entry:std` | 85 | 38 | 71 | 0 | `os.Stat` (8, 0); `(*sync.Cond).Broadcast` (6, 1); `(*go/token.FileSet).Position` (5, 0) |
| `recursion:through-method` | 26 | 10 | 20 | 0 | `(github.com/spachava753/laas/vego/internal/logic.Env).Qualified` (23, 7); `(github.com/spachava753/laas/vego/internal/logic.Env).Path` (4, 0); `(github.com/spachava753/laas/vego/internal/logic.Typer).PathType` (3, 0) |
| `recursion:through-call` | 25 | 4 | 9 | 0 | `(*sync/atomic.Pointer[T]).CompareAndSwap` (9, 0); `(*sync/atomic.Pointer[T]).Load` (8, 1); `(*sync.Cond).Broadcast` (7, 1) |
| `error:unknown-origin` | 23 | 4 | 5 | 0 | `formatted` (13, 3); `errors.Is` (7, 0); `Error called` (4, 1) |
| `recursion:through-value` | 14 | 2 | 6 | 0 | `paused` (7, 0); `compare` (2, 2); `match` (2, 0) |
| `type:map-key` | 14 | 2 | 11 | 0 | `map[*github.com/spachava753/laas/cmd/vegocensus.fn]float64` (9, 2); `map[*github.com/spachava753/laas/vego/internal/logic.Term]int` (1, 0); `map[[32]byte]bool` (1, 0) |
| `assign:target` | 13 | 0 | 2 | 0 |  |
| `func-value:no-contract` | 12 | 2 | 3 | 0 | `func(*golang.org/x/tools/go/analysis.Pass) (any, error)` (3, 0); `func()` (2, 1); `func() int64` (1, 0) |
| `handover:unknown-code` | 12 | 0 | 1 | 0 |  |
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
| `func-value:calls-values` | 1 | 0 | 0 | 0 |  |
| `generic:declared` | 1 | 0 | 1 | 1 |  |
| `no-entry:impossible` | 1 | 0 | 0 | 0 | `io.Copy` (1, 0) |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `package` | 1834 | 0 | 1834 | 1834 |  |
| `no-entry` | 85 | 40 | 73 | 0 |  |
| `recursion` | 56 | 19 | 35 | 0 |  |
| `error` | 23 | 4 | 5 | 0 |  |
| `type` | 17 | 6 | 14 | 0 |  |
| `generic` | 14 | 1 | 6 | 1 |  |
| `assign` | 13 | 1 | 4 | 0 |  |
| `func-value` | 13 | 2 | 3 | 0 |  |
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

Get through with nothing fixed: 186.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 38 | 224 |
| 2 | `recursion:through-method` | 10 | 234 |
| 3 | `error:unknown-origin` | 9 | 243 |
| 4 | `func-value:no-contract` | 6 | 249 |
| 5 | `type:map-key` | 5 | 254 |
| 6 | `recursion:through-call` | 4 | 258 |
| 7 | `recursion:through-value` | 7 | 265 |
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

Get through with nothing fixed: 186.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 40 | 226 |
| 2 | `recursion` | 21 | 247 |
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

Get through with nothing fixed: 186.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 40 | 226 |
| 2 | `recursion:through-method` | 10 | 236 |
| 3 | `error:unknown-origin` | 9 | 245 |
| 4 | `func-value:no-contract` | 6 | 251 |
| 5 | `recursion:through-call` | 5 | 256 |
| 6 | `recursion:through-value` | 6 | 262 |
| 7 | `type:map-key` | 6 | 268 |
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

Get through with nothing fixed: 186.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 40 | 226 |
| 2 | `recursion` | 21 | 247 |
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
- get through: 127 (66.5%), of which 1 only past refusals made when a proof fails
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
| `func-value:calls-values` | 3 | 3 | 3 | 0 |  |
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
| `no-entry` | 9 | 2 | 6 | 0 |  |
| `iface-method` | 8 | 6 | 6 | 0 |  |
| `error` | 7 | 1 | 1 | 0 |  |
| `func-value` | 4 | 3 | 3 | 0 |  |
| `json` | 4 | 1 | 4 | 0 |  |
| `generic` | 3 | 0 | 1 | 1 |  |
| `recursion` | 3 | 3 | 3 | 0 |  |
| `handover` | 2 | 0 | 1 | 0 |  |
| `append` | 1 | 0 | 0 | 0 |  |
| `call` | 1 | 0 | 0 | 0 |  |
| `convert` | 1 | 0 | 0 | 0 |  |
| `format` | 1 | 0 | 0 | 0 |  |
| `global` | 1 | 0 | 1 | 0 |  |
| `scoped` | 1 | 0 | 1 | 0 |  |

### Greedy order of classes

Get through with nothing fixed: 127.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `iface-method:no-contract` | 6 | 133 |
| 2 | `func-value:calls-values` | 3 | 136 |
| 3 | `recursion:through-method` | 3 | 139 |
| 4 | `no-entry:std` | 2 | 141 |
| 5 | `error:unknown-origin` | 2 | 143 |
| 6 | `handover:unknown-code` | 1 | 144 |
| 7 | `json:decode` | 1 | 145 |
| 8 | `json:form` | 1 | 146 |

### Greedy order of groups

Get through with nothing fixed: 127.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `iface-method` | 6 | 133 |
| 2 | `func-value` | 3 | 136 |
| 3 | `no-entry` | 3 | 139 |
| 4 | `recursion` | 3 | 142 |
| 5 | `error` | 2 | 144 |
| 6 | `json` | 2 | 146 |
| 7 | `generic` | 2 | 148 |
| 8 | `append` | 1 | 149 |
| 9 | `handover` | 1 | 150 |
| 10 | `global` | 1 | 151 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 127.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `iface-method:no-contract` | 6 | 133 |
| 2 | `func-value:calls-values` | 3 | 136 |
| 3 | `recursion:through-method` | 3 | 139 |
| 4 | `no-entry:std` | 2 | 141 |
| 5 | `error:unknown-origin` | 2 | 143 |
| 6 | `func-value:no-contract` | 1 | 144 |
| 7 | `generic:iterator` | 1 | 145 |
| 8 | `handover:unknown-code` | 1 | 146 |
| 9 | `json:decode` | 1 | 147 |
| 10 | `json:form` | 1 | 148 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 127.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `iface-method` | 6 | 133 |
| 2 | `func-value` | 3 | 136 |
| 3 | `no-entry` | 3 | 139 |
| 4 | `recursion` | 3 | 142 |
| 5 | `error` | 2 | 144 |
| 6 | `json` | 2 | 146 |
| 7 | `generic` | 2 | 148 |
| 8 | `append` | 1 | 149 |
| 9 | `handover` | 1 | 150 |
| 10 | `global` | 1 | 151 |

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
- not looked at in full (a statement no attempt entered, or the census stopped): 268, with 2921 statements not entered
- reach what only a declaration of the trust file allows: 51
- assume a callee, method, or function type of the module with the weakest contract: 7209

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion:through-call` | 2790 | 1144 | 1875 | 59 | `(*sync.Pool).Get` (181, 38); `(*sync.Pool).Put` (177, 87); `(*sync.Once).Do` (141, 48) |
| `recursion:through-method` | 1967 | 701 | 1106 | 43 | `(io.Writer).Write` (178, 61); `(go/ast.Node).Pos` (143, 30); `(io.Reader).Read` (105, 48) |
| `func-value:calls-values` | 798 | 185 | 336 | 22 |  |
| `recursion:through-value` | 570 | 153 | 266 | 12 | `fn` (94, 30); `f` (74, 34); `state` (20, 4) |
| `type:uintptr` | 388 | 86 | 275 | 11 | `uintptr` (168, 37); `reflect.flag` (134, 36); `syscall.Errno` (115, 9) |
| `dyntype:assert` | 355 | 39 | 165 | 9 |  |
| `func-value:no-contract` | 339 | 62 | 134 | 16 | `func()` (53, 6); `encoding/json/v2.marshaler` (18, 0); `encoding/json/v2.unmarshaler` (17, 0) |
| `assign:target` | 301 | 76 | 141 | 7 |  |
| `convert:to-error` | 274 | 35 | 71 | 9 |  |
| `global:read` | 230 | 51 | 127 | 12 |  |
| `type:unsafe-pointer` | 201 | 15 | 107 | 8 | `unsafe.Pointer` (201, 15) |
| `convert:value` | 182 | 6 | 6 | 7 | `uintptr to int` (20, 0); `unsafe.Pointer to *internal/unsafeheader.Slice` (17, 0); `unsafe.Pointer to *reflect.structType` (15, 0) |
| `error:unknown-origin` | 180 | 22 | 29 | 10 | `formatted` (86, 6); `Error called` (68, 15); `errors.Is` (19, 0) |
| `generic:called` | 165 | 38 | 81 | 6 | `os.doInRoot` (15, 0); `reflect.TypeAssert` (14, 0); `encoding/json/internal/jsonwire.NewInvalidCharacterError` (11, 0) |
| `generic:declared` | 163 | 0 | 163 | 163 |  |
| `channel:use` | 147 | 16 | 62 | 4 | `<-chan struct{}` (56, 0); `chan struct{}` (45, 2); `chan bool` (20, 1) |
| `dyntype:switch` | 141 | 20 | 57 | 2 |  |
| `call:builtin` | 136 | 44 | 52 | 1 | `clear` (37, 14); `imag` (29, 0); `real` (28, 0) |
| `convert:iface-no-contract` | 127 | 19 | 46 | 1 | `(text/template/parse.Node).Position` (23, 11); `(go/types.Object).Exported` (20, 1); `(sync.Locker).Lock` (12, 0) |
| `global:followed-code` | 127 | 0 | 18 | 1 |  |
| `type:array-in-struct` | 119 | 59 | 105 | 3 | `numbers: *image/jpeg.decoder` (30, 14); `numbers: *compress/flate.huffmanEncoder` (26, 13); `numbers: *image/jpeg.encoder` (13, 8) |
| `type:map-key` | 119 | 17 | 67 | 3 | `go/ast.CommentMap` (6, 0); `map[*crypto/x509.policyGraphNode]bool` (5, 1); `map[*encoding/gob.typeInfo]bool` (5, 0) |
| `package:not-loaded` | 116 | 0 | 116 | 116 |  |
| `handover:unknown-code` | 111 | 17 | 27 | 5 |  |
| `recursion:through-format` | 110 | 25 | 40 | 5 | `fmt.Errorf` (70, 3); `fmt.Sprintf` (24, 10); `log.Printf` (11, 8) |
| `expr:index` | 91 | 3 | 15 | 3 | `[128]byte` (9, 0); `[1]uintptr` (6, 0); `[50]uintptr` (6, 0) |
| `recursion:through-trusted` | 82 | 21 | 39 | 7 |  |
| `format:runs-code` | 74 | 14 | 19 | 2 |  |
| `error:sentinel` | 70 | 12 | 29 | 3 |  |
| `generic:method-call` | 65 | 25 | 39 | 2 |  |
| `type:array` | 65 | 12 | 22 | 0 | `numbers: [1]uintptr` (6, 0); `numbers: [50]uintptr` (6, 0); `structs: [16]unicode/utf8.acceptRange` (6, 4) |
| `select:statement` | 62 | 4 | 16 | 2 |  |
| `expr:value-shape` | 54 | 32 | 38 | 2 |  |
| `type:complex` | 52 | 8 | 38 | 3 | `complex128` (52, 8); `complex64` (1, 0) |
| `goroutine:go` | 51 | 2 | 4 | 2 |  |
| `append:in-expression` | 47 | 15 | 29 | 2 |  |
| `contract:unusable` | 43 | 4 | 14 | 3 |  |
| `format:slice-pack` | 40 | 11 | 32 | 0 |  |
| `assign:multi-value` | 36 | 1 | 21 | 0 |  |
| `generic:type-args` | 36 | 8 | 14 | 0 |  |
| `pointer:to-non-struct` | 36 | 2 | 9 | 2 | `*unsafe.Pointer` (13, 0); `*uintptr` (10, 0); `*encoding/json/v2.seenPointers` (7, 0) |
| `limit:paths` | 35 | 0 | 2 | 35 |  |
| `recover:call` | 35 | 10 | 16 | 1 |  |
| `stmt:goto` | 34 | 3 | 12 | 10 |  |
| `func-value:trusted-callee` | 33 | 0 | 7 | 3 |  |
| `pointer:to-array` | 33 | 7 | 17 | 0 | `numbers: *hash/crc32.Table` (4, 0); `arrays: *hash/crc32.slicing8Table` (3, 0); `numbers: image/jpeg.block` (3, 0) |
| `convert:iface-by-contract` | 32 | 0 | 6 | 3 |  |
| `scoped:kept` | 31 | 1 | 25 | 3 |  |
| `convert:iface-states` | 30 | 4 | 7 | 1 |  |
| `copy:elements` | 29 | 6 | 12 | 2 |  |
| `convert:multi-value` | 28 | 1 | 6 | 1 |  |
| `scoped:written` | 27 | 0 | 22 | 3 |  |
| `generic:iterator` | 26 | 8 | 10 | 1 |  |
| `stmt:expression` | 25 | 0 | 8 | 1 |  |
| `stmt:range-other` | 24 | 0 | 6 | 0 | `map[*crypto/x509.policyGraphNode]bool` (3, 0); `map[net.Conn]net/http.ConnState` (3, 0); `go/ast.CommentMap` (2, 0) |
| `func-literal:signature` | 22 | 0 | 22 | 1 |  |
| `convert:unplaced` | 20 | 0 | 0 | 0 |  |
| `global:assign` | 17 | 3 | 4 | 0 |  |
| `func-value:made-from` | 14 | 0 | 6 | 0 |  |
| `call:multi-value-args` | 13 | 4 | 8 | 0 |  |
| `convert:iface-wraps-writer` | 13 | 0 | 1 | 2 |  |
| `scoped:hidden` | 12 | 2 | 12 | 1 |  |
| `func-value:method-expr` | 11 | 1 | 5 | 2 |  |
| `type:iface-literal` | 11 | 2 | 5 | 0 | `net.Error` (10, 2); `testing.fuzzCrashError` (1, 0) |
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
| `defer:form` | 5 | 0 | 1 | 0 |  |
| `stmt:range-form` | 5 | 2 | 3 | 0 |  |
| `func-value:method-value` | 3 | 0 | 1 | 0 |  |
| `json:encode` | 3 | 0 | 2 | 0 |  |
| `annotation:unreadable` | 2 | 0 | 0 | 1 |  |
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
| `recursion` | 4269 | 2429 | 3326 | 71 |  |
| `func-value` | 1080 | 259 | 489 | 31 |  |
| `type` | 805 | 218 | 622 | 16 |  |
| `convert` | 664 | 68 | 143 | 21 |  |
| `dyntype` | 456 | 59 | 222 | 11 |  |
| `generic` | 445 | 79 | 307 | 172 |  |
| `global` | 364 | 57 | 154 | 13 |  |
| `assign` | 313 | 84 | 162 | 7 |  |
| `error` | 244 | 34 | 58 | 12 |  |
| `call` | 151 | 48 | 60 | 1 |  |
| `channel` | 147 | 16 | 62 | 4 |  |
| `expr` | 144 | 35 | 53 | 5 |  |
| `package` | 116 | 0 | 116 | 116 |  |
| `format` | 114 | 25 | 51 | 2 |  |
| `handover` | 112 | 17 | 27 | 5 |  |
| `stmt` | 88 | 5 | 29 | 11 |  |
| `pointer` | 69 | 9 | 26 | 2 |  |
| `select` | 62 | 4 | 16 | 2 |  |
| `scoped` | 61 | 3 | 59 | 5 |  |
| `limit` | 54 | 0 | 9 | 54 |  |
| `goroutine` | 51 | 2 | 4 | 2 |  |
| `append` | 47 | 15 | 29 | 2 |  |
| `contract` | 43 | 4 | 14 | 3 |  |
| `copy` | 35 | 8 | 18 | 2 |  |
| `recover` | 35 | 10 | 16 | 1 |  |
| `func-literal` | 31 | 6 | 29 | 1 |  |
| `json` | 12 | 5 | 10 | 0 |  |
| `defer` | 11 | 1 | 3 | 0 |  |
| `iface-method` | 7 | 2 | 7 | 0 |  |
| `operator` | 7 | 0 | 1 | 0 |  |
| `exit` | 6 | 0 | 0 | 0 |  |
| `annotation` | 2 | 0 | 0 | 1 |  |
| `closure` | 2 | 0 | 2 | 0 |  |

### Greedy order of classes

Get through with nothing fixed: 4691.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1144 | 5835 |
| 2 | `recursion:through-method` | 929 | 6764 |
| 3 | `func-value:calls-values` | 380 | 7144 |
| 4 | `recursion:through-value` | 292 | 7436 |
| 5 | `func-value:no-contract` | 154 | 7590 |
| 6 | `dyntype:assert` | 147 | 7737 |
| 7 | `type:uintptr` | 131 | 7868 |
| 8 | `convert:to-error` | 168 | 8036 |
| 9 | `global:read` | 128 | 8164 |
| 10 | `assign:target` | 137 | 8301 |
| 11 | `generic:called` | 108 | 8409 |
| 12 | `error:unknown-origin` | 88 | 8497 |
| 13 | `convert:iface-no-contract` | 83 | 8580 |
| 14 | `dyntype:switch` | 79 | 8659 |
| 15 | `type:array-in-struct` | 76 | 8735 |
| 16 | `call:builtin` | 77 | 8812 |
| 17 | `global:followed-code` | 69 | 8881 |
| 18 | `recursion:through-format` | 68 | 8949 |
| 19 | `recursion:through-trusted` | 59 | 9008 |
| 20 | `handover:unknown-code` | 54 | 9062 |

### Greedy order of groups

Get through with nothing fixed: 4691.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2429 | 7120 |
| 2 | `func-value` | 588 | 7708 |
| 3 | `type` | 314 | 8022 |
| 4 | `convert` | 430 | 8452 |
| 5 | `dyntype` | 250 | 8702 |
| 6 | `global` | 217 | 8919 |
| 7 | `assign` | 207 | 9126 |
| 8 | `generic` | 214 | 9340 |
| 9 | `error` | 176 | 9516 |
| 10 | `call` | 130 | 9646 |
| 11 | `expr` | 101 | 9747 |
| 12 | `format` | 95 | 9842 |
| 13 | `handover` | 75 | 9917 |
| 14 | `pointer` | 64 | 9981 |
| 15 | `stmt` | 48 | 10029 |
| 16 | `channel` | 62 | 10091 |
| 17 | `append` | 43 | 10134 |
| 18 | `scoped` | 42 | 10176 |
| 19 | `select` | 40 | 10216 |
| 20 | `goroutine` | 43 | 10259 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 4691.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1144 | 5835 |
| 2 | `recursion:through-method` | 930 | 6765 |
| 3 | `func-value:calls-values` | 380 | 7145 |
| 4 | `recursion:through-value` | 292 | 7437 |
| 5 | `func-value:no-contract` | 154 | 7591 |
| 6 | `dyntype:assert` | 147 | 7738 |
| 7 | `type:uintptr` | 131 | 7869 |
| 8 | `convert:to-error` | 168 | 8037 |
| 9 | `global:read` | 129 | 8166 |
| 10 | `assign:target` | 137 | 8303 |
| 11 | `generic:called` | 108 | 8411 |
| 12 | `error:unknown-origin` | 88 | 8499 |
| 13 | `convert:iface-no-contract` | 83 | 8582 |
| 14 | `dyntype:switch` | 79 | 8661 |
| 15 | `type:array-in-struct` | 76 | 8737 |
| 16 | `call:builtin` | 77 | 8814 |
| 17 | `global:followed-code` | 69 | 8883 |
| 18 | `recursion:through-format` | 68 | 8951 |
| 19 | `recursion:through-trusted` | 59 | 9010 |
| 20 | `handover:unknown-code` | 54 | 9064 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 4691.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2430 | 7121 |
| 2 | `func-value` | 588 | 7709 |
| 3 | `type` | 319 | 8028 |
| 4 | `convert` | 430 | 8458 |
| 5 | `dyntype` | 251 | 8709 |
| 6 | `global` | 220 | 8929 |
| 7 | `assign` | 209 | 9138 |
| 8 | `generic` | 216 | 9354 |
| 9 | `error` | 176 | 9530 |
| 10 | `call` | 130 | 9660 |
| 11 | `expr` | 105 | 9765 |
| 12 | `format` | 97 | 9862 |
| 13 | `handover` | 75 | 9937 |
| 14 | `pointer` | 64 | 10001 |
| 15 | `channel` | 48 | 10049 |
| 16 | `append` | 43 | 10092 |
| 17 | `scoped` | 42 | 10134 |
| 18 | `stmt` | 42 | 10176 |
| 19 | `select` | 40 | 10216 |
| 20 | `goroutine` | 43 | 10259 |

### Callees without an entry

| callee | class | functions stopped | stopped alone |
| --- | --- | --- | --- |

### Refusals made only when a proof fails

A census proves nothing, so it makes these wherever they are reached; the prover would often prove what they ask.

| class | functions met in | the only thing met | top details |
| --- | --- | --- | --- |
| `error:compare-unproved` | 35 | 0 |  |
| `format:length-unknown` | 2 | 0 |  |
| `global:unreliable` | 24 | 10 |  |

### Panics of the verifier (limit:internal)

- `compress/flate.(*fastEncL1).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x1237a68?, 0x6ea2466a500}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL2).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x1237a68?, 0x6ea24709c40}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL3).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x1237a68?, 0x6ea24f90340}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL4).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x1237a68?, 0x6ea24f99180}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL5).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x1237a68?, 0x6ea24fae400}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL6).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x1237a68?, 0x6ea24fc7000}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `crypto/tls.(*permanentError).Unwrap`: internal error: e.err at /home/spachava/.local/share/mise/installs/go/1.27.3/src/crypto/tls/conn.go:192:52 is checked as a conversion to error, which the list of conversions does not have there; at (*fnVerifier).evalConverted < (*fnVerifier).evalAs < (*fnVerifier).returnStmt < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).verify
- `os.Getwd`: runtime error: slice bounds out of range [58:57]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1

Functions of generated files, left out of every count above: 802.

## Corpus modules

- functions with a body: 5015, of which not loaded: 0
- get through: 2496 (49.8%), of which 2 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 181, with 1314 statements not entered
- reach what only a declaration of the trust file allows: 56
- assume a callee, method, or function type of the module with the weakest contract: 2756

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry:std` | 822 | 267 | 566 | 18 | `reflect.ValueOf` (89, 0); `(reflect.Value).Type` (85, 0); `(reflect.Value).Kind` (69, 1) |
| `recursion:through-call` | 582 | 150 | 267 | 11 | `fmt.Errorf` (86, 4); `reflect.ValueOf` (49, 10); `github.com/modelcontextprotocol/go-sdk/internal/json.Unmarshal` (43, 13) |
| `recursion:through-method` | 311 | 58 | 111 | 10 | `(github.com/go-sql-driver/mysql.Logger).Print` (53, 17); `(io.Closer).Close` (32, 3); `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (26, 1) |
| `recursion:through-value` | 300 | 141 | 212 | 2 | `cb` (62, 54); `ErrorHandler` (44, 22); `tree.Comparator` (31, 24) |
| `func-value:calls-values` | 254 | 66 | 117 | 8 |  |
| `error:unknown-origin` | 220 | 13 | 29 | 7 | `formatted` (176, 8); `Error called` (27, 4); `errors.Is` (20, 0) |
| `iface-method:no-contract` | 198 | 28 | 66 | 9 | `(reflect.Type).Kind` (71, 9); `(reflect.Type).Elem` (56, 0); `(reflect.Type).Field` (18, 0) |
| `format:runs-code` | 181 | 71 | 81 | 4 |  |
| `func-value:no-contract` | 157 | 24 | 58 | 8 | `func()` (15, 1); `func() *github.com/dlclark/regexp2/syntax.CharSet` (10, 9); `context.CancelCauseFunc` (7, 0) |
| `generic:declared` | 150 | 0 | 150 | 150 |  |
| `recursion:through-format` | 120 | 31 | 64 | 4 | `fmt.Errorf` (68, 14); `fmt.Sprintf` (54, 16); `fmt.Fprintf` (3, 0) |
| `channel:use` | 115 | 19 | 42 | 1 | `chan struct{}` (48, 2); `<-chan struct{}` (40, 3); `<-chan time.Time` (10, 0) |
| `assign:target` | 112 | 25 | 44 | 3 |  |
| `handover:unknown-code` | 97 | 26 | 37 | 4 |  |
| `generic:called` | 96 | 30 | 55 | 2 | `github.com/modelcontextprotocol/go-sdk/mcp.orZero` (23, 0); `github.com/modelcontextprotocol/go-sdk/mcp.handleSend` (19, 0); `github.com/modelcontextprotocol/go-sdk/mcp.AddTool` (17, 1) |
| `convert:iface-no-contract` | 82 | 6 | 55 | 1 | `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (50, 0); `(net/http.Handler).ServeHTTP` (5, 0); `(context.Context).Deadline` (3, 1) |
| `global:read` | 73 | 18 | 25 | 5 |  |
| `type:map-key` | 66 | 18 | 37 | 1 | `map[interface{}]interface{}` (9, 7); `map[*github.com/modelcontextprotocol/go-sdk/mcp.ServerSession]github.com/modelcontextprotocol/go-sdk/jsonrpc.ID` (8, 0); `map[interface{}]struct{}` (8, 6) |
| `convert:to-error` | 63 | 19 | 23 | 1 |  |
| `dyntype:assert` | 62 | 4 | 29 | 2 |  |
| `json:encode` | 59 | 27 | 39 | 1 |  |
| `scoped:kept` | 57 | 1 | 54 | 1 |  |
| `convert:value` | 47 | 29 | 37 | 1 | `[]rune to string` (30, 17); `string to []rune` (15, 8); `unsafe.Pointer to *string` (3, 0) |
| `select:statement` | 47 | 0 | 17 | 0 |  |
| `json:decode` | 38 | 8 | 26 | 0 |  |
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
| `stmt:goto` | 10 | 3 | 8 | 4 |  |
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
| `recursion` | 1116 | 417 | 654 | 15 |  |
| `no-entry` | 845 | 274 | 586 | 18 |  |
| `func-value` | 393 | 97 | 177 | 13 |  |
| `generic` | 291 | 42 | 223 | 153 |  |
| `convert` | 239 | 58 | 123 | 7 |  |
| `error` | 222 | 15 | 31 | 7 |  |
| `iface-method` | 204 | 29 | 69 | 9 |  |
| `format` | 200 | 82 | 95 | 4 |  |
| `assign` | 128 | 34 | 56 | 4 |  |
| `channel` | 115 | 19 | 42 | 1 |  |
| `json` | 107 | 40 | 68 | 1 |  |
| `handover` | 101 | 26 | 37 | 4 |  |
| `type` | 98 | 29 | 55 | 4 |  |
| `global` | 87 | 18 | 31 | 5 |  |
| `dyntype` | 81 | 4 | 34 | 3 |  |
| `call` | 65 | 38 | 42 | 1 |  |
| `scoped` | 59 | 1 | 58 | 2 |  |
| `expr` | 50 | 11 | 22 | 1 |  |
| `stmt` | 49 | 10 | 25 | 5 |  |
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

Get through with nothing fixed: 2496.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 267 | 2763 |
| 2 | `recursion:through-call` | 204 | 2967 |
| 3 | `recursion:through-value` | 158 | 3125 |
| 4 | `recursion:through-method` | 101 | 3226 |
| 5 | `func-value:calls-values` | 106 | 3332 |
| 6 | `iface-method:no-contract` | 90 | 3422 |
| 7 | `format:runs-code` | 95 | 3517 |
| 8 | `recursion:through-format` | 90 | 3607 |
| 9 | `error:unknown-origin` | 71 | 3678 |
| 10 | `convert:iface-no-contract` | 63 | 3741 |
| 11 | `func-value:no-contract` | 57 | 3798 |
| 12 | `generic:called` | 55 | 3853 |
| 13 | `handover:unknown-code` | 50 | 3903 |
| 14 | `global:read` | 49 | 3952 |
| 15 | `assign:target` | 48 | 4000 |
| 16 | `convert:to-error` | 40 | 4040 |
| 17 | `json:encode` | 41 | 4081 |
| 18 | `convert:value` | 38 | 4119 |
| 19 | `scoped:kept` | 36 | 4155 |
| 20 | `channel:use` | 36 | 4191 |

### Greedy order of groups

Get through with nothing fixed: 2496.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 417 | 2913 |
| 2 | `no-entry` | 369 | 3282 |
| 3 | `func-value` | 195 | 3477 |
| 4 | `convert` | 145 | 3622 |
| 5 | `format` | 116 | 3738 |
| 6 | `iface-method` | 112 | 3850 |
| 7 | `error` | 99 | 3949 |
| 8 | `generic` | 92 | 4041 |
| 9 | `json` | 66 | 4107 |
| 10 | `global` | 66 | 4173 |
| 11 | `handover` | 63 | 4236 |
| 12 | `assign` | 64 | 4300 |
| 13 | `dyntype` | 60 | 4360 |
| 14 | `type` | 57 | 4417 |
| 15 | `call` | 54 | 4471 |
| 16 | `expr` | 42 | 4513 |
| 17 | `scoped` | 41 | 4554 |
| 18 | `channel` | 44 | 4598 |
| 19 | `stmt` | 34 | 4632 |
| 20 | `select` | 32 | 4664 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 2507.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 267 | 2774 |
| 2 | `recursion:through-call` | 207 | 2981 |
| 3 | `recursion:through-value` | 158 | 3139 |
| 4 | `recursion:through-method` | 101 | 3240 |
| 5 | `func-value:calls-values` | 107 | 3347 |
| 6 | `iface-method:no-contract` | 91 | 3438 |
| 7 | `format:runs-code` | 96 | 3534 |
| 8 | `recursion:through-format` | 90 | 3624 |
| 9 | `error:unknown-origin` | 86 | 3710 |
| 10 | `convert:iface-no-contract` | 63 | 3773 |
| 11 | `func-value:no-contract` | 58 | 3831 |
| 12 | `generic:called` | 57 | 3888 |
| 13 | `handover:unknown-code` | 53 | 3941 |
| 14 | `global:read` | 52 | 3993 |
| 15 | `assign:target` | 48 | 4041 |
| 16 | `json:encode` | 42 | 4083 |
| 17 | `convert:to-error` | 44 | 4127 |
| 18 | `convert:value` | 38 | 4165 |
| 19 | `scoped:kept` | 36 | 4201 |
| 20 | `channel:use` | 36 | 4237 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 2507.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 420 | 2927 |
| 2 | `no-entry` | 363 | 3290 |
| 3 | `func-value` | 198 | 3488 |
| 4 | `convert` | 145 | 3633 |
| 5 | `format` | 117 | 3750 |
| 6 | `iface-method` | 111 | 3861 |
| 7 | `error` | 102 | 3963 |
| 8 | `generic` | 93 | 4056 |
| 9 | `json` | 90 | 4146 |
| 10 | `assign` | 66 | 4212 |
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
| `strconv.ParseFloat` | `no-entry:std` | 13 | 4 |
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
| `github.com/BurntSushi/toml` | 271 | 110 | 4 | `no-entry:std` (70), `recursion:through-format` (61), `recursion:through-call` (44) |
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
| `github.com/go-sql-driver/mysql` | 192 | 76 | 4 | `no-entry:std` (62), `recursion:through-method` (61), `recursion:through-call` (14) |
| `github.com/golang-jwt/jwt/v5` | 124 | 63 | 1 | `no-entry:std` (30), `func-value:calls-values` (11), `iface-method:no-contract` (9) |
| `github.com/google/go-cmp` | 339 | 195 | 4 | `no-entry:std` (57), `recursion:through-call` (53), `iface-method:no-contract` (40) |
| `github.com/google/jsonschema-go` | 65 | 12 | 7 | `no-entry:std` (33), `recursion:through-call` (17), `expr:index` (10) |
| `github.com/google/shlex` | 10 | 7 | 0 | `convert:value` (1), `copy:value-with-state` (1), `no-entry:std` (1) |
| `github.com/google/uuid` | 71 | 34 | 0 | `no-entry:std` (17), `recursion:through-call` (17), `global:read` (4) |
| `github.com/gorilla/websocket` | 132 | 38 | 3 | `no-entry:std` (43), `recursion:through-call` (37), `recursion:through-method` (28) |
| `github.com/hashicorp/go-version` | 53 | 47 | 0 | `call:initialiser-only` (3), `call:multi-value-args` (1), `copy:elements` (1) |
| `github.com/hashicorp/golang-lru/v2` | 77 | 0 | 77 | `generic:declared` (77) |
| `github.com/hashicorp/hcl` | 181 | 111 | 0 | `no-entry:std` (30), `recursion:through-call` (22), `format:runs-code` (16) |
| `github.com/jpillora/backoff` | 5 | 1 | 0 | `no-entry:std` (4) |
| `github.com/kevinburke/ssh_config` | 80 | 53 | 1 | `channel:use` (4), `func-value:calls-values` (4), `global:read` (4) |
| `github.com/kisielk/errcheck` | 48 | 12 | 0 | `no-entry:std` (27), `recursion:through-call` (14), `iface-method:no-contract` (5) |
| `github.com/lucasb-eyer/go-colorful` | 169 | 106 | 1 | `call:multi-value-args` (21), `no-entry:std` (20), `assign:target` (10) |
| `github.com/magiconair/properties` | 141 | 40 | 0 | `recursion:through-value` (45), `no-entry:std` (24), `global:read` (17) |
| `github.com/mitchellh/mapstructure` | 42 | 2 | 1 | `no-entry:std` (33), `recursion:through-call` (23), `iface-method:no-contract` (21) |
| `github.com/modelcontextprotocol/go-sdk` | 955 | 292 | 65 | `recursion:through-call` (210), `no-entry:std` (177), `recursion:through-method` (146) |
| `github.com/pelletier/go-toml` | 322 | 160 | 4 | `no-entry:std` (45), `recursion:through-format` (34), `func-value:calls-values` (32) |
| `github.com/sergi/go-diff` | 63 | 36 | 0 | `convert:value` (16), `no-entry:std` (7), `append:in-expression` (2) |

## Corpus modules, each module weighted equally

- functions with a body: 33.0, of which not loaded: 0.0
- get through: 16.2 (49.2%), of which 0.0 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 1.4, with 9.7 statements not entered
- reach what only a declaration of the trust file allows: 0.4
- assume a callee, method, or function type of the module with the weakest contract: 16.8

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry:std` | 7.5 | 3.4 | 5.8 | 0.1 | `reflect.ValueOf` (1.0, 0.0); `(reflect.Value).Type` (0.9, 0.0); `(reflect.Value).Kind` (0.8, 0.0) |
| `recursion:through-call` | 3.5 | 0.9 | 1.5 | 0.1 | `reflect.ValueOf` (0.6, 0.0); `(reflect.Value).Kind` (0.4, 0.0); `io.ReadFull` (0.3, 0.2) |
| `iface-method:no-contract` | 1.6 | 0.2 | 0.3 | 0.1 | `(reflect.Type).Kind` (0.6, 0.1); `(reflect.Type).Elem` (0.5, 0.0); `(reflect.Type).Key` (0.2, 0.0) |
| `recursion:through-value` | 1.6 | 0.8 | 1.2 | 0.0 | `cb` (0.5, 0.4); `ErrorHandler` (0.3, 0.2); `apply` (0.1, 0.0) |
| `format:runs-code` | 1.4 | 0.4 | 0.4 | 0.1 |  |
| `generic:declared` | 1.2 | 0.0 | 1.2 | 1.2 |  |
| `error:unknown-origin` | 1.1 | 0.1 | 0.2 | 0.0 | `formatted` (0.9, 0.1); `Error called` (0.2, 0.0); `errors.Is` (0.1, 0.0) |
| `recursion:through-method` | 1.0 | 0.3 | 0.4 | 0.0 | `(github.com/go-sql-driver/mysql.Logger).Print` (0.3, 0.1); `(io.Closer).Close` (0.1, 0.0); `(github.com/go-openapi/jsonpointer.JSONSetable).JSONSet` (0.1, 0.0) |
| `func-value:calls-values` | 0.9 | 0.3 | 0.5 | 0.0 |  |
| `func-value:no-contract` | 0.8 | 0.1 | 0.3 | 0.0 | `func() time.Time` (0.1, 0.0); `func(github.com/felixge/httpsnoop.WriteHeaderFunc) github.com/felixge/httpsnoop.WriteHeaderFunc` (0.1, 0.0); `func(mapKey string, fieldName string) bool` (0.0, 0.0) |
| `assign:target` | 0.6 | 0.1 | 0.2 | 0.0 |  |
| `convert:value` | 0.5 | 0.4 | 0.5 | 0.0 | `[]rune to string` (0.3, 0.2); `string to []rune` (0.2, 0.1); `unsafe.Pointer to *string` (0.0, 0.0) |
| `channel:use` | 0.5 | 0.1 | 0.3 | 0.0 | `chan struct{}` (0.2, 0.0); `<-chan struct{}` (0.2, 0.0); `<-chan time.Time` (0.0, 0.0) |
| `recursion:through-format` | 0.5 | 0.1 | 0.2 | 0.0 | `fmt.Errorf` (0.3, 0.1); `fmt.Sprintf` (0.2, 0.0); `fmt.Fprintf` (0.0, 0.0) |
| `global:read` | 0.4 | 0.1 | 0.2 | 0.0 |  |
| `handover:unknown-code` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `scoped:kept` | 0.4 | 0.0 | 0.4 | 0.0 |  |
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
| `recursion` | 5.9 | 2.3 | 3.4 | 0.1 |  |
| `generic` | 1.7 | 0.2 | 1.5 | 1.2 |  |
| `iface-method` | 1.7 | 0.2 | 0.4 | 0.1 |  |
| `func-value` | 1.6 | 0.5 | 0.8 | 0.1 |  |
| `format` | 1.6 | 0.5 | 0.6 | 0.1 |  |
| `convert` | 1.4 | 0.6 | 0.7 | 0.0 |  |
| `error` | 1.1 | 0.2 | 0.2 | 0.0 |  |
| `assign` | 0.7 | 0.1 | 0.3 | 0.0 |  |
| `json` | 0.5 | 0.2 | 0.3 | 0.0 |  |
| `global` | 0.5 | 0.1 | 0.2 | 0.0 |  |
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

Get through with nothing fixed: 16.2.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 3.4 | 19.6 |
| 2 | `recursion:through-call` | 1.4 | 21.1 |
| 3 | `recursion:through-value` | 0.9 | 22.0 |
| 4 | `iface-method:no-contract` | 0.6 | 22.6 |
| 5 | `format:runs-code` | 0.7 | 23.3 |
| 6 | `recursion:through-method` | 0.5 | 23.9 |
| 7 | `error:unknown-origin` | 0.5 | 24.3 |
| 8 | `func-value:calls-values` | 0.5 | 24.8 |
| 9 | `convert:value` | 0.4 | 25.3 |
| 10 | `recursion:through-format` | 0.4 | 25.6 |
| 11 | `func-value:no-contract` | 0.3 | 25.9 |
| 12 | `global:read` | 0.3 | 26.2 |
| 13 | `scoped:kept` | 0.3 | 26.5 |
| 14 | `assign:target` | 0.2 | 26.7 |
| 15 | `generic:called` | 0.2 | 26.9 |
| 16 | `call:multi-value-args` | 0.2 | 27.1 |
| 17 | `format:slice-pack` | 0.2 | 27.3 |
| 18 | `convert:iface-no-contract` | 0.2 | 27.6 |
| 19 | `channel:use` | 0.2 | 27.7 |
| 20 | `handover:unknown-code` | 0.2 | 27.9 |

### Greedy order of groups

Get through with nothing fixed: 16.2.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 3.5 | 19.7 |
| 2 | `recursion` | 3.1 | 22.8 |
| 3 | `func-value` | 0.9 | 23.6 |
| 4 | `convert` | 0.9 | 24.5 |
| 5 | `format` | 0.8 | 25.3 |
| 6 | `iface-method` | 0.8 | 26.2 |
| 7 | `error` | 0.7 | 26.9 |
| 8 | `call` | 0.4 | 27.3 |
| 9 | `global` | 0.4 | 27.6 |
| 10 | `generic` | 0.3 | 27.9 |
| 11 | `json` | 0.3 | 28.2 |
| 12 | `assign` | 0.4 | 28.6 |
| 13 | `scoped` | 0.3 | 28.9 |
| 14 | `func-literal` | 0.3 | 29.2 |
| 15 | `handover` | 0.3 | 29.4 |
| 16 | `dyntype` | 0.3 | 29.7 |
| 17 | `expr` | 0.3 | 30.0 |
| 18 | `type` | 0.3 | 30.3 |
| 19 | `copy` | 0.3 | 30.6 |
| 20 | `channel` | 0.2 | 30.8 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 16.3.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 3.4 | 19.7 |
| 2 | `recursion:through-call` | 1.5 | 21.2 |
| 3 | `recursion:through-value` | 0.9 | 22.1 |
| 4 | `iface-method:no-contract` | 0.6 | 22.7 |
| 5 | `format:runs-code` | 0.7 | 23.4 |
| 6 | `error:unknown-origin` | 0.6 | 23.9 |
| 7 | `recursion:through-method` | 0.6 | 24.5 |
| 8 | `func-value:calls-values` | 0.5 | 25.0 |
| 9 | `convert:value` | 0.4 | 25.4 |
| 10 | `recursion:through-format` | 0.4 | 25.8 |
| 11 | `func-value:no-contract` | 0.3 | 26.1 |
| 12 | `global:read` | 0.3 | 26.4 |
| 13 | `scoped:kept` | 0.3 | 26.6 |
| 14 | `assign:target` | 0.2 | 26.9 |
| 15 | `generic:called` | 0.2 | 27.1 |
| 16 | `call:multi-value-args` | 0.2 | 27.3 |
| 17 | `handover:unknown-code` | 0.2 | 27.5 |
| 18 | `format:slice-pack` | 0.2 | 27.7 |
| 19 | `convert:iface-no-contract` | 0.2 | 27.9 |
| 20 | `channel:use` | 0.2 | 28.1 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 16.3.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 3.4 | 19.7 |
| 2 | `recursion` | 3.1 | 22.8 |
| 3 | `func-value` | 0.9 | 23.7 |
| 4 | `convert` | 0.9 | 24.5 |
| 5 | `format` | 0.8 | 25.4 |
| 6 | `iface-method` | 0.8 | 26.2 |
| 7 | `error` | 0.7 | 26.9 |
| 8 | `call` | 0.4 | 27.3 |
| 9 | `global` | 0.4 | 27.7 |
| 10 | `json` | 0.4 | 28.1 |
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

- functions with a body: 18215, of which not loaded: 1987
- get through: 7500 (41.2%), of which 13 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 451, with 4245 statements not entered
- reach what only a declaration of the trust file allows: 137
- assume a callee, method, or function type of the module with the weakest contract: 10196

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `recursion:through-call` | 3397 | 1298 | 2151 | 70 | `fmt.Errorf` (224, 20); `(*sync.Pool).Get` (186, 38); `(*sync.Pool).Put` (178, 87) |
| `recursion:through-method` | 2307 | 772 | 1240 | 53 | `(io.Writer).Write` (193, 67); `(go/ast.Node).Pos` (143, 30); `(io.Reader).Read` (113, 53) |
| `package:not-loaded` | 1987 | 0 | 1987 | 1987 |  |
| `func-value:calls-values` | 1056 | 254 | 456 | 30 |  |
| `no-entry:std` | 916 | 307 | 642 | 18 | `reflect.ValueOf` (89, 0); `(reflect.Value).Type` (85, 0); `(reflect.Value).Kind` (69, 1) |
| `recursion:through-value` | 884 | 296 | 484 | 14 | `fn` (98, 31); `f` (91, 36); `cb` (62, 54) |
| `func-value:no-contract` | 509 | 88 | 195 | 24 | `func()` (70, 8); `encoding/json/v2.marshaler` (18, 0); `encoding/json/v2.unmarshaler` (17, 0) |
| `error:unknown-origin` | 430 | 40 | 64 | 17 | `formatted` (281, 18); `Error called` (100, 20); `errors.Is` (46, 0) |
| `assign:target` | 426 | 101 | 187 | 10 |  |
| `dyntype:assert` | 425 | 43 | 197 | 11 |  |
| `type:uintptr` | 398 | 87 | 279 | 11 | `uintptr` (178, 38); `reflect.flag` (134, 36); `syscall.Errno` (116, 9) |
| `convert:to-error` | 342 | 54 | 94 | 10 |  |
| `generic:declared` | 315 | 0 | 315 | 315 |  |
| `global:read` | 305 | 69 | 152 | 17 |  |
| `channel:use` | 272 | 35 | 105 | 5 | `<-chan struct{}` (104, 3); `chan struct{}` (96, 4); `<-chan time.Time` (31, 1) |
| `generic:called` | 265 | 68 | 137 | 8 | `github.com/modelcontextprotocol/go-sdk/mcp.orZero` (23, 0); `github.com/modelcontextprotocol/go-sdk/mcp.handleSend` (19, 0); `github.com/modelcontextprotocol/go-sdk/mcp.AddTool` (17, 1) |
| `format:runs-code` | 261 | 87 | 102 | 6 |  |
| `convert:value` | 230 | 36 | 44 | 8 | `[]rune to string` (42, 22); `uintptr to int` (22, 0); `string to []rune` (19, 9) |
| `recursion:through-format` | 230 | 56 | 104 | 9 | `fmt.Errorf` (138, 17); `fmt.Sprintf` (78, 26); `log.Printf` (11, 8) |
| `handover:unknown-code` | 221 | 43 | 66 | 9 |  |
| `iface-method:no-contract` | 212 | 34 | 72 | 9 | `(reflect.Type).Kind` (71, 9); `(reflect.Type).Elem` (56, 0); `(reflect.Type).Field` (18, 0) |
| `convert:iface-no-contract` | 210 | 25 | 101 | 2 | `(github.com/modelcontextprotocol/go-sdk/mcp.Params).GetMeta` (50, 0); `(text/template/parse.Node).Position` (23, 11); `(go/types.Object).Exported` (21, 1) |
| `type:unsafe-pointer` | 208 | 16 | 112 | 8 | `unsafe.Pointer` (208, 16) |
| `type:map-key` | 199 | 37 | 115 | 4 | `map[*github.com/spachava753/laas/cmd/vegocensus.fn]float64` (9, 2); `map[interface{}]interface{}` (9, 7); `map[*github.com/modelcontextprotocol/go-sdk/mcp.ServerSession]github.com/modelcontextprotocol/go-sdk/jsonrpc.ID` (8, 0) |
| `dyntype:switch` | 165 | 20 | 62 | 3 |  |
| `call:builtin` | 162 | 48 | 57 | 2 | `close` (41, 5); `clear` (37, 14); `imag` (30, 0) |
| `expr:index` | 132 | 8 | 27 | 4 | `[128]byte` (9, 0); `map[*github.com/google/jsonschema-go/jsonschema.Schema]*github.com/google/jsonschema-go/jsonschema.resolvedInfo` (9, 2); `map[reflect.Type]bool` (8, 0) |
| `global:followed-code` | 127 | 0 | 18 | 1 |  |
| `type:array-in-struct` | 119 | 59 | 105 | 3 | `numbers: *image/jpeg.decoder` (30, 14); `numbers: *compress/flate.huffmanEncoder` (26, 13); `numbers: *image/jpeg.encoder` (13, 8) |
| `select:statement` | 114 | 4 | 34 | 2 |  |
| `generic:method-call` | 97 | 27 | 47 | 2 |  |
| `goroutine:go` | 90 | 3 | 6 | 2 |  |
| `scoped:kept` | 89 | 2 | 80 | 4 |  |
| `recursion:through-trusted` | 82 | 21 | 39 | 7 |  |
| `append:in-expression` | 79 | 21 | 39 | 2 |  |
| `type:array` | 75 | 21 | 31 | 0 | `numbers: [1]uintptr` (6, 0); `numbers: [50]uintptr` (6, 0); `structs: [16]unicode/utf8.acceptRange` (6, 4) |
| `error:sentinel` | 72 | 14 | 31 | 3 |  |
| `expr:value-shape` | 70 | 38 | 45 | 2 |  |
| `assign:multi-value` | 67 | 8 | 35 | 1 |  |
| `json:encode` | 66 | 27 | 45 | 1 |  |
| `format:slice-pack` | 59 | 22 | 46 | 0 |  |
| `generic:type-args` | 58 | 10 | 23 | 0 |  |
| `type:complex` | 56 | 8 | 38 | 4 | `complex128` (56, 8); `complex64` (1, 0) |
| `convert:multi-value` | 54 | 1 | 14 | 2 |  |
| `copy:elements` | 54 | 21 | 32 | 2 |  |
| `stmt:range-other` | 52 | 5 | 19 | 1 | `map[interface{}]struct{}` (9, 3); `map[*crypto/x509.policyGraphNode]bool` (3, 0); `map[interface{}]interface{}` (3, 2) |
| `contract:unusable` | 48 | 5 | 17 | 3 |  |
| `limit:paths` | 47 | 0 | 3 | 47 |  |
| `recover:call` | 47 | 11 | 19 | 2 |  |
| `no-entry:other` | 45 | 6 | 19 | 0 | `(*golang.org/x/oauth2.Config).Exchange` (7, 0); `(*golang.org/x/oauth2.Token).Extra` (6, 1); `golang.org/x/oauth2.SetAuthURLParam` (6, 1) |
| `pointer:to-non-struct` | 45 | 3 | 16 | 3 | `*unsafe.Pointer` (13, 0); `*uintptr` (11, 0); `*github.com/google/go-cmp/cmp.pointerReferences` (8, 1) |
| `convert:unplaced` | 44 | 0 | 0 | 0 |  |
| `json:decode` | 44 | 13 | 31 | 0 |  |
| `stmt:goto` | 44 | 6 | 20 | 14 |  |
| `call:multi-value-args` | 43 | 32 | 38 | 0 |  |
| `func-literal:signature` | 42 | 0 | 42 | 3 |  |
| `generic:iterator` | 41 | 9 | 15 | 2 |  |
| `address-of:other` | 38 | 0 | 0 | 0 | `elements` (12, 0); `claims` (2, 0); `mbe` (2, 0) |
| `stmt:expression` | 38 | 0 | 10 | 1 |  |
| `convert:iface-states` | 35 | 4 | 7 | 1 |  |
| `pointer:to-array` | 34 | 7 | 17 | 0 | `numbers: *hash/crc32.Table` (4, 0); `arrays: *hash/crc32.slicing8Table` (3, 0); `numbers: image/jpeg.block` (3, 0) |
| `func-value:trusted-callee` | 33 | 0 | 7 | 3 |  |
| `convert:iface-by-contract` | 32 | 0 | 6 | 3 |  |
| `json:form` | 32 | 3 | 10 | 0 |  |
| `scoped:written` | 31 | 0 | 26 | 4 |  |
| `func-value:made-from` | 27 | 2 | 8 | 1 |  |
| `global:type` | 21 | 1 | 10 | 0 |  |
| `global:assign` | 19 | 3 | 6 | 0 |  |
| `call:initialiser-only` | 15 | 6 | 7 | 0 |  |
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
| `annotation:unreadable` | 3 | 1 | 1 | 1 |  |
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
| `recursion` | 5444 | 2868 | 4018 | 86 |  |
| `package` | 1987 | 0 | 1987 | 1987 |  |
| `func-value` | 1490 | 361 | 672 | 44 |  |
| `no-entry` | 939 | 316 | 665 | 18 |  |
| `type` | 920 | 253 | 691 | 20 |  |
| `convert` | 911 | 127 | 267 | 28 |  |
| `generic` | 753 | 122 | 537 | 327 |  |
| `dyntype` | 548 | 63 | 260 | 14 |  |
| `error` | 496 | 54 | 95 | 19 |  |
| `assign` | 454 | 119 | 222 | 11 |  |
| `global` | 454 | 75 | 186 | 18 |  |
| `format` | 320 | 109 | 148 | 6 |  |
| `channel` | 272 | 35 | 105 | 5 |  |
| `handover` | 227 | 43 | 66 | 9 |  |
| `iface-method` | 225 | 37 | 82 | 9 |  |
| `call` | 221 | 86 | 102 | 2 |  |
| `expr` | 205 | 46 | 77 | 6 |  |
| `stmt` | 142 | 15 | 54 | 16 |  |
| `json` | 129 | 48 | 86 | 1 |  |
| `scoped` | 121 | 4 | 118 | 7 |  |
| `select` | 114 | 4 | 34 | 2 |  |
| `goroutine` | 90 | 3 | 6 | 2 |  |
| `append` | 79 | 21 | 39 | 2 |  |
| `pointer` | 79 | 10 | 33 | 3 |  |
| `limit` | 69 | 0 | 10 | 69 |  |
| `copy` | 61 | 24 | 39 | 2 |  |
| `func-literal` | 61 | 7 | 57 | 3 |  |
| `contract` | 48 | 5 | 17 | 3 |  |
| `recover` | 47 | 11 | 19 | 2 |  |
| `address-of` | 38 | 0 | 0 | 0 |  |
| `defer` | 18 | 2 | 4 | 0 |  |
| `operator` | 10 | 0 | 1 | 0 |  |
| `exit` | 7 | 1 | 1 | 0 |  |
| `closure` | 5 | 0 | 5 | 0 |  |
| `annotation` | 3 | 1 | 1 | 1 |  |

### Greedy order of classes

Get through with nothing fixed: 7500.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1298 | 8798 |
| 2 | `recursion:through-method` | 1013 | 9811 |
| 3 | `func-value:calls-values` | 480 | 10291 |
| 4 | `recursion:through-value` | 457 | 10748 |
| 5 | `no-entry:std` | 399 | 11147 |
| 6 | `func-value:no-contract` | 207 | 11354 |
| 7 | `dyntype:assert` | 161 | 11515 |
| 8 | `error:unknown-origin` | 160 | 11675 |
| 9 | `global:read` | 155 | 11830 |
| 10 | `assign:target` | 162 | 11992 |
| 11 | `convert:to-error` | 156 | 12148 |
| 12 | `type:uintptr` | 199 | 12347 |
| 13 | `generic:called` | 165 | 12512 |
| 14 | `recursion:through-format` | 153 | 12665 |
| 15 | `format:runs-code` | 155 | 12820 |
| 16 | `convert:iface-no-contract` | 150 | 12970 |
| 17 | `iface-method:no-contract` | 140 | 13110 |
| 18 | `handover:unknown-code` | 121 | 13231 |
| 19 | `dyntype:switch` | 107 | 13338 |
| 20 | `call:builtin` | 85 | 13423 |

### Greedy order of groups

Get through with nothing fixed: 7500.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2868 | 10368 |
| 2 | `func-value` | 767 | 11135 |
| 3 | `no-entry` | 437 | 11572 |
| 4 | `convert` | 383 | 11955 |
| 5 | `type` | 558 | 12513 |
| 6 | `dyntype` | 268 | 12781 |
| 7 | `generic` | 275 | 13056 |
| 8 | `global` | 278 | 13334 |
| 9 | `error` | 292 | 13626 |
| 10 | `assign` | 284 | 13910 |
| 11 | `format` | 239 | 14149 |
| 12 | `call` | 183 | 14332 |
| 13 | `iface-method` | 178 | 14510 |
| 14 | `handover` | 157 | 14667 |
| 15 | `expr` | 153 | 14820 |
| 16 | `json` | 94 | 14914 |
| 17 | `channel` | 88 | 15002 |
| 18 | `stmt` | 102 | 15104 |
| 19 | `scoped` | 89 | 15193 |
| 20 | `select` | 75 | 15268 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 7511.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion:through-call` | 1301 | 8812 |
| 2 | `recursion:through-method` | 1014 | 9826 |
| 3 | `func-value:calls-values` | 481 | 10307 |
| 4 | `recursion:through-value` | 457 | 10764 |
| 5 | `no-entry:std` | 402 | 11166 |
| 6 | `func-value:no-contract` | 207 | 11373 |
| 7 | `error:unknown-origin` | 167 | 11540 |
| 8 | `dyntype:assert` | 168 | 11708 |
| 9 | `global:read` | 158 | 11866 |
| 10 | `assign:target` | 162 | 12028 |
| 11 | `convert:to-error` | 157 | 12185 |
| 12 | `type:uintptr` | 199 | 12384 |
| 13 | `generic:called` | 168 | 12552 |
| 14 | `recursion:through-format` | 153 | 12705 |
| 15 | `format:runs-code` | 158 | 12863 |
| 16 | `convert:iface-no-contract` | 150 | 13013 |
| 17 | `iface-method:no-contract` | 144 | 13157 |
| 18 | `handover:unknown-code` | 126 | 13283 |
| 19 | `dyntype:switch` | 107 | 13390 |
| 20 | `type:map-key` | 89 | 13479 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 7511.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `recursion` | 2872 | 10383 |
| 2 | `func-value` | 770 | 11153 |
| 3 | `no-entry` | 431 | 11584 |
| 4 | `convert` | 383 | 11967 |
| 5 | `type` | 565 | 12532 |
| 6 | `dyntype` | 269 | 12801 |
| 7 | `generic` | 278 | 13079 |
| 8 | `global` | 282 | 13361 |
| 9 | `error` | 299 | 13660 |
| 10 | `assign` | 292 | 13952 |
| 11 | `format` | 241 | 14193 |
| 12 | `call` | 185 | 14378 |
| 13 | `iface-method` | 176 | 14554 |
| 14 | `handover` | 162 | 14716 |
| 15 | `expr` | 156 | 14872 |
| 16 | `json` | 121 | 14993 |
| 17 | `channel` | 90 | 15083 |
| 18 | `scoped` | 89 | 15172 |
| 19 | `select` | 77 | 15249 |
| 20 | `append` | 74 | 15323 |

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
| `strconv.ParseFloat` | `no-entry:std` | 13 | 4 |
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
| `error:compare-unproved` | 36 | 0 |  |
| `format:length-unknown` | 3 | 1 |  |
| `global:unreliable` | 30 | 11 |  |
| `handover:apart-unproved` | 1 | 1 |  |

### Panics of the verifier (limit:internal)

- `compress/flate.(*fastEncL1).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x1237a68?, 0x6ea2466a500}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL2).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x1237a68?, 0x6ea24709c40}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL3).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x1237a68?, 0x6ea24f90340}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL4).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x1237a68?, 0x6ea24f99180}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL5).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x1237a68?, 0x6ea24fae400}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL6).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x1237a68?, 0x6ea24fc7000}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `crypto/tls.(*permanentError).Unwrap`: internal error: e.err at /home/spachava/.local/share/mise/installs/go/1.27.3/src/crypto/tls/conn.go:192:52 is checked as a conversion to error, which the list of conversions does not have there; at (*fnVerifier).evalConverted < (*fnVerifier).evalAs < (*fnVerifier).returnStmt < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).verify
- `os.Getwd`: runtime error: slice bounds out of range [58:57]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/coder/acp-go-sdk/example/gemini.main`: runtime error: slice bounds out of range [984:983]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/modelcontextprotocol/go-sdk/mcp.(*streamableServerConn).Write`: runtime error: slice bounds out of range [:-1]; at (*fnVerifier).rangeStmt.func8() < (*fnVerifier).unsupported < (*fnVerifier).branch < (*fnVerifier).appendTo < (*fnVerifier).assign < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt

## All corpora, each module weighted equally

- functions with a body: 36.0, of which not loaded: 1.0
- get through: 17.4 (48.3%), of which 0.0 only past refusals made when a proof fails
- not looked at in full (a statement no attempt entered, or the census stopped): 1.4, with 10.0 statements not entered
- reach what only a declaration of the trust file allows: 0.4
- assume a callee, method, or function type of the module with the weakest contract: 17.6

### Refusals by class

| class | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry:std` | 7.6 | 3.5 | 5.9 | 0.1 | `reflect.ValueOf` (1.0, 0.0); `(reflect.Value).Type` (0.9, 0.0); `(reflect.Value).Kind` (0.8, 0.0) |
| `recursion:through-call` | 3.8 | 1.0 | 1.7 | 0.1 | `reflect.ValueOf` (0.6, 0.0); `(reflect.Value).Kind` (0.4, 0.0); `io.ReadFull` (0.3, 0.2) |
| `iface-method:no-contract` | 1.7 | 0.2 | 0.4 | 0.1 | `(reflect.Type).Kind` (0.6, 0.1); `(reflect.Type).Elem` (0.5, 0.0); `(reflect.Type).Key` (0.2, 0.0) |
| `recursion:through-value` | 1.6 | 0.8 | 1.2 | 0.0 | `cb` (0.5, 0.4); `ErrorHandler` (0.3, 0.2); `fn` (0.1, 0.0) |
| `format:runs-code` | 1.4 | 0.4 | 0.4 | 0.1 |  |
| `recursion:through-method` | 1.2 | 0.3 | 0.6 | 0.1 | `(github.com/go-sql-driver/mysql.Logger).Print` (0.3, 0.1); `(io.Closer).Close` (0.1, 0.0); `(io.Writer).Write` (0.1, 0.0) |
| `generic:declared` | 1.2 | 0.0 | 1.2 | 1.2 |  |
| `error:unknown-origin` | 1.2 | 0.1 | 0.2 | 0.0 | `formatted` (0.9, 0.1); `Error called` (0.2, 0.0); `errors.Is` (0.1, 0.0) |
| `package:not-loaded` | 1.0 | 0.0 | 1.0 | 1.0 |  |
| `func-value:calls-values` | 1.0 | 0.4 | 0.6 | 0.0 |  |
| `func-value:no-contract` | 0.8 | 0.1 | 0.3 | 0.0 | `func() time.Time` (0.1, 0.0); `func(github.com/felixge/httpsnoop.WriteHeaderFunc) github.com/felixge/httpsnoop.WriteHeaderFunc` (0.1, 0.0); `func()` (0.1, 0.0) |
| `assign:target` | 0.6 | 0.1 | 0.2 | 0.0 |  |
| `convert:value` | 0.6 | 0.4 | 0.5 | 0.0 | `[]rune to string` (0.3, 0.2); `string to []rune` (0.2, 0.1); `unsafe.Pointer to *string` (0.0, 0.0) |
| `channel:use` | 0.5 | 0.1 | 0.3 | 0.0 | `chan struct{}` (0.2, 0.0); `<-chan struct{}` (0.2, 0.0); `<-chan time.Time` (0.1, 0.0) |
| `recursion:through-format` | 0.5 | 0.1 | 0.3 | 0.0 | `fmt.Errorf` (0.3, 0.1); `fmt.Sprintf` (0.2, 0.0); `fmt.Fprintf` (0.0, 0.0) |
| `global:read` | 0.4 | 0.1 | 0.2 | 0.0 |  |
| `handover:unknown-code` | 0.4 | 0.1 | 0.1 | 0.0 |  |
| `scoped:kept` | 0.4 | 0.0 | 0.4 | 0.0 |  |
| `dyntype:assert` | 0.3 | 0.0 | 0.1 | 0.0 |  |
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
| `convert:iface-wraps-writer` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `func-value:method-value` | 0.0 | 0.0 | 0.0 | 0.0 |  |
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
| `func-value:trusted-callee` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `convert:iface-by-contract` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `dyntype:errors-as` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `generic:as-value` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `handover:footprint` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `annotation:unreadable` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `scoped:hidden` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `func-value:method-expr` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `limit:facts` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `limit:formula` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `call:form` | 0.0 | 0.0 | 0.0 | 0.0 |  |
| `operator:pointer` | 0.0 | 0.0 | 0.0 | 0.0 |  |

### Refusals by group

| group | functions stopped | stopped alone | first cause | not looked at in full | top details (stopped, alone) |
| --- | --- | --- | --- | --- | --- |
| `no-entry` | 7.7 | 3.5 | 6.0 | 0.1 |  |
| `recursion` | 6.4 | 2.6 | 3.7 | 0.1 |  |
| `func-value` | 1.8 | 0.5 | 0.9 | 0.1 |  |
| `generic` | 1.8 | 0.2 | 1.5 | 1.2 |  |
| `iface-method` | 1.7 | 0.2 | 0.4 | 0.1 |  |
| `format` | 1.6 | 0.5 | 0.6 | 0.1 |  |
| `convert` | 1.4 | 0.6 | 0.8 | 0.0 |  |
| `error` | 1.2 | 0.2 | 0.2 | 0.0 |  |
| `package` | 1.0 | 0.0 | 1.0 | 1.0 |  |
| `assign` | 0.7 | 0.2 | 0.3 | 0.0 |  |
| `json` | 0.6 | 0.2 | 0.3 | 0.0 |  |
| `global` | 0.5 | 0.1 | 0.2 | 0.0 |  |
| `type` | 0.5 | 0.1 | 0.3 | 0.0 |  |
| `call` | 0.5 | 0.3 | 0.4 | 0.0 |  |
| `channel` | 0.5 | 0.1 | 0.3 | 0.0 |  |
| `dyntype` | 0.5 | 0.0 | 0.1 | 0.0 |  |
| `handover` | 0.4 | 0.1 | 0.1 | 0.0 |  |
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

Get through with nothing fixed: 17.4.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 3.5 | 20.9 |
| 2 | `recursion:through-call` | 1.6 | 22.4 |
| 3 | `recursion:through-value` | 1.0 | 23.4 |
| 4 | `iface-method:no-contract` | 0.6 | 24.0 |
| 5 | `format:runs-code` | 0.7 | 24.7 |
| 6 | `recursion:through-method` | 0.7 | 25.4 |
| 7 | `func-value:calls-values` | 0.5 | 25.9 |
| 8 | `error:unknown-origin` | 0.5 | 26.4 |
| 9 | `convert:value` | 0.4 | 26.8 |
| 10 | `recursion:through-format` | 0.4 | 27.2 |
| 11 | `func-value:no-contract` | 0.3 | 27.5 |
| 12 | `global:read` | 0.3 | 27.8 |
| 13 | `scoped:kept` | 0.3 | 28.1 |
| 14 | `assign:target` | 0.2 | 28.3 |
| 15 | `generic:called` | 0.2 | 28.5 |
| 16 | `call:multi-value-args` | 0.2 | 28.8 |
| 17 | `format:slice-pack` | 0.2 | 29.0 |
| 18 | `convert:iface-no-contract` | 0.2 | 29.2 |
| 19 | `handover:unknown-code` | 0.2 | 29.4 |
| 20 | `channel:use` | 0.2 | 29.6 |

### Greedy order of groups

Get through with nothing fixed: 17.4.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 3.5 | 20.9 |
| 2 | `recursion` | 3.3 | 24.2 |
| 3 | `func-value` | 1.0 | 25.2 |
| 4 | `convert` | 0.9 | 26.1 |
| 5 | `format` | 0.8 | 26.9 |
| 6 | `iface-method` | 0.9 | 27.8 |
| 7 | `error` | 0.7 | 28.5 |
| 8 | `call` | 0.4 | 28.9 |
| 9 | `global` | 0.4 | 29.3 |
| 10 | `generic` | 0.3 | 29.6 |
| 11 | `json` | 0.3 | 30.0 |
| 12 | `assign` | 0.4 | 30.3 |
| 13 | `scoped` | 0.3 | 30.6 |
| 14 | `type` | 0.3 | 30.9 |
| 15 | `expr` | 0.3 | 31.2 |
| 16 | `func-literal` | 0.3 | 31.5 |
| 17 | `handover` | 0.3 | 31.8 |
| 18 | `dyntype` | 0.4 | 32.2 |
| 19 | `copy` | 0.3 | 32.4 |
| 20 | `channel` | 0.2 | 32.7 |

### Greedy order of classes, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 17.5.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry:std` | 3.5 | 20.9 |
| 2 | `recursion:through-call` | 1.6 | 22.5 |
| 3 | `recursion:through-value` | 1.0 | 23.4 |
| 4 | `iface-method:no-contract` | 0.6 | 24.1 |
| 5 | `format:runs-code` | 0.7 | 24.8 |
| 6 | `recursion:through-method` | 0.7 | 25.4 |
| 7 | `error:unknown-origin` | 0.6 | 26.0 |
| 8 | `func-value:calls-values` | 0.5 | 26.5 |
| 9 | `convert:value` | 0.4 | 27.0 |
| 10 | `recursion:through-format` | 0.4 | 27.3 |
| 11 | `func-value:no-contract` | 0.3 | 27.7 |
| 12 | `global:read` | 0.3 | 28.0 |
| 13 | `scoped:kept` | 0.3 | 28.2 |
| 14 | `assign:target` | 0.2 | 28.5 |
| 15 | `generic:called` | 0.2 | 28.7 |
| 16 | `handover:unknown-code` | 0.2 | 28.9 |
| 17 | `call:multi-value-args` | 0.2 | 29.2 |
| 18 | `format:slice-pack` | 0.2 | 29.4 |
| 19 | `convert:iface-no-contract` | 0.2 | 29.6 |
| 20 | `channel:use` | 0.2 | 29.8 |

### Greedy order of groups, with what the project writes for other modules (no-entry:other and the classes ending in -other) left out of the causes

Get through with nothing fixed: 17.5.

| step | fixed | let through by it | let through in all |
| --- | --- | --- | --- |
| 1 | `no-entry` | 3.5 | 20.9 |
| 2 | `recursion` | 3.3 | 24.2 |
| 3 | `func-value` | 1.0 | 25.2 |
| 4 | `convert` | 0.9 | 26.1 |
| 5 | `format` | 0.8 | 26.9 |
| 6 | `iface-method` | 0.9 | 27.8 |
| 7 | `error` | 0.7 | 28.5 |
| 8 | `call` | 0.4 | 29.0 |
| 9 | `global` | 0.4 | 29.3 |
| 10 | `json` | 0.4 | 29.7 |
| 11 | `generic` | 0.4 | 30.1 |
| 12 | `assign` | 0.4 | 30.5 |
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

- `compress/flate.(*fastEncL1).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x1237a68?, 0x6ea2466a500}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL2).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x1237a68?, 0x6ea24709c40}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL3).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x1237a68?, 0x6ea24f90340}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL4).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x1237a68?, 0x6ea24f99180}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL5).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x1237a68?, 0x6ea24fae400}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `compress/flate.(*fastEncL6).encode`: interface conversion: types.Type is *types.Pointer, not *types.Struct; at (*fnVerifier).checkNotWritten.func1 < (*fnVerifier).checkNotWritten.func4({0x1237a68?, 0x6ea24fc7000}) < (*fnVerifier).checkNotWritten < (*fnVerifier).verify.func6() < (*fnVerifier).censusCheck < (*fnVerifier).verify < (*pkgVerifier).censusLook < (*pkgVerifier).runCensus
- `crypto/tls.(*permanentError).Unwrap`: internal error: e.err at /home/spachava/.local/share/mise/installs/go/1.27.3/src/crypto/tls/conn.go:192:52 is checked as a conversion to error, which the list of conversions does not have there; at (*fnVerifier).evalConverted < (*fnVerifier).evalAs < (*fnVerifier).returnStmt < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).verify
- `os.Getwd`: runtime error: slice bounds out of range [58:57]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/coder/acp-go-sdk/example/gemini.main`: runtime error: slice bounds out of range [984:983]; at (*fnVerifier).loop < (*fnVerifier).forStmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt < (*fnVerifier).seq < (*fnVerifier).seq.func1 < (*fnVerifier).censusStmt.func2 < (*fnVerifier).logging.func1
- `github.com/modelcontextprotocol/go-sdk/mcp.(*streamableServerConn).Write`: runtime error: slice bounds out of range [:-1]; at (*fnVerifier).rangeStmt.func8() < (*fnVerifier).unsupported < (*fnVerifier).branch < (*fnVerifier).appendTo < (*fnVerifier).assign < (*fnVerifier).stmt < (*fnVerifier).seq.func2 < (*fnVerifier).censusStmt


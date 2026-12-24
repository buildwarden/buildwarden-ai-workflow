# API

The Go layout and exported API of `wf`, and what its commands take and print. Behaviour is [`DESIGN.md`](DESIGN.md)'s;
its derivation rules are D1 to D7. Module `github.com/buildwarden/buildwarden-ai-workflow`, `go 1.26.3`, one dependency
(`go.yaml.in/yaml/v3`). Each package is `internal/<name>` and imports only the packages its heading names; `budget/`
is the size test. Several fields or functions share a line here to save lines; the code has them one a line.

YAML is decoded with `KnownFields(true)` and written with 2-space indent and LF. Times are UTC, RFC 3339 to the
second. An error says what to do next. A worker is `jeff`, `cloud/<session>`, `host:<host>/<machine>.<run>` or `machine:<machine>/<machine>.<run>` (a machine's wrapper, for merge). Each
package ships its tests and fakes what it does not own; no test reads a product repository or the network.

## item (imports nothing)

```go
const ( Design = "design"; DesignReview = "design-review"; Build = "build"; Review = "review"; Publish = "publish"
	Merge = "merge"; All = "all" ) // All is a question's blocks value only
const ( Fix = "fix"; Scoped = "scoped"; Note = "note"; Pass = "pass"; Fail = "fail"; Fixed = "fixed"
	Accepted = "accepted"; Jeff = "jeff" ) // the values of the file's closed sets
func ValidateStep(host string) string; func HostOf(step string) (host string, ok bool) // "validate/<host>" and back
func Kind(worker string) string; func Session(worker string) string // "host:qemu-any/macbook.r7" → "host:qemu-any"; "macbook.r7"
type Heads map[string]string // repository → commit id
type Item struct { Name string `yaml:"item"`; Title string `yaml:"title"`; Kind string `yaml:"kind,omitempty"`; Priority int `yaml:"priority"`
	After []string `yaml:"after,omitempty"`; Blocks string `yaml:"blocks,omitempty"`; Brief Brief `yaml:"brief,omitempty"`; RedMain *RedMain `yaml:"red_main,omitempty"`; Work []Work `yaml:"work,omitempty"`
	Hosts []string `yaml:"hosts,omitempty"`; Triggers []Trigger `yaml:"triggers,omitempty"`; Questions []Question `yaml:"questions,omitempty"`
	Findings []Finding `yaml:"findings,omitempty"`; Marks []Mark `yaml:"marks,omitempty"`; Leases []Lease `yaml:"leases,omitempty"` }
type Brief struct { Problem string `yaml:"problem"`; UseCases []string `yaml:"use_cases,omitempty"`; OutOfScope []string `yaml:"out_of_scope,omitempty"`
	Approach string `yaml:"approach,omitempty"`; Alternatives []string `yaml:"alternatives,omitempty"` }
type RedMain struct { Code int `yaml:"code"`; Tests int `yaml:"tests"`; Over string `yaml:"over,omitempty"` } // a red-trunk fix's estimate; Over: what wf mark counted when the fix came out over its limit, cleared by wf scope
func (it *Item) Unscoped() bool // awaits Jeff's scoping: no brief, and no RedMain or one with Over
type Work struct { Repository string `yaml:"repository"`; Trunk string `yaml:"trunk"`; Branch string `yaml:"branch"`
	PR int `yaml:"pr,omitempty"`; After []string `yaml:"after,omitempty"` }
type Trigger struct { Kind string `yaml:"kind"`; Why string `yaml:"why"`; By string `yaml:"by"`
	RaisedAt time.Time `yaml:"raised_at"`; ReviewedAt *time.Time `yaml:"reviewed_at,omitempty"` }
type Question struct { // Blocks: a step name or All; Resumes only with All; Applied: a commit, or "design"
	ID string `yaml:"id"`; Text string `yaml:"text"`; Options []string `yaml:"options,omitempty"`; Blocks string `yaml:"blocks"`
	Resumes string `yaml:"resumes,omitempty"`; By string `yaml:"by"`; AskedAt time.Time `yaml:"asked_at"`
	Answer string `yaml:"answer,omitempty"`; AnsweredAt *time.Time `yaml:"answered_at,omitempty"`; Applied string `yaml:"applied,omitempty"` }
type Finding struct { // Class: fix | note; open: Closed == ""; else fixed | accepted; Where: <repository>:<path>[:<line>]
	ID string `yaml:"id"`; Class string `yaml:"class"`; Rule string `yaml:"rule"`; Where string `yaml:"where"`; Text string `yaml:"text"`
	By string `yaml:"by"`; FoundAt Heads `yaml:"found_at"`; Closed string `yaml:"closed,omitempty"`
	ClosedAt Heads `yaml:"closed_at,omitempty"`; ClosedBy string `yaml:"closed_by,omitempty"` }
func (q *Question) Open() bool; func (q *Question) Unapplied() bool; func (f *Finding) Blocking() bool; func (b *Brief) Lacks() string // no answer yet; answered, unapplied and not blocking All; an open fix finding; the first part a brief lacks, or ""
type Mark struct { Step string `yaml:"step"`; Result string `yaml:"result"`; At Heads `yaml:"at,omitempty"` // Result: pass | fail
	By string `yaml:"by"`; When time.Time `yaml:"when"`; Note string `yaml:"note,omitempty"` }
type Lease struct { // live while Released == nil and now is before Until; the other fields record a release
	Step string `yaml:"step"`; By string `yaml:"by"`; Until time.Time `yaml:"until"`; Released *time.Time `yaml:"released,omitempty"`
	At Heads `yaml:"at,omitempty"`; Why string `yaml:"why,omitempty"`; Stalled bool `yaml:"stalled,omitempty"` }
func Parse(name string, data []byte) (*Item, error); func Load(path string) (*Item, error) // Load refuses a file not named <item>.yaml
func (it *Item) Bytes() ([]byte, error); func (it *Item) Save(path string) error // the canonical text; Save writes it
func (it *Item) Validate() []error; func (it *Item) Last(steps ...string) *Mark // shape only; the latest mark of any of the steps, or nil
func (it *Item) AddMark(m Mark); func (it *Item) Drop(step string); func (it *Item) FailsInARow(step string) int // AddMark drops the step's leases, as Drop does; the fails that end its marks
func (it *Item) Ask(q Question) string; func (it *Item) AddFinding(f Finding) string // set the next id (q1, f1, ...), append, return it
func (it *Item) Question(id string) (*Question, error); func (it *Item) Finding(id string) (*Finding, error); func (it *Item) Hold() *Question // Hold: the open question that blocks All and has a Resumes
func (it *Item) Live(step string, now time.Time) *Lease; func (it *Item) Started() bool // Started: has a mark or a lease entry
func (it *Item) Rounds() Rounds; type Rounds struct { Item, Kind string; Marks, Repeats, Fails int } // Repeats: marks after a step's first
```

`Parse` decodes and does not validate; it and `Bytes` bring times to UTC and the second. `Validate` reads the item
alone, not its leases, and refuses what the file's shape excludes (`validate.go` is the list): a value outside a closed
set, a name, host or id of the wrong shape, a work entry or a mark lacking a part, `accepted` not by `jeff`. An idea (no `kind`, no `brief.problem`, no `red_main`) has no work; any other item has some.

## derive (imports item)

```go
type World interface { // every git, GitHub, profile and config question derive asks; tests fake it
	Head(w item.Work) (string, error)                        // the branch's head on the remote; "" when absent
	OwnDelta(w item.Work, from, to string) ([]string, error) // the paths the branch itself changed (DESIGN.md)
	Reaches(w item.Work, host string, paths []string) ([]string, bool, error) // reached, mapped: native.unaffected
	PR(w item.Work) (PR, error)                              // the zero PR when w.PR == 0
	MergeBy(w item.Work) (string, error)                     // "jeff" | "cloud" | "machine:<machine>"
	InFlight(name string) bool }                             // the item named is open and scoped: an idea that blocks it is urgent
type PR struct { Head, MergeCommit, CI string; Draft, Merged, Mergeable, Behind bool } // CI: Green | Red | Pending; Behind: gh.Behind
type Step struct { Name, Who, Why string; From item.Heads // Who: Jeff | Cloud | "host:<host>" (validate; build after that host's fail) | "machine:<machine>" (merge); From, review only: the
	Blocked string } // commits a delta pass starts from, nil for a full pass. Blocked: the question's id, "design-review" or, on a merge not Jeff's, "GitHub to report <PR> mergeable"; "" can start
type State string; type Need struct { Group int; Text string } // Merged | Idea | Held | Queued | PRReady | Working | NeedsHost | NeedsJeff: "merged", "idea", ..., "needs-jeff"; Group, the agenda's (LOOP.md): Finish | FollowUp | Urgent | Saved, 1 to 4
type View struct { State State; Heads item.Heads
	Owed   []Step; Passes map[string]bool // D2 in lane order, blocked steps included; D1 for each step that has a mark
	Ready  bool; Missing []string         // D3; when not ready, each thing lacking, one line
	MergeWaits *Step                      // when CI pending is all it lacks, the merge that waits, Blocked "CI on <PRs>"; Next names it to its merger
	Jeff []Need; Notes []string } // D4, each thing that is Jeff's; defaults taken and reported (a host with no unaffected entry)
func Derive(it *item.Item, w World) (*View, error) // pure; its tests replay two recorded items on a real git repository
type Limits struct { Paused bool; InProgress, Steps int }; type Offer struct { Item *item.Item; Step Step } // 0: no limit
func Waiting(it *item.Item, items []*item.Item, merged func(string) bool) []string // the unmerged items it is after, by after: or their blocks:
// Next is D7. items: the open items in priority order, each with its view. merged: whether an item (one named in after:, or one whose
// blocks: names the item) has merged. takes: whether a host worker's machine lists the item's repositories. A session's steps taken: its marks and live leases.
func Next(items []*item.Item, views map[string]*View, lim Limits, worker string, now time.Time,
	merged func(name string) bool, takes func(*item.Item) bool) (offers []Offer, idle []string)
```

Where DESIGN.md is silent: an entry whose PR has merged is settled, its head the PR's and no mark stale on its
account; once every entry is settled the one owed step is `merge`, for `cloud`, which `wf merge` records. An answered
question that is not applied owes build whatever it blocked (while design is owed, design folds it in); the answer
to a question that blocked `all` has nothing to apply. A `design-review` fail, like a `design` mark, makes an older build mark stale. `design-review` is owed only once design is not, and build then carries `Blocked:
"design-review"`. An idea (`Item.Unscoped`, which no World question enters) is owed nothing and has one `Need`; an item whose every PR merged is no idea. When no step can start, nothing is Jeff's and the item is not PR ready, the state is `needs-jeff`
with a line starting `stuck:`. `Next` offers a worker the steps of its kind, and Jeff also `design`, which is his alone while `Brief.Lacks`.

## store (imports item, hosts)

```go
const ( Branch = "queue"; QueueFile = "QUEUE.md"; ConfigFile = "config.yaml"; Tries = 3 )
type Config struct { Paused bool `yaml:"paused"`; Repositories []Repository `yaml:"repositories"`; Machines []hosts.Machine `yaml:"machines,omitempty"`
	Limits Limits `yaml:"limits,omitempty"`; RedMain RedMain `yaml:"red_main,omitempty"`; LeaseMinutes int `yaml:"lease_minutes,omitempty"`; HostLeaseMinutes int `yaml:"host_lease_minutes,omitempty"` }
type Repository struct { Name string `yaml:"name"`; Profile string `yaml:"profile,omitempty"`; Trunks []Trunk `yaml:"trunks"` }
type Trunk struct { Name string `yaml:"name"`; Merge string `yaml:"merge,omitempty"` } // "" and jeff, loop, or a machine's name; MergeBy: "jeff" | "cloud" | "machine:<machine>"
type Limits struct { InProgress int `yaml:"in_progress,omitempty"`; FailedInARow int `yaml:"failed_in_a_row,omitempty"`
	RunSteps int `yaml:"run_steps,omitempty"`; NativeSteps int `yaml:"native_steps,omitempty"` } // 0: 5, 3, 24, 8
func (c *Config) Repository(name string) (*Repository, error); func (c *Config) MergeBy(w item.Work) (string, error); func (c *Config) InProgress() int; func (c *Config) FailedInARow() int; func (c *Config) Steps(worker string) int // by kind
type RedMain struct { EstimateCode, EstimateTests, DiffCode, DiffTests int }; func (c *Config) RedMainLimits() RedMain // yaml: estimate_code, ..., diff_tests; 0: 10, 50, 20, 100, which RedMainLimits fills in
func (c *Config) Lease(worker string) time.Duration   // 120 minutes, or 1200 for a host worker, unless set
type State struct { Dir string; Config Config; Items, Done []*item.Item } // items/*.yaml by priority then name; items/done/
func Load(dir string) (*State, error); func (s *State) Merged(name string) bool // a checkout of Branch; the item is in items/done/
func (s *State) Item(name string) (*item.Item, error) // an open item; the error says so when it is done
func (s *State) Validate() []error // config.yaml and every file; and: after and blocks name an item, a trunk is listed, a host has a taking machine
func (s *State) Add(it *item.Item) error              // refuses a name already used, open or done
func (s *State) Close(it *item.Item)                  // its items/<name>.* files move to items/done/ when the change is saved
func (s *State) File(it *item.Item, suffix string) string // <Dir>/items/<name><suffix>: .yaml | .md | .design.md
// Change is how every wf command that edits items writes. It refuses while ConfigPushed does (config.yaml is not origin/queue's).
// It loads dir, runs fn, saves each item whose text fn changed (refusing one that fails Validate or whose file has an uncommitted
// hand edit), commits those paths only, as "<message>\n\nWorker: <worker>", and pushes. On a rejected push it takes its commit back,
// fast-forwards and runs fn again, Tries times in all: it pushes or changes nothing. fn's first error is returned; a later one is Code 4.
func Change(dir, worker, message string, fn func(*State) error) error; func ConfigPushed(dir string) error
// Commit is wf commit, for files wf does not write. It validates, refuses config.yaml and items/**.yaml from any worker but jeff, commits paths and pushes; a rejected push is
// replayed by cherry-pick. A conflict keeps the remote's QueueFile; any other restores the commit and is Code 5.
func Commit(dir, worker, message string, paths []string) (lines []string, err error)
func (s *State) Claim(it *item.Item, step, worker string, now time.Time) error // leases only; or extends the worker's own
// Release turns the lease into a release entry at the heads (one per repository, "" with no branch) and applies D6. Nil heads, jeff or an open question stall nothing.
func (s *State) Release(it *item.Item, step, worker string, at item.Heads, why string, now time.Time) (stalled bool, err error)
func (s *State) ReleaseSession(session, why string, now time.Time) []Released
func (s *State) ReleaseStale(machine, current, why string, now time.Time) []Released // never a run named attended-...
type Released struct { Item, Step, By string }; type CommitError struct { Code int; Msg string } // an error
```

## profile, hosts, gate, gh, repo, rounds

```go
package profile // imports nothing
type Profile struct { // Version must be 1; an unknown key is refused
	Version int `yaml:"version"`; Trunk string `yaml:"trunk"`; FastGate [][]string `yaml:"fast_gate"`
	PlatformGate PlatformGate `yaml:"platform_gate"`; ToolchainCheck []string `yaml:"toolchain_check"`
	Native Native `yaml:"native"`; Triggers Triggers `yaml:"triggers"` }
type Native struct { Prepare, Check map[string][][]string; Required []string; Unaffected, Checks map[string][]string } // yaml: prepare, check, required, unaffected, checks
type Triggers struct { Seam, Security, Surface []string }; type PlatformGate struct { GOOS, Command []string } // yaml: lower case
func Parse(name string, data []byte) (*Profile, error); func (p *Profile) CheckTrunk(name, firstTrunk string) error
func Match(paths []string, p string) bool // "dir/" matches everything under it; any other entry, that file
func (p *Profile) Reaches(host string, changed []string) (reached []string, mapped bool) // not under unaffected
func (p *Profile) Requires(changed []string) []string // the required hosts a changed path reaches
func (p *Profile) Outside(host string, changed []string) (outside []string, mapped bool) // not under checks: a carry is refused
func (p *Profile) Triggered(changed []string) map[string][]string; func (t Triggers) Paths() map[string][]string // kind → changed paths; kind → listed paths
package hosts // imports nothing
type Machine struct { Name string `yaml:"name"`; Hosts []string `yaml:"hosts"`; Repositories []string `yaml:"repositories"`; Note string `yaml:"note,omitempty"` }
func Find(ms []Machine, name string) (*Machine, error); func (m *Machine) Missing(repositories []string) []string
func Takers(ms []Machine, host string, repositories []string) (ok, serving []string); func Validate(ms []Machine) []error
package gate // imports profile
type Result struct { Name string; OK bool; Output string } // Output: the last 2,000 bytes
const TrunkEnv = "WF_TRUNK"                                // set to trunk for every gate command
func Fast(dir, trunk string, p *profile.Profile) []Result  // each fast_gate command, run in dir
func Platform(dir, trunk string, g profile.PlatformGate, changed []string) ([]Result, error) // g.Command with GOOS=<os> for each listed system, the host's apart, that a changed .go file is tagged for
package gh // imports nothing. REST only, through gh api: gh pr is refused in a cloud session
type Client struct { Command func(name string, args ...string) *exec.Cmd } // nil runs the real gh; tests set it; type PR struct { Number int; Base, Head, Branch, Mergeable, MergeCommit string; Draft, Merged bool }
func (c Client) PR(repository string, number int) (PR, error); func (c Client) Open(repository, branch string) (number int, err error)
func (c Client) Required(repository, branch string) ([]string, error) // the ruleset's required checks. Open: the branch's open PR, or 0
// CI is Red when a completed check run concluded other than success, skipped or neutral; else Pending when a run is
// incomplete, none exists, or a check base's ruleset requires has not succeeded; else Green.
func (c Client) CI(repository, base, sha string) (state string, why []string, err error)
func (c Client) Merge(repository string, number int, sha string) (commit string, err error) // PUT pulls/<n>/merge, pinned to sha
func Mergeable(state string) bool // mergeable_state is clean, unstable or has_hooks; unknown is not
func Behind(state string) bool    // mergeable_state is behind or dirty: the trunk must be merged in
package repo // imports nothing
type Repo struct { Dir string }
func At(checkouts, repository string) (Repo, error) // <checkouts>/<owner>/<name>; never clones: the error is the command
func CloneCommand(checkouts, repository string) string // that command: git clone https://github.com/<owner>/<name>.git <dir>
func (r Repo) Fetch() error; func (r Repo) Head(branch string) (string, error) // fetch --prune; origin/<branch>, "" when absent
// OwnDelta: base is git merge-base <to> origin/<trunk>; tree is from's when from contains base, else git merge-tree
// --write-tree <from> <base> (exit 1 still gives it); result: git diff --name-only --no-renames <tree> <to>. git 2.38.
func (r Repo) OwnDelta(trunk, from, to string) ([]string, error)
func (r Repo) Changed(trunk, branch string) ([]string, error); func (r Repo) Lines(trunk, branch string) (map[string]int, error) // against the merge base with origin/<trunk>: the paths; the lines added and removed in each (-1: a binary file)
func (r Repo) Show(ref, path string) ([]byte, error); func (r Repo) IsAncestor(a, b string) (bool, error)
func Worktree(scratch, repository, name string) string; func CleanAt(dir, sha string) error // <scratch>/<owner>/<name>/<item>; HEAD is sha, nothing uncommitted
package rounds // imports item
type Row struct { item.Rounds; Questions int; Done bool }; func Of(open, done []*item.Item) []Row; func Line(rows []Row) string
func Report(open, done []*item.Item, top int) string // what wf rounds prints: the most repeated first, then Line's totals
```

## cmd/wf (imports all)

It adapts `repo`, `gh`, `profile` and `store` to `derive.World`: within one run each clone is fetched once and each
profile (at `origin/<trunk>`) and PR read once; the state checkout is read as it stands. Global flags come before the
command: `-state` (`.dev/queue`), `-checkouts` (`.dev/checkouts`), `-scratch` (`.scratch`); a command's flags and words
go in any order. Exit: 0 done; 1 refused or failed; 2 usage, as an unknown flag or word; 3 nothing to do; 4, 5 `CommitError`.

| Command | Does |
|---|---|
| `validate` | prints `State.Validate`'s lines; exit 1 with any |
| `status [ITEM] [-o FILE]` | every item's state and owed steps (`waits for` a question, `design-review`, or the item it is after), what is Jeff's under a heading for each group of the agenda that has any, and each default taken (a profile with no paths for a trigger kind), or one item's `View`, headed by its title and kind: `no kind yet` for an idea, `a fix for a red trunk, not scoped by Jeff: estimated at ...` for one with `red_main` and no kind, which publish copies; `-o` writes it to FILE, as `QUEUE.md` is written |
| `next -worker W [-all]` | prints `ITEM<tab>STEP<tab>WHY` for the first offer, or all; exit 3 with the idle lines, among them `ITEM merge: it waits for ...` for a merge of W's that waits for CI or for GitHub |
| `claim ITEM STEP -worker W` | leases a step `next` would offer W, or says why it is not offered and what the item is owed. `next`, `claim` and `gate` refuse while `ConfigPushed` does |
| `release ITEM STEP -worker W -why T` | also `release -session S -why T` and `release -stale -machine M -session S`: these print `released<tab>ITEM<tab>STEP<tab>WORKER` a lease, exit 3 with none |
| `mark ITEM STEP pass\|fail -worker W [-note T] [-trigger KIND=WHY]... [-carries CASE]...` | refused on an idea, as `ask`, `hold`, `answer`, `apply`, `find` and `close-finding` are. W holds the step's lease (`design-review` is Jeff's and needs none); a fail, and any host mark, needs `-note`. Checks the step's row of DESIGN.md's table; a build, validate or review mark is at the remote heads with each worktree clean at its head. `build pass`: no open `fix` finding, answers applied, each entry's open PR recorded, the gates run in the worktrees, a trigger raised for each kind the changed paths touch, and each host of the profile's `native.required` they reach added to the item's `hosts` (refused when no machine can take it). Before any of that, on an item with `red_main`, no brief and no build pass yet, `repo.Lines` of each entry are summed once: over `red_main`'s `diff_code` or `diff_tests`, or with a binary file, nothing of the mark is kept, a second commit (`ITEM: over the limit of a fix for a red trunk, to Jeff`) sets `red_main.over` and drops the build's leases, and the exit is 1 with what was counted. `review`: pass with no open `fix` finding, fail with one. `-trigger` goes with `design pass`. `-carries`, on a validate step only: the step's latest mark is W's and each entry's own delta since it is under the profile's `native.checks.<host>`, else refused; the note gains `carries <cases> from its round at <heads>`. Applies D5. `publish` and `merge` are refused |
| `merge ITEM -worker W` | once every PR is merged, marks `merge` and closes the item, for any worker. Before that, for the worker that holds the `merge` lease and whose kind the trunk names (a cloud worker on `merge: loop`; `machine:<machine>/<machine>.<run>`, the machine's wrapper, on `merge: <machine>`), merges the next PR in `after` order when the item is PR ready, the PR mergeable and the ruleset requires a check; otherwise exit 3 saying what it waits for |
| `ask ITEM -blocks STEP\|all -text T [-option T]... -worker W` | prints the new id |
| `answer ITEM Q -text T -worker jeff` | then prints what the item is now owed |
| `apply ITEM Q [-at SHA] -worker W` | `-at` is a commit of the item's branch on the remote; without it, and only while design is owed, `design` |
| `find ITEM -class fix\|note -rule R -where W -text T -worker W` | prints the new id |
| `close-finding ITEM F -fixed\|-accepted -worker W` | `-fixed` needs a push since the finding; `-accepted` is refused unless W is `jeff` |
| `new ITEM -title T [-blocks ITEM] -worker W` | with these alone, an idea, from any worker; its commit is `ITEM: new idea` (`new red-main fix`, `new fix`, `new scoped`), which a run's digest and the morning summary read. With `-redmain CODE/TESTS -repository R[@TRUNK]...`, a fix for a red trunk, from any worker: refused when the estimate is over `red_main`'s or `gh.CI` of a trunk's head is not `Red`. With `-kind fix\|scoped -problem T -repository R[@TRUNK]... [-host H]... [-priority N] [-after ITEM]...`, scoped at filing, and refused unless W is `jeff`, as each of those five flags is. The branch is `feat/<item>`; the trunk, the repository's first unless given; without `-priority`, last, and a red-trunk fix at 1; refused when `validate` would fail |
| `scope ITEM -kind fix\|scoped -problem T [-repository R[@TRUNK]]... [-host H]... [-priority N] [-after ITEM]... -worker jeff` | Jeff's scoping of an item that has neither kind nor problem, an idea or a fix for a red trunk: writes them with the hosts, the `after` items and a work entry per `-repository`, as `new` does (one code path), keeps the priority unless given, and prints `scoped<tab>ITEM<tab>KIND<tab>priority N`. Clears `red_main.over`. Refused from any worker but `jeff`, on an item that is scoped (changing one is his edit of its file), and when `validate` would fail |
| `hold ITEM -why T -resumes WHEN -worker jeff` | asks the hold question; `answer` ends it, with nothing to apply |
| `commit -worker W -m MSG PATH...` | `store.Commit`, paths relative to the state directory: the note, the design, evidence, `QUEUE.md`, a machine's status; from `jeff` alone, a hand edit of an item's file or of `config.yaml`: from any other worker it is refused, naming the file |
| `rounds [-top N]` | each item's marks, repeats and fails, done items included |
| `clones` | `git clone https://github.com/<owner>/<name>.git <checkouts>/<owner>/<name>`, `repo.CloneCommand`, for each repository `config.yaml` lists with no clone, one line each in its order; nothing, and exit 0, when every clone is there, so its output runs as a shell script |
| `gate -machine M` | exit 0 with the offers when `next` would offer one of M's hosts a step, else 3, the reason on the first line |
| `native -machine M -clones\|-prepare\|-check\|-settings` | `-clones`: `<owner>/<name><tab><trunk>...` for each repository M lists; `-prepare` runs each served host's `native.prepare` and prints `prepared\|stale<tab><host><tab><what>`; `-check`, the installers': each clone present, named and clean, `toolchain_check`, and `native.check` as warnings; `-settings` prints the session's settings: `native/settings.native.json` with `native/machines/M.json`, if any, applied (its `lift` drops shared denies, its `allow` and `deny` add; with `Bash(sudo:*)` allowed each shared Bash deny is denied after `sudo ` too) |

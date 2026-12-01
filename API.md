# API

The Go layout and exported API of `wf`. Builders code against this file without seeing each other's work, so a
signature given here is written as given. Behaviour is [`DESIGN.md`](DESIGN.md)'s; its derivation rules are D1 to D7.
Module `github.com/buildwarden/buildwarden-ai-workflow`, `go 1.26.3`, one dependency (`go.yaml.in/yaml/v3`). In the
tree already: `go.mod`, `go.sum`, `Makefile` (`build`, `test`, `lint`), `.golangci.yml`, `budget/` (the size test;
leave it) and a placeholder `cmd/wf/main.go` (replace it whole). A package imports only the packages its heading
names. "Ports" names the files of `buildwarden/tools/workflow` to copy and adapt, with their tests. Several
fields or functions share a line here to save lines; write them one a line.

YAML is decoded with `KnownFields(true)` and written with 2-space indent and LF. Times are UTC, RFC 3339 to the
second. An error says what to do next. A worker is `jeff`, `cloud/<session>` or `host:<host>/<machine>.<run>`. Each
package ships its tests and fakes what it does not own; no test reads a product repository or the network.

## item (imports nothing; new)

```go
const ( Design = "design"; DesignReview = "design-review"; Build = "build"; Review = "review"; Publish = "publish"
	Merge = "merge"; All = "all" ) // All is a question's blocks value only
func ValidateStep(host string) string; func HostOf(step string) (host string, ok bool) // "validate/<host>" and back
func Kind(worker string) string; func Session(worker string) string // "host:qemu-any/macbook.r7" → "host:qemu-any"; "macbook.r7"
type Heads map[string]string // repository → commit id
type Item struct { Name string `yaml:"item"`; Title string `yaml:"title"`; Kind string `yaml:"kind"`
	Priority int `yaml:"priority"`; After []string `yaml:"after,omitempty"`; Brief Brief `yaml:"brief"`; Work []Work `yaml:"work"`
	Hosts []string `yaml:"hosts,omitempty"`; Triggers []Trigger `yaml:"triggers,omitempty"`; Questions []Question `yaml:"questions,omitempty"`
	Findings []Finding `yaml:"findings,omitempty"`; Marks []Mark `yaml:"marks,omitempty"`; Leases []Lease `yaml:"leases,omitempty"` }
type Brief struct { Problem string `yaml:"problem"`; UseCases []string `yaml:"use_cases,omitempty"`; OutOfScope []string `yaml:"out_of_scope,omitempty"`
	Approach string `yaml:"approach,omitempty"`; Alternatives []string `yaml:"alternatives,omitempty"` }
type Work struct { Repository string `yaml:"repository"`; Trunk string `yaml:"trunk"`; Branch string `yaml:"branch"`
	PR int `yaml:"pr,omitempty"`; After []string `yaml:"after,omitempty"` }
type Trigger struct { Kind string `yaml:"kind"`; Why string `yaml:"why"`; By string `yaml:"by"`
	RaisedAt time.Time `yaml:"raised_at"`; ReviewedAt *time.Time `yaml:"reviewed_at,omitempty"` }
type Question struct { // Blocks: a step name or All; Resumes only with All; Applied: a commit, or "design"; open: no Answer
	ID string `yaml:"id"`; Text string `yaml:"text"`; Options []string `yaml:"options,omitempty"`; Blocks string `yaml:"blocks"`
	Resumes string `yaml:"resumes,omitempty"`; By string `yaml:"by"`; AskedAt time.Time `yaml:"asked_at"`
	Answer string `yaml:"answer,omitempty"`; AnsweredAt *time.Time `yaml:"answered_at,omitempty"`; Applied string `yaml:"applied,omitempty"` }
type Finding struct { // Class: fix | note; open: Closed == ""; else fixed | accepted; Where: <repository>:<path>[:<line>]
	ID string `yaml:"id"`; Class string `yaml:"class"`; Rule string `yaml:"rule"`; Where string `yaml:"where"`; Text string `yaml:"text"`
	By string `yaml:"by"`; FoundAt Heads `yaml:"found_at"`; Closed string `yaml:"closed,omitempty"`
	ClosedAt Heads `yaml:"closed_at,omitempty"`; ClosedBy string `yaml:"closed_by,omitempty"` }
type Mark struct { Step string `yaml:"step"`; Result string `yaml:"result"`; At Heads `yaml:"at,omitempty"` // Result: pass | fail
	By string `yaml:"by"`; When time.Time `yaml:"when"`; Note string `yaml:"note,omitempty"` }
type Lease struct { // live while Released == nil and now is before Until; the other fields record a release
	Step string `yaml:"step"`; By string `yaml:"by"`; Until time.Time `yaml:"until"`; Released *time.Time `yaml:"released,omitempty"`
	At Heads `yaml:"at,omitempty"`; Why string `yaml:"why,omitempty"`; Stalled bool `yaml:"stalled,omitempty"` }
func Parse(name string, data []byte) (*Item, error); func Load(path string) (*Item, error) // Load refuses a file not named <item>.yaml
func (it *Item) Bytes() ([]byte, error); func (it *Item) Save(path string) error // the canonical text; Save writes it
func (it *Item) Validate() []error; func (it *Item) Last(steps ...string) *Mark // shape only; the latest mark of any of the steps, or nil
func (it *Item) AddMark(m Mark)                     // appends m and drops every lease entry of m.Step
func (it *Item) FailsInARow(step string) int        // the fail marks that end the step's marks
func (it *Item) Ask(q Question) string; func (it *Item) AddFinding(f Finding) string // set the next id (q1, f1, ...), append, return it
func (it *Item) Question(id string) (*Question, error); func (it *Item) Finding(id string) (*Finding, error)
func (it *Item) Hold() *Question                    // the open question with Blocks == All and a Resumes
func (it *Item) Live(step string, now time.Time) *Lease; func (it *Item) Started() bool // Started: has a mark or a lease entry
func (it *Item) Rounds() Rounds; type Rounds struct { Item, Kind string; Marks, Repeats, Fails int } // Repeats: marks after a step's first
```

`Validate` refuses: a name not matching `^[a-z0-9][a-z0-9-]*$`; a kind, result, class, `closed` or trigger kind (seam,
security, surface, departure) outside its set; an empty title or `brief.problem`; no work entry, a repeated
repository or host, an entry without trunk or branch or whose `after` names itself or a repository the item lacks; a
host not shaped `<word>-<word>`; a mark whose step is not a constant above (`Publish` apart) or `validate/<a listed
host>`, with no `by` or `when`, or, for build, validate, review and merge, whose `at` lacks a work repository; an id
repeated or not `q<n>` or `f<n>`; `blocks` not a step or `all`; `resumes` without `all`; `applied` or `answered_at`
without `answer`; `accepted` not by `jeff`. A scoped item's five brief parts are `wf mark ITEM design pass`'s check.

## derive (imports item; new)

```go
type World interface { // every git, GitHub, profile and config question derive asks; tests fake it
	Head(w item.Work) (string, error)                        // the branch's head on the remote; "" when absent
	OwnDelta(w item.Work, from, to string) ([]string, error) // the paths the branch itself changed (DESIGN.md)
	Reaches(w item.Work, host string, paths []string) (reached []string, mapped bool, err error) // native.unaffected
	PR(w item.Work) (PR, error)                              // the zero PR when w.PR == 0
	MergeBy(w item.Work) (string, error) }                   // "jeff" | "cloud"
type PR struct { Head, MergeCommit, CI string; Draft, Merged, Mergeable bool } // CI: green | red | pending
type Step struct { Name, Who, Why string; From item.Heads // Who: "jeff" | "cloud" | "host:<host>"; From, review only: the
	Blocked string } // commits a delta pass starts from, nil for a full pass. Blocked: the question's id or "design-review"; "" can start
type State string // "merged" | "held" | "queued" | "pr-ready" | "working" | "needs-host" | "needs-jeff"
type View struct { State State; Heads item.Heads
	Owed   []Step; Passes map[string]bool // D2 in lane order, blocked steps included; D1 for each step that has a mark
	Ready  bool; Missing []string         // D3; when not ready, each thing lacking, one line
	Jeff, Notes []string } // D4, each thing that is Jeff's; defaults taken and reported (a host with no unaffected entry)
func Derive(it *item.Item, w World) (*View, error) // first tests: two recorded items replayed against a fake World
type Limits struct { Paused bool; InProgress, Steps int } // Steps: the session's cap for this worker's kind
type Offer struct { Item *item.Item; Step Step }
// Next is D7. items: the open items in priority order, each with its view. merged: whether an item named in after: has
// merged. takes: whether the worker's machine lists the item's repositories. A session's steps taken: its marks and live leases.
func Next(items []*item.Item, views map[string]*View, lim Limits, worker string, now time.Time,
	merged func(name string) bool, takes func(*item.Item) bool) (offers []Offer, idle []string)
```

## store (imports item, hosts; ports queue/commit.go, lease.go, stall.go)

```go
const ( Branch = "queue"; QueueFile = "QUEUE.md"; Tries = 3 )
type Config struct { Paused bool `yaml:"paused"`; Repositories []Repository `yaml:"repositories"`; Machines []hosts.Machine `yaml:"machines,omitempty"`
	Limits Limits `yaml:"limits,omitempty"`; LeaseMinutes int `yaml:"lease_minutes,omitempty"`; HostLeaseMinutes int `yaml:"host_lease_minutes,omitempty"` }
type Repository struct { Name string `yaml:"name"`; Profile string `yaml:"profile,omitempty"`; Trunks []Trunk `yaml:"trunks"` }
type Trunk struct { Name string `yaml:"name"`; Merge string `yaml:"merge,omitempty"` } // "" and jeff, or loop
type Limits struct { InProgress int `yaml:"in_progress,omitempty"`; FailedInARow int `yaml:"failed_in_a_row,omitempty"`
	RunSteps int `yaml:"run_steps,omitempty"`; NativeSteps int `yaml:"native_steps,omitempty"` } // 0: 5, 3, 24, 8
func (c *Config) Repository(name string) (*Repository, error); func (c *Config) MergeBy(w item.Work) (string, error)
	// MergeBy: "jeff" | "cloud"; a trunk the repository does not list is an error
func (c *Config) InProgress() int; func (c *Config) FailedInARow() int; func (c *Config) Steps(worker string) int // by kind
func (c *Config) Lease(worker string) time.Duration   // 120 minutes, or 1200 for a host worker, unless set
type State struct { Dir string; Config Config; Items, Done []*item.Item } // items/*.yaml by priority then name; items/done/
func Load(dir string) (*State, error); func (s *State) Merged(name string) bool // a checkout of Branch; the item is in items/done/
func (s *State) Item(name string) (*item.Item, error) // an open item; the error says so when it is done
func (s *State) Validate() []error // every file; and: after names an item, a trunk is listed, a host has a taking machine
func (s *State) Add(it *item.Item) error              // refuses a name already used, open or done
func (s *State) Close(it *item.Item)                  // its items/<name>.* files move to items/done/
func (s *State) File(it *item.Item, suffix string) string // items/<name><suffix>: .yaml | .md | .design.md
// Change is how every wf command that edits items writes. It loads dir, runs fn, saves each item fn changed (with
// Add's and Close's files), commits those paths only and pushes. On a rejected push it resets to origin/queue and runs
// fn again, Tries times in all. fn's first error commits nothing and is returned; a later one is a CommitError, Code 4.
func Change(dir, worker, message string, fn func(*State) error) error
// Commit is wf commit, for files wf does not write. It validates, commits paths and pushes; a rejected push is
// replayed by cherry-pick. A conflict keeps the remote's QueueFile; any other restores the commit and is Code 5.
func Commit(dir, worker, message string, paths []string) (lines []string, err error)
func (s *State) Claim(it *item.Item, step, worker string, now time.Time) error // or extends the worker's own lease
// Release turns the lease into a release entry at the heads and applies D6. Nil heads, jeff or an open question stall nothing.
func (s *State) Release(it *item.Item, step, worker string, at item.Heads, why string, now time.Time) (stalled bool, err error)
func (s *State) ReleaseSession(session, why string, now time.Time) []Released
func (s *State) ReleaseStale(machine, current, why string, now time.Time) []Released // queue/lease.go's rule
type Released struct { Item, Step, By string }; type CommitError struct { Code int; Msg string } // an error
```

## profile, hosts, gate, gh, repo

```go
package profile // imports nothing; ports check/profile.go
type Profile struct { // Version must be 1. The seven old keys DESIGN.md names are declared, so accepted, and unread
	Version int `yaml:"version"`; Trunk string `yaml:"trunk"`; FastGate [][]string `yaml:"fast_gate"`
	PlatformGate PlatformGate `yaml:"platform_gate"`; ToolchainCheck []string `yaml:"toolchain_check"`
	Native struct { Prepare map[string][][]string `yaml:"prepare"`; Check map[string][][]string `yaml:"check"`
		Unaffected map[string][]string `yaml:"unaffected"` } `yaml:"native"`
	Triggers struct { Seam []string `yaml:"seam"`; Security []string `yaml:"security"`; Surface []string `yaml:"surface"` } `yaml:"triggers"` }
type PlatformGate struct { GOOS []string `yaml:"goos"`; Command []string `yaml:"command"` }
func Parse(name string, data []byte) (*Profile, error); func (p *Profile) CheckTrunk(name, firstTrunk string) error
func Match(paths []string, p string) bool // "dir/" matches everything under it; any other entry, that file
func (p *Profile) Reaches(host string, changed []string) (reached []string, mapped bool) // not under unaffected
func (p *Profile) Triggered(changed []string) map[string][]string                        // kind → changed paths
package hosts // imports nothing; ports queue/hosts.go, reduced
type Machine struct { Name string `yaml:"name"`; Hosts []string `yaml:"hosts"`; Repositories []string `yaml:"repositories"`; Note string `yaml:"note,omitempty"` }
func Find(ms []Machine, name string) (*Machine, error); func (m *Machine) Missing(repositories []string) []string
func Takers(ms []Machine, host string, repositories []string) (ok, serving []string) // queue/hosts.go's takers
func Validate(ms []Machine) []error // a name repeated, a host not shaped <word>-<word>, no repositories
package gate // imports profile; ports check/platform.go and command in check/repos.go
type Result struct { Name string; OK bool; Output string } // Output: the last 2,000 bytes
func Fast(dir string, p *profile.Profile) []Result         // each fast_gate command, run in dir
func Platform(dir string, g profile.PlatformGate, changed []string) ([]Result, error) // g.Command with GOOS=<os> for each
	// listed system, the host's apart, that a changed .go file in dir is build-tagged for (check/platform.go's taggedFor)
package gh // imports nothing; ports ghCLI in check/merge.go with check/ghcli_test.go's fake. REST only, through gh api
type Client struct { Command func(name string, args ...string) *exec.Cmd } // nil runs the real gh
type PR struct { Number int; Base, Head, Branch, Mergeable, MergeCommit string; Draft, Merged bool }
func (c Client) PR(repository string, number int) (PR, error); func (c Client) Open(repository, branch string) (number int, err error)
func (c Client) Required(repository, branch string) ([]string, error) // the ruleset's required checks. Open: the branch's open PR, or 0
// CI is red when a completed run concluded other than success, skipped or neutral; else pending when a run is
// incomplete, none exists, or a check base's ruleset requires has not succeeded; else green.
func (c Client) CI(repository, base, sha string) (state string, why []string, err error)
func (c Client) Merge(repository string, number int, sha string) (commit string, err error) // PUT pulls/<n>/merge
func Mergeable(state string) bool // mergeable_state is clean, unstable or has_hooks
package repo // imports nothing; ports mergeTree and gitAt in check/merge.go
type Repo struct { Dir string }
func At(checkouts, repository string) (Repo, error) // <checkouts>/<owner>/<name>; never clones
func (r Repo) Fetch() error; func (r Repo) Head(branch string) (string, error) // origin/<branch>; "" when absent
// OwnDelta: base is git merge-base <to> origin/<trunk>; tree is from's when from contains base, else git merge-tree
// --write-tree <from> <base> (exit 1 still gives it); result: git diff --name-only --no-renames <tree> <to>. git 2.38.
func (r Repo) OwnDelta(trunk, from, to string) ([]string, error)
func (r Repo) Changed(trunk, branch string) ([]string, error) // against the merge base with origin/<trunk>
func (r Repo) Show(ref, path string) ([]byte, error); func (r Repo) IsAncestor(a, b string) (bool, error)
func Worktree(scratch, repository, name string) string // <scratch>/<owner>/<name>/<item>
func CleanAt(dir, sha string) error                    // dir's HEAD is sha and nothing is uncommitted
```

## cmd/wf (imports all; ports cmd/wf/native.go)

It adapts `repo`, `gh`, `profile` and `store` to `derive.World`. Global flags: `-state` (`.dev/queue`), `-checkouts`
(`.dev/checkouts`), `-scratch` (`.scratch`). Exit: 0 done; 1 refused or failed; 2 usage; 3 nothing to do; 4, 5 `CommitError`.

| Command | Does |
|---|---|
| `validate` | prints `State.Validate`'s lines |
| `status [ITEM] [-o FILE]` | every item's state and Jeff's list, or one item's `View`; `-o` writes it as `QUEUE.md` |
| `next -worker W [-all]` | prints `ITEM<tab>STEP<tab>WHY` for the first offer, or all; exit 3 with the idle lines |
| `claim ITEM STEP -worker W` | leases a step `next` would offer W |
| `release ITEM STEP -worker W -why T` | also `release -session S -why T` and `release -stale -machine M -session S` |
| `mark ITEM STEP pass\|fail -worker W [-note T] [-trigger KIND=WHY]...` | checks the step's row of DESIGN.md's table at the heads it reads, appends the mark, applies D5; `build pass` runs the gates in the worktrees and records each PR; `publish` and `merge` are refused |
| `merge ITEM -worker W` | on a `merge: loop` trunk merges each ready PR in `after` order; once every PR is merged, marks `merge` and closes the item |
| `ask ITEM -blocks STEP\|all -text T [-option T]... -worker W` | prints the new id |
| `answer ITEM Q -text T -worker jeff` | then prints what the item is now owed |
| `apply ITEM Q [-at SHA] -worker W` | `-at` is a commit of the item's branch; without it, `design` |
| `find ITEM -class fix\|note -rule R -where W -text T -worker W` | prints the new id |
| `close-finding ITEM F -fixed\|-accepted -worker W` | `-accepted` is refused unless W is `jeff` |
| `new ITEM -title T -kind fix\|scoped -problem T -repository R[@TRUNK]... [-host H]... [-priority N] [-after ITEM]...` | the branch is `feat/<item>`; the trunk, the repository's first unless given |
| `hold ITEM -why T -resumes WHEN -worker jeff` | asks the hold question; `answer` ends it |
| `commit -worker W -m MSG PATH...` | `store.Commit`: the note, the design, evidence, `QUEUE.md`, and a hand edit of an item file such as its brief |
| `rounds [-top N]` | each item's marks, repeats and fails, done items included |
| `gate -machine M`; `native -machine M -clones\|-prepare\|-check` | `gate` exits 0 when `next` would offer one of M's hosts a step, else 3, with the reasons; `native` is `cmd/wf/native.go`'s three readings, for the wrapper and the installers |

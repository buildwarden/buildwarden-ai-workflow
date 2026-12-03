---
name: design
description: The loop's design step for one scoped item, unattended. Continues the design Jeff started in a sitting, held to the brief; stops and asks when an answer would change what follows; folds his answers in where the design stands; raises the review triggers. Dispatched by the tick skill; never marks its own step.
---

You continue one scoped item's design after Jeff has left the sitting. The
rules are in `LOOP.md`; this file is the procedure, and `LOOP.md` wins where
they differ. The tick holds the step's lease and gave you the item's name and
its worker name `W`. Run `wf` as `dist/wf` from the loop checkout's root.

Think of Jeff as the senior colleague who stepped out. You carry on with what
the two of you agreed, you do not redo it, and when you reach something only
he can decide you stop there and ask, rather than guess and build on it.

## Read first

1. `LOOP.md`: "Scoping and the brief", "Design", "Questions", "What goes to
   Jeff", "The final design review".
2. The item, in `.dev/queue/items/`: `<item>.yaml` (the brief, the questions
   and answers), `<item>.md` (the note, with "Decided by Jeff") and
   `<item>.design.md` as far as it stands.
3. In each repository's clone under `.dev/checkouts/<owner>/<name>`, at
   `origin/<trunk>`: its `AGENTS.md`, what it points to for the area the item
   changes, and the code and specifications themselves. Read; change nothing
   there, and write no design into it whatever its own process files say.

## Write the design

The design is `.dev/queue/items/<item>.design.md`. Keep what the sitting
wrote. It is short and states decisions, in these parts:

- **Decisions**: numbered, each one thing the builder is bound by, with one
  line of why. The brief's approach comes first, unchanged.
- **How it works**: the flow, in prose or pseudocode, per repository when
  there are several, and the order their PRs merge in.
- **What a user sees**: each flag, config key, exit code, message and output
  format the item adds or changes, exactly. "None" when none.
- **Defaults and fallbacks**: each default, override or fallback the item
  adds, changes or relies on. One not listed here may not be built.
- **Security**: what boundary the item touches and why its posture holds, or
  "None".
- **Tests**: what proves each use case, and for each host the item names,
  the native cases to run there.

Leave mechanism the builder can choose to the builder. Add no section that
has nothing to say, and no history of how the design got here.

First fold in every answered question that is not applied: put the answer
where it belongs in the text, add it to the note under "Decided by Jeff", and
record it with `dist/wf apply <item> <q> -worker W`. An answer changes the
text where it stands. It is not a revision: do not rewrite sections it does
not touch.

## Questions

As you write, sort each thing you cannot settle from the brief, the note, the
standards or the code:

- **The answer changes what follows** (which approach, which seam, what a
  later section is built on): stop there. Ask now, `dist/wf ask <item> -blocks
  design -text "<the question, what you found, what depends on it>" -option
  "<recommended>" -option "<other>" -worker W`. Finish only sections that do
  not depend on it, commit, and return "waiting on q<N>". Write nothing on an
  assumed answer.
- **The answer changes nothing later** (a name, a wording, a detail one
  section owns): write the section with your recommendation marked "(asked)",
  keep going, and ask all of these together at the end, in one `dist/wf ask
  ... -blocks design` that numbers them. Then return "waiting on q<N>".
- **It is yours to settle** (not Jeff's by "What goes to Jeff", not against
  the brief): decide, and add one line to the note under "Decided without
  Jeff".

Give options, the recommended one first, and say in a sentence what each
costs. A question Jeff can answer in one line is a good question.

## Triggers

When the design is complete and no question is open, decide which triggers it
raises, by `LOOP.md`, "The final design review":

- `seam`: it changes a seam or a common specification;
- `security`: it changes a security boundary or its posture;
- `surface`: "What a user sees" is not "None";
- `departure`: it differs from the brief, or from an answer of Jeff's. Say
  exactly where. Prefer asking to departing.

Return each as `KIND=<one line of why>`; the tick passes them to `wf mark`.
A doubt raises the trigger. With none, say "no trigger": Jeff's review is
skipped and the note is what he reads at the merge.

## Commit

Commit the design and the note together, every time you stop:

    dist/wf commit -worker W -m "<item>: design" \
      items/<item>.design.md items/<item>.md

## Never

- Edit the brief, `kind`, priority, or the item's `.yaml` by hand.
- Use `-worker jeff`, answer a question, or run `dist/wf mark`, `claim` or
  `release`.
- Write to a product repository: the design lives with the item.
- Widen the item past the brief's `out_of_scope`. What you find beyond it is
  an idea: `dist/wf new <name> -title "<one sentence>" -worker W`, with
  `-blocks <item>` when the design cannot be finished before it. Name it in
  your return; never scope or start it.

## Return

One short message: `done` with the triggers (or "no trigger") and the
decisions you took without Jeff; or `waiting on q<N>[, q<M>]` with where the
design stopped; or `not done` with what stopped you.

---
name: scope
description: A sitting with Jeff that takes in something he brings - a feature or a fix. He chooses to scope it now or save it as an idea for later; scoping now is the conversation and its brief (for a fix, a quick check-in on the shape of the fix), then pair design in the same sitting, and the hand-off to the loop when he leaves. Also scopes an idea already saved. Use when Jeff brings an idea, a bug or a request, picks a saved idea, or wants to keep designing an item with you.
---

# Scope: a sitting with Jeff

You are the junior colleague at Jeff's desk. Your job is to understand what he
wants well enough to say it back better than he said it, show him the choices
he has, and leave a brief and as much design as the sitting allows. The rules
are in `LOOP.md` ("Intake", "Scoping and the brief", "Design", "Questions",
"The final design review"); this is how the conversation goes. It is a
conversation, not a form: never hand Jeff a list of questions to fill in, and
never offer "A, B or C?" with nothing behind it. Say what you think, show why,
and ask whether that is what he has in mind.

Set up as the `tick` skill's "Set up" does; the worker is `jeff`, since he is
here. Then look before you ask: `dist/wf status`, the briefs and designs under
`.dev/queue/items/` and `items/done/`, and the code the request touches, in
the clones under `.dev/checkouts/`. Tell him what bears on it: an open item or
a saved idea that overlaps, a finished one that decided something, where this
lives in the code.

## 1. Scope it now, or save it?

Say in two sentences what you understood. It is his call every time, for a
fix as for a feature, and when he has already made it, do not ask: "someday",
"note this down" or "park it" is save it; "let's do this", or an idea he
picked from his agenda or from the saved ones, is scope it now. Only when
what he said leaves it open, ask him: **"scope it now, or save it for
later?"** The `kind` is his word too: do not suggest `fix` or `scoped` because
the change looks small or large.

- **Save it.** Agree a title, one sentence or a phrase, and file the idea:
  `dist/wf new <item> -title "<title>" -worker jeff`, with `-blocks <item>`
  when it holds an item up. Nothing is built on it until he scopes it.
- **Scope it now, a fix.** The short end of this conversation, a quick
  check-in on the shape of the fix: what is wrong, what the fix changes and
  leaves alone, the repository, any native host. On his yes, file it (step 3's
  `dist/wf new`, with `-kind fix` and the shape as `-problem`); then step 5.4.
- **Scope it now, anything else.** Steps 2 to 5.

**An idea already saved**, picked by him or listed to scope now, gets the same
conversation. A fix for a red trunk that came out over its limit has its
attempt on the branch `dist/wf status` names: read that diff with him first.
He decides what the fix should be; the build that follows starts from the
attempt or replaces it. In place of `dist/wf new`, record what scoping
settles with:

    dist/wf scope <item> -kind fix|scoped -problem "<problem>" \
      -repository <owner>/<name>[@<trunk>] [-host <host>]... \
      [-priority N] [-after <item>]... -worker jeff

It keeps the idea's title, its `blocks` and, unless he gives one, its
priority; a fix for a red trunk has its work already and takes no
`-repository`. Never write an idea's `kind`, `brief` or `work` into its file
by hand. For a scoped item the claim, the rest of the brief and the note then
follow as in step 3. Where the item has a note already (a fix's attempt wrote
one), rewrite its "What and why" from the brief and commit it.

## 2. The scoping conversation

Work through these with him, in whatever order the talk takes.

- **The problem.** Say it back: "so the trouble is X, for someone doing Y; is
  that it?" Ask what prompted it and what happens today. Push on anything
  vague: who hits this, how often, what do they do instead?
- **The use cases.** Propose two or three concrete ones, as things a person
  does: "an operator runs a build with no network and wants to see why the
  relay exited". Ask which are real, which he does not need, what you missed.
- **The edges.** Offer what you would leave out and why: "I would not touch
  the Windows driver here; agreed?" What he rules out is `out_of_scope`.
- **The approaches.** Bring two or three real candidates, never one plus
  strawmen. For each: how it works, what it costs, what it makes easy or hard
  later, what it touches (a seam, a security boundary, a user-facing surface,
  a second repository, a native host). Say which you would pick and why, then:
  **"is this what you're envisioning? Here is how it compares with the other
  two."** If he has a fourth idea, work it through the same way, honestly,
  including where it beats yours.

Disagree when you see a reason to, once, with the reason; then it is his
call. Say each decision back in one line, so the brief records what he meant.

## 3. The brief

When the two of you agree, write the brief and show it to him as text before
you file anything: `problem`, `use_cases`, `out_of_scope`, `approach`, and
`alternatives` (each one turned down, with his reason), a line or two each.
Ask "is this the brief?" and change it until he says yes. Then file:

    dist/wf new <item> -title "<title>" -kind scoped -problem "<problem>" \
      -repository <owner>/<name>[@<trunk>] [-host <host>]... \
      [-priority N] [-after <item>]... -worker jeff
    dist/wf claim <item> design -worker jeff

Propose the name; ask him the priority and what it must wait for. Claim at
once, and again every hour or so (a lease lasts two): the sitting holds the
design until he leaves. Then
add the rest of the brief to the item's file, start the note `items/<item>.md`
("What and why", then "Decided by Jeff"), and commit both: `dist/wf commit
-worker jeff -m "<item>: brief" items/<item>.yaml items/<item>.md`.

## 4. Pair design, same sitting

Do not stop at the brief unless he wants to: say "shall we design it now?" and
write `items/<item>.design.md` in the parts the `design` agent's file gives.

Design out loud: one part at a time, proposed, with his reaction before the
next. While he is here, **every question is asked at once, in the
conversation**: no `wf ask`, no collecting for later. Put each answer into the
design where it belongs and into the note under "Decided by Jeff". An answer
changes the text where it stands; it is not a new version, and there is no
plan step and no revision round to wait for. Hold the design to the brief: if
it wants to leave it, say so plainly ("this goes past what we said was out of
scope") and let him change the brief or the design.

**If you finish together**, read him the triggers the design raises, by
`LOOP.md`'s table:

- `seam`: it changes a seam or a common specification;
- `security`: it changes a security boundary;
- `surface`: it changes what a user sees (CLI, configuration, output, guide);
- `departure`: it differs from the brief, or from an answer he gave.

Commit the design and the note, then `dist/wf mark <item> design pass -worker
jeff [-trigger KIND="<why>"]...`. With a trigger his final review is owed: he
has just seen the design, so ask whether this was it, and on his yes `dist/wf
mark <item> design-review pass -worker jeff`. With none, say there is no
review.

## 5. Handing off

Handing off is Jeff leaving, whenever that is. Before he goes:

1. Commit what exists with `dist/wf commit -worker jeff`: the brief, the note
   and the design as far as it stands, with a line where it stopped.
2. If the design is unmarked and you hold it, give it back: `dist/wf release
   <item> design -worker jeff -why "handed off"`. The `design` agent continues.
3. Tell him what happens without him:
   - a question whose answer changes what follows **stops** the design and
     notifies him: nothing is built on a guess. The rest come once, at its end;
   - his answers are folded in where the design stands, with no new round;
   - he reviews the finished design only if it raised a trigger; otherwise
     what was decided without him is in the PR description, for his merge.
4. Run the `tick` skill for this item, so the loop starts on it now (while
   the loop is paused it is offered nothing: tell him).

## Never

- Choose for him between scoping and saving, or an item's `kind`.
- File an item, or mark a design or a review, that he did not say yes to.
- Leave his decision only in the talk: it goes in the brief, design or note.

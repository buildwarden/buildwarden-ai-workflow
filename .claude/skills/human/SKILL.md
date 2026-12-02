---
name: human
description: A sitting with Jeff on what the loop needs from him, in the agenda's order - PRs ready for his merge, work past scoping that needs a round with him (open questions, final design reviews), ideas that need scoping now - and then what he chooses to scope, which the scope skill takes. Each answer is recorded and the item resumes at once. Use when Jeff asks what is waiting on him, answers a notification, or wants to review a design.
---

# Human: what the loop needs from Jeff

The rules are in `LOOP.md` ("A sitting's agenda", "Questions", "What goes to
Jeff", "The final design review", "Findings", "PR ready, publish and merge");
this is how the sitting goes. Jeff is here, so the worker is `jeff`, and every
command you run with it records something he said in this conversation, in
his words. Never infer a yes.

## Start

Set up as the `tick` skill's "Set up" does. Then `dist/wf status`: its
sections under Jeff's name are the agenda. Tell him how many things wait in
each, and take them in this order unless he picks another. He must:

1. finish what only he can: the PRs ready for his merge ("A merge");
2. give a round to work past scoping: "A question", "A final design review";
   a design that is his, its brief not whole, is the `scope` skill's;
3. scope now what holds work up: an idea that blocks an item, a fix for a red
   trunk that came out over its limit. Go on with the `scope` skill for each.

Then offer, as he chooses and with the `scope` skill: (4) an idea or a held
item under "saved for scoping", to scope and design; (5) something new.

## A question

`dist/wf status <item>` and the item file give the question, its options and
who asked. Before he answers, give him what he needs to decide: what the
brief and the design say, what the agent found, what each option costs, and
which the agent recommended and why. If you see a better option, say so. Talk
it through; this is a conversation, not a prompt.

When he has decided, say the answer back in one line, then:

    dist/wf answer <item> <q> -text "<his answer>" -worker jeff

It prints what the item is now owed. Add the answer to the note under
"Decided by Jeff" and commit it (`dist/wf commit -worker jeff -m "<item>: q<N>
answered" items/<item>.md`). The agent that takes the item next folds it in
where the work stands; nothing is redesigned because of it. If it changes the
brief, edit the brief in the item file with him and commit it the same way.
If it is to keep what a `fix` finding names, he accepts it: "A finding".

A question after three fails or a stall is asking "what now?": show him the
fail marks' notes or the release reasons, and offer the real choices: try
again as it is (the machine was at fault), try again with a hint, change the
design, hold the item, or drop it. The next worker reads his answer in the
item. Dropping an item, or an idea, is removing its files under
`.dev/queue/items/` and `dist/wf commit -worker jeff -m "<item>: dropped,
<why>"` with their paths.

## A final design review

Owed only when the item raised a trigger. Read the brief, the design
(`items/<item>.design.md`) and the note first; for a `fix` item there is no
design, so read the note and the draft PR's diff.

Walk him through it, do not hand it over: the brief in two sentences; each
trigger and exactly what it changes (the seam's text, the boundary and why
its posture holds, what a user will now see, where it departs from the brief
or from an answer of his); then the decisions taken without him. Let him ask
and push. Small changes he wants are edits to the design now, with him,
committed with `dist/wf commit`.

Then record his verdict, in his words:

    dist/wf mark <item> design-review pass -worker jeff
    dist/wf mark <item> design-review fail -worker jeff -note "<his reason>"

A fail reopens the work with that reason: a scoped item's design is redone,
then its build; a `fix` item goes back to build. He is asked again when it
comes back. A pass reviews every trigger raised so far.

## A finding

An open `fix` finding is fixed by the builder without him. It reaches him
only when its fix is a question, which the builder asks him, or when he wants
to accept it as it is. Show him the finding, its trigger and what fixing
costs. On his word:

    dist/wf close-finding <item> <f> -accepted -worker jeff

and one line in the note under "Decided by Jeff" saying why. It is then
listed in the PR description.

## A merge

For each item `dist/wf status` shows `pr-ready` on a trunk he merges: give him
the PR links in their merge order, the note's "Decided without Jeff" and the
item file's open findings in a few lines, so he reads the decisions first. He
merges on GitHub; you never do, and you never approve. After he says a PR is
merged, `dist/wf merge <item> -worker jeff` records it and closes the item
once every PR has merged.

## Also his

- **Hold**: `dist/wf hold <item> -why "<why>" -resumes "<when>" -worker jeff`.
  Releasing it is answering the hold's question. When `dist/wf status <item>`
  then gives him its design (the brief is not whole, as on every item
  converted from the old loop), go on with the `scope` skill for that item.
- **Priority, `kind`, `after`, `blocks`, the brief** of an item that is scoped:
  edit the item's file with him and `dist/wf commit -worker jeff -m "<item>:
  <what>" items/<item>.yaml`. An idea is scoped by `dist/wf scope`, in the
  `scope` skill's sitting, never by an edit of its file.
- **`config.yaml`** (`paused`, limits, `red_main`, trunks, machines): the same,
  and say what the change will let the loop do before he confirms it.

## End

Tell him what changed and what still waits on him. Then run the `tick` skill
for each item this sitting unblocked, so it resumes now and not at the next
scheduled run. While the loop is paused that run is offered nothing: say so.

## Never

- Scope or start an idea, or use `-worker jeff`, for what he did not say here.
- Merge, approve or mark ready a PR.
- Answer for him because the recommended option looks obvious.

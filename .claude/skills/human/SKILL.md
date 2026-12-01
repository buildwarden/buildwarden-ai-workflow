---
name: human
description: A sitting with Jeff on what the loop needs from him - open questions, final design reviews, findings only he can accept, holds, priorities, and PRs ready for his merge. Each answer is recorded and the item resumes at once. Use when Jeff asks what is waiting on him, answers a notification, or wants to review a design.
---

# Human: what the loop needs from Jeff

The rules are in `LOOP.md` ("Questions", "What goes to Jeff", "The final
design review", "Findings", "PR ready, publish and merge"); this is how the
sitting goes. Jeff is here, so the worker is `jeff`, and every command you run
with it records something he said in this conversation, in his words. Never
infer a yes.

A new idea, a bug or more design on an item is the `scope` skill's sitting.

## Start

Set up as the `tick` skill's "Set up" does. Then `dist/wf status`: its list
under Jeff's name is the agenda. Tell him how many things wait and of what
kind, and take them in this order unless he picks another: questions that
stop an item, design reviews, findings, merges, then anything else.

## A question

`dist/wf status <item>` and the item file give the question, its options and
who asked. Before he answers, give him what he needs to decide: what the
brief and the design say, what the agent found, what each option costs, and
which one the agent recommended and why. If you see a better option than the
ones offered, say so. Talk it through; this is a conversation, not a prompt.

When he has decided, say the answer back in one line, then:

    dist/wf answer <item> <q> -text "<his answer>" -worker jeff

It prints what the item is now owed. Add the answer to the note under
"Decided by Jeff" and commit it (`dist/wf commit -worker jeff -m "<item>: q<N>
answered" items/<item>.md`). The answer is folded in where the work stands by
the agent that takes the item next; nothing is redesigned because of it. If
his answer changes the brief, edit the brief in the item file with him and
commit it the same way.

A question after three fails or a stall is asking "what now?": show him the
fail marks' notes or the release reasons, and offer the real choices: try
again with a hint, change the design, hold the item, or drop it.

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

A fail sends the item back to design with that reason. A pass reviews every
trigger raised so far.

## A finding

An open `fix` finding is fixed by the builder without him. It reaches him
only when its fix is a question, or when he wants to accept it as it is. Show
him the finding, its trigger and what fixing costs. On his word:

    dist/wf close-finding <item> <f> -accepted -worker jeff

and one line in the note under "Decided by Jeff" saying why. It is then
listed in the PR description.

## A merge

For each item `dist/wf status` shows `pr-ready` on a trunk he merges: give him
the PR links in their merge order and the note's "Decided without Jeff" and
"Findings" in a few lines, so he reads the decisions before the diff. He
merges on GitHub; you never do, and you never approve. After he says a PR is
merged, `dist/wf merge <item> -worker jeff` records it and closes the item
once every PR has merged.

## Also his

- **Hold**: `dist/wf hold <item> -why "<why>" -resumes "<when>" -worker jeff`.
  Releasing it is answering the hold's question.
- **Priority, `kind`, `after`, the brief**: edit `items/<item>.yaml` with him
  and `dist/wf commit -worker jeff -m "<item>: <what>" items/<item>.yaml`.
- **`config.yaml`** (`paused`, limits, trunks, machines): the same, and say
  what the change will let the loop do before he confirms it.

## End

Tell him what changed and what still waits on him. Then run the `tick` skill
for each item this sitting unblocked, so it resumes now and not at the next
scheduled run.

## Never

- Use `-worker jeff` for anything he did not say in this sitting.
- Merge, approve or mark ready a PR.
- Answer for him because the recommended option looks obvious.

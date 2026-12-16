# Smart queue

[Español](cola-inteligente.md) · [English](cola-inteligente.en.md)

Organize first, execute after. Chase's queue is not only "smallest
to largest": some large tasks block smaller ones until they are
done. Like on a farm: the coffee cannot be shipped before the
processing shed is ready; but a small job that waits on nobody gets
done at once and banks the progress.

## The rule, in order

Among tasks ready to run (dependencies completed):

1. **Urgent first.**
2. **A ready paused task resumes** before new work opens.
3. **Whatever unlocks 2 or more tasks goes first**, even if large.
4. **Easy first:** size S, then M, then L.
5. Whatever unlocks more goes first.
6. FIFO on ties (first arrived, first served).

If a large task unlocks only one task, the loose easy one goes
first: a sure advance is not held back for a one-link chain.

## What never happens

- A task is **never claimed** unless its dependencies are truly
  completed.
- **Blocked work does not stop the rest**: it is declared with its
  reason ("waits on M-…", "M-… is blocked", "not in the queue")
  and the rest of the plan keeps moving.
- **Circular dependencies are rejected** when registering or
  adjusting, with the cycle named.
- The plan always states **why** each task sits where it sits.
  No mysterious ordering.

## How to ask

- "plan de la cola", "cola inteligente" or "organiza la cola":
  full order with the reason for each place and what is waiting.
- "siguiente misión" or "qué sigue": the best task that can run
  right now, with its reason.
- All local and deterministic: **0 tokens**, no model, no network.

## Example

Finishing Chase (L) unlocks videos, podcasts and articles (S).
The smart queue puts finishing Chase first, even though it is the
large one, then the three small ones in arrival order. A loose
easy task that waits on nobody only goes between the large task
and its children if it does not delay the unlock; if the large
task unlocked only one, the easy one would go first.

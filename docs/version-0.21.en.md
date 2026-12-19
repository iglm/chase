# Chase 0.21 — More work for the model: the thread no longer hijacks a new question

Author: Lucas Mateo Tabares Franco · MIT License

## The failure

Lucas evidenced it on 2026-12-19: after an adult conversation
answered well by the model, he asked twice how many exercises
Baldor's algebra book has, and Chase answered with local rules
and no model, reciting the previous thread, even recursively,
without ever answering the question.

The root cause was order plus trigger: thread recall ran before
the model, captured any question starting with "how many", and a
single common word shared with the previous turn was enough to
hijack a brand-new factual question. Repeating the question fed
the recitation back into the thread, so the next answer recited
the failure itself.

## The fix and the audit

Under Lucas's order to give the model more work, everything that
interpreted intent, topic, thread, memory, search, or the answer
before the model was audited and demoted to no-model fallback or
to a model-invokable tool:

- Thread recall only runs as no-model fallback and only on an
  explicit question about the conversation or a clear reference
  such as "that, but shorter"; a new factual question is never a
  follow-up for starting with a question word or sharing common
  words, and a repeated question is never recited back.
- The numbered-list commander, local owner identity, local
  impossibility replies, the fluid brain that classified class,
  topic, and hints and replaced the summary, local rewriting of
  long requests, chat classification that hid the tool catalog,
  local reference expansion, and the visible shadow-rules footer
  no longer interpret before the model.
- The fast path is now only a closed exact whitelist: explicit
  closed-grammar commands, pure arithmetic, bare DOI, real ISO
  date, exact conversion, and exact greetings, status, or time.
  Notes, agenda, search, memory, diagnostics, capability,
  identity, and worded calculation no longer hijack the turn:
  the model receives them and invokes the hands, with notes and
  delegations added to the invokable catalog.
- Protective rules stay intact: secrets, fabricated evidence,
  consequential danger, and permissions.
- The message reaches the model verbatim, with no vocative
  stripping or rewriting; the compact catalog always travels and
  the model decides by its own criterion whether to converse,
  search, use memory, or invoke another tool. Without a model,
  the declared local fallback still answers.

## Measurement

Permanent 30-turn battery with adult conversation, topic change
to Baldor with typo and repetition, real references, thread
question, common factual question, notes, search, memory,
agenda, diagnostics, capability, irony, ambiguity, negation,
identity, impossibility, numbered list, worded calculation,
exact whitelist, and safety:

- Before (0.20): 14 of 30 turns reached the model, 47%;
  16 calls and about 1,920 approximate input tokens;
  max prompt 5,841 characters.
- After (0.21): 24 of 30 turns reach the model, 80%;
  24 calls and about 2,880 approximate input tokens;
  max prompt 8,781 runes.

Spend rises because the model finally thinks the turns the rules
used to hijack, but context did not inflate: the max prompt
shrank. The 6 turns that remain local are exactly the exact
whitelist and safety.

## Structural invariant

Every new question, follow-up, or topic change in natural language
goes to the model first. Local code only protects, executes tools
chosen by the model or exact formal commands, and accelerates a
formal-syntax allowlist with no side effects or intent guessing.
Memory, summaries, cache, and local matches are context evidence,
never the answer. Each reply declares its origin, the quality gate
blocks unrequested recitation or memory-origin answers and reroutes
once to the model, and model failure is declared degraded mode
without memory substitution. Per-turn traces record route, reason,
explicit recall, model call, provenance-bearing context, origin,
and prompt hash. Summaries are never summarized: they are extracted
from original turns with source IDs.

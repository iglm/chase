# Chase 0.21.1 — "yes" runs your goal

[Español](version-0.21.1.md) · [English](version-0.21.1.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

- **Fixed the "dumb Chase" bug:** you created a goal with
  `/goal`, Chase planned it, you said "si" (yes)… and it replied
  with the generic greeting. The short affirmation fell into the
  noise router and nothing connected it to the active goal.
- **Now "yes" executes:** "sí", "dale", "hazlo" or "ejecuta la
  meta" run the planned goal without repeating the request. Web
  searches return the cited listing at 0 model tokens, fixing
  common typos ("githun" → GitHub). Anything else enters the
  normal pipeline (local tools first).
- **Honest steps:** steps are only marked and the goal only
  completed when it really succeeded; on failure the goal stays
  active and says so.
- With no active goal, "sí" asks "yes to what?".
- Regression test with the exact reported case.

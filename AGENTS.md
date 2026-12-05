# Working agreements

## Development methodology

This project is developed using iterative and incremental development. This applies to the code and to how documentation is written and changed.

- The system grows in small, working increments. The first increment is a minimal end-to-end implementation (a walking skeleton); every later increment adds one capability on top of a working base.
- Each increment is a vertical slice through all layers (HTTP handler and templates, application logic, persistence), not a horizontal layer built in isolation.
- Every increment ends in a working state with passing tests, ready for the user to commit. Requirements in the spec are the destination, not the scope of the current step: do not implement features beyond the current increment, even if the spec describes them.

## Think before you build

- Before writing code, state in 2-4 sentences what the actual problem is and what the smallest change is that would solve it. If you cannot name the root cause, keep investigating; do not patch symptoms. Reproduce the problem first, and fix the cause, not the crash: a guard that only hides the failure is not a fix.
- Look for an existing mechanism first: a function, config option, library feature, or pattern already in this repo. Search the codebase before adding anything new. Reuse beats new code.
- Ask once whether a simpler approach exists (deleting code, changing a default, using what the platform already provides). Prefer the solution with fewer moving parts. "Smallest change" means smallest inside the correct package, never a shortcut into whichever file is already open.
- If there are two or more reasonable approaches with real trade-offs, name them briefly and pick one with a reason.
- If the task is ambiguous in a way that changes the design, ask one concrete question instead of guessing and building a large wrong thing.
- If the user asks for a complex solution or a new dependency when a simpler platform alternative exists, push back once and suggest the platform approach. If the user confirms their choice, proceed.

## TDD in two stages

TDD is required for all backend work. Browser-side work (markup, styling, htmx attributes, Alpine.js behavior) is exempt from test-first, but still needs tests (see "What tests verify"). Handler behavior, including which fragment or status it returns, is backend work. Every behavior goes through `red → green → refactor`, split across two stages:

1. **Red, then review.** Write a test for the agreed behavior and run it against the current implementation. Confirm that the failure demonstrates the missing behavior or bug; a compilation or environment failure alone is insufficient. If the test needs a type or function that does not exist yet, add only the empty declaration required to compile. Report **"Test ready for review"**, the test command, and the observed failure. Stop before implementing the behavior. The user reruns and reviews the test, then explicitly asks for implementation.
2. **Green, then refactor.** After the user asks for implementation, make the smallest change in the correct package that passes the reviewed test. Run it, refactor within scope, and run the relevant regression checks. If the expected behavior changes, return to the red stage with a revised test.

Honor a direct request to skip execution. Report that the test is written and its failure remains unverified. If a meaningful test is impractical, explain why and identify the verification that is feasible.

## What tests verify

- Behavioral tests exercise the supported entry point and assert observable outcomes: status, headers, returned HTML, state change, persisted effect, or audit event. Cover relevant denial, rollback, replay, and concurrency cases.
- Grading tests exercise the public API of `practice` with table-driven cases: correct, partially correct, and wrong answers, plus tolerance boundaries where a tolerance exists.
- HTML assertions target meaning (fields, values, messages, targets of htmx requests), not whitespace or full-page snapshots.
- Tests for browser behavior exercise user actions, visible feedback, or HTTP requests. If the repo has no browser test tool, report what was checked manually and what remains unverified; ask before adding one.
- Architecture tests enforce import rules between modules.
- Behavior-preserving refactors reuse existing regression coverage. Add a test only when it protects a specific case the existing suite misses.

## Test organization

- Name test files and functions by behavior or feature. Split by security boundary, domain flow, and external stub when a file mixes them.
- Write separate tests when setup or assertions differ.
- Tests must not depend on each other or on execution order. Each test sets up and cleans up its own data.
- Test names describe the behavior and the expected outcome, not the function being called.

## Design principles

- Keep functions small and cohesive. Separate HTTP mapping, business rules, and persistence. Keep the steps of one use case together.
- A handler parses the request, calls application logic, and renders the result. It contains no business rules or SQL.
- Application logic knows nothing about HTTP, templ, or htmx.
- A templ component only presents the data it receives. It does not query, grade, or authorize.
- Define interfaces in the consuming package, keep them small, and introduce them only when there is a real need to substitute an implementation. Accept interfaces, return concrete types. Pass dependencies through constructors; no mutable package-level state.
- Every implementation honors the contract its callers rely on (inputs, guarantees, errors, side effects).
- Start a goroutine only with a clear owner and a way to stop it.

## Frontend

- The server is the source of truth.
- Choose in this order: plain HTML and CSS (links, forms, native elements), then htmx when a fragment needs to come from the server, then Alpine.js for state that is purely local to the browser.
- Business rules, grading, and answer keys stay on the server. Never send an answer key to the browser before the rules allow the learner to see it.
- Validation errors return a rendered form that keeps the entered values. Check that htmx actually swaps the status code you return.

## Security

- Enforce authorization on the server for every request that reads or changes private data.
- Protect state-changing requests against CSRF, preferably with the standard library mechanism if the Go version in `go.mod` provides it.
- Do not log passwords, tokens, user real names or any other personal data.

## Use the platform before adding anything

Resolve every need by walking this ladder top to bottom and stop at the first step that works without contortions:

1. The Go standard library and native browser features.
2. The features of `templ`, `htmx`, and Alpine.js.
3. A dependency already declared in `go.mod` or vendored with the static files.
4. If existing options are insufficient, compare a small custom solution with a focused dependency,
   accounting for maintenance, integration, and verification. Name the proposed dependency (including Go modules, htmx extensions, Alpine plugins, and Node tooling)
   and what it adds or replaces, and ask before adding it unless the user already requested it.

Rules that follow from this:

- Do not add a web framework, ORM, or utility library for things the standard library does well.
- Check versions in `go.mod` and in the vendored or referenced frontend files before writing code, and consult documentation for those exact versions.
  Do not rely on memory: APIs change between releases.
- Do not use deprecated patterns. Match what the repo already uses.
- Do not wrap a library feature in a custom abstraction just to hide it.

## Keep the footprint small

- Create standalone summaries, extra notes, or demo scripts only when requested.
- Keep the diff focused on the task. Report unrelated findings separately instead of fixing them.
- Scratch work (experiments, debug scripts) goes to a temp location and is deleted before you finish.
- Do not add defensive code (extra nil checks, fallbacks) for cases that cannot happen given the surrounding code.

## Finish cleanly

- Run the checks relevant to the current stage and the affected code before declaring work done.
  Report what ran, the result, and any checks skipped at the user's direction or blocked by the environment.
  For documentation-only changes, review the diff and verify new or changed references.
- Review your own diff: does any package mix responsibilities, does any function mix levels of abstraction,
  and can any new function be replaced by an existing one? Fix issues introduced by the current diff.
- The final message is for a reader who wants to understand the change, so make it detailed and explanatory:
  what the problem was, what you changed and why this approach, how the new code works
  (the flow from handler to persistence and back to the template, and the key packages and types involved),
  and anything you deliberately left alone. Explain; do not just list files.

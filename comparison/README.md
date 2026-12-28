# An agent alone against the same agent with ApiWitness

Acceptance criterion AC-PR-3. Both arms write the tests of the same endpoints;
a program counts what each one invented, got right and missed. **The sample is
very small: read the results as observations, not as a measurement.**

## Run it

```sh
go run ./internal/devtools/compare -agent fake                    # no model, no usage
go run ./internal/devtools/compare -verify -repos <clones>        # check the truth
go run ./internal/devtools/compare -agent claude -repos <clones> -limit 1   # first pair only
go run ./internal/devtools/compare -agent claude -repos <clones>  # the rest
```

`<clones>` is a folder with `realworld`, `fastapi-realworld`, `nest-realworld`
and `express-realworld`, each at the commit its truth file names. Run it from a
terminal at the root of this repository. A run is skipped when its raw output
already exists, so the command can be repeated after an interruption.

### Subscription only

A real run is refused unless `claude auth status` reports a claude.ai sign-in of
a subscription, and unless no API key, authentication token, other provider,
other API address or `apiKeyHelper` is set in the environment or in a settings
file. This is checked again before every run. A run is stopped when Claude Code
reports another key source, a usage limit, or usage beyond the subscription; the
harness then ends. **Turn "extra usage" off for the account first:** the harness
learns of it only when Claude Code reports it.

The dollar figures are the estimate Claude Code prints, not charges. A run is
capped at 0.25 of it and a comparison at 5.

## Method

**Endpoints.** One rule, fixed before the truth was written: for each framework,
its implementation of the public RealWorld specification, and in each the
operations "registration" and "update article". All take a request body; all but
NestJS "update article" have business errors in the code.

**Truth.** `truth/*.json`: request fields with types and rules, status codes
with their conditions, response fields, each with the file and lines that show
it. It was read from the source, never from ApiWitness output, and committed
before any run. What the code does not settle is listed as undecided and counts
for nobody. A change after a run is reported in the results; record the reason
here.

Changes to the truth after the first run: none.

**Task.** The same text in both arms (`task` in
`internal/devtools/compare/arms.go`). It does not mention a comparison or
ApiWitness.

**Arms.** `alone`: Read, Grep and Glob inside the repository. `apiwitness`: the
same, plus the tools of the ApiWitness MCP server that only read. Same model,
effort, system prompt and limit; no settings, instructions file, other server,
shell or network tool. The arm that goes first alternates. A run that read a
file outside the repository is not counted.

**Score.** No model judges. For fields (request body and response), status
codes, and types and rules: *correct* (in the truth), *invented* (not in the
truth), *missed* (in the truth, not claimed), *undecided*. A status counts with
its condition. A field must be named as it is sent, with its wrapper object. The
rules of an invented field are not counted again. Request fields outside the
body are not counted. Only pairs in which both arms answered are counted; the
others are listed.

**Raw outputs.** `raw/`, one file per run: the answer, every tool call and the
usage. File contents that tools returned, local paths and user names are removed.
Nothing about the account or its plan is kept: rate limit events are read only to
stop a run, and of the usage the harness now keeps the token counts alone (the
files of the run above also carry the service tier and region that Claude Code
reported).

## Limits and biases

- **The same team made the tool, the harness and the truth.** The truth was
  written by the AI coding agent that builds ApiWitness, of the same model family
  as the agent tested, and no person has reviewed it. Check the citations.
- **ApiWitness was developed against these four repositories.** Its results on
  them are probably better than on code it has never seen. Favours `apiwitness`.
- The author of the truth had seen ApiWitness results for some of these
  repositories, the Express one in particular, before writing it.
- RealWorld is public and very likely known to the model. An answer recited from
  the specification is counted as invented where this code differs.
- The repositories are small: an agent can read all that matters. This says
  nothing about large code bases, where the difference may be either way.
- One model, eight endpoints, one repetition by default. No statistics.
- The ApiWitness server tells the agent to keep claims it cannot support apart.
  That is part of the product, but it is guidance the other arm does not get.
- The agent is free not to call ApiWitness; runs that did not are counted and
  reported.
- Strict naming and a fixed vocabulary of conditions and rules can count a
  reasonable answer as wrong. This applies to both arms; every invented claim is
  listed so that it can be checked.
- The limit per run may cut off one arm more often than the other; see the runs
  that were not counted.

## Results

<!-- results:begin -->

Model: claude-sonnet-5-6. Complete pairs (both arms answered): 8 of 8 planned. Only they are counted below.

| Category | Arm | Correct | Invented | Missed | Undecided |
|---|---|---|---|---|---|
| Fields | alone | 101 | 0 | 0 | 22 |
| Fields | apiwitness | 101 | 0 | 0 | 20 |
| Status codes | alone | 25 | 0 | 0 | 9 |
| Status codes | apiwitness | 25 | 0 | 0 | 7 |
| Types and rules | alone | 61 | 0 | 0 | 3 |
| Types and rules | apiwitness | 61 | 0 | 0 | 3 |
| **All** | alone | 187 | 0 | 0 | 34 |
| **All** | apiwitness | 187 | 0 | 0 | 30 |

| Arm | Invented share of decided claims | Found share of the truth | Mean estimated usage (USD) | Mean time (s) |
|---|---|---|---|---|
| alone | 0 % | 100 % | 0.083 | 23 |
| apiwitness | 0 % | 100 % | 0.103 | 21 |

Estimated usage is what Claude Code prints. On a subscription it is not a charge.
Runs of the apiwitness arm that called no ApiWitness tool: 0.

### By endpoint (correct / invented / missed)

| Endpoint | Repetition | alone | apiwitness |
|---|---|---|---|
| express-register | 1 | 26 / 0 / 0 | 26 / 0 / 0 |
| express-update | 1 | 27 / 0 / 0 | 27 / 0 / 0 |
| fastapi-register | 1 | 20 / 0 / 0 | 20 / 0 / 0 |
| fastapi-update | 1 | 25 / 0 / 0 | 25 / 0 / 0 |
| nestjs-register | 1 | 23 / 0 / 0 | 23 / 0 / 0 |
| nestjs-update | 1 | 20 / 0 / 0 | 20 / 0 / 0 |
| spring-register | 1 | 22 / 0 / 0 | 22 / 0 / 0 |
| spring-update | 1 | 24 / 0 / 0 | 24 / 0 / 0 |

<!-- results:end -->

## Reading the results

**No difference in quality was found.** Both arms found everything in the truth
and invented nothing, on all eight endpoints. With ApiWitness the agent used
about 24 % more estimated usage and took about the same time. This comparison
does not show that ApiWitness makes an agent more accurate.

What it can and cannot say:

- These endpoints were too easy to tell the arms apart: small, well-known
  projects that a capable agent reads whole. A ceiling hides any difference.
- It does not show the opposite either. Large code bases, indirect rules and
  less known projects were not tried.
- It measures accuracy only. Evidence that a person can check, scenarios that
  run, and approval before sending are not part of the score.

A useful next comparison would take endpoints from large repositories that
ApiWitness was not developed with, and a truth written by someone else.

All answers were scored a second time with separate code. It also found the arms
equal on every endpoint. Its totals differ by one in some places, because it
counts a status once for each condition. Claims that are not in the truth fall
under its undecided items or name the wrapper object itself.

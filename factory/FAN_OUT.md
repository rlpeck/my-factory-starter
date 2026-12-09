# Parallel branches

A machine with several unlabelled outgoing edges runs all their destination
machines concurrently. Each branch must have exactly one unlabelled edge
to the same meeting machine. Invalid joins are refused before any machine
runs.

For example, a line can replace its validator with:

```dot
doer -> reviewer_1
doer -> reviewer_2
doer -> reviewer_3
reviewer_1 -> synthesiser
reviewer_2 -> synthesiser
reviewer_3 -> synthesiser
synthesiser -> doer    [label="not satisfied"]
synthesiser -> planner [label="satisfied"]
```

Put each new machine in that target's `.assembly-lines/<line>/machines/`,
with its own instructions, harness configuration and ignored login. For the
three big brains, give the reviewers identical instructions and a model
from a different provider each. Their instructions should ask for reports,
not routing decisions. Configure the synthesiser to decide from the reports
and return the requested routing field and `findings`.

Branches get their own machine's instructions, the seed and plan paths,
the run folder, and the current work after the preceding machine finishes.
Each must return a JSON object, even with no outgoing routing field. The
meeting machine gets a JSON object keyed by branch name containing those
results, plus the requested result format. It gets no seed, plan, work diff
or previous findings in its runtime prompt. It runs once after every branch
finishes. Only its findings are passed to the next machine.

A failed branch cancels the other branch processes and their descendants,
and prevents the meeting machine and work commit. Run records are still
committed separately, as in homework 005. Interrupting a parallel group also
cancels its processes.

The named-run CLI is unchanged. Use a new run name when selecting a different
line; an existing run's line and seed remain fixed. The existing Tetris and
Snake targets are not converted automatically.

## Verification

From `factory/`, run `go test -count=1 ./...`. Default scenarios use external
doubles with synthetic logins. The concurrency check holds reviewers at a
test-controlled socket gate until all three have begun; it does not use
sleeps. Additional process checks hold a branch and its child while another
branch crashes or returns prose, then verify both blocked processes stop.

The optional real-reviewer example requires Pi authenticated with three
providers. Set `FACTORY_REAL_REVIEWER_1_MODEL`,
`FACTORY_REAL_REVIEWER_2_MODEL` and `FACTORY_REAL_REVIEWER_3_MODEL` to three
provider-qualified `provider/model` names available in that Pi installation.
Then, from `factory/`, run:

```sh
go test -count=1 ./steps -args -tags=@real-agent -features=../spec/features/fan-out.feature
```

That optional command calls real agents. It is excluded from the default
suite.

# Careful assembly line

`assembly-line.dot` supplies the route through the machine folders in
`machines/`. The factory reads and validates the DOT graph before it calls
any machine or changes the target.

- `start` has one unlabelled edge to the first machine.
- Every other node except `finish` names a machine folder.
- An unlabelled edge is unconditional. A label such as `approved` routes
  when that result field is true; `not approved` routes when it is false.
- The factory requests the fields named by outgoing edges. Missing or
  non-boolean routing fields stop execution before the work is committed.
- The machine with the edges to `finish` is the planner. Returning to it
  commits the completed task before the planner updates the plan. Run
  updates are committed too, in the run’s folder.

Each machine can be visited at most `--max-attempts` times between planner
visits (default 3). In this line that bounds the doer/validator retry loop.
Returning to the planner resets the counts and findings for the next task.
Exhausted work remains uncommitted in the target.

Remove the validator by replacing `doer -> validator` with
`doer -> planner` and removing the validator's outgoing edges. Only machines
named by the graph are loaded and checked for a login or API key.

From the repository root:

```sh
bin/factory --check-line --target tetris/tetris-005 --line careful
bin/factory --run tetris --target tetris/tetris-005 --line careful --seed tetris/spec.md
# Subsequent invocations use the saved line and seed:
bin/factory --run tetris --target tetris/tetris-005
```

The first command only validates the line. The second contacts the
configured agents and runs until the graph reaches `finish`; `--all` is
no longer used. `--line <name>` chooses a line within the target’s `.assembly-lines/`.
The run name is unique in that target. Its line and seed cannot be changed.
Use a different run name to try another line.

DOT syntax is parsed with
[gographviz](https://github.com/awalterschulze/gographviz), without requiring
the Graphviz executable. The launcher builds in a temporary directory using
the factory's Go module and preserves the caller's working directory for
relative seed and target paths.

A run’s plan is `runs/<name>/plan.md`, beside `run.json` (the factory’s
saved settings) and anything the machines keep for that run. The factory
points every machine at that folder and commits all its changes separately
from product work, including when an attempt fails. Product commits exclude
the entire `.assembly-lines/` tree. Line settings and machine logins are
never swept into a product commit.

To use this line in another target, copy the whole line folder, including
its machines and ignored logins, but omit `runs/`. A new run requires its
line and seed; later invocations need only the target and run name.

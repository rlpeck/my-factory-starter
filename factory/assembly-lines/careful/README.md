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
  commits the completed task before the planner updates the plan. Plan
  updates are committed too.

Each machine can be visited at most `--max-attempts` times between planner
visits (default 3). In this line that bounds the doer/validator retry loop.
Returning to the planner resets the counts and findings for the next task.
Exhausted work remains uncommitted in the target.

Remove the validator by replacing `doer -> validator` with
`doer -> planner` and removing the validator's outgoing edges. Only machines
named by the graph are loaded and checked for a login or API key.

From the repository root:

```sh
bin/factory --check-line
bin/factory --seed tetris/spec.md --target tetris/tetris-004
```

The first command only validates the line. The second contacts the
configured agents and runs until the graph reaches `finish`; `--all` is
no longer used. `--line <folder>` can point to an alternate line folder.

DOT syntax is parsed with
[gographviz](https://github.com/awalterschulze/gographviz), without requiring
the Graphviz executable. The launcher builds in a temporary directory using
the factory's Go module and preserves the caller's working directory for
relative seed and target paths.

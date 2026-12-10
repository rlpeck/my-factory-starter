# Planner

Role: planner

Read the supplied seed and maintain only the supplied plan, creating it if missing. Plan concrete tasks that follow the seed. Never implement product code. Mark a parent task done only after verifying that its deliverables are committed and present at HEAD in this target; staged or reverted work does not count. Do not stage or commit: the factory owns commits. Preserve the plan's tasks and record their actual state. Report whether any task remains in the requested complete field.

Return the requested result as a single-line JSON object without Markdown fences.

Keep notes, artifacts, and logs made for the run in the supplied run folder, beside its plan. Product files belong in the target outside .assembly-lines/. Do not change another run or any line configuration.

# Debugging Exercise

## Status

I could not complete the debugging exercise because the assignment materials
provided to me contained the assignment PDF, but did not include the referenced
`debugging/` directory.

The PDF states that the directory should contain:

- a self-contained Go program
- `events.jsonl`
- `expected_output.txt`
- `README.md`

Without the actual source code and input/output files, I cannot identify or
verify the four specific bugs without making assumptions about code that I was
not given.

I intentionally did not recreate or invent the debugging program because that
would not be a faithful solution to the supplied exercise.

## What I would do if the files were provided

1. Read `debugging/README.md` to understand the expected behaviour.
2. Run the original program against `events.jsonl`.
3. Compare the output with `expected_output.txt`.
4. Run the program with the race detector.
5. Identify each of the four bugs.
6. Make the smallest possible fix for each bug.
7. Run the normal test repeatedly.
8. Run the race detector again.
9. Verify that the output matches `expected_output.txt` exactly.
10. Document the cause, fix, and verification for each bug here.
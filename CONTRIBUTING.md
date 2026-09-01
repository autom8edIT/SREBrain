# Contributing

SREBrain treats verification as part of the feature.

Pull requests must:

- describe the failure or capability being addressed;
- keep platform-specific behavior behind the backend interface;
- include deterministic tests;
- preserve fixed command definitions and avoid shell construction;
- document failure behavior;
- update the README support matrix when capability changes.

A new mutating action additionally requires an allowlist entry, typed plan,
postcondition verifier, rollback implementation, and failure-path fixtures.
Apply-only changes are not eligible for merge.

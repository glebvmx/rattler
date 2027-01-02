# Security and trust boundaries

This research toolchain has known limitations. Treat source files, build rules, proof caches and generated inputs as trusted only after review. Do not execute code from external pull requests on privileged or persistent runners. Keep credentials out of checkouts, logs, snapshots, artifacts and test environments.

For a suspected vulnerability, check the [repository security page](https://github.com/glebvmx/rattler/security) for private reporting. If private reporting is unavailable, contact the maintainer privately before disclosing sensitive details. Avoid publishing exploit material or personal data in a public issue. Include the affected commit, environment, observed outcome and a minimal safe example where possible.

Report a false proof acceptance, unexplained change in the trusted computing base or mismatched artifact hash as a release blocker. Preserve the affected bytes and verification records. Never replace an expected digest to make a verification failure disappear.

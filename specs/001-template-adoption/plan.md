# Adoption plan

Compare repository ID, refs and release asset IDs before and after transfer.
Use a branch off the unchanged main commit for the Go module move and
contributor tooling. Adapt the pinned template recorded in
[third-party notices](../../THIRD_PARTY_NOTICES.md). Run native CI and
[environment checks](../../docs/verification.md) before review.
Reverting the branch changes leaves GitHub ownership and existing tags intact.

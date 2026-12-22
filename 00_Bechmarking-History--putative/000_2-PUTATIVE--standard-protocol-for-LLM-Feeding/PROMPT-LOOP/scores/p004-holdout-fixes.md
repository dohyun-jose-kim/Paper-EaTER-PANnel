# p004-holdout: verified critical issues and gate failures

- [codex/biorxiv33] protocol · 01. Bibliographic Metadata · x1: The source identifies bioRxiv as a preprint platform and supplies no journal name. Assigning bioRxiv to the journal field violates the requirement to use null for unavailable metadata. | FIX: Set journal to null when the PDF identifies only a preprint server and gives no journal name.

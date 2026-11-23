# Dependency Graph

> Living document. Shows which component calls which.

Last updated: 0000008-repo-catalogue

```mermaid
flowchart LR
    cli --> repos
```

The `cli` component calls `repos`. The `repos` component calls no other component. Neither calls a network service.

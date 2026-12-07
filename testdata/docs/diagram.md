# A diagram

How a document gets from an agent on forge to the window on the Mac:

```mermaid
flowchart LR
  subgraph forge[forge]
    A[Agent writes docs/plan.md] --> B{Changed?}
  end
  subgraph mac[Viswa's Mac]
    C[glow pager] --> D[Ghostty window]
  end
  B -->|yes| C
  B -->|no| A
  D -->|click a link| E((partner://show))
```

Press `m` in the pager to see the diagram's source instead, and `m` again to
get the drawing back.

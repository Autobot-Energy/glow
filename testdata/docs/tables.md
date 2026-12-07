# Tables

## Short columns stay on one line

| # | Repo | State | Note |
|---|------|-------|------|
| 1 | glow | open | The Markdown viewer, from charmbracelet, with our changes on the autobot branch. |
| 2 | glamour | open | The renderer under it: soft line breaks, fitted tables and link rewriting. |
| 3 | factory | merged | Rules, runner and briefs for the agents on forge. |

## A wide table, sized from its content

| Task | Owner | Status | What was decided | Next step |
|------|-------|--------|------------------|-----------|
| Viewer | claude | in progress | Fork glow and glamour, keep the changes as small commits on a branch that rebases on upstream main | Release a macOS arm64 binary from CI |
| Mermaid | claude | done | Render with mermaid-cli to a PNG in the kit's dark colours, shown with kitty graphics; box text when images can't show | Check it in Ghostty |
| Links | partner | waiting | Local files open through partner://show?path=ABS on the Mac | Register the scheme on the Mac |

## Too wide for the window: one block per row

| Identifier | Environment | Region | Instance type | Availability zone | Deployment strategy | Health check endpoint | Owner team |
|------------|-------------|--------|---------------|-------------------|---------------------|-----------------------|------------|
| api-gateway-production | production | ap-south-1 | c7g.2xlarge | ap-south-1a | blue-green | /internal/healthz/ready | platform-infrastructure |
| ingest-worker-staging | staging | eu-central-1 | m7g.large | eu-central-1b | rolling | /internal/healthz/live | data-engineering |

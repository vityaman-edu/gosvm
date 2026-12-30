---
name: debug
description: Find root cause of an issue
---

# Debug

You given an issue description. Find a root cause. You should not 
change sources, but can temporarily add some logging for an
exploration. Do not suggest the fix.

Do not output any reasoning, only outcomes.

Use source file locations relative to project root.

When the report is done, wait for next user commands or questions.

There is a template for a report.

```md
# Report

**TLDR**: <Very Short Description>

<Description>

## Trace

1. `<path>.go:<line>`. <Very Short Description>. 

2. `<path>.go:<line>`. <Very Short Description>. 

...

```

# Agent Operational Logging Design

## Goal

Expand the WorkstationCFN Agent local log from startup-only records into a useful field troubleshooting log for heartbeat, resource collection, diagnostics, and scheduler-related checks.

## Scope

The Agent keeps writing to the existing platform-specific log paths:

- Linux: `/var/log/workstation-cfn/agent.log`
- Windows: `C:\ProgramData\WorkstationCFN\logs\agent.log`

The log remains local-first and human-readable. It must not contain registration tokens, agent tokens, or raw request payloads.

## Behavior

- Heartbeat success is logged as a concise summary on the first report, after the configured success-log interval, and whenever failures recover.
- Heartbeat failures are logged every time with operation context.
- Resource success is logged as a concise summary: CPU, memory, disk, accelerator count, and accelerator type summary.
- Diagnostics success is logged as a status summary. Individual diagnostic keys are logged when their status changes.
- Scheduler-related Agent evidence is included through a `scheduler.k3s_agent` diagnostic on Linux. Windows nodes report this check as skipped because Windows Agent nodes are not k3s workers in the current MVP.
- Logs use secret redaction before writing operational entries.
- Log files rotate locally with default limits of 10 MB per file and 5 retained files.

## Non-Goals

- Do not log full JSON payloads by default.
- Do not move central scheduling decisions into the Agent.
- Do not introduce a heavy external logging dependency for MVP.

## Verification

- Agent unit tests cover operational summaries, secret redaction, scheduler diagnostic behavior, and log rotation.
- Existing Go and static tests must continue to pass.

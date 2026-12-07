# Changelog

## 2.1.0

Generated from Meibel API 0.6.24. Compared with 2.0.12. Existing code keeps compiling: everything that changed shape keeps its published signature, and everything deprecated keeps working.

### Agents by permanent id

Every agent has a permanent id, returned as `agent_id` on agent responses. The agent methods now accept it wherever they take an agent id. A version id (the `id` on agent responses) still works there and behaves exactly as before; that use is deprecated, and the API marks those responses with `Deprecation` and `Link` headers. Migration guide: https://docs.meibel.ai/api-ref-guides/migrate-agents-permanent-id

With a permanent id:

- `Agents.Get` returns the agent's current version, with `agent_id` and `system_deployment_id`.
- `Agents.Update` saves a new version from the agent's current version.
- `Agents.Delete` deletes the whole agent: every version, deployment and share. It is refused (409 `agent_has_enabled_deployments`) while a deployment other than the system deployment is enabled. **With a version id it still deletes only that version.**
- `Agents.ListVersions` lists the agent's versions.
- `Agents.Sessions.Create` takes an optional `deployment` (by name) or `version` (an id, a number or `"latest"`). With neither, the agent's system deployment runs. An agent that was never deployed has no system deployment, and the call is refused (409 `agent_not_deployed`); pass `version="latest"` to run the newest saved version. Session settings default to the deployment's own, else 20 iterations per message and a 259200-second wait.
- `Agents.Sessions.List` gains optional `Where`, `Deployment` and `Since` options: the agent's sessions across all its versions, filtered by kind (`all`, `latest`, `tests`), deployment and start time.

Two new sub-resources take the permanent id only: `Agents.Versions` (version history, one version by id or number, restore) and `Agents.Deployments` (named deployments, their history, and the system deployment).

### New endpoints

| Endpoint | Method |
|---|---|
| `GET /v2/datasources/{id}/uploads` | `Datasources.FileUploads.ListUploads` |
| `GET /v2/datasources/{id}/uploads/{upload_id}` | `Datasources.FileUploads.GetUpload` |
| `GET /v2/datasources/{id}/ingest-runs` | `Datasources.Ingest.ListRuns` |
| `GET /v2/datasources/{id}/ingest-runs/{run_id}/files` | `Datasources.Ingest.ListRunFiles` |
| `GET /v2/agents/{agent_id}/versions/history` | `Agents.Versions.GetAgentHistory` |
| `GET /v2/agents/{agent_id}/versions/{version}` | `Agents.Versions.GetAgent` |
| `POST /v2/agents/{agent_id}/versions/{version}/restore` | `Agents.Versions.RestoreAgent` |
| `GET, POST /v2/agents/{agent_id}/deployments` | `Agents.Deployments.ListAgent, CreateAgent` |
| `GET, PATCH, DELETE /v2/agents/{agent_id}/deployments/{name}` | `Agents.Deployments.GetAgent, UpdateAgent, DeleteAgent` |
| `GET /v2/agents/{agent_id}/deployments/{name}/history` | `Agents.Deployments.GetAgentHistory` |
| `PUT /v2/agents/{agent_id}/system-deployment` | `Agents.Deployments.SetAgentSystem` |
| `GET /v2/sessions/{session_id}/outputs` | `Sessions.GetOutputs` |
| `DELETE /v2/datasources/{id}/data-elements/{data_element_id}` | `Datasources.DataElements.Delete` |
| `GET /v2/batch-executions/id/{execution_id}/items` | `Batches.Executions.ListItems` |

`include=outputs` on `run` and `run/stream` adds the turn's answer with its citations and confidence-score state to the response: `Agents.Sessions.SendRunWithParams(ctx, id, &meibel.AgentsSessionsSendRunParams{Include: ...})`.

### New fields

- Session creation: `deployment` and `version` (permanent id only).
- Agents: permanent `agent_id` and `system_deployment_id`. Sessions: permanent `agent_id`, `deployment_id`, `owner`. Session execution details: `permanent_agent_id` (`agent_id` there stays the version id), `deployment_id`, `owner`.
- Data elements: `stage`, `stage_status`, `stage_reason`, `is_stale`, `path`, `size`. Data element list and search accept `stage` and `stage_status` filters, so every file that failed a stage is one call.
- Ingest status: `outcome` (`succeeded`, `completed_with_errors`, `failed`), `failure` (stage, code, message), `summary` (processed, succeeded, failed) and `queued`. `errors` now reports the number of failed files; it was always 0 before.
- The synchronous upload response adds `upload_id` and `failed_files`.
- Datasource list: optional `page_size` / `page_cursor`, and `next_cursor`. Without them the list returns every datasource, as before.
- Citations: sources carry `datasource_id`, `original_filename`, `page_number`, `chunk_id`, `regions`, `tables`, `section_headings`, `tool_name`.
- Execution policies: `mcp_servers` with per-tool `require_approval`.

### Deprecated

Everything deprecated keeps working. Responses carry a `Deprecation` header and a `Link` to the migration guide. No removal date is set.

- Passing a version id where an agent id is expected. Use the agent's permanent id (`agent_id`).

| Method | Endpoint | Replacement |
|---|---|---|
| `Agents.Publish` | `POST /v2/agents/{agent_id}/publish` | `PUT /v2/agents/{agent_id}/system-deployment` |
| `Agents.Sessions.CreateByName` | `POST /v2/agents/name/{name}/sessions` | `POST /v2/agents/{agent_id}/sessions with the permanent id` |
| `Agents.Sessions.SendChatMessage` | `POST /v2/sessions/{id}/chat` | `POST /v2/sessions/{id}/run` |
| `Agents.Sessions.SendChatMessageStream` | `POST /v2/sessions/{id}/chat/stream` | `POST /v2/sessions/{id}/run/stream` |

Removed fields are kept so existing code compiles: `recurrence_cron` on batch definitions (scheduled definitions were removed) and `tools` on execution policies (moved to `mcp_servers.<server>.tools`). They are never sent.

### Behaviour changes

- Deprecated methods carry `// Deprecated:` doc comments, so `staticcheck` and gopls flag their use. Removed fields are documented as deprecated and are never sent.
- `SendRun` now sends multipart form data to `/run`, which is what the endpoint reads, and keeps its 2.0.12 signature (`ChatMessageRequest` in, `*ChatMessageResponse` out). It is deprecated in favour of `SendRunWithParams`, which sends optional fields only when set, attaches a file (`Files`, `FilesName`) and returns `*RunResponseWithOutputs`. `SendRunStreamWithParams` does the same for streaming.
- New `...WithParams` / `...WithOptions` / `...WithBody` variants exist where an operation gained options or a body (for example `Execute`, `Parse`, `Trigger`, `Datasources.List`). The 2.0.12 signatures are unchanged.
- `Batches.Executions.UpdateById` is kept as a deprecated stub. The API removed `PUT /batch-executions/id/{id}`; the method returns an error without making a request.

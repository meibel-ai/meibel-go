# Changelog

## 2.1.0

Generated from Meibel API 0.6.23. Compared with 2.0.12. Existing code keeps compiling: everything that changed shape keeps its published signature, and everything deprecated keeps working.

### New endpoints

| Endpoint | Method |
|---|---|
| `GET /v2/datasources/{id}/uploads` | `Datasources.FileUploads.ListUploads` |
| `GET /v2/datasources/{id}/uploads/{upload_id}` | `Datasources.FileUploads.GetUpload` |
| `GET /v2/datasources/{id}/ingest-runs` | `Datasources.Ingest.ListRuns` |
| `GET /v2/datasources/{id}/ingest-runs/{run_id}/files` | `Datasources.Ingest.ListRunFiles` |
| `GET /v2/agents/id/{agent_id}` | `Agents.GetById` |
| `PUT /v2/agents/id/{agent_id}` | `Agents.SaveById` |
| `DELETE /v2/agents/id/{agent_id}` | `Agents.DeleteById` |
| `POST /v2/agents/id/{agent_id}/sessions` | `Agents.Sessions.CreateById` |
| `GET /v2/agents/id/{agent_id}/sessions` | `Agents.Sessions.ListAgentById` |
| `GET /v2/agents/id/{agent_id}/versions, /versions/history, /versions/{version}; POST .../restore` | `Agents.Versions.ListAgentById, GetAgentHistory, GetAgent, RestoreAgent` |
| `GET/POST /v2/agents/id/{agent_id}/deployments; GET/PATCH/DELETE .../deployments/{name}, .../history; PUT .../system-deployment` | `Agents.Deployments.ListAgent, CreateAgent, GetAgent, UpdateAgent, DeleteAgent, GetAgentHistory, SetAgentSystem` |
| `GET /v2/sessions/{session_id}/outputs` | `Sessions.GetOutputs` |
| `DELETE /v2/datasources/{id}/data-elements/{data_element_id}` | `Datasources.DataElements.Delete` |
| `GET /v2/batch-executions/id/{execution_id}/items` | `Batches.Executions.ListItems` |

`include=outputs` on `run` and `run/stream` adds the turn's answer with its citations and confidence-score state to the response: `Agents.Sessions.SendRunWithParams(ctx, id, &meibel.AgentsSessionsSendRunParams{Include: ...})`.

### New fields

- Data elements: `stage`, `stage_status`, `stage_reason`, `is_stale`, `path`, `size`. Data element list and search accept `stage` and `stage_status` filters, so every file that failed a stage is one call.
- Ingest status: `outcome` (`succeeded`, `completed_with_errors`, `failed`), `failure` (stage, code, message), `summary` (processed, succeeded, failed) and `queued`. `errors` now reports the number of failed files; it was always 0 before.
- The synchronous upload response adds `upload_id` and `failed_files`. Ingest runs are listed with the new ingest-runs endpoints.
- Datasource list: optional `page_size` / `page_cursor`, and `next_cursor`. Without them the list returns every datasource, as before.
- Agents: permanent `agent_id` and `system_deployment_id`. Sessions: permanent `agent_id`, `deployment_id`, `owner`. Session execution details: `permanent_agent_id` (`agent_id` there stays the version id), `deployment_id`, `owner`.
- Citations: sources carry `datasource_id`, `original_filename`, `page_number`, `chunk_id`, `regions`, `tables`, `section_headings`, `tool_name`.
- Execution policies: `mcp_servers` with per-tool `require_approval`.

### Deprecated

Every deprecated endpoint keeps working. The gateway answers with a `Deprecation` header and a `Link` to the migration guide, https://docs.meibel.ai/api-reference/guides/migrate-agents-permanent-id. No sunset date is set.

| Method | Endpoint | Replacement |
|---|---|---|
| `Agents.Sessions.Create` | `POST /v2/agents/{agent_id}/sessions` | `POST /v2/agents/id/{agent_id}/sessions` with `version` |
| `Agents.Sessions.CreateByName` | `POST /v2/agents/name/{name}/sessions` | `POST /v2/agents/id/{agent_id}/sessions` |
| `Agents.Sessions.List` | `GET /v2/agents/{agent_id}/sessions` | `GET /v2/agents/id/{agent_id}/sessions` |
| `Agents.Update, Agents.Delete` | `PUT, DELETE /v2/agents/{agent_id}` | `PUT, DELETE /v2/agents/id/{agent_id}` |
| `Agents.Publish` | `POST /v2/agents/{agent_id}/publish` | `PUT /v2/agents/id/{agent_id}/system-deployment` |
| `Agents.ListVersions` | `GET /v2/agents/{agent_id}/versions` | `GET /v2/agents/id/{agent_id}/versions` |
| `Agents.Sessions.SendChatMessage, SendChatMessageStream` | `POST /v2/sessions/{id}/chat, /chat/stream` | `/run, /run/stream` |

Removed fields are kept so existing code compiles: `recurrence_cron` on batch definitions (scheduled definitions were removed) and `tools` on execution policies (moved to `mcp_servers.<server>.tools`). They are never sent.

### Behaviour changes

- Deprecated methods carry `// Deprecated:` doc comments, so `staticcheck` and gopls flag their use. Removed fields are documented as deprecated and are never sent.
- `SendRun` now sends multipart form data to `/run`, which is what the endpoint reads, and keeps its 2.0.12 signature (`ChatMessageRequest` in, `*ChatMessageResponse` out). It is deprecated in favour of `SendRunWithParams`, which sends optional fields only when set, attaches a file (`Files`, `FilesName`) and returns `*RunResponseWithOutputs`. `SendRunStreamWithParams` does the same for streaming.
- New `...WithParams` / `...WithOptions` / `...WithBody` variants exist where an operation gained options or a body (for example `Execute`, `Parse`, `Trigger`, `Datasources.List`). The 2.0.12 signatures are unchanged.
- `Batches.Executions.UpdateById` is kept as a deprecated stub. The API removed `PUT /batch-executions/id/{id}`; the method returns an error without making a request.

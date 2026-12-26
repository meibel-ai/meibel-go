# Changelog

## 2.2.0

Generated from Meibel API 0.6.38. Adds only: existing code keeps compiling.

- `client.Me.Get(ctx)` returns the organization and project the API key works in, with their names (`MeResponse`). Every request made with a key works in its project.
- `client.ConfidenceScoring.ListModules(ctx)` lists the confidence scoring modules available (`ConfidenceScoringModule`: `Name`, `Description`, `UnifiedBatchRoute`).
- Batch definitions and executions carry `ConfidenceConfigs`: the modules a unified batch definition scores with. Set it on create and update.
- `DatasourcesCreateOptions.SyncSchedule` sets how often a datasource syncs (`manual`, `hourly`, `daily`, `weekly`, `monthly` or a cron expression); `DatasourceResponse` returns `SyncSchedule` and `SyncScheduleLabel`.
- Errors carry the API's message. An error body with FastAPI's `detail` (most of the API's errors) used to give "request failed"; `APIError.Message` is now the API's own, such as "Agent … has no deployment 'production'.", and a validation error lists each field as `loc: msg`.

## 2.1.1

Removes internal references (ticket numbers, internal service names) from doc comments. Also: `AgentExecutionDetailsResponse` gains an optional `Source *string` field (where the session started: `new_session`, `builder_test`, `try`, `share` or `api`). The API already returns it.

## 2.1.0

Generated from Meibel API 0.6.25 (with integrations). Compared with 2.0.12. Existing code keeps compiling: everything that changed shape keeps its published signature, and everything deprecated keeps working. The one exception is the `database` and `web_crawl` datasource connectors, which never worked and are removed (see Datasource connectors).

### Agents by permanent id

Every agent has a permanent id, returned as `agent_id` on agent responses. The agent methods now accept it wherever they take an agent id. A version id (the `id` on agent responses) still works there and behaves exactly as before; that use is deprecated, and the API marks those responses with `Deprecation` and `Link` headers. Migration guide: https://docs.meibel.ai/api-ref-guides/migrate-agents-permanent-id

With a permanent id:

- `Agents.Get` returns the agent's current version, with the permanent `agent_id`.
- `Agents.Update` saves a new version from the agent's current version.
- `Agents.Delete` deletes the whole agent: every version, deployment and share. It is refused (409 `agent_has_enabled_deployments`) while any of its deployments is enabled. **With a version id it still deletes only that version.**
- `Agents.ListVersions` lists the agent's versions.
- `Agents.Sessions.Create` requires a `deployment` (by name) or a `version` (an id, a number or `"latest"`) in the body. Naming neither is refused (422 `deployment_or_version_required`), and so is naming both. Use a named deployment for applications and `version="latest"` for testing. Session settings you leave out come from the deployment's own `session_defaults`, else 20 iterations per message and a 259200-second wait.
- `Agents.Sessions.List` gains optional `Where`, `Deployment` and `Since` options: the agent's sessions across all its versions, filtered by kind (`all`, `latest`, `tests`), deployment and start time.

Two new sub-resources take the permanent id only: `Agents.Versions` (`History`, `Get` (by id or number), `Restore`) and `Agents.Deployments` (`List`, `Create`, `Get`, `Update`, `Delete`, `History`). A deployment is a named pin on one version, with its own session defaults and policies; it can be repointed, enabled and disabled.

### Datasource connectors

Datasource connectors are documented for the first time. A datasource's `connector` (`ConnectorConfig`) takes one of two types:

- `integration`: the datasource reads from one of your integrations. Set `integration.integration_id`, optionally `integration.config_id` (a saved config; the integration's default config is used otherwise) and `integration.config` (a partial override). The integration decides the source, such as a database, a SaaS app or a web crawl. `Integrations.List` and `Integrations.Get` return your integrations, with `can_back_datasource`, `sync_status` and their configs.
- `cloud_storage`: the direct bucket connection, unchanged.

Datasource responses report the connector as `ConnectorSummary`, which gains `integration` and the types `integration` and `file_upload`.

**Removed:** the `database` and `web_crawl` connector types, the `DatabaseConnector` type, `ConnectorConfig.Database` / `ConnectorConfig.WebCrawl`, and the `ConnectorConfigTypeDatabase` / `ConnectorConfigTypeWebCrawl` constants. They never worked: requests that used them were not processed, so no working integration is affected. Use an `integration` connector for databases and web crawls.

### New endpoints

| Endpoint | Method |
|---|---|
| `GET /v2/datasources/{id}/uploads` | `Datasources.FileUploads.ListUploads` |
| `GET /v2/datasources/{id}/uploads/{upload_id}` | `Datasources.FileUploads.GetUpload` |
| `GET /v2/datasources/{id}/ingest-runs` | `Datasources.Ingest.ListRuns` |
| `GET /v2/datasources/{id}/ingest-runs/{run_id}/files` | `Datasources.Ingest.ListRunFiles` |
| `GET /v2/agents/{agent_id}/versions/history` | `Agents.Versions.History` |
| `GET /v2/agents/{agent_id}/versions/{version}` | `Agents.Versions.Get` |
| `POST /v2/agents/{agent_id}/versions/{version}/restore` | `Agents.Versions.Restore` |
| `GET, POST /v2/agents/{agent_id}/deployments` | `Agents.Deployments.List, Create` |
| `GET, PATCH, DELETE /v2/agents/{agent_id}/deployments/{name}` | `Agents.Deployments.Get, Update, Delete` |
| `GET /v2/agents/{agent_id}/deployments/{name}/history` | `Agents.Deployments.History` |
| `GET /v2/integrations` | `Integrations.List` |
| `GET /v2/integrations/{integration_id}` | `Integrations.Get` |
| `GET /v2/sessions/{session_id}/outputs` | `Sessions.GetOutputs` |
| `DELETE /v2/datasources/{id}/data-elements/{data_element_id}` | `Datasources.DataElements.Delete` |
| `GET /v2/batch-executions/id/{execution_id}/items` | `Batches.Executions.ListItems` |

`include=outputs` on `run` and `run/stream` adds the turn's answer with its citations and confidence-score state to the response: `Agents.Sessions.SendRunWithParams(ctx, id, &meibel.AgentsSessionsSendRunParams{Include: ...})`.

### New fields

- Session creation: `deployment` and `version`; one of them is required with a permanent id.
- Agents: permanent `agent_id`. Sessions: permanent `agent_id`, `deployment_id`, `owner`. Session execution details: `permanent_agent_id` (`agent_id` there stays the version id), `deployment_id`, `owner`.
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
| `Agents.Publish` | `POST /v2/agents/{agent_id}/publish` | Create (`POST /v2/agents/{agent_id}/deployments`) or repoint (`PATCH /v2/agents/{agent_id}/deployments/{name}`) a named deployment, and start sessions on it |
| `Agents.Sessions.CreateByName` | `POST /v2/agents/name/{name}/sessions` | `POST /v2/agents/{agent_id}/sessions` with the permanent id and a `deployment` or `version` |
| `Agents.Sessions.SendChatMessage` | `POST /v2/sessions/{id}/chat` | `POST /v2/sessions/{id}/run` |
| `Agents.Sessions.SendChatMessageStream` | `POST /v2/sessions/{id}/chat/stream` | `POST /v2/sessions/{id}/run/stream` |

Removed fields are kept so existing code compiles: `recurrence_cron` on batch definitions (scheduled definitions were removed) and `tools` on execution policies (moved to `mcp_servers.<server>.tools`). They are never sent.

### Behaviour changes

- Deprecated methods carry `// Deprecated:` doc comments, so `staticcheck` and gopls flag their use. Removed fields are documented as deprecated and are never sent.
- `SendRun` now sends multipart form data to `/run`, which is what the endpoint reads, and keeps its 2.0.12 signature (`ChatMessageRequest` in, `*ChatMessageResponse` out). It is deprecated in favour of `SendRunWithParams`, which sends optional fields only when set, attaches a file (`Files`, `FilesName`) and returns `*RunResponseWithOutputs`. `SendRunStreamWithParams` does the same for streaming.
- New `...WithParams` / `...WithOptions` / `...WithBody` variants exist where an operation gained options or a body (for example `Execute`, `Parse`, `Trigger`, `Datasources.List`). The 2.0.12 signatures are unchanged.
- `Batches.Executions.UpdateById` is kept as a deprecated stub. The API removed `PUT /batch-executions/id/{id}`; the method returns an error without making a request.

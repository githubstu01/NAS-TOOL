# HalalCloud Offline Download Provider

This provider integrates HalalCloud's offline download service with NAS-TOOL.

## Overview

HalalCloud provides cloud-based offline downloading capabilities. This provider allows NAS-TOOL to create and manage offline download tasks using the HalalCloud API.

## Configuration

The provider requires the following environment variables:

### Required
- `HALALCLOUD_API_KEY` - Your HalalCloud API key
- `HALALCLOUD_API_SECRET` - Your HalalCloud API secret

### Optional
- `HALALCLOUD_ENDPOINT` - API endpoint (default: `openapi.2dland.cn`)
- `HALALCLOUD_TIMEOUT` - Request timeout in seconds (default: `15`)
- `HALALCLOUD_CONFIG_FILE` - Path to SDK token storage file (default: temp directory)

## Integration

### 1. Register the Provider

The provider must be registered in the offline download registry. See `pkg/offline/registry/registry.go`.

### 2. Environment Setup

Set the required environment variables before starting the application:

```bash
export HALALCLOUD_API_KEY="your-api-key"
export HALALCLOUD_API_SECRET="your-api-secret"
export HALALCLOUD_ENDPOINT="openapi.2dland.cn"
```

### 3. Create Download Tasks

Use the API handler at `/api/offline/halalcloud/create` to create new offline download tasks.

Example request:
```json
{
  "url": "https://example.com/file.zip",
  "filename": "file.zip"
}
```

Example response:
```json
{
  "local_task_id": "uuid-generated-task-id",
  "provider_name": "halalcloud",
  "provider_task_id": "provider-specific-task-id"
}
```

### 4. Query Task Status

Use the provider's `GetTask` method to query the status of a task:

```go
info, err := provider.GetTask(ctx, providerTaskID)
```

## Status Synchronization

There are two approaches for syncing task status from HalalCloud:

### Option A: Webhook (Recommended)
Configure HalalCloud to send webhook notifications when task status changes. This requires:
- Exposing a webhook endpoint
- Implementing webhook signature verification
- Processing status update events

### Option B: Polling
Periodically poll HalalCloud API for task status updates. This requires:
- Background worker to poll tasks
- Configurable polling interval
- Rate limiting to respect API quotas

**TODO**: Implement status synchronization (webhook or polling)

## Database Persistence

The API handler creates local task records but does not yet persist them to the database.

**TODO**: Implement database persistence for offline download tasks including:
- Local task ID
- Provider name
- Provider task ID
- Source URL
- Filename
- Status
- Created/updated timestamps

See `migrations/20251024_add_provider_fields.sql` for the required database schema changes.

## SDK Documentation

For more information about the HalalCloud SDK, see:
https://github.com/halalcloud/golang-sdk-lite

## Error Handling

The provider includes robust error handling and will:
- Return descriptive errors for API failures
- Parse common response formats automatically
- Fallback to generic JSON parsing when specific fields are not found
- Log raw API responses for debugging

## Testing

**TODO**: Add unit tests for:
- Provider initialization
- Task creation
- Task status queries
- Error scenarios
- Response parsing

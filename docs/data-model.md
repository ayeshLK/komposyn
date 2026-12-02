# Data model

See the [events and identity spec](../openspec/specs/token-logger/events-and-identity/spec.md) for identity behavior, the [storage spec](../openspec/specs/token-logger/storage-and-migrations/spec.md) for transaction behavior, and the [pricing spec](../openspec/specs/token-logger/pricing-and-reports/spec.md) for pricing behavior.

The library stores normalized usage data in SQLite. Provider-specific fields
that do not fit the common model may be retained in `usage_events.attributes_json`.

## Current schema reference

This inventory describes schema version 19. Migration history and upgrade
procedure live in [migrations.md](migrations.md). OpenSpec defines behavioral
contracts. The inventory is maintained from the numbered migrations and
current schema tests.

### Tables and columns

| Table | Columns at schema 19 |
| --- | --- |
| `projects` | `id`, `root`, `display_name`, `created_at`, `display_name_source` |
| `project_locations` | `project_id`, `canonical_path`, `display_path`, `is_preferred`, `first_seen_at`, `last_seen_at`, `provenance` |
| `project_aliases` | `scope`, `alias`, `project_id`, `provenance`, `first_seen_at`, `last_seen_at` |
| `sessions` | `id`, `project_id`, `client_name`, `client_version`, `client_mode`, `started_at`, `ended_at`, `source_metadata` |
| `session_aliases` | `scope`, `alias`, `session_id`, `project_id`, `provenance`, `first_seen_at`, `last_seen_at` |
| `reconciliation_warnings` | `id`, `kind`, `scope`, `alias_digest`, `project_id`, `session_id`, `message`, `first_seen_at`, `last_seen_at`, `occurrence_count` |
| `usage_events` | `event_id`, `schema_version`, `event_type`, `occurred_at`, `started_at`, `completed_at`, `project_id`, `session_id`, `request_id`, `attempt`, `operation`, `client_name`, `client_version`, `client_mode`, `provider_name`, `requested_model`, `resolved_model`, `input_tokens`, `output_tokens`, `cache_read_tokens`, `cache_write_tokens`, `reasoning_tokens`, `cost_status`, `cost_amount_micros`, `cost_currency`, `pricing_version`, `provider_cost_amount_micros`, `provider_cost_currency`, `source_adapter`, `source_id`, `source_record_id`, `source_offset`, `source_record_hash`, `ingestion_key`, `attributes_json`, `billing_context_json`, `cache_write_5m_tokens`, `cache_write_1h_tokens` |
| `source_cursors` | `source_id`, `file_fingerprint`, `byte_offset`, `last_provider_record_id`, `updated_at`, `source_generation`, `pending_tail`, `snapshot_reusable` |
| `pricing_rules` | `id`, `provider_name`, `model_selector`, `token_category`, `rate_micros`, `currency`, `effective_from`, `effective_to`, `pricing_version`, `source`, `notes`, `rate_numerator_micros`, `rate_denominator_tokens`, `catalog_entry_id`, `source_url`, `source_reviewed_at`, `service_tier_selector`, `region_selector`, `speed_selector` |
| `diagnostics` | `fingerprint`, `message`, `occurrence_count`, `first_seen_at`, `last_seen_at`, `status`, `category`, `core_version`, `cli_version`, `protocol_version`, `schema_version` |
| `collector_source_identities` | `canonical_key`, `adapter`, `source_id`, `created_at` |
| `collector_sources` | `id`, `canonical_path`, `display_path`, `enabled`, `created_at`, `updated_at`, `latest_status`, `latest_error`, `last_checked_at` |
| `collector_runtime` | `singleton`, `instance_id`, `pid`, `executable_version`, `mode`, `state`, `interval_millis`, `started_at`, `heartbeat_at`, `last_poll_at`, `last_completed_at`, `stopped_at`, `stop_requested_at`, `imported`, `duplicates`, `ignored_non_usage`, `unchanged_snapshot`, `deferred_incomplete_tail`, `unsupported_usage`, `malformed_record`, `failed_source`, `pending`, `source_count`, `discovered_sources`, `discovery_failures`, `recovered_from_stale`, `last_error` |
| `collector_runs` | `instance_id`, `pid`, `executable_version`, `mode`, `interval_millis`, `started_at`, `stopped_at`, `terminal_state`, `last_error` |
| `parser_checkpoints` | `source_id`, `adapter`, `parser_revision`, `format_version`, `source_generation`, `boundary_offset`, `prefix_fingerprint`, `state_json`, `state_digest`, `updated_at` |
| `diagnostic_detail_meta` | `singleton`, `namespace_key`, `overflow_count`, `overflow_saturated`, `next_evidence_order`, `problem_count`, `persistence_available` |
| `diagnostic_details` | `problem_id`, `created_at`, `component`, `operation`, `reason`, `severity`, `category`, `adapter`, `subject_kind`, `subject_reference`, `subject_availability`, `identity_scope`, `first_seen_at`, `last_seen_at`, `last_positive_at`, `latest_poll_id`, `latest_poll_order`, `latest_poll_count`, `latest_poll_available`, `latest_poll_saturated`, `finding_slot_cursor`, `observation_history_truncated`, `latest_run_id`, `latest_run_order`, `latest_run_count`, `latest_run_available`, `latest_run_saturated`, `lifetime_count`, `lifetime_saturated`, `condition`, `condition_as_of`, `condition_generation`, `condition_offset`, `condition_order`, `condition_coverage`, `condition_reason`, `material_revision`, `review_state`, `reviewed_revision`, `reviewed_at`, `samples_truncated`, `overflowed`, `legacy_fingerprint` |
| `diagnostic_detail_samples` | `problem_id`, `slot`, `byte_offset`, `line_number`, `generation`, `coverage` |
| `diagnostic_detail_findings` | `problem_id`, `slot`, `finding_key`, `evidence_order` |
| `recovery_meta` | `singleton`, `namespace_key`, `format_version` |
| `recovery_runs` | `run_id`, `plan_digest`, `format_version`, `source_id`, `source_generation`, `snapshot_digest`, `snapshot_size`, `inserted_event_count`, `overridden_event_count`, `audit_json`, `committed_at` |
| `recovery_allocations` | `allocation_id`, `run_id`, `event_id`, `entry_kind`, `previous_allocation_id`, `before_input_tokens`, `before_output_tokens`, `before_cache_read_tokens`, `before_cache_write_tokens`, `before_cache_write_5m_tokens`, `before_cache_write_1h_tokens`, `before_reasoning_tokens`, `after_input_tokens`, `after_output_tokens`, `after_cache_read_tokens`, `after_cache_write_tokens`, `after_cache_write_5m_tokens`, `after_cache_write_1h_tokens`, `after_reasoning_tokens`, `created_at` |
| `current_event_allocations` | `event_id`, `allocation_id` |
| `source_allocation_revisions` | `source_id`, `source_generation`, `revision` |
| `schema_migrations` | `version`, `applied_at` |

The `effective_usage_events` view projects base usage events with the current
recovery allocation applied to token counts. Indexes, constraints, and triggers
are defined by the numbered migration source. Consult those migrations for
exact SQL and upgrade history.

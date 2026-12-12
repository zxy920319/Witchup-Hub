import {exportSchemas} from './export-schema.ts';
// Strict runtime contract subset; synchronized with contracts/openapi.json.
export const contractSchemas: Record<string, object> ={
  "AcceptanceItem": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string"
      },
      "text": {
        "type": "string"
      },
      "required": {
        "type": "boolean"
      },
      "verification": {
        "enum": [
          "agent",
          "human"
        ]
      }
    },
    "additionalProperties": false,
    "required": [
      "id",
      "text",
      "required"
    ],
    "$id": "AcceptanceItem"
  },
  "Agent": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "name": {
        "type": "string"
      },
      "disabled": {
        "type": "boolean"
      },
      "historical_only": {
        "type": "boolean"
      }
    },
    "required": [
      "id",
      "etag",
      "name",
      "disabled",
      "historical_only"
    ],
    "additionalProperties": false,
    "$id": "Agent"
  },
  "AgentCreate": {
    "type": "object",
    "properties": {
      "name": {
        "type": "string"
      }
    },
    "additionalProperties": false,
    "required": [
      "name"
    ],
    "$id": "AgentCreate"
  },
  "AgentListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "Agent#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "AgentListResponse"
  },
  "Meta": {
    "type": "object",
    "properties": {
      "request_id": {
        "type": "string"
      },
      "replayed": {
        "type": "boolean"
      }
    },
    "required": [
      "request_id"
    ],
    "additionalProperties": false,
    "$id": "Meta"
  },
  "Page": {
    "type": "object",
    "properties": {
      "next_cursor": {
        "type": [
          "string",
          "null"
        ]
      },
      "has_more": {
        "type": "boolean"
      }
    },
    "required": [
      "next_cursor",
      "has_more"
    ],
    "additionalProperties": false,
    "$id": "Page"
  },
  "AgentPatch": {
    "type": "object",
    "properties": {
      "name": {
        "type": "string"
      },
      "disabled": {
        "type": "boolean"
      }
    },
    "additionalProperties": false,
    "$id": "AgentPatch"
  },
  "AgentResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "Agent#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "AgentResponse"
  },
  "AncestorContent": {
    "type": "object",
    "properties": {
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "task_version": {
        "type": "integer",
        "minimum": 0
      },
      "definition": {
        "$ref": "TicketDefinition#"
      }
    },
    "required": [
      "ticket_id",
      "task_version",
      "definition"
    ],
    "additionalProperties": false,
    "$id": "AncestorContent"
  },
  "TicketDefinition": {
    "type": "object",
    "properties": {
      "description": {
        "type": "string"
      },
      "scope": {
        "type": "array",
        "items": {
          "type": "string"
        }
      },
      "out_of_scope": {
        "type": "array",
        "items": {
          "type": "string"
        }
      },
      "acceptance": {
        "type": "array",
        "items": {
          "$ref": "AcceptanceItem#"
        }
      },
      "spec_ids": {
        "type": "array",
        "items": {
          "type": "string",
          "format": "uuid"
        }
      },
      "depends_on_ids": {
        "type": "array",
        "items": {
          "type": "string",
          "format": "uuid"
        }
      },
      "resource_scopes": {
        "type": "array",
        "items": {
          "type": "string"
        }
      }
    },
    "additionalProperties": false,
    "required": [
      "description",
      "scope",
      "out_of_scope",
      "acceptance",
      "spec_ids",
      "depends_on_ids",
      "resource_scopes"
    ],
    "$id": "TicketDefinition"
  },
  "Attention": {
    "type": "object",
    "properties": {
      "kind": {
        "type": "string",
        "enum": [
          "none",
          "decision",
          "provider_request",
          "missing_resource",
          "connection",
          "context_changed"
        ]
      },
      "summary": {
        "type": "string"
      }
    },
    "required": [
      "kind",
      "summary"
    ],
    "additionalProperties": false,
    "$id": "Attention"
  },
  "AuthCsrf": {
    "type": "object",
    "properties": {
      "csrf_token": {
        "type": "string"
      }
    },
    "required": [
      "csrf_token"
    ],
    "additionalProperties": false,
    "$id": "AuthCsrf"
  },
  "AuthCsrfResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "AuthCsrf#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "AuthCsrfResponse"
  },
  "Background": {
    "type": "object",
    "properties": {
      "kind": {
        "type": "string",
        "enum": [
          "bundled_photo",
          "local_photo",
          "solid"
        ]
      },
      "asset_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "color": {
        "type": [
          "string",
          "null"
        ],
        "pattern": "^#[0-9a-fA-F]{6}$"
      },
      "shade_percent": {
        "type": "integer",
        "minimum": 0,
        "maximum": 65
      },
      "photographer": {
        "type": [
          "string",
          "null"
        ]
      },
      "source_url": {
        "type": [
          "string",
          "null"
        ]
      }
    },
    "required": [
      "kind",
      "asset_id",
      "color",
      "shade_percent",
      "photographer",
      "source_url"
    ],
    "additionalProperties": false,
    "$id": "Background"
  },
  "CollaborationSession": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "agent_id": {
        "type": "string",
        "format": "uuid"
      },
      "provider": {
        "type": "string",
        "enum": [
          "codex",
          "link_only",
          "external"
        ]
      },
      "binding_mode": {
        "type": "string",
        "enum": [
          "managed",
          "external_import",
          "link_only",
          "unbound"
        ]
      },
      "thread_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "directory_grant_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "runtime": {
        "type": "string",
        "enum": [
          "unknown",
          "idle",
          "running",
          "waiting_input",
          "interrupted",
          "failed",
          "turn_ended"
        ]
      },
      "expected_turn_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "last_trusted_event_at": {
        "type": [
          "string",
          "null"
        ],
        "format": "date-time"
      },
      "writer_state": {
        "type": "string",
        "enum": [
          "held",
          "unavailable",
          "none"
        ]
      },
      "active": {
        "type": "boolean"
      },
      "capabilities": {
        "$ref": "SessionCapabilities#"
      },
      "provider_auth": {
        "type": "string",
        "enum": [
          "unknown",
          "authenticated",
          "auth_required",
          "expired"
        ]
      }
    },
    "required": [
      "id",
      "etag",
      "project_id",
      "agent_id",
      "provider",
      "binding_mode",
      "thread_id",
      "directory_grant_id",
      "runtime",
      "expected_turn_id",
      "last_trusted_event_at",
      "writer_state",
      "active",
      "capabilities",
      "provider_auth"
    ],
    "additionalProperties": false,
    "$id": "CollaborationSession"
  },
  "SessionCapabilities": {
    "type": "object",
    "properties": {
      "history_read": {
        "type": "boolean"
      },
      "events_read": {
        "type": "boolean"
      },
      "turn_start": {
        "type": "boolean"
      },
      "turn_steer": {
        "type": "boolean"
      },
      "provider_reply": {
        "type": "boolean"
      },
      "resume": {
        "type": "boolean"
      },
      "open_original": {
        "type": "boolean"
      },
      "unavailable_reason": {
        "type": [
          "string",
          "null"
        ]
      },
      "empty_recovery": {
        "type": "boolean"
      }
    },
    "required": [
      "history_read",
      "events_read",
      "turn_start",
      "turn_steer",
      "provider_reply",
      "resume",
      "open_original",
      "unavailable_reason"
    ],
    "additionalProperties": false,
    "$id": "SessionCapabilities"
  },
  "CollaborationSessionListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "CollaborationSession#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "CollaborationSessionListResponse"
  },
  "CollaborationSessionResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "CollaborationSession#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "CollaborationSessionResponse"
  },
  "ContextChanges": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "previous_snapshot_id",
      "current_snapshot_id",
      "previous_sha256",
      "current_sha256",
      "changed_sections"
    ],
    "properties": {
      "previous_snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "current_snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "previous_sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "current_sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "changed_sections": {
        "type": "array",
        "items": {
          "enum": [
            "ticket",
            "instruction",
            "specs",
            "dependencies",
            "repository",
            "ancestors",
            "tool_manifest",
            "reference_ids"
          ]
        }
      }
    },
    "$id": "ContextChanges"
  },
  "ContextChangesResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "ContextChanges#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "ContextChangesResponse"
  },
  "ContextContent": {
    "type": "object",
    "properties": {
      "schema_version": {
        "const": 2
      },
      "ticket": {
        "$ref": "ContextTicket#"
      },
      "instruction": {
        "$ref": "InstructionContent#"
      },
      "specs": {
        "type": "array",
        "items": {
          "$ref": "SpecContent#"
        }
      },
      "dependencies": {
        "type": "array",
        "items": {
          "$ref": "DependencyContent#"
        }
      },
      "repository": {
        "oneOf": [
          {
            "$ref": "RepositoryContent#"
          },
          {
            "type": "null"
          }
        ]
      },
      "ancestors": {
        "type": "array",
        "items": {
          "$ref": "AncestorContent#"
        }
      },
      "tool_manifest": {
        "type": "object",
        "properties": {
          "revision": {
            "type": "integer",
            "minimum": 0
          },
          "sha256": {
            "type": "string",
            "pattern": "^[a-f0-9]{64}$"
          }
        },
        "required": [
          "revision",
          "sha256"
        ],
        "additionalProperties": false
      },
      "reference_ids": {
        "type": "array",
        "items": {
          "type": "string",
          "format": "uuid"
        }
      },
      "default_instruction": {
        "$ref": "InstructionContent#"
      }
    },
    "required": [
      "schema_version",
      "ticket",
      "instruction",
      "specs",
      "dependencies",
      "repository",
      "ancestors",
      "tool_manifest",
      "reference_ids"
    ],
    "additionalProperties": false,
    "$id": "ContextContent"
  },
  "ContextTicket": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "key": {
        "type": "string"
      },
      "task_version": {
        "type": "integer",
        "minimum": 0
      },
      "assignment_epoch": {
        "type": "integer",
        "minimum": 0
      },
      "type": {
        "type": "string",
        "enum": [
          "code",
          "general"
        ]
      },
      "definition": {
        "$ref": "TicketDefinition#"
      },
      "parent_ticket_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      }
    },
    "required": [
      "id",
      "key",
      "task_version",
      "assignment_epoch",
      "type",
      "definition",
      "parent_ticket_id",
      "session_id"
    ],
    "additionalProperties": false,
    "$id": "ContextTicket"
  },
  "InstructionContent": {
    "type": "object",
    "properties": {
      "revision": {
        "type": "integer",
        "minimum": 0
      },
      "body": {
        "type": "string"
      },
      "sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      }
    },
    "required": [
      "revision",
      "body",
      "sha256"
    ],
    "additionalProperties": false,
    "$id": "InstructionContent"
  },
  "SpecContent": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "revision": {
        "type": "integer",
        "minimum": 0
      },
      "body": {
        "type": "string"
      },
      "sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      }
    },
    "required": [
      "id",
      "revision",
      "body",
      "sha256"
    ],
    "additionalProperties": false,
    "$id": "SpecContent"
  },
  "DependencyContent": {
    "type": "object",
    "properties": {
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "completion_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "result_commit": {
        "type": [
          "string",
          "null"
        ]
      },
      "summary": {
        "type": "string"
      },
      "closure_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      }
    },
    "required": [
      "ticket_id",
      "completion_id",
      "result_commit",
      "summary",
      "closure_id"
    ],
    "additionalProperties": false,
    "$id": "DependencyContent"
  },
  "RepositoryContent": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "canonical_url": {
        "type": "string"
      },
      "integration_branch": {
        "type": "string"
      },
      "configuration_revision": {
        "type": "integer",
        "minimum": 0
      },
      "aliases": {
        "type": "array",
        "items": {
          "type": "string"
        },
        "maxItems": 100
      },
      "merge_method": {
        "enum": [
          "merge",
          "squash",
          "rebase"
        ]
      }
    },
    "required": [
      "id",
      "canonical_url",
      "integration_branch",
      "configuration_revision"
    ],
    "additionalProperties": false,
    "$id": "RepositoryContent"
  },
  "ContextSnapshot": {
    "type": "object",
    "properties": {
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "snapshot_sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "content": {
        "$ref": "ContextContent#"
      },
      "ticket": {
        "type": "object",
        "properties": {
          "id": {
            "type": "string",
            "format": "uuid"
          },
          "etag": {
            "type": "string"
          }
        },
        "required": [
          "id",
          "etag"
        ],
        "additionalProperties": false
      }
    },
    "required": [
      "snapshot_id",
      "snapshot_sha256",
      "created_at",
      "content",
      "ticket"
    ],
    "additionalProperties": false,
    "$id": "ContextSnapshot"
  },
  "ContextSnapshotResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "ContextSnapshot#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "ContextSnapshotResponse"
  },
  "DraftPatch": {
    "type": "object",
    "properties": {
      "title": {
        "type": "string"
      },
      "body": {
        "type": "string"
      },
      "archived": {
        "type": "boolean"
      }
    },
    "additionalProperties": false,
    "$id": "DraftPatch"
  },
  "InstructionAck": {
    "type": "object",
    "properties": {
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "session_id": {
        "type": "string",
        "format": "uuid"
      },
      "revision": {
        "type": "integer",
        "minimum": 0
      },
      "sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "acknowledged_at": {
        "type": "string",
        "format": "date-time"
      }
    },
    "required": [
      "project_id",
      "session_id",
      "revision",
      "sha256",
      "acknowledged_at"
    ],
    "additionalProperties": false,
    "$id": "InstructionAck"
  },
  "InstructionAckListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "InstructionAck#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "InstructionAckListResponse"
  },
  "InstructionAckRequest": {
    "type": "object",
    "properties": {
      "session_id": {
        "type": "string",
        "format": "uuid"
      },
      "revision": {
        "type": "integer",
        "minimum": 0
      },
      "sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      }
    },
    "required": [
      "session_id",
      "revision",
      "sha256"
    ],
    "additionalProperties": false,
    "$id": "InstructionAckRequest"
  },
  "InstructionAckResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "InstructionAck#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "InstructionAckResponse"
  },
  "InstructionDocument": {
    "type": "object",
    "properties": {
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "draft_body": {
        "type": [
          "string",
          "null"
        ]
      },
      "published": {
        "oneOf": [
          {
            "$ref": "Revision#"
          },
          {
            "type": "null"
          }
        ]
      },
      "default_body": {
        "type": "string",
        "maxLength": 20000
      }
    },
    "required": [
      "project_id",
      "etag",
      "draft_body",
      "published"
    ],
    "additionalProperties": false,
    "$id": "InstructionDocument"
  },
  "Revision": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "document_id": {
        "type": "string",
        "format": "uuid"
      },
      "revision": {
        "type": "integer",
        "minimum": 0
      },
      "body": {
        "type": "string"
      },
      "sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "published_at": {
        "type": "string",
        "format": "date-time"
      },
      "actor_id": {
        "type": "string",
        "format": "uuid"
      },
      "document_kind": {
        "enum": [
          "instruction",
          "spec"
        ]
      },
      "import_source_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid",
        "readOnly": true
      }
    },
    "required": [
      "id",
      "document_id",
      "revision",
      "body",
      "sha256",
      "published_at",
      "actor_id",
      "document_kind"
    ],
    "additionalProperties": false,
    "$id": "Revision"
  },
  "InstructionDocumentResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "InstructionDocument#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "InstructionDocumentResponse"
  },
  "InstructionPatch": {
    "type": "object",
    "properties": {
      "body": {
        "type": "string"
      }
    },
    "additionalProperties": false,
    "required": [
      "body"
    ],
    "$id": "InstructionPatch"
  },
  "LocalApp": {
    "type": "object",
    "properties": {
      "contract_version": {
        "const": "0.14"
      },
      "lifecycle": {
        "type": "string",
        "enum": [
          "starting",
          "ready",
          "migrating",
          "degraded",
          "stopping"
        ]
      },
      "storage": {
        "type": "string",
        "enum": [
          "sqlite"
        ]
      },
      "installation": {
        "type": "string",
        "enum": [
          "development",
          "installer"
        ]
      },
      "update_state": {
        "type": "string",
        "enum": [
          "current",
          "available",
          "restart_required",
          "unsupported"
        ]
      },
      "capabilities": {
        "$ref": "LocalCapabilities#"
      },
      "platform": {
        "type": "string",
        "enum": [
          "windows",
          "macos",
          "linux"
        ]
      },
      "locale": {
        "type": "string",
        "enum": [
          "zh-CN",
          "en"
        ]
      },
      "data_directory_label": {
        "type": "string"
      },
      "etag": {
        "type": "string"
      }
    },
    "required": [
      "contract_version",
      "lifecycle",
      "storage",
      "installation",
      "update_state",
      "capabilities",
      "platform",
      "locale",
      "data_directory_label",
      "etag"
    ],
    "additionalProperties": false,
    "$id": "LocalApp"
  },
  "LocalCapabilities": {
    "type": "object",
    "properties": {
      "embedded_chat": {
        "type": "boolean"
      },
      "start_turn": {
        "type": "boolean"
      },
      "steer_turn": {
        "type": "boolean"
      },
      "provider_approval": {
        "type": "boolean"
      },
      "desktop_thread_link": {
        "type": "boolean"
      },
      "native_directory_picker": {
        "type": "boolean"
      },
      "backup": {
        "type": "boolean"
      }
    },
    "required": [
      "embedded_chat",
      "start_turn",
      "steer_turn",
      "provider_approval",
      "desktop_thread_link",
      "native_directory_picker",
      "backup"
    ],
    "additionalProperties": false,
    "$id": "LocalCapabilities"
  },
  "LocalAppResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "LocalApp#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "LocalAppResponse"
  },
  "LocalAuth": {
    "type": "object",
    "properties": {
      "authenticated": {
        "type": "boolean"
      },
      "csrf_token": {
        "type": "string"
      },
      "owner_id": {
        "type": "string",
        "format": "uuid"
      },
      "expires_at": {
        "type": "string",
        "format": "date-time"
      }
    },
    "required": [
      "authenticated",
      "csrf_token",
      "owner_id",
      "expires_at"
    ],
    "additionalProperties": false,
    "$id": "LocalAuth"
  },
  "LocalAuthResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "LocalAuth#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "LocalAuthResponse"
  },
  "Node": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "parent_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "title": {
        "type": "string"
      },
      "position": {
        "type": "integer",
        "minimum": 0
      },
      "archived": {
        "type": "boolean"
      },
      "row_version": {
        "type": "integer",
        "minimum": 0
      }
    },
    "required": [
      "id",
      "etag",
      "project_id",
      "parent_id",
      "title",
      "position",
      "archived",
      "row_version"
    ],
    "additionalProperties": false,
    "$id": "Node"
  },
  "NodeCreate": {
    "type": "object",
    "properties": {
      "title": {
        "type": "string"
      },
      "parent_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "position": {
        "type": "integer",
        "minimum": 0
      }
    },
    "additionalProperties": false,
    "required": [
      "title"
    ],
    "$id": "NodeCreate"
  },
  "NodeListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "Node#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "NodeListResponse"
  },
  "NodePatch": {
    "type": "object",
    "properties": {
      "title": {
        "type": "string"
      },
      "parent_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "position": {
        "type": "integer",
        "minimum": 0
      },
      "archived": {
        "type": "boolean"
      }
    },
    "additionalProperties": false,
    "$id": "NodePatch"
  },
  "NodeResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "Node#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "NodeResponse"
  },
  "PrincipalAssignment": {
    "type": "object",
    "properties": {
      "kind": {
        "enum": [
          "owner",
          "agent"
        ]
      },
      "id": {
        "type": "string",
        "format": "uuid"
      }
    },
    "additionalProperties": false,
    "required": [
      "kind",
      "id"
    ],
    "$id": "PrincipalAssignment"
  },
  "Project": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "key": {
        "type": "string"
      },
      "name": {
        "type": "string"
      },
      "description": {
        "type": "string"
      },
      "workspace_id": {
        "type": "string",
        "format": "uuid"
      },
      "default_ticket_type": {
        "type": "string",
        "enum": [
          "code",
          "general"
        ]
      },
      "directory_grant_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "archived": {
        "type": "boolean"
      },
      "background": {
        "$ref": "Background#"
      },
      "row_version": {
        "type": "integer",
        "minimum": 0
      },
      "counts": {
        "type": "object",
        "properties": {
          "todo": {
            "type": "integer",
            "minimum": 0
          },
          "in_progress": {
            "type": "integer",
            "minimum": 0
          },
          "done": {
            "type": "integer",
            "minimum": 0
          }
        },
        "required": [
          "todo",
          "in_progress",
          "done"
        ],
        "additionalProperties": false
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "repository": {
        "oneOf": [
          {
            "$ref": "Repository#"
          },
          {
            "type": "null"
          }
        ]
      },
      "repository_configuration_revision": {
        "type": "integer",
        "minimum": 0,
        "readOnly": true
      },
      "work_summary": {
        "type": "object",
        "additionalProperties": false,
        "properties": {
          "effective_leaves": {
            "type": "integer",
            "minimum": 0
          },
          "done_leaves": {
            "type": "integer",
            "minimum": 0
          },
          "blocked_leaves": {
            "type": "integer",
            "minimum": 0
          },
          "last_report_at": {
            "type": [
              "string",
              "null"
            ],
            "format": "date-time"
          }
        },
        "required": [
          "effective_leaves",
          "done_leaves",
          "blocked_leaves",
          "last_report_at"
        ],
        "readOnly": true
      }
    },
    "required": [
      "id",
      "etag",
      "key",
      "name",
      "description",
      "workspace_id",
      "default_ticket_type",
      "directory_grant_id",
      "archived",
      "background",
      "row_version",
      "counts",
      "created_at"
    ],
    "additionalProperties": false,
    "$id": "Project"
  },
  "Repository": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "canonical_url": {
        "type": "string"
      },
      "provider_repo_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "integration_branch": {
        "type": "string"
      },
      "aliases": {
        "type": "array",
        "items": {
          "type": "string"
        }
      },
      "merge_method": {
        "enum": [
          "merge",
          "squash",
          "rebase"
        ]
      }
    },
    "additionalProperties": false,
    "required": [
      "canonical_url",
      "integration_branch"
    ],
    "$id": "Repository"
  },
  "ProjectCreate": {
    "type": "object",
    "properties": {
      "name": {
        "type": "string",
        "minLength": 1,
        "maxLength": 200
      },
      "key": {
        "type": "string",
        "pattern": "^[A-Z][A-Z0-9]{1,15}$"
      },
      "description": {
        "type": "string"
      },
      "default_ticket_type": {
        "enum": [
          "code",
          "general"
        ]
      },
      "directory_grant_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "background": {
        "$ref": "Background#"
      }
    },
    "additionalProperties": false,
    "required": [
      "name",
      "key",
      "default_ticket_type"
    ],
    "$id": "ProjectCreate"
  },
  "ProjectListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "Project#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "ProjectListResponse"
  },
  "ProjectPatch": {
    "type": "object",
    "properties": {
      "name": {
        "type": "string"
      },
      "description": {
        "type": "string"
      },
      "archived": {
        "type": "boolean"
      },
      "repository": {
        "$ref": "Repository#"
      },
      "directory_grant_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "background": {
        "$ref": "Background#"
      }
    },
    "additionalProperties": false,
    "$id": "ProjectPatch"
  },
  "ProjectResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "Project#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "ProjectResponse"
  },
  "PublishRequest": {
    "type": "object",
    "properties": {
      "change_note": {
        "type": "string"
      }
    },
    "additionalProperties": false,
    "required": [
      "change_note"
    ],
    "$id": "PublishRequest"
  },
  "ReasonRequest": {
    "type": "object",
    "properties": {
      "reason": {
        "type": "string"
      }
    },
    "additionalProperties": false,
    "required": [
      "reason"
    ],
    "$id": "ReasonRequest"
  },
  "RevisionResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "Revision#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "RevisionResponse"
  },
  "ScopeProgress": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "counts",
      "total_leaves",
      "done_leaves",
      "ratio"
    ],
    "properties": {
      "counts": {
        "type": "object",
        "additionalProperties": false,
        "required": [
          "todo",
          "in_progress",
          "done"
        ],
        "properties": {
          "todo": {
            "type": "integer",
            "minimum": 0
          },
          "in_progress": {
            "type": "integer",
            "minimum": 0
          },
          "done": {
            "type": "integer",
            "minimum": 0
          }
        }
      },
      "total_leaves": {
        "type": "integer",
        "minimum": 0
      },
      "done_leaves": {
        "type": "integer",
        "minimum": 0
      },
      "ratio": {
        "type": [
          "number",
          "null"
        ],
        "minimum": 0,
        "maximum": 1
      }
    },
    "$id": "ScopeProgress"
  },
  "ScopeProgressResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "ScopeProgress#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "ScopeProgressResponse"
  },
  "SessionCreate": {
    "type": "object",
    "properties": {
      "agent_id": {
        "type": "string",
        "format": "uuid"
      },
      "provider": {
        "type": "string",
        "enum": [
          "codex",
          "link_only",
          "external"
        ]
      },
      "binding_mode": {
        "type": "string",
        "enum": [
          "managed",
          "external_import",
          "link_only"
        ]
      },
      "directory_grant_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "external_thread_id": {
        "type": [
          "string",
          "null"
        ]
      }
    },
    "required": [
      "agent_id",
      "provider",
      "binding_mode",
      "directory_grant_id"
    ],
    "additionalProperties": false,
    "$id": "SessionCreate"
  },
  "SessionCredential": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "agent_id": {
        "type": "string",
        "format": "uuid"
      },
      "prefix": {
        "type": "string"
      },
      "token_secret": {
        "type": [
          "string",
          "null"
        ]
      },
      "secret_reissue_required": {
        "type": "boolean"
      },
      "expires_at": {
        "type": "string",
        "format": "date-time"
      },
      "revoked": {
        "type": "boolean"
      },
      "session_id": {
        "type": "string",
        "format": "uuid"
      },
      "token_id": {
        "type": "string",
        "format": "uuid"
      }
    },
    "required": [
      "id",
      "etag",
      "agent_id",
      "prefix",
      "token_secret",
      "secret_reissue_required",
      "expires_at",
      "revoked",
      "session_id",
      "token_id"
    ],
    "additionalProperties": false,
    "$id": "SessionCredential"
  },
  "SessionCredentialCreate": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "token_id"
    ],
    "properties": {
      "token_id": {
        "type": "string",
        "format": "uuid"
      },
      "expires_at": {
        "type": "string",
        "format": "date-time"
      }
    },
    "$id": "SessionCredentialCreate"
  },
  "SessionCredentialListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "SessionCredential#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "SessionCredentialListResponse"
  },
  "SessionCredentialResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "SessionCredential#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "SessionCredentialResponse"
  },
  "SpecCreate": {
    "type": "object",
    "properties": {
      "title": {
        "type": "string"
      },
      "node_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "body": {
        "type": "string"
      }
    },
    "additionalProperties": false,
    "required": [
      "title",
      "body"
    ],
    "$id": "SpecCreate"
  },
  "SpecDocument": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "title": {
        "type": "string"
      },
      "draft_body": {
        "type": [
          "string",
          "null"
        ]
      },
      "published_revision": {
        "type": [
          "integer",
          "null"
        ]
      },
      "archived": {
        "type": "boolean"
      },
      "source_reference_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "language": {
        "type": "string"
      },
      "node_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "import_source": {
        "oneOf": [
          {
            "$ref": "SpecImportSourceMeta#"
          },
          {
            "type": "null"
          }
        ],
        "readOnly": true
      }
    },
    "required": [
      "id",
      "etag",
      "project_id",
      "title",
      "draft_body",
      "published_revision",
      "archived",
      "source_reference_id",
      "language",
      "node_id"
    ],
    "additionalProperties": false,
    "$id": "SpecDocument"
  },
  "SpecImportSourceMeta": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "spec_id": {
        "type": "string",
        "format": "uuid"
      },
      "kind": {
        "type": "string",
        "enum": [
          "pasted_text"
        ]
      },
      "label": {
        "type": "string"
      },
      "sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "normalized_sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "actor_id": {
        "type": "string",
        "format": "uuid"
      },
      "session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "source_reference": {
        "$ref": "ReferenceSourceSnapshot#"
      }
    },
    "required": [
      "id",
      "spec_id",
      "kind",
      "label",
      "sha256",
      "normalized_sha256",
      "created_at",
      "actor_id",
      "session_id"
    ],
    "$id": "SpecImportSourceMeta"
  },
  "ReferenceSourceSnapshot": {
    "type": [
      "object",
      "null"
    ],
    "additionalProperties": false,
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "kind": {
        "type": "string",
        "enum": [
          "url",
          "file",
          "model",
          "image",
          "book",
          "document"
        ]
      },
      "locator": {
        "type": "string",
        "minLength": 1,
        "maxLength": 4000
      },
      "provenance": {
        "type": "string",
        "minLength": 1,
        "maxLength": 4000
      },
      "access_condition": {
        "type": "string",
        "minLength": 1,
        "maxLength": 4000
      },
      "language": {
        "type": "string",
        "minLength": 1,
        "maxLength": 64
      }
    },
    "required": [
      "id",
      "etag",
      "kind",
      "locator",
      "provenance",
      "access_condition",
      "language"
    ],
    "$id": "ReferenceSourceSnapshot"
  },
  "SpecDocumentListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "SpecDocument#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "SpecDocumentListResponse"
  },
  "SpecDocumentResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "SpecDocument#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "SpecDocumentResponse"
  },
  "SpecImportRequest": {
    "type": "object",
    "properties": {
      "title": {
        "type": "string"
      },
      "body": {
        "type": "string"
      },
      "source_reference_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "language": {
        "type": "string"
      },
      "source_label": {
        "type": "string",
        "minLength": 1,
        "maxLength": 200
      }
    },
    "required": [
      "title",
      "body",
      "source_reference_id",
      "language"
    ],
    "additionalProperties": false,
    "$id": "SpecImportRequest"
  },
  "Ticket": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "parent_ticket_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "node_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "key": {
        "type": "string"
      },
      "title": {
        "type": "string"
      },
      "type": {
        "type": "string",
        "enum": [
          "code",
          "general"
        ]
      },
      "state": {
        "type": "string",
        "enum": [
          "backlog",
          "todo",
          "in_progress",
          "blocked",
          "done",
          "cancelled"
        ]
      },
      "board_column": {
        "type": "string",
        "enum": [
          "todo",
          "in_progress",
          "done"
        ]
      },
      "definition": {
        "$ref": "TicketDefinition#"
      },
      "task_version": {
        "type": "integer",
        "minimum": 0
      },
      "row_version": {
        "type": "integer",
        "minimum": 0
      },
      "assignment_epoch": {
        "type": "integer",
        "minimum": 0
      },
      "assignee": {
        "oneOf": [
          {
            "$ref": "PrincipalAssignment#"
          },
          {
            "type": "null"
          }
        ]
      },
      "session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "completion_gate": {
        "type": "string",
        "enum": [
          "work_completed",
          "merged"
        ]
      },
      "priority": {
        "type": "string",
        "enum": [
          "P0",
          "P1",
          "P2",
          "P3"
        ]
      },
      "position": {
        "type": "integer",
        "minimum": 0
      },
      "archived": {
        "type": "boolean"
      },
      "attention": {
        "$ref": "Attention#"
      },
      "closure_valid": {
        "type": "boolean"
      },
      "has_children": {
        "type": "boolean",
        "readOnly": true
      },
      "tags": {
        "type": "array",
        "maxItems": 20,
        "items": {
          "type": "string",
          "minLength": 1,
          "maxLength": 50
        }
      },
      "blockage": {
        "oneOf": [
          {
            "$ref": "TicketBlockage#"
          },
          {
            "type": "null"
          }
        ],
        "readOnly": true
      },
      "work_branch": {
        "type": [
          "string",
          "null"
        ],
        "maxLength": 200,
        "description": "Optional integration work branch for this subproject; children target the nearest parent work branch."
      }
    },
    "required": [
      "id",
      "etag",
      "project_id",
      "parent_ticket_id",
      "node_id",
      "key",
      "title",
      "type",
      "state",
      "board_column",
      "definition",
      "task_version",
      "row_version",
      "assignment_epoch",
      "assignee",
      "session_id",
      "completion_gate",
      "priority",
      "position",
      "archived",
      "attention",
      "closure_valid"
    ],
    "additionalProperties": false,
    "$id": "Ticket"
  },
  "TicketBlockage": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "reason": {
        "type": "string"
      },
      "unblock_condition": {
        "type": [
          "string",
          "null"
        ]
      },
      "next_step": {
        "type": [
          "string",
          "null"
        ]
      }
    },
    "required": [
      "reason",
      "unblock_condition",
      "next_step"
    ],
    "$id": "TicketBlockage"
  },
  "TicketCreate": {
    "type": "object",
    "properties": {
      "title": {
        "type": "string",
        "minLength": 1,
        "maxLength": 200
      },
      "type": {
        "enum": [
          "code",
          "general"
        ]
      },
      "node_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "definition": {
        "$ref": "TicketDefinition#"
      },
      "completion_gate": {
        "enum": [
          "work_completed",
          "merged"
        ]
      },
      "priority": {
        "enum": [
          "P0",
          "P1",
          "P2",
          "P3"
        ]
      },
      "parent_ticket_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "tags": {
        "type": "array",
        "maxItems": 20,
        "items": {
          "type": "string",
          "minLength": 1,
          "maxLength": 50
        }
      },
      "work_branch": {
        "type": [
          "string",
          "null"
        ],
        "maxLength": 200,
        "description": "Optional integration work branch for this subproject; children target the nearest parent work branch."
      }
    },
    "additionalProperties": false,
    "required": [
      "title"
    ],
    "description": "parent_ticket_id must be same-project and non-active; ordinary creation rejects active parent with ACTIVE_EXECUTION. Only the atomic split command can convert an active leaf into a parent.",
    "$id": "TicketCreate"
  },
  "TicketListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "Ticket#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "TicketListResponse"
  },
  "TicketPatch": {
    "type": "object",
    "properties": {
      "title": {
        "type": "string"
      },
      "node_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "definition": {
        "$ref": "TicketDefinition#"
      },
      "completion_gate": {
        "enum": [
          "work_completed",
          "merged"
        ]
      },
      "priority": {
        "enum": [
          "P0",
          "P1",
          "P2",
          "P3"
        ]
      },
      "position": {
        "type": "integer",
        "minimum": 0
      },
      "archived": {
        "type": "boolean"
      },
      "assignee": {
        "oneOf": [
          {
            "$ref": "PrincipalAssignment#"
          },
          {
            "type": "null"
          }
        ]
      },
      "parent_ticket_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "tags": {
        "type": "array",
        "maxItems": 20,
        "items": {
          "type": "string",
          "minLength": 1,
          "maxLength": 50
        }
      },
      "work_branch": {
        "type": [
          "string",
          "null"
        ],
        "maxLength": 200,
        "description": "Optional integration work branch for this subproject; children target the nearest parent work branch."
      }
    },
    "additionalProperties": false,
    "$id": "TicketPatch"
  },
  "TicketResponse": {
    "$id": "TicketResponse",
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "data": {
        "$ref": "Ticket#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ]
  },
  "Token": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "agent_id": {
        "type": "string",
        "format": "uuid"
      },
      "prefix": {
        "type": "string"
      },
      "token_secret": {
        "type": [
          "string",
          "null"
        ]
      },
      "secret_reissue_required": {
        "type": "boolean"
      },
      "expires_at": {
        "type": "string",
        "format": "date-time"
      },
      "revoked": {
        "type": "boolean"
      },
      "project_grants": {
        "type": "array",
        "items": {
          "type": "object",
          "properties": {
            "project_id": {
              "type": "string",
              "format": "uuid"
            },
            "scopes": {
              "type": "array",
              "items": {
                "enum": [
                  "read",
                  "plan:write",
                  "project:create",
                  "instruction:publish",
                  "review:write",
                  "claim",
                  "execution:start",
                  "execution:report",
                  "execution:complete",
                  "retro:write"
                ]
              }
            }
          },
          "additionalProperties": false,
          "required": [
            "project_id",
            "scopes"
          ]
        }
      }
    },
    "required": [
      "id",
      "etag",
      "agent_id",
      "prefix",
      "token_secret",
      "secret_reissue_required",
      "expires_at",
      "revoked"
    ],
    "additionalProperties": false,
    "$id": "Token"
  },
  "TokenCreate": {
    "type": "object",
    "properties": {
      "project_grants": {
        "type": "array",
        "items": {
          "type": "object",
          "properties": {
            "project_id": {
              "type": "string",
              "format": "uuid"
            },
            "scopes": {
              "type": "array",
              "items": {
                "enum": [
                  "read",
                  "plan:write",
                  "project:create",
                  "instruction:publish",
                  "review:write",
                  "claim",
                  "execution:start",
                  "execution:report",
                  "execution:complete",
                  "retro:write"
                ]
              }
            }
          },
          "additionalProperties": false,
          "required": [
            "project_id",
            "scopes"
          ]
        }
      },
      "expires_at": {
        "type": "string",
        "format": "date-time"
      },
      "rotate_token_id": {
        "type": "string",
        "format": "uuid"
      }
    },
    "additionalProperties": false,
    "required": [
      "project_grants"
    ],
    "$id": "TokenCreate"
  },
  "TokenListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "Token#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "TokenListResponse"
  },
  "TokenResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "Token#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "TokenResponse"
  },
  "ToolEntry": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "kind": {
        "type": "string",
        "enum": [
          "skill",
          "mcp"
        ]
      },
      "name": {
        "type": "string"
      },
      "version": {
        "type": "string"
      },
      "source": {
        "type": "string"
      },
      "content_sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "required": {
        "type": "boolean"
      },
      "purpose": {
        "type": "string",
        "minLength": 1,
        "maxLength": 1000
      },
      "adapters": {
        "type": "array",
        "minItems": 1,
        "maxItems": 2,
        "uniqueItems": true,
        "items": {
          "enum": [
            "codex",
            "link_only"
          ]
        }
      }
    },
    "required": [
      "id",
      "etag",
      "kind",
      "name",
      "version",
      "source",
      "content_sha256",
      "required",
      "purpose",
      "adapters"
    ],
    "additionalProperties": false,
    "$id": "ToolEntry"
  },
  "ToolEntryInput": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "kind": {
        "type": "string",
        "enum": [
          "skill",
          "mcp"
        ]
      },
      "name": {
        "type": "string"
      },
      "version": {
        "type": "string"
      },
      "source": {
        "type": "string"
      },
      "content_sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "required": {
        "type": "boolean"
      },
      "purpose": {
        "type": "string",
        "minLength": 1,
        "maxLength": 1000
      },
      "adapters": {
        "type": "array",
        "minItems": 1,
        "maxItems": 2,
        "uniqueItems": true,
        "items": {
          "enum": [
            "codex",
            "link_only"
          ]
        }
      }
    },
    "required": [
      "kind",
      "name",
      "version",
      "source",
      "content_sha256",
      "required",
      "purpose"
    ],
    "additionalProperties": false,
    "$id": "ToolEntryInput"
  },
  "ToolEnvironmentReport": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "id",
      "etag",
      "project_id",
      "session_id",
      "manifest_revision",
      "actor_id",
      "source",
      "reported_at",
      "observations",
      "readiness"
    ],
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "session_id": {
        "type": "string",
        "format": "uuid"
      },
      "manifest_revision": {
        "type": "integer",
        "minimum": 0
      },
      "actor_id": {
        "type": "string",
        "format": "uuid"
      },
      "source": {
        "enum": [
          "session_reported",
          "owner_confirmed",
          "native_observed"
        ]
      },
      "reported_at": {
        "type": "string",
        "format": "date-time"
      },
      "observations": {
        "type": "array",
        "items": {
          "$ref": "ToolObservation#"
        }
      },
      "readiness": {
        "$ref": "ToolReadiness#"
      }
    },
    "$id": "ToolEnvironmentReport"
  },
  "ToolObservation": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "entry_id",
      "availability",
      "observed_version",
      "observed_sha256",
      "auth_state"
    ],
    "properties": {
      "entry_id": {
        "type": "string",
        "format": "uuid"
      },
      "availability": {
        "enum": [
          "available",
          "missing",
          "unsupported",
          "error"
        ]
      },
      "observed_version": {
        "type": [
          "string",
          "null"
        ],
        "maxLength": 128
      },
      "observed_sha256": {
        "type": [
          "string",
          "null"
        ],
        "pattern": "^[a-f0-9]{64}$"
      },
      "auth_state": {
        "enum": [
          "unknown",
          "not_required",
          "authenticated",
          "missing",
          "expired"
        ]
      }
    },
    "$id": "ToolObservation"
  },
  "ToolReadiness": {
    "type": "object",
    "properties": {
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "session_id": {
        "type": "string",
        "format": "uuid"
      },
      "manifest_revision": {
        "type": "integer",
        "minimum": 0
      },
      "checked_at": {
        "type": "string",
        "format": "date-time"
      },
      "items": {
        "type": "array",
        "items": {
          "type": "object",
          "properties": {
            "entry_id": {
              "type": "string",
              "format": "uuid"
            },
            "state": {
              "type": "string",
              "enum": [
                "unknown",
                "ready",
                "missing",
                "version_mismatch",
                "auth_required",
                "unsupported",
                "error"
              ]
            },
            "auth_state": {
              "type": "string",
              "enum": [
                "unknown",
                "not_required",
                "authenticated",
                "missing",
                "expired"
              ]
            },
            "detail": {
              "type": "string"
            },
            "observed_version": {
              "type": [
                "string",
                "null"
              ]
            },
            "observed_sha256": {
              "type": [
                "string",
                "null"
              ],
              "pattern": "^[a-f0-9]{64}$"
            },
            "applicable": {
              "type": "boolean"
            },
            "required": {
              "type": "boolean"
            }
          },
          "required": [
            "entry_id",
            "state",
            "auth_state",
            "detail",
            "observed_version",
            "observed_sha256",
            "applicable",
            "required"
          ],
          "additionalProperties": false
        }
      },
      "required_ready": {
        "type": "boolean"
      },
      "source": {
        "enum": [
          "unobserved",
          "session_reported",
          "owner_confirmed",
          "native_observed"
        ]
      },
      "source_report_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      }
    },
    "required": [
      "project_id",
      "session_id",
      "manifest_revision",
      "checked_at",
      "items",
      "required_ready",
      "source",
      "source_report_id"
    ],
    "additionalProperties": false,
    "$id": "ToolReadiness"
  },
  "ToolEnvironmentReportListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "ToolEnvironmentReport#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "ToolEnvironmentReportListResponse"
  },
  "ToolEnvironmentReportResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "ToolEnvironmentReport#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "ToolEnvironmentReportResponse"
  },
  "ToolManifest": {
    "type": "object",
    "properties": {
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "revision": {
        "type": "integer",
        "minimum": 0
      },
      "etag": {
        "type": "string"
      },
      "sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "entries": {
        "type": "array",
        "items": {
          "$ref": "ToolEntry#"
        }
      }
    },
    "required": [
      "project_id",
      "revision",
      "etag",
      "sha256",
      "entries"
    ],
    "additionalProperties": false,
    "$id": "ToolManifest"
  },
  "ToolManifestResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "ToolManifest#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "ToolManifestResponse"
  },
  "ToolManifestUpdate": {
    "type": "object",
    "properties": {
      "entries": {
        "type": "array",
        "maxItems": 100,
        "items": {
          "$ref": "ToolEntryInput#"
        }
      }
    },
    "required": [
      "entries"
    ],
    "additionalProperties": false,
    "$id": "ToolManifestUpdate"
  },
  "ToolReadinessRequest": {
    "type": "object",
    "properties": {
      "session_id": {
        "type": "string",
        "format": "uuid"
      },
      "manifest_revision": {
        "type": "integer",
        "minimum": 0
      }
    },
    "required": [
      "session_id",
      "manifest_revision"
    ],
    "additionalProperties": false,
    "$id": "ToolReadinessRequest"
  },
  "ToolReadinessResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "ToolReadiness#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "ToolReadinessResponse"
  },
  "ToolReportRequest": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "manifest_revision",
      "observations"
    ],
    "properties": {
      "manifest_revision": {
        "type": "integer",
        "minimum": 0
      },
      "observations": {
        "type": "array",
        "maxItems": 100,
        "items": {
          "$ref": "ToolObservation#"
        }
      }
    },
    "$id": "ToolReportRequest"
  },
  "ToolSync": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "session_id": {
        "type": "string",
        "format": "uuid"
      },
      "manifest_revision": {
        "type": "integer",
        "minimum": 0
      },
      "authorization": {
        "type": "string",
        "enum": [
          "existing_project_grant",
          "owner_once"
        ]
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "outcomes": {
        "type": "array",
        "items": {
          "type": "object",
          "properties": {
            "entry_id": {
              "type": "string",
              "format": "uuid"
            },
            "source": {
              "type": "string"
            },
            "expected_version": {
              "type": "string"
            },
            "observed_version": {
              "type": [
                "string",
                "null"
              ]
            },
            "expected_sha256": {
              "type": "string",
              "pattern": "^[a-f0-9]{64}$"
            },
            "observed_sha256": {
              "type": [
                "string",
                "null"
              ],
              "pattern": "^[a-f0-9]{64}$"
            },
            "download_state": {
              "type": "string",
              "enum": [
                "not_needed",
                "downloaded",
                "failed",
                "not_authorized"
              ]
            },
            "install_state": {
              "type": "string",
              "enum": [
                "not_needed",
                "installed",
                "failed",
                "not_authorized"
              ]
            },
            "auth_state": {
              "type": "string",
              "enum": [
                "unknown",
                "not_required",
                "authenticated",
                "missing",
                "expired"
              ]
            },
            "readiness": {
              "type": "string",
              "enum": [
                "unknown",
                "ready",
                "missing",
                "version_mismatch",
                "auth_required",
                "unsupported",
                "error"
              ]
            },
            "detail": {
              "type": "string"
            },
            "observation_source": {
              "enum": [
                "unobserved",
                "session_reported",
                "owner_confirmed",
                "native_observed"
              ]
            }
          },
          "required": [
            "entry_id",
            "source",
            "expected_version",
            "observed_version",
            "expected_sha256",
            "observed_sha256",
            "download_state",
            "install_state",
            "auth_state",
            "readiness",
            "detail",
            "observation_source"
          ],
          "additionalProperties": false
        }
      }
    },
    "required": [
      "id",
      "etag",
      "project_id",
      "session_id",
      "manifest_revision",
      "authorization",
      "created_at",
      "outcomes"
    ],
    "additionalProperties": false,
    "$id": "ToolSync"
  },
  "ToolSyncGrant": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "id",
      "etag",
      "project_id",
      "manifest_revision",
      "entry_ids",
      "created_at",
      "revoked"
    ],
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "manifest_revision": {
        "type": "integer",
        "minimum": 0
      },
      "entry_ids": {
        "type": "array",
        "items": {
          "type": "string",
          "format": "uuid"
        }
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "revoked": {
        "type": "boolean"
      }
    },
    "$id": "ToolSyncGrant"
  },
  "ToolSyncGrantRequest": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "manifest_revision",
      "entry_ids"
    ],
    "properties": {
      "manifest_revision": {
        "type": "integer",
        "minimum": 0
      },
      "entry_ids": {
        "type": "array",
        "minItems": 1,
        "maxItems": 100,
        "uniqueItems": true,
        "items": {
          "type": "string",
          "format": "uuid"
        }
      }
    },
    "$id": "ToolSyncGrantRequest"
  },
  "ToolSyncGrantResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "ToolSyncGrant#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "ToolSyncGrantResponse"
  },
  "ToolSyncRequest": {
    "type": "object",
    "properties": {
      "session_id": {
        "type": "string",
        "format": "uuid"
      },
      "manifest_revision": {
        "type": "integer",
        "minimum": 0
      },
      "entry_ids": {
        "type": "array",
        "items": {
          "type": "string",
          "format": "uuid"
        }
      },
      "authorization": {
        "type": "string",
        "enum": [
          "existing_project_grant",
          "owner_once"
        ]
      }
    },
    "required": [
      "session_id",
      "manifest_revision",
      "entry_ids",
      "authorization"
    ],
    "additionalProperties": false,
    "$id": "ToolSyncRequest"
  },
  "ToolSyncResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "ToolSync#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "ToolSyncResponse"
  },
  "TransitionRequest": {
    "type": "object",
    "properties": {
      "action": {
        "enum": [
          "prepare",
          "block_before_start",
          "unblock_before_start",
          "cancel",
          "reopen"
        ]
      },
      "reason": {
        "type": "string"
      },
      "unblock_condition": {
        "type": "string"
      }
    },
    "additionalProperties": false,
    "required": [
      "action"
    ],
    "$id": "TransitionRequest"
  },
  "ToolSyncGrantListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "ToolSyncGrant#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "ToolSyncGrantListResponse"
  },
  "ClaimRequest": {
    "type": "object",
    "properties": {
      "session_id": {
        "type": "string",
        "format": "uuid"
      },
      "expected_assignment_epoch": {
        "type": "integer",
        "minimum": 0
      },
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      }
    },
    "required": [
      "session_id",
      "expected_assignment_epoch",
      "snapshot_id"
    ],
    "additionalProperties": false,
    "$id": "ClaimRequest"
  },
  "StartRequest": {
    "type": "object",
    "properties": {
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "expected_assignment_epoch": {
        "type": "integer",
        "minimum": 0
      },
      "workspace_report": {
        "$ref": "WorkspaceReport#"
      }
    },
    "additionalProperties": false,
    "required": [
      "snapshot_id",
      "expected_assignment_epoch",
      "workspace_report"
    ],
    "$id": "StartRequest"
  },
  "WorkspaceReport": {
    "type": "object",
    "properties": {
      "host_label": {
        "type": "string"
      },
      "workspace_label": {
        "type": "string"
      },
      "workspace_mode": {
        "enum": [
          "filesystem",
          "logical"
        ],
        "default": "filesystem"
      },
      "repository_id": {
        "type": "string",
        "format": "uuid"
      },
      "repository_identity_match": {
        "type": "boolean"
      },
      "branch": {
        "type": "string"
      },
      "base_commit": {
        "type": "string",
        "pattern": "^(?:[a-fA-F0-9]{40}|[a-fA-F0-9]{64})$"
      },
      "dirty": {
        "type": "boolean"
      },
      "dirty_handling": {
        "type": "string"
      },
      "dependency_checks": {
        "type": "array",
        "items": {
          "$ref": "DependencyCheck#"
        }
      },
      "checks_summary": {
        "type": "string"
      }
    },
    "additionalProperties": false,
    "required": [
      "host_label",
      "workspace_label",
      "checks_summary"
    ],
    "$id": "WorkspaceReport"
  },
  "DependencyCheck": {
    "type": "object",
    "properties": {
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "completion_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "included": {
        "type": "boolean"
      },
      "evidence": {
        "type": "string"
      },
      "closure_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      }
    },
    "additionalProperties": false,
    "required": [
      "ticket_id",
      "included",
      "evidence"
    ],
    "oneOf": [
      {
        "required": [
          "completion_id"
        ],
        "properties": {
          "completion_id": {
            "type": "string",
            "format": "uuid"
          },
          "closure_id": {
            "type": "null"
          }
        },
        "type": "object"
      },
      {
        "required": [
          "closure_id"
        ],
        "properties": {
          "closure_id": {
            "type": "string",
            "format": "uuid"
          },
          "completion_id": {
            "type": "null"
          }
        },
        "type": "object"
      }
    ],
    "$id": "DependencyCheck"
  },
  "ExecutionResultResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "ExecutionResult#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "ExecutionResultResponse"
  },
  "ExecutionResult": {
    "type": "object",
    "properties": {
      "execution": {
        "$ref": "Execution#"
      },
      "ticket": {
        "$ref": "Ticket#"
      },
      "completion_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      }
    },
    "required": [
      "execution",
      "ticket",
      "completion_id"
    ],
    "additionalProperties": false,
    "$id": "ExecutionResult"
  },
  "Execution": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "actor_id": {
        "type": "string",
        "format": "uuid"
      },
      "assignment_epoch": {
        "type": "integer",
        "minimum": 0
      },
      "state": {
        "type": "string",
        "enum": [
          "active",
          "completed",
          "handed_off",
          "stopped",
          "cancelled"
        ]
      },
      "started_at": {
        "type": "string",
        "format": "date-time"
      },
      "ended_at": {
        "type": [
          "string",
          "null"
        ],
        "format": "date-time"
      },
      "acked_snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "base_snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "workspace_report": {
        "$ref": "WorkspaceReport#"
      },
      "last_report_at": {
        "type": [
          "string",
          "null"
        ],
        "format": "date-time"
      },
      "handoff": {
        "oneOf": [
          {
            "type": "object",
            "properties": {
              "summary": {
                "type": "string"
              },
              "source_refs": {
                "type": "array",
                "items": {
                  "type": "string"
                }
              },
              "dirty_handling": {
                "type": "string"
              },
              "tests": {
                "type": "string"
              },
              "remaining": {
                "type": "string"
              },
              "external_actions": {
                "type": "string"
              },
              "next_step": {
                "type": "string"
              }
            },
            "additionalProperties": false,
            "required": [
              "summary",
              "source_refs",
              "dirty_handling",
              "tests",
              "remaining",
              "external_actions",
              "next_step"
            ]
          },
          {
            "type": "null"
          }
        ]
      },
      "blockage": {
        "type": "object",
        "additionalProperties": false,
        "required": [
          "reason",
          "unblock_condition",
          "next_step",
          "blocked_at",
          "resolved_at"
        ],
        "properties": {
          "reason": {
            "type": "string"
          },
          "unblock_condition": {
            "type": "string"
          },
          "next_step": {
            "type": "string"
          },
          "blocked_at": {
            "type": "string",
            "format": "date-time"
          },
          "resolved_at": {
            "type": [
              "string",
              "null"
            ],
            "format": "date-time"
          }
        }
      },
      "integration_target": {
        "readOnly": true,
        "oneOf": [
          {
            "type": "object",
            "additionalProperties": false,
            "required": [
              "snapshot_id",
              "repository_id",
              "repository_configuration_revision",
              "integration_branch"
            ],
            "properties": {
              "snapshot_id": {
                "type": "string",
                "format": "uuid"
              },
              "repository_id": {
                "type": "string",
                "format": "uuid"
              },
              "repository_configuration_revision": {
                "type": "integer",
                "minimum": 0
              },
              "integration_branch": {
                "type": "string"
              }
            }
          },
          {
            "type": "null"
          }
        ]
      }
    },
    "required": [
      "id",
      "etag",
      "ticket_id",
      "actor_id",
      "assignment_epoch",
      "state",
      "started_at",
      "ended_at",
      "acked_snapshot_id",
      "base_snapshot_id",
      "workspace_report",
      "last_report_at"
    ],
    "additionalProperties": false,
    "$id": "Execution"
  },
  "SplitRequest": {
    "type": "object",
    "properties": {
      "confirm_stop_and_split": {
        "const": true
      },
      "expected_execution_id": {
        "type": "string",
        "format": "uuid"
      },
      "expected_assignment_epoch": {
        "type": "integer",
        "minimum": 0
      },
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "reason": {
        "type": "string",
        "minLength": 1,
        "maxLength": 200000
      },
      "handoff_text": {
        "type": "string",
        "minLength": 1,
        "maxLength": 200000
      },
      "children": {
        "type": "array",
        "minItems": 1,
        "maxItems": 50,
        "items": {
          "$ref": "SplitChildDefinition#"
        }
      }
    },
    "required": [
      "confirm_stop_and_split",
      "expected_execution_id",
      "expected_assignment_epoch",
      "snapshot_id",
      "session_id",
      "reason",
      "handoff_text",
      "children"
    ],
    "additionalProperties": false,
    "$id": "SplitRequest"
  },
  "SplitChildDefinition": {
    "type": "object",
    "properties": {
      "title": {
        "type": "string",
        "minLength": 1,
        "maxLength": 200
      },
      "type": {
        "enum": [
          "code",
          "general"
        ]
      },
      "definition": {
        "$ref": "TicketDefinition#"
      },
      "completion_gate": {
        "enum": [
          "work_completed",
          "merged"
        ]
      },
      "priority": {
        "enum": [
          "P0",
          "P1",
          "P2",
          "P3"
        ]
      }
    },
    "additionalProperties": false,
    "required": [
      "title",
      "type",
      "definition",
      "completion_gate",
      "priority"
    ],
    "$id": "SplitChildDefinition"
  },
  "SplitResultResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "SplitResult#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "SplitResultResponse"
  },
  "SplitResult": {
    "type": "object",
    "properties": {
      "parent": {
        "$ref": "Ticket#"
      },
      "children": {
        "type": "array",
        "minItems": 1,
        "maxItems": 50,
        "items": {
          "$ref": "Ticket#"
        }
      },
      "ended_execution": {
        "$ref": "Execution#"
      }
    },
    "required": [
      "parent",
      "children",
      "ended_execution"
    ],
    "additionalProperties": false,
    "$id": "SplitResult"
  },
  "ExecutionListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "Execution#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "ExecutionListResponse"
  },
  "ProgressRequest": {
    "type": "object",
    "properties": {
      "expected_assignment_epoch": {
        "type": "integer",
        "minimum": 0
      },
      "summary": {
        "type": "string",
        "minLength": 1,
        "maxLength": 8000
      },
      "next_step": {
        "type": "string"
      },
      "evidence": {
        "type": "array",
        "items": {
          "$ref": "ArtifactRef#"
        }
      },
      "client_reported_at": {
        "type": "string",
        "format": "date-time"
      }
    },
    "additionalProperties": false,
    "required": [
      "expected_assignment_epoch",
      "summary"
    ],
    "$id": "ProgressRequest"
  },
  "ArtifactRef": {
    "type": "object",
    "properties": {
      "kind": {
        "enum": [
          "commit",
          "document",
          "log",
          "report",
          "other"
        ]
      },
      "uri": {
        "type": "string"
      },
      "checksum": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      }
    },
    "additionalProperties": false,
    "required": [
      "kind",
      "uri"
    ],
    "$id": "ArtifactRef"
  },
  "ProgressEntryResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "ProgressEntry#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "ProgressEntryResponse"
  },
  "ProgressEntry": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "execution_id": {
        "type": "string",
        "format": "uuid"
      },
      "summary": {
        "type": "string"
      },
      "context_stale": {
        "type": "boolean"
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "next_step": {
        "type": [
          "string",
          "null"
        ]
      },
      "evidence": {
        "type": "array",
        "items": {
          "$ref": "ArtifactRef#"
        }
      },
      "actor_id": {
        "type": "string",
        "format": "uuid"
      },
      "client_reported_at": {
        "type": [
          "string",
          "null"
        ],
        "format": "date-time"
      },
      "source": {
        "enum": [
          "owner_confirmed",
          "session_reported"
        ]
      },
      "session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      }
    },
    "required": [
      "id",
      "etag",
      "execution_id",
      "summary",
      "context_stale",
      "created_at",
      "next_step",
      "evidence",
      "actor_id",
      "client_reported_at",
      "source",
      "session_id"
    ],
    "additionalProperties": false,
    "$id": "ProgressEntry"
  },
  "ProgressEntryListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "ProgressEntry#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "ProgressEntryListResponse"
  },
  "AckRequest": {
    "type": "object",
    "properties": {
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "expected_assignment_epoch": {
        "type": "integer",
        "minimum": 0
      },
      "workspace_report": {
        "$ref": "WorkspaceReport#"
      }
    },
    "additionalProperties": false,
    "required": [
      "snapshot_id",
      "expected_assignment_epoch",
      "workspace_report"
    ],
    "$id": "AckRequest"
  },
  "BlockRequest": {
    "type": "object",
    "properties": {
      "expected_assignment_epoch": {
        "type": "integer",
        "minimum": 0
      },
      "reason": {
        "type": "string"
      },
      "unblock_condition": {
        "type": "string"
      },
      "next_step": {
        "type": "string"
      }
    },
    "additionalProperties": false,
    "required": [
      "expected_assignment_epoch",
      "reason",
      "unblock_condition",
      "next_step"
    ],
    "$id": "BlockRequest"
  },
  "ResumeRequest": {
    "type": "object",
    "properties": {
      "expected_assignment_epoch": {
        "type": "integer",
        "minimum": 0
      },
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      }
    },
    "additionalProperties": false,
    "required": [
      "expected_assignment_epoch",
      "snapshot_id"
    ],
    "$id": "ResumeRequest"
  },
  "StopRequest": {
    "type": "object",
    "properties": {
      "reason": {
        "type": "string"
      },
      "clear_assignee": {
        "type": "boolean"
      }
    },
    "additionalProperties": false,
    "required": [
      "reason",
      "clear_assignee"
    ],
    "$id": "StopRequest"
  },
  "HandoffRequest": {
    "type": "object",
    "properties": {
      "reason": {
        "type": "string"
      },
      "handoff": {
        "type": "object",
        "properties": {
          "summary": {
            "type": "string"
          },
          "source_refs": {
            "type": "array",
            "items": {
              "type": "string"
            }
          },
          "dirty_handling": {
            "type": "string"
          },
          "tests": {
            "type": "string"
          },
          "remaining": {
            "type": "string"
          },
          "external_actions": {
            "type": "string"
          },
          "next_step": {
            "type": "string"
          }
        },
        "additionalProperties": false,
        "required": [
          "summary",
          "source_refs",
          "dirty_handling",
          "tests",
          "remaining",
          "external_actions",
          "next_step"
        ]
      },
      "new_assignee": {
        "oneOf": [
          {
            "$ref": "PrincipalAssignment#"
          },
          {
            "type": "null"
          }
        ]
      },
      "new_session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      }
    },
    "additionalProperties": false,
    "required": [
      "new_assignee",
      "reason",
      "handoff"
    ],
    "$id": "HandoffRequest"
  },
  "ExecutionAcknowledgementListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "ExecutionAcknowledgement#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "ExecutionAcknowledgementListResponse"
  },
  "ExecutionAcknowledgement": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "execution_id": {
        "type": "string",
        "format": "uuid"
      },
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "workspace_report": {
        "$ref": "WorkspaceReport#"
      },
      "acknowledged_at": {
        "type": "string",
        "format": "date-time"
      },
      "actor_id": {
        "type": "string",
        "format": "uuid"
      },
      "source": {
        "enum": [
          "owner_confirmed",
          "session_reported"
        ]
      },
      "session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      }
    },
    "required": [
      "id",
      "etag",
      "execution_id",
      "snapshot_id",
      "workspace_report",
      "acknowledged_at",
      "actor_id",
      "source",
      "session_id"
    ],
    "$id": "ExecutionAcknowledgement"
  },
  "CompleteRequest": {
    "type": "object",
    "properties": {
      "expected_assignment_epoch": {
        "type": "integer",
        "minimum": 0
      },
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "summary": {
        "type": "string"
      },
      "acceptance_results": {
        "type": "array",
        "items": {
          "$ref": "AcceptanceResult#"
        }
      },
      "result": {
        "$ref": "Result#"
      },
      "review_requested": {
        "type": "boolean",
        "default": false
      }
    },
    "additionalProperties": false,
    "required": [
      "expected_assignment_epoch",
      "snapshot_id",
      "summary",
      "acceptance_results",
      "result"
    ],
    "$id": "CompleteRequest"
  },
  "AcceptanceResult": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string"
      },
      "status": {
        "enum": [
          "pass",
          "fail",
          "not_run"
        ]
      },
      "evidence": {
        "type": "string"
      }
    },
    "additionalProperties": false,
    "required": [
      "id",
      "status",
      "evidence"
    ],
    "$id": "AcceptanceResult"
  },
  "Result": {
    "type": "object",
    "properties": {
      "body": {
        "type": "string"
      },
      "repository_id": {
        "type": "string",
        "format": "uuid"
      },
      "base_commit": {
        "type": "string",
        "pattern": "^(?:[a-fA-F0-9]{40}|[a-fA-F0-9]{64})$"
      },
      "result_commit": {
        "type": "string",
        "pattern": "^(?:[a-fA-F0-9]{40}|[a-fA-F0-9]{64})$"
      },
      "changed_paths": {
        "type": "array",
        "items": {
          "type": "string"
        }
      },
      "artifact_refs": {
        "type": "array",
        "items": {
          "$ref": "ArtifactRef#"
        }
      },
      "tests": {
        "type": "array",
        "items": {
          "$ref": "TestResult#"
        }
      },
      "unverified": {
        "type": "array",
        "items": {
          "type": "string"
        }
      },
      "handoff_summary": {
        "type": "string"
      }
    },
    "additionalProperties": false,
    "required": [
      "artifact_refs",
      "tests",
      "unverified",
      "handoff_summary"
    ],
    "$id": "Result"
  },
  "TestResult": {
    "type": "object",
    "properties": {
      "command": {
        "type": "string"
      },
      "result": {
        "enum": [
          "pass",
          "fail",
          "not_run"
        ]
      },
      "observed_at": {
        "type": "string",
        "format": "date-time"
      },
      "evidence": {
        "type": "string"
      }
    },
    "additionalProperties": false,
    "required": [
      "command",
      "result",
      "observed_at",
      "evidence"
    ],
    "$id": "TestResult"
  },
  "ClosureRequest": {
    "type": "object",
    "properties": {
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "expected_descendant_signature": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "summary": {
        "type": "string"
      },
      "acceptance_results": {
        "type": "array",
        "items": {
          "$ref": "AcceptanceResult#"
        }
      },
      "session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      }
    },
    "required": [
      "snapshot_id",
      "expected_descendant_signature",
      "summary",
      "acceptance_results",
      "session_id"
    ],
    "additionalProperties": false,
    "$id": "ClosureRequest"
  },
  "ClosureResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "Closure#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "ClosureResponse"
  },
  "Closure": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "descendant_signature": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "valid": {
        "type": "boolean"
      },
      "summary": {
        "type": "string"
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "acceptance_results": {
        "type": "array",
        "items": {
          "$ref": "AcceptanceResult#"
        }
      },
      "source": {
        "enum": [
          "owner_confirmed",
          "session_reported"
        ]
      },
      "actor_id": {
        "type": "string",
        "format": "uuid"
      },
      "session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      }
    },
    "required": [
      "id",
      "etag",
      "ticket_id",
      "descendant_signature",
      "valid",
      "summary",
      "created_at",
      "snapshot_id",
      "acceptance_results",
      "source",
      "actor_id",
      "session_id"
    ],
    "additionalProperties": false,
    "$id": "Closure"
  },
  "AcceptedCompletionListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "AcceptedCompletion#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "AcceptedCompletionListResponse"
  },
  "AcceptedCompletion": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "execution_id": {
        "type": "string",
        "format": "uuid"
      },
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "assignment_epoch": {
        "type": "integer",
        "minimum": 0
      },
      "task_version": {
        "type": "integer",
        "minimum": 0
      },
      "summary": {
        "type": "string"
      },
      "acceptance_results": {
        "type": "array",
        "items": {
          "$ref": "AcceptanceResult#"
        }
      },
      "result": {
        "$ref": "Result#"
      },
      "source": {
        "enum": [
          "owner_confirmed",
          "session_reported"
        ]
      },
      "actor_id": {
        "type": "string",
        "format": "uuid"
      },
      "session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "review_state": {
        "enum": [
          "not_requested",
          "pending",
          "accepted",
          "rejected"
        ]
      },
      "integration_state": {
        "enum": [
          "not_applicable",
          "not_merged",
          "reported_merged",
          "confirmed_merged"
        ]
      },
      "deployment_state": {
        "enum": [
          "not_applicable",
          "not_deployed",
          "reported_deployed",
          "confirmed_deployed"
        ]
      },
      "delivery_sources": {
        "type": "object",
        "additionalProperties": false,
        "required": [
          "review",
          "integration",
          "deployment"
        ],
        "properties": {
          "review": {
            "oneOf": [
              {
                "$ref": "DeliveryStateSource#"
              },
              {
                "type": "null"
              }
            ]
          },
          "integration": {
            "oneOf": [
              {
                "$ref": "DeliveryStateSource#"
              },
              {
                "type": "null"
              }
            ]
          },
          "deployment": {
            "oneOf": [
              {
                "$ref": "DeliveryStateSource#"
              },
              {
                "type": "null"
              }
            ]
          }
        }
      },
      "is_current": {
        "type": "boolean"
      }
    },
    "required": [
      "id",
      "etag",
      "ticket_id",
      "execution_id",
      "snapshot_id",
      "assignment_epoch",
      "task_version",
      "summary",
      "acceptance_results",
      "result",
      "source",
      "actor_id",
      "session_id",
      "created_at",
      "review_state",
      "integration_state",
      "deployment_state",
      "delivery_sources",
      "is_current"
    ],
    "$id": "AcceptedCompletion"
  },
  "DeliveryStateSource": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "id",
      "source_type",
      "source",
      "created_at",
      "evidence",
      "target_branch"
    ],
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "source_type": {
        "enum": [
          "report",
          "confirmation",
          "git"
        ]
      },
      "source": {
        "enum": [
          "session_reported",
          "owner_reported",
          "owner_confirmed",
          "git_verified"
        ]
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "evidence": {
        "type": "string"
      },
      "target_branch": {
        "type": [
          "string",
          "null"
        ]
      }
    },
    "$id": "DeliveryStateSource"
  },
  "ClosureListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "Closure#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "ClosureListResponse"
  },
  "ClosurePreviewResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "ClosurePreview#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "ClosurePreviewResponse"
  },
  "ClosurePreview": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "eligible": {
        "type": "boolean"
      },
      "descendant_signature": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "effective_leaves": {
        "type": "integer",
        "minimum": 0
      },
      "blockers": {
        "type": "array",
        "items": {
          "type": "object",
          "additionalProperties": false,
          "required": [
            "ticket_id",
            "reason"
          ],
          "properties": {
            "ticket_id": {
              "type": "string",
              "format": "uuid"
            },
            "reason": {
              "type": "string"
            }
          }
        }
      }
    },
    "required": [
      "ticket_id",
      "etag",
      "eligible",
      "descendant_signature",
      "effective_leaves",
      "blockers"
    ],
    "$id": "ClosurePreview"
  },
  "ConfirmationRequest": {
    "type": "object",
    "properties": {
      "execution_id": {
        "type": "string",
        "format": "uuid"
      },
      "completion_id": {
        "type": "string",
        "format": "uuid"
      },
      "dimension": {
        "enum": [
          "review",
          "integration",
          "deployment"
        ]
      },
      "state": {
        "type": "string"
      },
      "result_commit": {
        "type": "string",
        "pattern": "^(?:[a-fA-F0-9]{40}|[a-fA-F0-9]{64})$"
      },
      "evidence": {
        "type": "string"
      },
      "reopen_reason": {
        "type": "string"
      },
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "reason": {
        "type": "string",
        "maxLength": 20000
      },
      "repository_id": {
        "type": "string",
        "format": "uuid"
      },
      "repository_configuration_revision": {
        "type": "integer",
        "minimum": 0
      },
      "integration_branch": {
        "type": "string"
      }
    },
    "additionalProperties": false,
    "required": [
      "dimension",
      "state",
      "evidence"
    ],
    "$id": "ConfirmationRequest"
  },
  "ConfirmationResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "Confirmation#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "ConfirmationResponse"
  },
  "Confirmation": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "execution_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "completion_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "dimension": {
        "type": "string",
        "enum": [
          "review",
          "integration",
          "deployment"
        ]
      },
      "state": {
        "type": "string",
        "enum": [
          "accepted",
          "rejected",
          "confirmed_merged",
          "confirmed_deployed",
          "revoked"
        ]
      },
      "result_commit": {
        "type": [
          "string",
          "null"
        ]
      },
      "evidence": {
        "type": "string"
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "snapshot_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "repository_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "repository_configuration_revision": {
        "type": [
          "integer",
          "null"
        ],
        "minimum": 0
      },
      "integration_branch": {
        "type": [
          "string",
          "null"
        ]
      },
      "source": {
        "enum": [
          "owner_confirmed"
        ]
      },
      "actor_id": {
        "type": "string",
        "format": "uuid"
      },
      "session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "reason": {
        "type": [
          "string",
          "null"
        ]
      },
      "reopen_reason": {
        "type": [
          "string",
          "null"
        ]
      }
    },
    "required": [
      "id",
      "etag",
      "ticket_id",
      "execution_id",
      "completion_id",
      "dimension",
      "state",
      "result_commit",
      "evidence",
      "created_at"
    ],
    "additionalProperties": false,
    "$id": "Confirmation"
  },
  "DeliveryReportRequest": {
    "type": "object",
    "properties": {
      "dimension": {
        "enum": [
          "integration",
          "deployment"
        ]
      },
      "state": {
        "enum": [
          "reported_merged",
          "not_merged",
          "reported_deployed",
          "not_deployed"
        ]
      },
      "result_commit": {
        "type": "string",
        "pattern": "^(?:[a-fA-F0-9]{40}|[a-fA-F0-9]{64})$"
      },
      "evidence": {
        "type": "string"
      },
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      }
    },
    "additionalProperties": false,
    "required": [
      "dimension",
      "state",
      "evidence"
    ],
    "$id": "DeliveryReportRequest"
  },
  "DeliveryReportResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "DeliveryReport#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "DeliveryReportResponse"
  },
  "DeliveryReport": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "execution_id": {
        "type": "string",
        "format": "uuid"
      },
      "dimension": {
        "type": "string",
        "enum": [
          "integration",
          "deployment"
        ]
      },
      "state": {
        "type": "string",
        "enum": [
          "reported_merged",
          "not_merged",
          "reported_deployed",
          "not_deployed"
        ]
      },
      "result_commit": {
        "type": [
          "string",
          "null"
        ]
      },
      "evidence": {
        "type": "string"
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "source": {
        "enum": [
          "owner_reported",
          "session_reported"
        ]
      },
      "actor_id": {
        "type": "string",
        "format": "uuid"
      },
      "session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "snapshot_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "repository_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "repository_configuration_revision": {
        "type": [
          "integer",
          "null"
        ],
        "minimum": 0
      },
      "integration_branch": {
        "type": [
          "string",
          "null"
        ]
      }
    },
    "required": [
      "id",
      "etag",
      "execution_id",
      "dimension",
      "state",
      "result_commit",
      "evidence",
      "created_at",
      "source",
      "actor_id",
      "session_id",
      "snapshot_id",
      "repository_id",
      "repository_configuration_revision",
      "integration_branch"
    ],
    "additionalProperties": false,
    "$id": "DeliveryReport"
  },
  "DeliveryReportListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "DeliveryReport#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "DeliveryReportListResponse"
  },
  "ConfirmationListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "Confirmation#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "ConfirmationListResponse"
  },
  "TicketSummaryListResponse": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "TicketSummary#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "$id": "TicketSummaryListResponse"
  },
  "TicketSummary": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "parent_ticket_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "node_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "key": {
        "type": "string"
      },
      "title": {
        "type": "string"
      },
      "type": {
        "type": "string",
        "enum": [
          "code",
          "general"
        ]
      },
      "state": {
        "type": "string",
        "enum": [
          "backlog",
          "todo",
          "in_progress",
          "blocked",
          "done",
          "cancelled"
        ]
      },
      "board_column": {
        "type": "string",
        "enum": [
          "todo",
          "in_progress",
          "done"
        ]
      },
      "task_version": {
        "type": "integer",
        "minimum": 0
      },
      "row_version": {
        "type": "integer",
        "minimum": 0
      },
      "assignee": {
        "oneOf": [
          {
            "$ref": "PrincipalAssignment#"
          },
          {
            "type": "null"
          }
        ]
      },
      "session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "priority": {
        "type": "string",
        "enum": [
          "P0",
          "P1",
          "P2",
          "P3"
        ]
      },
      "position": {
        "type": "integer",
        "minimum": 0
      },
      "archived": {
        "type": "boolean"
      },
      "attention": {
        "$ref": "Attention#"
      },
      "has_children": {
        "type": "boolean",
        "readOnly": true
      },
      "tags": {
        "type": "array",
        "maxItems": 20,
        "items": {
          "type": "string",
          "minLength": 1,
          "maxLength": 50
        }
      },
      "blockage": {
        "oneOf": [
          {
            "$ref": "TicketBlockage#"
          },
          {
            "type": "null"
          }
        ],
        "readOnly": true
      },
      "ticket_etag": {
        "type": "string"
      },
      "description_excerpt": {
        "type": "string",
        "maxLength": 240
      },
      "description_truncated": {
        "type": "boolean"
      },
      "ancestor_path": {
        "type": "array",
        "maxItems": 7,
        "items": {
          "type": "object",
          "additionalProperties": false,
          "properties": {
            "id": {
              "type": "string",
              "format": "uuid"
            },
            "key": {
              "type": "string"
            },
            "title": {
              "type": "string"
            }
          },
          "required": [
            "id",
            "key",
            "title"
          ]
        }
      },
      "last_report_at": {
        "type": [
          "string",
          "null"
        ],
        "format": "date-time",
        "readOnly": true
      }
    },
    "required": [
      "id",
      "etag",
      "project_id",
      "parent_ticket_id",
      "node_id",
      "key",
      "title",
      "type",
      "state",
      "board_column",
      "task_version",
      "row_version",
      "assignee",
      "session_id",
      "priority",
      "position",
      "archived",
      "attention",
      "has_children",
      "tags",
      "blockage",
      "ticket_etag",
      "description_excerpt",
      "description_truncated",
      "ancestor_path",
      "last_report_at"
    ],
    "$id": "TicketSummary"
  },
  "TicketOrderQuery": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "parent_ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "node_id": {
        "type": "string",
        "format": "uuid"
      },
      "state": {
        "type": "string",
        "enum": [
          "backlog",
          "todo",
          "in_progress",
          "blocked",
          "done",
          "cancelled"
        ]
      },
      "board_column": {
        "type": "string",
        "enum": [
          "todo",
          "in_progress",
          "done"
        ]
      }
    },
    "required": [
      "state",
      "board_column"
    ],
    "$id": "TicketOrderQuery"
  },
  "TicketOrderRequest": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "parent_ticket_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "node_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "state": {
        "type": "string",
        "enum": [
          "backlog",
          "todo",
          "in_progress",
          "blocked",
          "done",
          "cancelled"
        ]
      },
      "board_column": {
        "type": "string",
        "enum": [
          "todo",
          "in_progress",
          "done"
        ]
      },
      "ordered_ids": {
        "type": "array",
        "maxItems": 5000,
        "items": {
          "type": "string",
          "format": "uuid"
        }
      }
    },
    "required": [
      "parent_ticket_id",
      "node_id",
      "state",
      "board_column",
      "ordered_ids"
    ],
    "$id": "TicketOrderRequest"
  },
  "TicketOrderResponse": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "data": {
        "$ref": "TicketOrder#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "$id": "TicketOrderResponse"
  },
  "TicketOrder": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "parent_ticket_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "node_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "state": {
        "type": "string",
        "enum": [
          "backlog",
          "todo",
          "in_progress",
          "blocked",
          "done",
          "cancelled"
        ]
      },
      "board_column": {
        "type": "string",
        "enum": [
          "todo",
          "in_progress",
          "done"
        ]
      },
      "etag": {
        "type": "string"
      },
      "items": {
        "type": "array",
        "items": {
          "type": "object",
          "additionalProperties": false,
          "properties": {
            "id": {
              "type": "string",
              "format": "uuid"
            },
            "etag": {
              "type": "string"
            },
            "position": {
              "type": "integer",
              "minimum": 0
            }
          },
          "required": [
            "id",
            "etag",
            "position"
          ]
        }
      }
    },
    "required": [
      "project_id",
      "parent_ticket_id",
      "node_id",
      "state",
      "board_column",
      "etag",
      "items"
    ],
    "$id": "TicketOrder"
  },
  "SpecImportSourceResponse": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "data": {
        "$ref": "SpecImportSource#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "$id": "SpecImportSourceResponse"
  },
  "SpecImportSource": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "spec_id": {
        "type": "string",
        "format": "uuid"
      },
      "kind": {
        "type": "string",
        "enum": [
          "pasted_text"
        ]
      },
      "label": {
        "type": "string"
      },
      "sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "normalized_sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "actor_id": {
        "type": "string",
        "format": "uuid"
      },
      "session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "title": {
        "type": "string"
      },
      "body": {
        "type": "string"
      },
      "language": {
        "type": "string"
      },
      "source_reference": {
        "$ref": "ReferenceSourceSnapshot#"
      }
    },
    "required": [
      "id",
      "spec_id",
      "kind",
      "label",
      "sha256",
      "normalized_sha256",
      "created_at",
      "actor_id",
      "session_id",
      "title",
      "body",
      "language"
    ],
    "$id": "SpecImportSource"
  },
  "ActivityEventListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "ActivityEvent#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "type": "object",
        "additionalProperties": false,
        "properties": {
          "next_cursor": {
            "type": [
              "string",
              "null"
            ]
          },
          "has_more": {
            "type": "boolean"
          },
          "checkpoint_cursor": {
            "type": [
              "string",
              "null"
            ]
          }
        },
        "required": [
          "next_cursor",
          "has_more",
          "checkpoint_cursor"
        ]
      },
      "sync": {
        "type": "object",
        "additionalProperties": false,
        "properties": {
          "observed_at": {
            "type": "string",
            "format": "date-time"
          },
          "stream_started_at": {
            "type": [
              "string",
              "null"
            ],
            "format": "date-time"
          },
          "history_from_schema": {
            "type": "integer",
            "enum": [
              20
            ]
          }
        },
        "required": [
          "observed_at",
          "stream_started_at",
          "history_from_schema"
        ]
      }
    },
    "required": [
      "data",
      "meta",
      "page",
      "sync"
    ],
    "additionalProperties": false,
    "$id": "ActivityEventListResponse"
  },
  "ActivityEvent": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "sequence": {
        "type": "integer",
        "minimum": 0
      },
      "object_type": {
        "type": "string"
      },
      "object_id": {
        "type": "string",
        "format": "uuid"
      },
      "kind": {
        "type": "string"
      },
      "before_version": {
        "type": [
          "integer",
          "null"
        ]
      },
      "after_version": {
        "type": [
          "integer",
          "null"
        ],
        "minimum": 0
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "actor_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "project_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "payload": {
        "type": "object",
        "properties": {
          "reason": {
            "type": [
              "string",
              "null"
            ]
          },
          "snapshot_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "assignment_epoch": {
            "type": [
              "integer",
              "null"
            ]
          },
          "session_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "decision_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "delivery_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "closure_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "revision_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "completion_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "result_commit": {
            "type": [
              "string",
              "null"
            ]
          },
          "affected_ids": {
            "type": "array",
            "items": {
              "type": "string",
              "format": "uuid"
            }
          },
          "ticket_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "spec_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "execution_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "import_source_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "acknowledged_revision": {
            "type": [
              "integer",
              "null"
            ],
            "minimum": 0
          },
          "manifest_revision": {
            "type": [
              "integer",
              "null"
            ],
            "minimum": 0
          },
          "report_source": {
            "type": [
              "string",
              "null"
            ]
          },
          "dimension": {
            "type": [
              "string",
              "null"
            ]
          },
          "state": {
            "type": [
              "string",
              "null"
            ]
          }
        },
        "required": [],
        "additionalProperties": false
      },
      "request_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "source": {
        "type": "string",
        "enum": [
          "owner",
          "session",
          "local_database"
        ]
      },
      "operation": {
        "type": [
          "string",
          "null"
        ]
      }
    },
    "required": [
      "id",
      "sequence",
      "object_type",
      "object_id",
      "kind",
      "before_version",
      "after_version",
      "created_at",
      "actor_id",
      "project_id",
      "payload",
      "request_id",
      "source",
      "operation"
    ],
    "additionalProperties": false,
    "$id": "ActivityEvent"
  },
  "SessionCapabilitiesResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "SessionCapabilities#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "SessionCapabilitiesResponse"
  },
  "MessageListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "Message#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "MessageListResponse"
  },
  "Message": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string"
      },
      "thread_id": {
        "type": "string"
      },
      "turn_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "role": {
        "type": "string",
        "enum": [
          "user",
          "assistant",
          "tool",
          "system"
        ]
      },
      "kind": {
        "type": "string",
        "enum": [
          "text",
          "tool_call",
          "tool_result",
          "approval",
          "notice"
        ]
      },
      "text": {
        "type": "string"
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "source": {
        "type": "string",
        "enum": [
          "provider",
          "local_decision"
        ]
      },
      "sort_order": {
        "type": "integer",
        "minimum": 0
      },
      "created_at_source": {
        "type": "string",
        "enum": [
          "provider",
          "observed"
        ]
      }
    },
    "required": [
      "id",
      "thread_id",
      "turn_id",
      "role",
      "kind",
      "text",
      "created_at",
      "source"
    ],
    "additionalProperties": false,
    "$id": "Message"
  },
  "SessionEventListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "SessionEvent#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "SessionEventListResponse"
  },
  "SessionEvent": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "sequence": {
        "type": "integer",
        "minimum": 0
      },
      "thread_id": {
        "type": "string"
      },
      "turn_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "provider_event_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "kind": {
        "type": "string",
        "enum": [
          "message",
          "runtime",
          "provider_request",
          "delivery",
          "connection"
        ]
      },
      "message_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "request_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "runtime": {
        "type": "string",
        "enum": [
          "unknown",
          "idle",
          "running",
          "waiting_input",
          "interrupted",
          "failed",
          "turn_ended"
        ]
      },
      "observed_at": {
        "type": "string",
        "format": "date-time"
      }
    },
    "required": [
      "id",
      "sequence",
      "thread_id",
      "turn_id",
      "provider_event_id",
      "kind",
      "message_id",
      "request_id",
      "runtime",
      "observed_at"
    ],
    "additionalProperties": false,
    "$id": "SessionEvent"
  },
  "ProviderRequestListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "ProviderRequest#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "ProviderRequestListResponse"
  },
  "ProviderRequest": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "session_id": {
        "type": "string",
        "format": "uuid"
      },
      "provider_request_id": {
        "type": "string"
      },
      "thread_id": {
        "type": "string"
      },
      "turn_id": {
        "type": "string"
      },
      "kind": {
        "type": "string",
        "enum": [
          "command_approval",
          "file_approval",
          "user_input"
        ]
      },
      "state": {
        "type": "string",
        "enum": [
          "pending",
          "answered",
          "expired"
        ]
      },
      "summary": {
        "type": "string"
      },
      "questions": {
        "type": "array",
        "items": {
          "type": "object",
          "properties": {
            "id": {
              "type": "string"
            },
            "prompt": {
              "type": "string"
            },
            "options": {
              "type": "array",
              "items": {
                "type": "string"
              }
            }
          },
          "required": [
            "id",
            "prompt",
            "options"
          ],
          "additionalProperties": false
        }
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "operation_display": {
        "type": [
          "string",
          "null"
        ],
        "maxLength": 200000
      },
      "can_approve": {
        "type": "boolean"
      },
      "approval_unavailable_reason": {
        "type": [
          "string",
          "null"
        ]
      }
    },
    "required": [
      "id",
      "etag",
      "session_id",
      "provider_request_id",
      "thread_id",
      "turn_id",
      "kind",
      "state",
      "summary",
      "questions",
      "created_at",
      "operation_display",
      "can_approve",
      "approval_unavailable_reason"
    ],
    "additionalProperties": false,
    "$id": "ProviderRequest"
  },
  "SessionBind": {
    "type": "object",
    "properties": {
      "thread_id": {
        "type": [
          "string",
          "null"
        ],
        "minLength": 1,
        "maxLength": 200,
        "description": "null creates a new application-managed thread; non-null must match its existing managed registry, never an arbitrary Desktop thread."
      },
      "directory_grant_id": {
        "type": "string",
        "format": "uuid"
      },
      "mode": {
        "type": "string",
        "enum": [
          "managed",
          "external_import"
        ]
      },
      "single_writer_confirmed": {
        "type": "boolean"
      },
      "recover_empty": {
        "type": "boolean",
        "default": false,
        "description": "Explicit replacement only when no prompt was dispatched or left uncertain and no interaction was observed; previous binding remains immutable history."
      },
      "previous_thread_id": {
        "type": [
          "string",
          "null"
        ],
        "maxLength": 200
      }
    },
    "required": [
      "thread_id",
      "directory_grant_id",
      "mode",
      "single_writer_confirmed"
    ],
    "additionalProperties": false,
    "$id": "SessionBind"
  },
  "SessionResume": {
    "type": "object",
    "properties": {
      "expected_thread_id": {
        "type": "string"
      },
      "expected_assignment_epoch": {
        "type": "integer",
        "minimum": 0
      },
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      }
    },
    "required": [
      "expected_thread_id",
      "expected_assignment_epoch",
      "ticket_id"
    ],
    "additionalProperties": false,
    "$id": "SessionResume"
  },
  "SendRequest": {
    "type": "object",
    "properties": {
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "decision_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "text": {
        "type": "string",
        "minLength": 1,
        "maxLength": 200000
      },
      "mode": {
        "type": "string",
        "enum": [
          "start",
          "steer"
        ]
      },
      "expected_thread_id": {
        "type": "string"
      },
      "expected_turn_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "expected_assignment_epoch": {
        "type": "integer",
        "minimum": 0
      },
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      }
    },
    "required": [
      "ticket_id",
      "decision_id",
      "text",
      "mode",
      "expected_thread_id",
      "expected_turn_id",
      "expected_assignment_epoch",
      "snapshot_id"
    ],
    "additionalProperties": false,
    "$id": "SendRequest"
  },
  "DeliveryResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "Delivery#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "DeliveryResponse"
  },
  "Delivery": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "session_id": {
        "type": "string",
        "format": "uuid"
      },
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "decision_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "mode": {
        "type": "string",
        "enum": [
          "start",
          "steer",
          "provider_reply"
        ]
      },
      "status": {
        "type": "string",
        "enum": [
          "saved",
          "sending",
          "accepted",
          "failed",
          "unknown"
        ]
      },
      "thread_id": {
        "type": "string"
      },
      "turn_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "provider_request_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "failure_code": {
        "type": [
          "string",
          "null"
        ]
      },
      "retry_policy": {
        "type": "string",
        "enum": [
          "none",
          "reconcile_first",
          "explicit_retry"
        ]
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "updated_at": {
        "type": "string",
        "format": "date-time"
      },
      "text": {
        "type": "string",
        "maxLength": 200000
      },
      "snapshot_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "expected_turn_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "expected_assignment_epoch": {
        "type": "integer",
        "minimum": 0
      },
      "command_sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "idempotency_key": {
        "type": "string",
        "format": "uuid"
      },
      "provider_reply": {
        "oneOf": [
          {
            "$ref": "ProviderReply#"
          },
          {
            "type": "null"
          }
        ]
      }
    },
    "required": [
      "id",
      "etag",
      "session_id",
      "ticket_id",
      "decision_id",
      "mode",
      "status",
      "thread_id",
      "turn_id",
      "provider_request_id",
      "failure_code",
      "retry_policy",
      "created_at",
      "updated_at",
      "text",
      "snapshot_id",
      "expected_turn_id",
      "expected_assignment_epoch",
      "command_sha256",
      "idempotency_key",
      "provider_reply"
    ],
    "additionalProperties": false,
    "$id": "Delivery"
  },
  "ProviderReply": {
    "type": "object",
    "properties": {
      "provider_request_id": {
        "type": "string"
      },
      "expected_thread_id": {
        "type": "string"
      },
      "expected_turn_id": {
        "type": "string"
      },
      "decision": {
        "type": "string",
        "enum": [
          "approve_once",
          "reject",
          "answer"
        ]
      },
      "answers": {
        "type": "array",
        "items": {
          "type": "object",
          "properties": {
            "question_id": {
              "type": "string"
            },
            "value": {
              "type": "string"
            }
          },
          "required": [
            "question_id",
            "value"
          ],
          "additionalProperties": false
        }
      }
    },
    "required": [
      "provider_request_id",
      "expected_thread_id",
      "expected_turn_id",
      "decision",
      "answers"
    ],
    "additionalProperties": false,
    "$id": "ProviderReply"
  },
  "DirectoryPickRequest": {
    "type": "object",
    "properties": {
      "purpose": {
        "type": "string",
        "enum": [
          "project"
        ]
      },
      "access": {
        "type": "string",
        "enum": [
          "read",
          "read_write"
        ]
      }
    },
    "required": [
      "purpose",
      "access"
    ],
    "additionalProperties": false,
    "$id": "DirectoryPickRequest"
  },
  "DirectoryGrantResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "DirectoryGrant#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "DirectoryGrantResponse"
  },
  "DirectoryGrant": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "display_label": {
        "type": "string"
      },
      "access": {
        "type": "string",
        "enum": [
          "read",
          "read_write"
        ]
      },
      "revoked": {
        "type": "boolean"
      }
    },
    "required": [
      "id",
      "display_label",
      "access",
      "revoked"
    ],
    "additionalProperties": false,
    "$id": "DirectoryGrant"
  },
  "CodexAuthStatusResponse": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "data",
      "meta"
    ],
    "properties": {
      "data": {
        "$ref": "CodexAuthStatus#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "$id": "CodexAuthStatusResponse"
  },
  "CodexAuthStatus": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "configured",
      "connected",
      "provider_auth",
      "version",
      "login_state",
      "pending_login_id"
    ],
    "properties": {
      "configured": {
        "type": "boolean"
      },
      "connected": {
        "type": "boolean"
      },
      "provider_auth": {
        "type": "string",
        "enum": [
          "unknown",
          "authenticated",
          "auth_required",
          "expired"
        ]
      },
      "version": {
        "type": "string"
      },
      "login_state": {
        "type": "string",
        "enum": [
          "none",
          "pending",
          "failed",
          "succeeded",
          "cancelled",
          "expired"
        ]
      },
      "pending_login_id": {
        "type": [
          "string",
          "null"
        ],
        "maxLength": 200
      }
    },
    "$id": "CodexAuthStatus"
  },
  "CodexDeviceLoginResponse": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "data",
      "meta"
    ],
    "properties": {
      "data": {
        "$ref": "CodexDeviceLogin#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "$id": "CodexDeviceLoginResponse"
  },
  "CodexDeviceLogin": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "login_id",
      "verification_url",
      "user_code",
      "status"
    ],
    "properties": {
      "login_id": {
        "type": "string"
      },
      "verification_url": {
        "type": "string",
        "format": "uri"
      },
      "user_code": {
        "type": "string",
        "maxLength": 200
      },
      "status": {
        "type": "string",
        "enum": [
          "pending"
        ]
      }
    },
    "$id": "CodexDeviceLogin"
  },
  "CodexDeviceLoginRequest": {
    "type": "object",
    "additionalProperties": false,
    "required": [],
    "properties": {},
    "$id": "CodexDeviceLoginRequest"
  },
  "CodexLoginCancelRequest": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "login_id"
    ],
    "properties": {
      "login_id": {
        "type": "string",
        "minLength": 1,
        "maxLength": 200
      }
    },
    "$id": "CodexLoginCancelRequest"
  },
  "CodexLoginCancelResponse": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "data",
      "meta"
    ],
    "properties": {
      "data": {
        "type": "object",
        "additionalProperties": false,
        "required": [
          "cancelled"
        ],
        "properties": {
          "cancelled": {
            "type": "boolean"
          }
        }
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "$id": "CodexLoginCancelResponse"
  },
  "ConversationHistorySyncRequest": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "expected_thread_id"
    ],
    "properties": {
      "expected_thread_id": {
        "type": "string",
        "minLength": 1,
        "maxLength": 200
      }
    },
    "$id": "ConversationHistorySyncRequest"
  },
  "ConversationHistorySyncResponse": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "data",
      "meta"
    ],
    "properties": {
      "data": {
        "type": "object",
        "additionalProperties": false,
        "required": [
          "complete",
          "items_observed",
          "omitted_items",
          "observed_at"
        ],
        "properties": {
          "complete": {
            "type": "boolean"
          },
          "items_observed": {
            "type": "integer",
            "minimum": 0
          },
          "omitted_items": {
            "type": "integer",
            "minimum": 0
          },
          "observed_at": {
            "type": "string",
            "format": "date-time"
          }
        }
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "$id": "ConversationHistorySyncResponse"
  },
  "ReferenceCreate": {
    "type": "object",
    "properties": {
      "title": {
        "type": "string",
        "minLength": 1,
        "maxLength": 200
      },
      "kind": {
        "type": "string",
        "enum": [
          "url",
          "file",
          "model",
          "image",
          "book",
          "document"
        ]
      },
      "locator": {
        "type": "string",
        "minLength": 1,
        "maxLength": 4000
      },
      "attachment_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "access_condition": {
        "type": "string",
        "minLength": 1,
        "maxLength": 4000
      },
      "provenance": {
        "type": "string",
        "minLength": 1,
        "maxLength": 4000
      },
      "language": {
        "type": "string",
        "minLength": 1,
        "maxLength": 64
      },
      "ticket_ids": {
        "type": "array",
        "maxItems": 50,
        "uniqueItems": true,
        "items": {
          "type": "string",
          "format": "uuid"
        }
      },
      "spec_ids": {
        "type": "array",
        "maxItems": 50,
        "uniqueItems": true,
        "items": {
          "type": "string",
          "format": "uuid"
        }
      },
      "local_source": {
        "type": [
          "object",
          "null"
        ],
        "additionalProperties": false,
        "required": [
          "directory_grant_id",
          "relative_path"
        ],
        "properties": {
          "directory_grant_id": {
            "type": "string",
            "format": "uuid"
          },
          "relative_path": {
            "type": "string",
            "minLength": 1,
            "maxLength": 4000
          }
        }
      }
    },
    "required": [
      "title",
      "kind",
      "locator",
      "attachment_id",
      "access_condition",
      "provenance",
      "language"
    ],
    "additionalProperties": false,
    "$id": "ReferenceCreate"
  },
  "ReferencePatch": {
    "type": "object",
    "properties": {
      "title": {
        "type": "string",
        "minLength": 1,
        "maxLength": 200
      },
      "kind": {
        "type": "string",
        "enum": [
          "url",
          "file",
          "model",
          "image",
          "book",
          "document"
        ]
      },
      "locator": {
        "type": "string",
        "minLength": 1,
        "maxLength": 4000
      },
      "attachment_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "access_condition": {
        "type": "string",
        "minLength": 1,
        "maxLength": 4000
      },
      "provenance": {
        "type": "string",
        "minLength": 1,
        "maxLength": 4000
      },
      "language": {
        "type": "string",
        "minLength": 1,
        "maxLength": 64
      },
      "archived": {
        "type": "boolean"
      },
      "ticket_ids": {
        "type": "array",
        "maxItems": 50,
        "uniqueItems": true,
        "items": {
          "type": "string",
          "format": "uuid"
        }
      },
      "spec_ids": {
        "type": "array",
        "maxItems": 50,
        "uniqueItems": true,
        "items": {
          "type": "string",
          "format": "uuid"
        }
      },
      "local_source": {
        "type": [
          "object",
          "null"
        ],
        "additionalProperties": false,
        "required": [
          "directory_grant_id",
          "relative_path"
        ],
        "properties": {
          "directory_grant_id": {
            "type": "string",
            "format": "uuid"
          },
          "relative_path": {
            "type": "string",
            "minLength": 1,
            "maxLength": 4000
          }
        }
      }
    },
    "required": [],
    "additionalProperties": false,
    "$id": "ReferencePatch"
  },
  "ReferenceResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "Reference#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "ReferenceResponse"
  },
  "Reference": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "title": {
        "type": "string",
        "minLength": 1,
        "maxLength": 200
      },
      "kind": {
        "type": "string",
        "enum": [
          "url",
          "file",
          "model",
          "image",
          "book",
          "document"
        ]
      },
      "locator": {
        "type": "string",
        "minLength": 1,
        "maxLength": 4000
      },
      "attachment_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "access_condition": {
        "type": "string",
        "minLength": 1,
        "maxLength": 4000
      },
      "provenance": {
        "type": "string",
        "minLength": 1,
        "maxLength": 4000
      },
      "language": {
        "type": "string",
        "minLength": 1,
        "maxLength": 64
      },
      "archived": {
        "type": "boolean"
      },
      "ticket_ids": {
        "type": "array",
        "maxItems": 50,
        "uniqueItems": true,
        "items": {
          "type": "string",
          "format": "uuid"
        }
      },
      "spec_ids": {
        "type": "array",
        "maxItems": 50,
        "uniqueItems": true,
        "items": {
          "type": "string",
          "format": "uuid"
        }
      },
      "local_source": {
        "type": [
          "object",
          "null"
        ],
        "additionalProperties": false,
        "required": [
          "directory_grant_id",
          "relative_path"
        ],
        "properties": {
          "directory_grant_id": {
            "type": "string",
            "format": "uuid"
          },
          "relative_path": {
            "type": "string",
            "minLength": 1,
            "maxLength": 4000
          }
        }
      },
      "availability": {
        "enum": [
          "reference_only",
          "available",
          "missing",
          "denied",
          "unavailable"
        ]
      },
      "checked_at": {
        "type": [
          "string",
          "null"
        ],
        "format": "date-time"
      },
      "source_byte_length": {
        "type": [
          "integer",
          "null"
        ],
        "minimum": 0
      },
      "source_modified_at": {
        "type": [
          "string",
          "null"
        ],
        "format": "date-time"
      }
    },
    "required": [
      "id",
      "etag",
      "project_id",
      "title",
      "kind",
      "locator",
      "attachment_id",
      "access_condition",
      "provenance",
      "language",
      "archived",
      "ticket_ids",
      "spec_ids",
      "local_source",
      "availability",
      "checked_at",
      "source_byte_length",
      "source_modified_at"
    ],
    "additionalProperties": false,
    "$id": "Reference"
  },
  "ReferenceListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "Reference#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "ReferenceListResponse"
  },
  "AttachmentResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "Attachment#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "AttachmentResponse"
  },
  "Attachment": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "media_type": {
        "type": "string",
        "enum": [
          "image/jpeg",
          "image/png",
          "image/webp"
        ]
      },
      "byte_length": {
        "type": "integer",
        "maximum": 10485760,
        "minimum": 1
      },
      "sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "width": {
        "type": "integer",
        "minimum": 1
      },
      "height": {
        "type": "integer",
        "minimum": 1
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "frames": {
        "type": "integer",
        "minimum": 1,
        "maximum": 100
      }
    },
    "required": [
      "id",
      "etag",
      "project_id",
      "media_type",
      "byte_length",
      "sha256",
      "width",
      "height",
      "created_at",
      "frames"
    ],
    "additionalProperties": false,
    "$id": "Attachment"
  },
  "ReferenceSourceCheckRequest": {
    "type": "object",
    "additionalProperties": false,
    "properties": {},
    "$id": "ReferenceSourceCheckRequest"
  },
  "Decision": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "body": {
        "type": "string"
      },
      "status": {
        "type": "string",
        "enum": [
          "saved",
          "superseded"
        ]
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "actor_id": {
        "type": "string",
        "format": "uuid"
      },
      "version": {
        "type": "integer",
        "minimum": 1
      },
      "assignment_epoch": {
        "type": "integer",
        "minimum": 0
      },
      "task_version": {
        "type": "integer",
        "minimum": 1
      },
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "snapshot_sha256": {
        "type": "string"
      },
      "thread_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "directory_grant_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "questions_sha256": {
        "type": "string"
      },
      "delivery_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "delivery_status": {
        "enum": [
          "saved",
          "sending",
          "accepted",
          "failed",
          "unknown"
        ]
      },
      "needs_attention": {
        "type": "boolean"
      },
      "expected_turn_id": {
        "type": [
          "string",
          "null"
        ]
      }
    },
    "required": [
      "id",
      "etag",
      "ticket_id",
      "session_id",
      "body",
      "status",
      "created_at",
      "actor_id",
      "version",
      "assignment_epoch",
      "task_version",
      "snapshot_id",
      "snapshot_sha256",
      "thread_id",
      "directory_grant_id",
      "questions_sha256",
      "delivery_id",
      "delivery_status",
      "needs_attention",
      "expected_turn_id"
    ],
    "additionalProperties": false,
    "$id": "Decision"
  },
  "DecisionCreate": {
    "type": "object",
    "properties": {
      "body": {
        "type": "string",
        "minLength": 1,
        "maxLength": 200000
      },
      "expected_assignment_epoch": {
        "type": "integer",
        "minimum": 0
      },
      "session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "binding_sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$",
        "description": "Required for session-bound decisions; returned by owner-only decision-context and checked at save."
      }
    },
    "required": [
      "body",
      "expected_assignment_epoch",
      "session_id"
    ],
    "additionalProperties": false,
    "$id": "DecisionCreate"
  },
  "DecisionResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "Decision#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "DecisionResponse"
  },
  "DecisionListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "Decision#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "DecisionListResponse"
  },
  "ReconcileRequest": {
    "type": "object",
    "properties": {
      "expected_thread_id": {
        "type": "string"
      }
    },
    "required": [
      "expected_thread_id"
    ],
    "additionalProperties": false,
    "$id": "ReconcileRequest"
  },
  "DecisionContext": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "ticket_etag": {
        "type": "string"
      },
      "session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "assignment_epoch": {
        "type": "integer"
      },
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "binding_sha256": {
        "type": "string"
      },
      "expected_turn_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "content": {
        "$ref": "ContextContent#"
      }
    },
    "required": [
      "ticket_id",
      "ticket_etag",
      "session_id",
      "assignment_epoch",
      "snapshot_id",
      "binding_sha256",
      "expected_turn_id",
      "content"
    ],
    "$id": "DecisionContext"
  },
  "DecisionContextResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "DecisionContext#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "DecisionContextResponse"
  },
  "AttentionReason": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "kind": {
        "enum": [
          "decision",
          "provider_request",
          "missing_resource",
          "connection",
          "context_changed",
          "blocked"
        ]
      },
      "code": {
        "type": "string"
      },
      "object_id": {
        "type": "string"
      },
      "session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "message": {
        "type": "string"
      },
      "action": {
        "enum": [
          "conversation",
          "ticket",
          "reference",
          "context"
        ]
      },
      "reference_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      }
    },
    "required": [
      "kind",
      "code",
      "object_id",
      "session_id",
      "message",
      "action",
      "reference_id"
    ],
    "$id": "AttentionReason"
  },
  "AttentionMatch": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "key": {
        "type": "string"
      },
      "title": {
        "type": "string"
      },
      "state": {
        "enum": [
          "backlog",
          "todo",
          "in_progress",
          "blocked",
          "done"
        ]
      },
      "board_column": {
        "enum": [
          "todo",
          "in_progress",
          "done"
        ]
      },
      "session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "ancestor_path": {
        "type": "array",
        "items": {
          "type": "object",
          "additionalProperties": false,
          "properties": {
            "id": {
              "type": "string",
              "format": "uuid"
            },
            "key": {
              "type": "string"
            },
            "title": {
              "type": "string"
            }
          },
          "required": [
            "id",
            "key",
            "title"
          ]
        }
      },
      "node_path": {
        "type": "array",
        "items": {
          "type": "object",
          "additionalProperties": false,
          "properties": {
            "id": {
              "type": "string",
              "format": "uuid"
            },
            "title": {
              "type": "string"
            }
          },
          "required": [
            "id",
            "title"
          ]
        }
      },
      "reasons": {
        "type": "array",
        "items": {
          "$ref": "AttentionReason#"
        },
        "maxItems": 50
      },
      "reason_count": {
        "type": "integer",
        "minimum": 0
      },
      "reasons_has_more": {
        "type": "boolean"
      }
    },
    "required": [
      "id",
      "etag",
      "ticket_id",
      "key",
      "title",
      "state",
      "board_column",
      "session_id",
      "ancestor_path",
      "node_path",
      "reasons",
      "reason_count",
      "reasons_has_more"
    ],
    "$id": "AttentionMatch"
  },
  "AttentionListResponse": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "AttentionMatch#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      },
      "summary": {
        "type": "object",
        "additionalProperties": false,
        "properties": {
          "total": {
            "type": "integer",
            "minimum": 0
          },
          "etag": {
            "type": "string"
          },
          "by_reason": {
            "type": "object",
            "additionalProperties": false,
            "properties": {
              "decision": {
                "type": "integer",
                "minimum": 0
              },
              "provider_request": {
                "type": "integer",
                "minimum": 0
              },
              "missing_resource": {
                "type": "integer",
                "minimum": 0
              },
              "connection": {
                "type": "integer",
                "minimum": 0
              },
              "context_changed": {
                "type": "integer",
                "minimum": 0
              },
              "blocked": {
                "type": "integer",
                "minimum": 0
              }
            },
            "required": [
              "decision",
              "provider_request",
              "missing_resource",
              "connection",
              "context_changed",
              "blocked"
            ]
          },
          "carriers": {
            "type": "array",
            "items": {
              "type": "object",
              "additionalProperties": false,
              "properties": {
                "ticket_id": {
                  "type": "string",
                  "format": "uuid"
                },
                "matching_tickets": {
                  "type": "integer"
                },
                "own_match": {
                  "type": "boolean"
                },
                "descendant_matches": {
                  "type": "integer"
                }
              },
              "required": [
                "ticket_id",
                "matching_tickets",
                "own_match",
                "descendant_matches"
              ]
            }
          },
          "direct_columns": {
            "type": "object",
            "additionalProperties": false,
            "properties": {
              "todo": {
                "type": "integer",
                "minimum": 0
              },
              "in_progress": {
                "type": "integer",
                "minimum": 0
              },
              "done": {
                "type": "integer",
                "minimum": 0
              }
            },
            "required": [
              "todo",
              "in_progress",
              "done"
            ]
          }
        },
        "required": [
          "total",
          "etag",
          "by_reason",
          "carriers",
          "direct_columns"
        ]
      }
    },
    "required": [
      "data",
      "meta",
      "page",
      "summary"
    ],
    "$id": "AttentionListResponse"
  },
  "ProviderReplyHistory": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "request_id": {
        "type": "string",
        "format": "uuid"
      },
      "provider_request_id": {
        "type": "string"
      },
      "thread_id": {
        "type": "string"
      },
      "turn_id": {
        "type": "string"
      },
      "kind": {
        "type": "string",
        "enum": [
          "command_approval",
          "file_approval",
          "user_input"
        ]
      },
      "summary": {
        "type": "string"
      },
      "decision": {
        "type": "string",
        "enum": [
          "approve_once",
          "reject",
          "answer"
        ]
      },
      "answers": {
        "type": "array",
        "items": {
          "type": "object",
          "properties": {
            "question_id": {
              "type": "string"
            },
            "value": {
              "type": "string"
            }
          },
          "required": [
            "question_id",
            "value"
          ],
          "additionalProperties": false
        }
      },
      "status": {
        "type": "string",
        "enum": [
          "saved",
          "sending",
          "unknown",
          "failed"
        ]
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "updated_at": {
        "type": "string",
        "format": "date-time"
      },
      "operation_display": {
        "type": [
          "string",
          "null"
        ]
      },
      "questions": {
        "type": "array",
        "items": {
          "type": "object",
          "properties": {
            "id": {
              "type": "string"
            },
            "prompt": {
              "type": "string"
            },
            "options": {
              "type": "array",
              "items": {
                "type": "string"
              }
            }
          },
          "required": [
            "id",
            "prompt",
            "options"
          ],
          "additionalProperties": false
        }
      },
      "local_write_recorded": {
        "type": "boolean"
      }
    },
    "required": [
      "id",
      "etag",
      "request_id",
      "provider_request_id",
      "thread_id",
      "turn_id",
      "kind",
      "summary",
      "decision",
      "answers",
      "status",
      "created_at",
      "updated_at",
      "operation_display",
      "questions",
      "local_write_recorded"
    ],
    "$id": "ProviderReplyHistory"
  },
  "ProviderReplyHistoryListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "ProviderReplyHistory#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "ProviderReplyHistoryListResponse"
  },
  "TicketOutline": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "parent_ticket_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "node_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "key": {
        "type": "string"
      },
      "title": {
        "type": "string"
      },
      "type": {
        "type": "string",
        "enum": [
          "code",
          "general"
        ]
      },
      "state": {
        "type": "string",
        "enum": [
          "backlog",
          "todo",
          "in_progress",
          "blocked",
          "done",
          "cancelled"
        ]
      },
      "board_column": {
        "type": "string",
        "enum": [
          "todo",
          "in_progress",
          "done"
        ]
      },
      "task_version": {
        "type": "integer",
        "minimum": 0
      },
      "row_version": {
        "type": "integer",
        "minimum": 0
      },
      "assignee": {
        "oneOf": [
          {
            "$ref": "PrincipalAssignment#"
          },
          {
            "type": "null"
          }
        ]
      },
      "session_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "priority": {
        "type": "string",
        "enum": [
          "P0",
          "P1",
          "P2",
          "P3"
        ]
      },
      "position": {
        "type": "integer",
        "minimum": 0
      },
      "archived": {
        "type": "boolean"
      },
      "attention": {
        "$ref": "Attention#"
      },
      "tags": {
        "type": "array",
        "maxItems": 20,
        "items": {
          "type": "string",
          "minLength": 1,
          "maxLength": 50
        }
      },
      "ticket_etag": {
        "type": "string"
      }
    },
    "required": [
      "id",
      "etag",
      "project_id",
      "parent_ticket_id",
      "node_id",
      "key",
      "title",
      "type",
      "state",
      "board_column",
      "task_version",
      "row_version",
      "assignee",
      "session_id",
      "priority",
      "position",
      "archived",
      "attention",
      "tags",
      "ticket_etag"
    ],
    "$id": "TicketOutline"
  },
  "TicketOutlineListResponse": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "TicketOutline#"
        },
        "maxItems": 1000
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "$id": "TicketOutlineListResponse"
  },
  "NativeToolSyncIntent": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "session_id": {
        "type": "string",
        "format": "uuid"
      },
      "operation_key": {
        "type": "string",
        "format": "uuid"
      },
      "manifest_revision": {
        "type": "integer",
        "minimum": 0
      },
      "entries": {
        "type": "array",
        "items": {
          "$ref": "ToolEntry#"
        }
      },
      "state": {
        "type": "string",
        "enum": [
          "saved",
          "downloading",
          "published",
          "completed",
          "failed",
          "unknown",
          "inactive"
        ]
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "updated_at": {
        "type": "string",
        "format": "date-time"
      },
      "sync_result": {
        "anyOf": [
          {
            "$ref": "ToolSync#"
          },
          {
            "type": "null"
          }
        ]
      },
      "error_code": {
        "type": [
          "string",
          "null"
        ],
        "maxLength": 100
      }
    },
    "required": [
      "id",
      "etag",
      "project_id",
      "session_id",
      "operation_key",
      "manifest_revision",
      "entries",
      "state",
      "created_at",
      "updated_at",
      "sync_result",
      "error_code"
    ],
    "additionalProperties": false,
    "$id": "NativeToolSyncIntent"
  },
  "NativeToolSyncIntentResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "NativeToolSyncIntent#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false,
    "$id": "NativeToolSyncIntentResponse"
  },
  "NativeToolSyncIntentListResponse": {
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "NativeToolSyncIntent#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false,
    "$id": "NativeToolSyncIntentListResponse"
  },
  "NativeToolSyncReconcileRequest": {
    "type": "object",
    "properties": {},
    "additionalProperties": false,
    "$id": "NativeToolSyncReconcileRequest"
  },
  "AgentIdentityResponse": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "data": {
        "type": "object",
        "additionalProperties": false,
        "properties": {
          "contract_version": {
            "type": "string",
            "enum": [
              "0.14"
            ]
          },
          "agent": {
            "type": "object",
            "additionalProperties": false,
            "properties": {
              "id": {
                "type": "string",
                "format": "uuid"
              },
              "name": {
                "type": "string"
              }
            },
            "required": [
              "id",
              "name"
            ]
          },
          "project": {
            "type": "object",
            "additionalProperties": false,
            "properties": {
              "id": {
                "type": "string",
                "format": "uuid"
              },
              "key": {
                "type": "string"
              },
              "name": {
                "type": "string"
              }
            },
            "required": [
              "id",
              "key",
              "name"
            ]
          },
          "session": {
            "type": "object",
            "additionalProperties": false,
            "properties": {
              "id": {
                "type": "string",
                "format": "uuid"
              },
              "binding_mode": {
                "type": "string"
              },
              "capabilities": {
                "$ref": "SessionCapabilities#"
              }
            },
            "required": [
              "id",
              "binding_mode",
              "capabilities"
            ]
          },
          "scopes": {
            "type": "array",
            "items": {
              "type": "string"
            }
          },
          "workspace_scopes": {"type":"array","items":{"type":"string"}},
          "credential": {
            "type": "object",
            "additionalProperties": false,
            "properties": {
              "expires_at": {
                "type": "string",
                "format": "date-time"
              }
            },
            "required": [
              "expires_at"
            ]
          }
        },
        "required": [
          "contract_version",
          "agent",
          "project",
          "session",
          "scopes",
          "credential"
        ]
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "$id": "AgentIdentityResponse"
  },
  "IntegrationPrepareRequest": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "snapshot_id",
      "result_commit",
      "tests"
    ],
    "properties": {
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "result_commit": {
        "type": "string",
        "pattern": "^[a-f0-9]{40}([a-f0-9]{24})?$"
      },
      "tests": {
        "type": "array",
        "minItems": 1,
        "maxItems": 100,
        "items": {
          "type": "object",
          "additionalProperties": false,
          "required": [
            "command",
            "result",
            "observed_at",
            "evidence"
          ],
          "properties": {
            "command": {
              "type": "string",
              "minLength": 1,
              "maxLength": 4000
            },
            "result": {
              "enum": [
                "pass",
                "fail",
                "not_run"
              ]
            },
            "observed_at": {
              "type": "string",
              "format": "date-time"
            },
            "evidence": {
              "type": "string",
              "minLength": 1,
              "maxLength": 20000
            }
          }
        }
      },
      "existing_merge_commit": {
        "type": "string",
        "pattern": "^[a-f0-9]{40}([a-f0-9]{24})?$"
      },
      "merge_method": {
        "enum": [
          "merge",
          "squash",
          "rebase"
        ]
      }
    },
    "$id": "IntegrationPrepareRequest"
  },
  "IntegrationVerifyRequest": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "lease_id",
      "merge_commit"
    ],
    "properties": {
      "lease_id": {
        "type": "string",
        "format": "uuid"
      },
      "merge_commit": {
        "type": "string",
        "pattern": "^[a-f0-9]{40}([a-f0-9]{24})?$"
      }
    },
    "$id": "IntegrationVerifyRequest"
  },
  "IntegrationRevokeRequest": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "receipt_id",
      "confirm_invalidated",
      "reason",
      "evidence"
    ],
    "properties": {
      "receipt_id": {
        "type": "string",
        "format": "uuid"
      },
      "confirm_invalidated": {
        "const": true
      },
      "reason": {
        "type": "string",
        "minLength": 1,
        "maxLength": 4000
      },
      "evidence": {
        "type": "string",
        "minLength": 1,
        "maxLength": 20000
      }
    },
    "$id": "IntegrationRevokeRequest"
  },
  "PullRequestUpdate": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "expected_latest_id",
      "url",
      "state",
      "summary",
      "tests",
      "remaining"
    ],
    "properties": {
      "expected_latest_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "url": {
        "type": "string",
        "format": "uri",
        "maxLength": 2048
      },
      "state": {
        "enum": [
          "draft",
          "open",
          "merged",
          "closed"
        ]
      },
      "summary": {
        "type": "string",
        "minLength": 1,
        "maxLength": 20000
      },
      "tests": {
        "type": "array",
        "maxItems": 100,
        "items": {
          "type": "object",
          "additionalProperties": false,
          "required": [
            "command",
            "result",
            "observed_at",
            "evidence"
          ],
          "properties": {
            "command": {
              "type": "string",
              "minLength": 1,
              "maxLength": 4000
            },
            "result": {
              "enum": [
                "pass",
                "fail",
                "not_run"
              ]
            },
            "observed_at": {
              "type": "string",
              "format": "date-time"
            },
            "evidence": {
              "type": "string",
              "minLength": 1,
              "maxLength": 20000
            }
          }
        }
      },
      "remaining": {
        "type": "array",
        "maxItems": 100,
        "items": {
          "type": "string",
          "minLength": 1,
          "maxLength": 4000
        }
      }
    },
    "$id": "PullRequestUpdate"
  },
  "IntegrationLease": {
    "$id": "IntegrationLease",
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "execution_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "repository_id": {
        "type": "string",
        "format": "uuid"
      },
      "configuration_revision": {
        "type": "integer"
      },
      "target_branch": {
        "type": "string"
      },
      "result_commit": {
        "type": "string",
        "pattern": "^[a-f0-9]{40}(?:[a-f0-9]{24})?$"
      },
      "existing_merge_commit": {
        "type": "string",
        "pattern": "^[a-f0-9]{40}(?:[a-f0-9]{24})?$"
      },
      "merge_method": {
        "enum": [
          "merge",
          "squash",
          "rebase"
        ]
      },
      "tests": {
        "type": "array",
        "minItems": 1,
        "maxItems": 100,
        "items": {
          "type": "object",
          "additionalProperties": false,
          "required": [
            "command",
            "result",
            "observed_at",
            "evidence"
          ],
          "properties": {
            "command": {
              "type": "string",
              "minLength": 1,
              "maxLength": 4000
            },
            "result": {
              "enum": [
                "pass",
                "fail",
                "not_run"
              ]
            },
            "observed_at": {
              "type": "string",
              "format": "date-time"
            },
            "evidence": {
              "type": "string",
              "minLength": 1,
              "maxLength": 20000
            }
          }
        }
      },
      "target_before": {
        "type": "string",
        "pattern": "^[a-f0-9]{40}(?:[a-f0-9]{24})?$"
      },
      "work_branch": {
        "type": "string"
      },
      "remote": {
        "type": [
          "string",
          "null"
        ]
      },
      "repository_url": {
        "type": "string"
      },
      "expires_at": {
        "type": "integer"
      }
    },
    "required": [
      "id",
      "etag",
      "ticket_id",
      "execution_id",
      "snapshot_id",
      "repository_id",
      "configuration_revision",
      "target_branch",
      "result_commit",
      "merge_method",
      "tests",
      "target_before",
      "work_branch",
      "remote",
      "repository_url",
      "expires_at"
    ]
  },
  "IntegrationReceipt": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "execution_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "repository_id": {
        "type": "string",
        "format": "uuid"
      },
      "configuration_revision": {
        "type": "integer"
      },
      "target_branch": {
        "type": "string"
      },
      "result_commit": {
        "type": "string",
        "pattern": "^[a-f0-9]{40}(?:[a-f0-9]{24})?$"
      },
      "merge_method": {
        "enum": [
          "merge",
          "squash",
          "rebase"
        ]
      },
      "tests": {
        "type": "array",
        "minItems": 1,
        "maxItems": 100,
        "items": {
          "type": "object",
          "additionalProperties": false,
          "required": [
            "command",
            "result",
            "observed_at",
            "evidence"
          ],
          "properties": {
            "command": {
              "type": "string",
              "minLength": 1,
              "maxLength": 4000
            },
            "result": {
              "enum": [
                "pass",
                "fail",
                "not_run"
              ]
            },
            "observed_at": {
              "type": "string",
              "format": "date-time"
            },
            "evidence": {
              "type": "string",
              "minLength": 1,
              "maxLength": 20000
            }
          }
        }
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "verification": {
        "type": "object",
        "additionalProperties": false,
        "properties": {
          "target_before": {
            "type": "string",
            "pattern": "^[a-f0-9]{40}(?:[a-f0-9]{24})?$"
          },
          "target_commit": {
            "type": "string",
            "pattern": "^[a-f0-9]{40}(?:[a-f0-9]{24})?$"
          },
          "remote": {
            "type": [
              "string",
              "null"
            ]
          },
          "source": {
            "const": "git_verified"
          }
        },
        "required": [
          "target_before",
          "target_commit",
          "remote",
          "source"
        ]
      }
    },
    "required": [
      "id",
      "etag",
      "ticket_id",
      "execution_id",
      "snapshot_id",
      "repository_id",
      "configuration_revision",
      "target_branch",
      "result_commit",
      "merge_method",
      "tests",
      "created_at",
      "verification"
    ],
    "$id": "IntegrationReceipt"
  },
  "IntegrationView": {
    "$id": "IntegrationView",
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "target": {
        "type": [
          "object",
          "null"
        ],
        "properties": {
          "id": {
            "type": "string",
            "format": "uuid"
          },
          "canonical_url": {
            "type": "string"
          },
          "provider_repo_id": {
            "type": [
              "string",
              "null"
            ]
          },
          "integration_branch": {
            "type": "string"
          },
          "aliases": {
            "type": "array",
            "items": {
              "type": "string"
            }
          },
          "merge_method": {
            "enum": [
              "merge",
              "squash",
              "rebase"
            ]
          },
          "configuration_revision": {
            "type": "integer"
          }
        },
        "additionalProperties": false,
        "required": [
          "canonical_url",
          "integration_branch"
        ]
      },
      "receipt": {
        "anyOf": [
          {
            "$ref": "IntegrationReceipt#"
          },
          {
            "type": "null"
          }
        ]
      },
      "prepared": {
        "anyOf": [
          {
            "$ref": "IntegrationLease#"
          },
          {
            "type": "null"
          }
        ]
      }
    },
    "required": [
      "target",
      "receipt",
      "prepared"
    ]
  },
  "PullRequestRecord": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "expected_latest_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "url": {
        "type": "string",
        "format": "uri",
        "maxLength": 2048
      },
      "state": {
        "enum": [
          "draft",
          "open",
          "merged",
          "closed"
        ]
      },
      "summary": {
        "type": "string",
        "minLength": 1,
        "maxLength": 20000
      },
      "tests": {
        "type": "array",
        "maxItems": 100,
        "items": {
          "type": "object",
          "additionalProperties": false,
          "required": [
            "command",
            "result",
            "observed_at",
            "evidence"
          ],
          "properties": {
            "command": {
              "type": "string",
              "minLength": 1,
              "maxLength": 4000
            },
            "result": {
              "enum": [
                "pass",
                "fail",
                "not_run"
              ]
            },
            "observed_at": {
              "type": "string",
              "format": "date-time"
            },
            "evidence": {
              "type": "string",
              "minLength": 1,
              "maxLength": 20000
            }
          }
        }
      },
      "remaining": {
        "type": "array",
        "maxItems": 100,
        "items": {
          "type": "string",
          "minLength": 1,
          "maxLength": 4000
        }
      },
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      }
    },
    "required": [
      "expected_latest_id",
      "url",
      "state",
      "summary",
      "tests",
      "remaining",
      "id",
      "etag",
      "ticket_id",
      "created_at"
    ],
    "$id": "PullRequestRecord"
  },
  "IntegrationLeaseResponse": {
    "$id": "IntegrationLeaseResponse",
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "data": {
        "$ref": "IntegrationLease#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ]
  },
  "IntegrationReceiptResponse": {
    "$id": "IntegrationReceiptResponse",
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "data": {
        "$ref": "IntegrationReceipt#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ]
  },
  "IntegrationViewResponse": {
    "$id": "IntegrationViewResponse",
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "data": {
        "$ref": "IntegrationView#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ]
  },
  "PullRequestRecordResponse": {
    "$id": "PullRequestRecordResponse",
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "data": {
        "$ref": "PullRequestRecord#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ]
  },
  "PullRequestListResponse": {
    "$id": "PullRequestListResponse",
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "PullRequestRecord#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ]
  },
  "ExportHierarchyEvent": {...exportSchemas.ExportHierarchyEvent,$id:"ExportHierarchyEvent"},
  "OwnerDecisionAudit": {...exportSchemas.OwnerDecisionAudit,$id:"OwnerDecisionAudit"},
  "TicketSession": {
    "$id": "TicketSession",
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string"
      },
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "agent_id": {
        "type": "string",
        "format": "uuid"
      },
      "provider": {
        "type": "string",
        "enum": [
          "codex",
          "link_only",
          "external"
        ]
      },
      "binding_mode": {
        "type": "string",
        "enum": [
          "managed",
          "external_import",
          "link_only",
          "unbound"
        ]
      },
      "thread_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "directory_grant_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "runtime": {
        "type": "string",
        "enum": [
          "unknown",
          "idle",
          "running",
          "waiting_input",
          "interrupted",
          "failed",
          "turn_ended"
        ]
      },
      "expected_turn_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "last_trusted_event_at": {
        "type": [
          "string",
          "null"
        ],
        "format": "date-time"
      },
      "writer_state": {
        "type": "string",
        "enum": [
          "held",
          "unavailable",
          "none"
        ]
      },
      "active": {
        "type": "boolean"
      },
      "capabilities": {
        "$ref": "SessionCapabilities#"
      },
      "provider_auth": {
        "type": "string",
        "enum": [
          "unknown",
          "authenticated",
          "auth_required",
          "expired"
        ]
      },
      "linked_at": {
        "type": "string",
        "format": "date-time"
      },
      "ticket_activity_at": {
        "type": "string",
        "format": "date-time"
      },
      "native_session_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "original_cwd": {
        "type": [
          "string",
          "null"
        ],
        "maxLength": 8000
      },
      "availability": {
        "enum": [
          "unknown",
          "unavailable"
        ]
      },
      "unavailable_reason": {
        "type": [
          "string",
          "null"
        ]
      },
      "ticket_execution_state": {
        "type": "string",
        "enum": [
          "unknown",
          "active",
          "blocked",
          "completed",
          "stopped",
          "handed_off"
        ],
        "description": "Last known participation on this ticket, independent of native session availability or process activity."
      }
    },
    "required": [
      "id",
      "etag",
      "project_id",
      "agent_id",
      "provider",
      "binding_mode",
      "thread_id",
      "directory_grant_id",
      "runtime",
      "expected_turn_id",
      "last_trusted_event_at",
      "writer_state",
      "active",
      "capabilities",
      "provider_auth",
      "linked_at",
      "ticket_activity_at",
      "ticket_execution_state"
    ],
    "additionalProperties": false
  },
  "TicketSessionListResponse": {
    "$id": "TicketSessionListResponse",
    "type": "object",
    "properties": {
      "data": {
        "type": "array",
        "items": {
          "$ref": "TicketSession#"
        }
      },
      "meta": {
        "$ref": "Meta#"
      },
      "page": {
        "$ref": "Page#"
      },
      "total_count": {
        "type": "integer",
        "minimum": 0
      }
    },
    "required": [
      "data",
      "meta",
      "page"
    ],
    "additionalProperties": false
  },
  "ExportIdentityEvent": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "sequence": {
        "type": "integer",
        "minimum": 0
      },
      "object_id": {
        "type": "string",
        "format": "uuid"
      },
      "action": {
        "type": "string",
        "maxLength": 200
      },
      "actor_id": {
        "type": "string",
        "format": "uuid"
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "payload": {
        "type": "object",
        "additionalProperties": false,
        "properties": {
          "disabled": {
            "type": "boolean"
          },
          "agent_id": {
            "type": "string",
            "format": "uuid"
          },
          "project_id": {
            "type": "string",
            "format": "uuid"
          },
          "session_id": {
            "type": "string",
            "format": "uuid"
          },
          "token_id": {
            "type": "string",
            "format": "uuid"
          },
          "project_ids": {
            "type": "array",
            "maxItems": 10000,
            "items": {
              "type": "string",
              "format": "uuid"
            }
          },
          "reason": {
            "type": "string",
            "maxLength": 20000
          },
          "revision": {
            "type": "integer",
            "minimum": 0
          },
          "sha256": {
            "type": "string",
            "pattern": "^[a-f0-9]{64}$"
          },
          "manifest_revision": {
            "type": "integer",
            "minimum": 0
          },
          "source": {
            "enum": [
              "owner_confirmed",
              "session_reported",
              "native_observed"
            ]
          },
          "entry_ids": {
            "type": "array",
            "maxItems": 1000,
            "items": {
              "type": "string",
              "format": "uuid"
            }
          },
          "authorization": {
            "type": "string",
            "maxLength": 200
          },
          "import_schema_version": {
            "const": 2
          },
          "source_workspace_id": {
            "type": "string",
            "format": "uuid"
          },
          "target_workspace_id": {
            "type": "string",
            "format": "uuid"
          },
          "restored_objects": {
            "type": "integer",
            "minimum": 0,
            "maximum": 100000
          },
          "sessions_unbound": {
            "type": "integer",
            "minimum": 0,
            "maximum": 100000
          },
          "executions_stopped": {
            "type": "integer",
            "minimum": 0,
            "maximum": 100000
          },
          "all_projects": {
            "type": "boolean"
          }
        },
        "required": []
      }
    },
    "required": [
      "sequence",
      "object_id",
      "action",
      "actor_id",
      "created_at",
      "payload"
    ],
    "$id": "ExportIdentityEvent"
  }
};

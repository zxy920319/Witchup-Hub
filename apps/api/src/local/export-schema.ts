// Strict logical schema2 graph. Static copy of the documented export/import contracts.
export const exportSchemas:Record<string,object>={
  "ExportBundle": {
    "type": "object",
    "properties": {
      "schema_version": {
        "const": 2
      },
      "exported_at": {
        "type": "string",
        "format": "date-time"
      },
      "manifest": {
        "type": "array",
        "items": {
          "$ref": "BundleManifestEntry#"
        },
        "minItems": 54,
        "maxItems": 54
      },
      "payload": {
        "$ref": "ExportPayload#"
      }
    },
    "required": [
      "schema_version",
      "exported_at",
      "manifest",
      "payload"
    ],
    "additionalProperties": false
  },
  "BundleManifestEntry": {
    "type": "object",
    "properties": {
      "collection": {
        "type": "string",
        "enum": [
          "projects",
          "nodes",
          "tickets",
          "specs",
          "spec_revisions",
          "instructions",
          "instruction_revisions",
          "sessions",
          "decisions",
          "deliveries",
          "session_events",
          "provider_requests",
          "tool_manifests",
          "tool_readiness",
          "references",
          "attachments",
          "retrospectives",
          "closures",
          "instruction_acks",
          "agents",
          "executions",
          "contexts",
          "progress",
          "delivery_reports",
          "confirmations",
          "events",
          "workspaces",
          "principals",
          "repositories",
          "dependencies",
          "assignment_history",
          "completions",
          "artifacts",
          "execution_acks",
          "messages",
          "tool_syncs",
          "retro_actions",
          "idempotency_history",
          "attachment_blobs",
          "knowledge_candidates",
          "candidate_revisions",
          "retrospective_revisions",
          "spec_import_sources",
          "tool_manifest_revisions",
          "tool_environment_reports",
          "execution_ack_reports",
          "turn_bindings",
          "history_observations",
          "binding_history",
          "hierarchy_events",
          "identity_events",
          "provider_effects",
          "activity_boundaries",
          "tool_sync_authorizations"
        ]
      },
      "count": {
        "type": "integer",
        "minimum": 0
      },
      "sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      }
    },
    "required": [
      "collection",
      "count",
      "sha256"
    ],
    "additionalProperties": false
  },
  "ExportPayload": {
    "type": "object",
    "properties": {
      "projects": {
        "type": "array",
        "items": {
          "$ref": "ExportProject#"
        },
        "maxItems": 100000
      },
      "nodes": {
        "type": "array",
        "items": {
          "$ref": "Node#"
        },
        "maxItems": 100000
      },
      "tickets": {
        "type": "array",
        "items": {
          "$ref": "ExportTicket#"
        },
        "maxItems": 100000
      },
      "specs": {
        "type": "array",
        "items": {
          "$ref": "ExportSpecDocument#"
        },
        "maxItems": 100000
      },
      "spec_revisions": {
        "type": "array",
        "items": {
          "$ref": "ExportRevision#"
        },
        "maxItems": 100000
      },
      "instructions": {
        "type": "array",
        "items": {
          "$ref": "ExportInstructionDocument#"
        },
        "maxItems": 100000
      },
      "instruction_revisions": {
        "type": "array",
        "items": {
          "$ref": "ExportRevision#"
        },
        "maxItems": 100000
      },
      "sessions": {
        "type": "array",
        "items": {
          "$ref": "CollaborationSession#"
        },
        "maxItems": 100000
      },
      "decisions": {
        "type": "array",
        "items": {
          "$ref": "ExportDecision#"
        },
        "maxItems": 100000
      },
      "deliveries": {
        "type": "array",
        "items": {
          "$ref": "Delivery#"
        },
        "maxItems": 100000
      },
      "session_events": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "ExportSessionEvent#"
        }
      },
      "provider_requests": {
        "type": "array",
        "items": {
          "$ref": "ExportProviderRequest#"
        },
        "maxItems": 100000
      },
      "tool_manifests": {
        "type": "array",
        "items": {
          "$ref": "ToolManifest#"
        },
        "maxItems": 100000
      },
      "tool_readiness": {
        "type": "array",
        "items": {
          "$ref": "ToolReadiness#"
        },
        "maxItems": 100000
      },
      "references": {
        "type": "array",
        "items": {
          "$ref": "ExportReference#"
        },
        "maxItems": 100000
      },
      "attachments": {
        "type": "array",
        "items": {
          "$ref": "Attachment#"
        },
        "maxItems": 100000
      },
      "retrospectives": {
        "type": "array",
        "items": {
          "$ref": "Retrospective#"
        },
        "maxItems": 100000
      },
      "closures": {
        "type": "array",
        "items": {
          "$ref": "ExportClosure#"
        },
        "maxItems": 100000
      },
      "instruction_acks": {
        "type": "array",
        "items": {
          "$ref": "InstructionAck#"
        },
        "maxItems": 100000
      },
      "agents": {
        "type": "array",
        "items": {
          "$ref": "ExportAgent#"
        },
        "maxItems": 100000
      },
      "executions": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "ExportExecution#"
        }
      },
      "contexts": {
        "type": "array",
        "items": {
          "$ref": "ExportContextSnapshot#"
        },
        "maxItems": 100000
      },
      "progress": {
        "type": "array",
        "items": {
          "$ref": "ProgressEntry#"
        },
        "maxItems": 100000
      },
      "delivery_reports": {
        "type": "array",
        "items": {
          "$ref": "DeliveryReport#"
        },
        "maxItems": 100000
      },
      "confirmations": {
        "type": "array",
        "items": {
          "$ref": "ExportConfirmation#"
        },
        "maxItems": 100000
      },
      "events": {
        "type": "array",
        "items": {
          "$ref": "ExportActivityEvent#"
        },
        "maxItems": 100000
      },
      "workspaces": {
        "type": "array",
        "items": {
          "$ref": "WorkspaceRecord#"
        },
        "maxItems": 100000
      },
      "principals": {
        "type": "array",
        "items": {
          "$ref": "PrincipalRecord#"
        },
        "maxItems": 100000
      },
      "repositories": {
        "type": "array",
        "items": {
          "$ref": "Repository#"
        },
        "maxItems": 100000
      },
      "dependencies": {
        "type": "array",
        "items": {
          "$ref": "DependencyRecord#"
        },
        "maxItems": 100000
      },
      "assignment_history": {
        "type": "array",
        "items": {
          "$ref": "AssignmentRecord#"
        },
        "maxItems": 100000
      },
      "completions": {
        "type": "array",
        "items": {
          "$ref": "ExportCompletion#"
        },
        "maxItems": 100000
      },
      "artifacts": {
        "type": "array",
        "items": {
          "$ref": "ArtifactRef#"
        },
        "maxItems": 100000
      },
      "execution_acks": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "ExportExecutionAck#"
        }
      },
      "messages": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "ExportMessageObservation#"
        }
      },
      "tool_syncs": {
        "type": "array",
        "items": {
          "$ref": "ToolSync#"
        },
        "maxItems": 100000
      },
      "retro_actions": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "ExportRetrospectiveAction#"
        }
      },
      "idempotency_history": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "ExportIdempotencyRecord#"
        }
      },
      "attachment_blobs": {
        "type": "array",
        "items": {
          "$ref": "AttachmentBlob#"
        },
        "maxItems": 100000
      },
      "knowledge_candidates": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "KnowledgeCandidate#"
        }
      },
      "candidate_revisions": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "CandidateRevision#"
        }
      },
      "retrospective_revisions": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "RetrospectiveRevision#"
        }
      },
      "spec_import_sources": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "SpecImportSource#"
        }
      },
      "tool_manifest_revisions": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "ExportToolManifestRevision#"
        }
      },
      "tool_environment_reports": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "ToolEnvironmentReport#"
        }
      },
      "execution_ack_reports": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "ExportExecutionAcknowledgement#"
        }
      },
      "turn_bindings": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "ExportTurnBinding#"
        }
      },
      "history_observations": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "ExportHistoryObservation#"
        }
      },
      "binding_history": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "ExportBindingHistory#"
        }
      },
      "hierarchy_events": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "ExportHierarchyEvent#"
        }
      },
      "identity_events": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "ExportIdentityEvent#"
        }
      },
      "provider_effects": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "ExportProviderEffect#"
        }
      },
      "activity_boundaries": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "ExportActivityBoundary#"
        }
      },
      "tool_sync_authorizations": {
        "type": "array",
        "maxItems": 100000,
        "items": {
          "$ref": "ExportToolAuthorization#"
        }
      }
    },
    "required": [
      "projects",
      "nodes",
      "tickets",
      "specs",
      "spec_revisions",
      "instructions",
      "instruction_revisions",
      "sessions",
      "decisions",
      "deliveries",
      "session_events",
      "provider_requests",
      "tool_manifests",
      "tool_readiness",
      "references",
      "attachments",
      "retrospectives",
      "closures",
      "instruction_acks",
      "agents",
      "executions",
      "contexts",
      "progress",
      "delivery_reports",
      "confirmations",
      "events",
      "workspaces",
      "principals",
      "repositories",
      "dependencies",
      "assignment_history",
      "completions",
      "artifacts",
      "execution_acks",
      "messages",
      "tool_syncs",
      "retro_actions",
      "idempotency_history",
      "attachment_blobs",
      "knowledge_candidates",
      "candidate_revisions",
      "retrospective_revisions",
      "spec_import_sources",
      "tool_manifest_revisions",
      "tool_environment_reports",
      "execution_ack_reports",
      "turn_bindings",
      "history_observations",
      "binding_history",
      "hierarchy_events",
      "identity_events",
      "provider_effects",
      "activity_boundaries",
      "tool_sync_authorizations"
    ],
    "additionalProperties": false
  },
  "ExportProject": {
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
      },
      "next_ticket_number": {
        "type": "integer",
        "minimum": 1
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
      "created_at",
      "next_ticket_number"
    ],
    "additionalProperties": false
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
    "additionalProperties": false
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
    ]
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
    "additionalProperties": false
  },
  "ExportTicket": {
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
      "active_execution_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "current_completion_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "current_closure_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "work_branch": {
        "type": [
          "string",
          "null"
        ],
        "maxLength": 200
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
      "closure_valid",
      "active_execution_id",
      "current_completion_id",
      "current_closure_id"
    ],
    "additionalProperties": false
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
    ]
  },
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
    ]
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
    ]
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
    "additionalProperties": false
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
    ]
  },
  "ExportSpecDocument": {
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
      },
      "published_title": {
        "type": [
          "string",
          "null"
        ],
        "maxLength": 200
      },
      "row_version": {
        "type": "integer",
        "minimum": 1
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
      "node_id",
      "published_title",
      "row_version"
    ],
    "additionalProperties": false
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
    ]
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
    ]
  },
  "ExportRevision": {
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
      },
      "change_note": {
        "type": "string",
        "maxLength": 4000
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
      "document_kind",
      "change_note"
    ],
    "additionalProperties": false
  },
  "ExportInstructionDocument": {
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
      "row_version": {
        "type": "integer",
        "minimum": 1
      }
    },
    "required": [
      "project_id",
      "etag",
      "draft_body",
      "published",
      "row_version"
    ],
    "additionalProperties": false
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
    "additionalProperties": false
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
    "additionalProperties": false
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
    "additionalProperties": false
  },
  "ExportDecision": {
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
      "expected_turn_id": {
        "type": [
          "string",
          "null"
        ]
      },
      "source_sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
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
      "expected_turn_id",
      "source_sha256"
    ],
    "additionalProperties": false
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
    "additionalProperties": false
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
    "additionalProperties": false
  },
  "ExportSessionEvent": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "session_id": {
        "type": "string",
        "format": "uuid"
      },
      "record": {
        "$ref": "SessionEvent#"
      }
    },
    "required": [
      "session_id",
      "record"
    ]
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
    "additionalProperties": false
  },
  "ExportProviderRequest": {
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
      },
      "item_id": {
        "type": "string",
        "maxLength": 2000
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
      "approval_unavailable_reason",
      "item_id"
    ],
    "additionalProperties": false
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
    "additionalProperties": false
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
    "additionalProperties": false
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
    "additionalProperties": false
  },
  "ExportReference": {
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
      },
      "row_version": {
        "type": "integer",
        "minimum": 1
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
      "source_modified_at",
      "row_version"
    ],
    "additionalProperties": false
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
    "additionalProperties": false
  },
  "Retrospective": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string",
        "minLength": 1,
        "maxLength": 200
      },
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "ticket_id": {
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
      "scope": {
        "enum": [
          "ticket",
          "board"
        ]
      },
      "title": {
        "type": "string",
        "minLength": 1,
        "maxLength": 200
      },
      "body": {
        "type": "string",
        "minLength": 0,
        "maxLength": 200000
      },
      "source_ids": {
        "type": "array",
        "maxItems": 100,
        "uniqueItems": true,
        "items": {
          "type": "string",
          "format": "uuid"
        }
      },
      "unknowns": {
        "type": "array",
        "maxItems": 50,
        "uniqueItems": true,
        "items": {
          "type": "string",
          "minLength": 1,
          "maxLength": 2000
        }
      },
      "state": {
        "enum": [
          "draft",
          "recorded"
        ]
      },
      "receipt": {
        "type": "string",
        "minLength": 0,
        "maxLength": 4000
      },
      "sources": {
        "type": "array",
        "maxItems": 100,
        "items": {
          "type": "object",
          "additionalProperties": false,
          "properties": {
            "id": {
              "type": "string",
              "format": "uuid"
            },
            "kind": {
              "enum": [
                "ticket",
                "execution",
                "completion",
                "closure",
                "decision",
                "reference"
              ]
            },
            "version": {
              "type": "string",
              "minLength": 1,
              "maxLength": 300
            }
          },
          "required": [
            "id",
            "kind",
            "version"
          ]
        }
      },
      "action_ticket_ids": {
        "type": "array",
        "items": {
          "type": "string",
          "format": "uuid"
        }
      },
      "authorization_decision_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "provenance": {
        "type": "object",
        "additionalProperties": false,
        "properties": {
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
          "source": {
            "enum": [
              "owner_confirmed",
              "session_reported"
            ]
          },
          "user_instruction": {
            "type": "string",
            "minLength": 1,
            "maxLength": 4000
          }
        },
        "required": [
          "actor_id",
          "session_id",
          "source",
          "user_instruction"
        ]
      },
      "revision": {
        "type": "integer",
        "minimum": 1
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "updated_at": {
        "type": "string",
        "format": "date-time"
      }
    },
    "required": [
      "id",
      "etag",
      "project_id",
      "ticket_id",
      "node_id",
      "scope",
      "title",
      "body",
      "source_ids",
      "unknowns",
      "state",
      "receipt",
      "sources",
      "action_ticket_ids",
      "authorization_decision_id",
      "provenance",
      "revision",
      "created_at",
      "updated_at"
    ]
  },
  "ExportClosure": {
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
      },
      "source_sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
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
      "session_id",
      "source_sha256"
    ],
    "additionalProperties": false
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
    ]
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
    "additionalProperties": false
  },
  "ExportAgent": {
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
      },
      "workspace_id": {
        "type": "string",
        "format": "uuid"
      },
      "row_version": {
        "type": "integer",
        "minimum": 1
      }
    },
    "required": [
      "id",
      "etag",
      "name",
      "disabled",
      "historical_only",
      "workspace_id",
      "row_version"
    ],
    "additionalProperties": false
  },
  "ExportExecution": {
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
        "$ref": "ExportWorkspaceReport#"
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
      "actor_id",
      "assignment_epoch",
      "state",
      "started_at",
      "ended_at",
      "acked_snapshot_id",
      "base_snapshot_id",
      "workspace_report",
      "last_report_at",
      "session_id"
    ],
    "additionalProperties": false
  },
  "ExportWorkspaceReport": {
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
        ]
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
    ]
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
    ]
  },
  "ExportContextSnapshot": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "content": {
        "$ref": "ContextContent#"
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      }
    },
    "required": [
      "id",
      "ticket_id",
      "sha256",
      "content",
      "created_at"
    ]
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
    "additionalProperties": false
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
    "additionalProperties": false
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
    "additionalProperties": false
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
    "additionalProperties": false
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
    "additionalProperties": false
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
    "additionalProperties": false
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
    "additionalProperties": false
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
    "additionalProperties": false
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
    ]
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
    "additionalProperties": false
  },
  "ExportConfirmation": {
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
      },
      "source_sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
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
      "created_at",
      "source_sha256"
    ],
    "additionalProperties": false
  },
  "ExportActivityEvent": {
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
          },
          "retro_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "candidate_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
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
    "additionalProperties": false
  },
  "WorkspaceRecord": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "name": {
        "type": "string"
      },
      "timezone": {
        "type": "string"
      },
      "owner_principal_id": {
        "type": "string",
        "format": "uuid"
      },
      "next_event_sequence": {
        "type": "integer",
        "minimum": 0
      },
      "locale": {
        "enum": [
          "en",
          "zh-CN"
        ]
      }
    },
    "required": [
      "id",
      "name",
      "timezone",
      "owner_principal_id",
      "next_event_sequence",
      "locale"
    ],
    "additionalProperties": false
  },
  "PrincipalRecord": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "kind": {
        "type": "string",
        "enum": [
          "owner",
          "agent"
        ]
      },
      "display_name": {
        "type": "string"
      },
      "historical_only": {
        "type": "boolean"
      }
    },
    "required": [
      "id",
      "kind",
      "display_name",
      "historical_only"
    ],
    "additionalProperties": false
  },
  "DependencyRecord": {
    "type": "object",
    "properties": {
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "depends_on_id": {
        "type": "string",
        "format": "uuid"
      }
    },
    "required": [
      "ticket_id",
      "depends_on_id"
    ],
    "additionalProperties": false
  },
  "AssignmentRecord": {
    "type": "object",
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "ticket_id": {
        "type": "string",
        "format": "uuid"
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
      "assignment_epoch": {
        "type": "integer",
        "minimum": 0
      },
      "reason": {
        "type": "string"
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      }
    },
    "required": [
      "id",
      "ticket_id",
      "assignee",
      "session_id",
      "assignment_epoch",
      "reason",
      "created_at"
    ],
    "additionalProperties": false
  },
  "ExportCompletion": {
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
      "source_sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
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
      "source_sha256"
    ]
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
    ]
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
    ]
  },
  "ExportExecutionAck": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "execution_id": {
        "type": "string",
        "format": "uuid"
      },
      "snapshot_id": {
        "type": "string",
        "format": "uuid"
      },
      "acknowledged_at": {
        "type": "string",
        "format": "date-time"
      },
      "actor_id": {
        "type": "string",
        "format": "uuid"
      }
    },
    "required": [
      "execution_id",
      "snapshot_id",
      "acknowledged_at",
      "actor_id"
    ]
  },
  "ExportMessageObservation": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "session_id": {
        "type": "string",
        "format": "uuid"
      },
      "sequence": {
        "type": "integer",
        "minimum": 0
      },
      "complete": {
        "type": "boolean"
      },
      "record": {
        "$ref": "Message#"
      }
    },
    "required": [
      "session_id",
      "sequence",
      "complete",
      "record"
    ]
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
    "additionalProperties": false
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
    "additionalProperties": false
  },
  "ExportRetrospectiveAction": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string",
        "maxLength": 200
      },
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "retro_id": {
        "type": "string",
        "format": "uuid"
      },
      "candidate_id": {
        "type": "string",
        "format": "uuid"
      },
      "candidate_revision": {
        "type": "integer",
        "minimum": 1
      },
      "action_key": {
        "type": "string",
        "maxLength": 200
      },
      "input_sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "ticket_id": {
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
      "actor_id": {
        "type": "string",
        "format": "uuid"
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      }
    },
    "required": [
      "id",
      "etag",
      "project_id",
      "retro_id",
      "candidate_id",
      "candidate_revision",
      "action_key",
      "input_sha256",
      "ticket_id",
      "parent_ticket_id",
      "node_id",
      "actor_id",
      "created_at"
    ]
  },
  "ExportIdempotencyRecord": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "principal_id": {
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
      "source_workspace_id": {
        "type": "string",
        "format": "uuid"
      },
      "method": {
        "enum": [
          "POST",
          "PATCH"
        ]
      },
      "route": {
        "type": "string",
        "maxLength": 1000
      },
      "key": {
        "type": "string",
        "format": "uuid"
      },
      "body_sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "response_status": {
        "type": [
          "integer",
          "null"
        ],
        "minimum": 100,
        "maximum": 599
      },
      "resource_kind": {
        "type": "string",
        "maxLength": 100
      },
      "resource_id": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "created_at": {
        "type": [
          "string",
          "null"
        ],
        "format": "date-time"
      }
    },
    "required": [
      "principal_id",
      "session_id",
      "source_workspace_id",
      "method",
      "route",
      "key",
      "body_sha256",
      "response_status",
      "resource_kind",
      "resource_id",
      "created_at"
    ]
  },
  "AttachmentBlob": {
    "type": "object",
    "properties": {
      "attachment_id": {
        "type": "string",
        "format": "uuid"
      },
      "sha256": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "content_base64": {
        "type": "string",
        "contentEncoding": "base64",
        "maxLength": 13981016
      }
    },
    "required": [
      "attachment_id",
      "sha256",
      "content_base64"
    ],
    "additionalProperties": false
  },
  "KnowledgeCandidate": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string",
        "minLength": 1,
        "maxLength": 200
      },
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "proposal_key": {
        "type": "string",
        "pattern": "^[a-zA-Z0-9._-]{1,128}$"
      },
      "title": {
        "type": "string",
        "minLength": 1,
        "maxLength": 200
      },
      "body": {
        "type": "string",
        "minLength": 1,
        "maxLength": 50000
      },
      "future_use": {
        "type": "string",
        "minLength": 1,
        "maxLength": 4000
      },
      "applicability": {
        "type": "object",
        "additionalProperties": false,
        "properties": {
          "module": {
            "type": "string",
            "minLength": 1,
            "maxLength": 500
          },
          "change_type": {
            "type": "string",
            "minLength": 1,
            "maxLength": 500
          },
          "version": {
            "type": "string",
            "minLength": 1,
            "maxLength": 500
          }
        },
        "required": [
          "module",
          "change_type",
          "version"
        ]
      },
      "evidence": {
        "type": "array",
        "maxItems": 30,
        "items": {
          "type": "string",
          "minLength": 1,
          "maxLength": 2000
        },
        "minItems": 1
      },
      "assumptions": {
        "type": "array",
        "maxItems": 30,
        "items": {
          "type": "string",
          "minLength": 1,
          "maxLength": 2000
        }
      },
      "superseded_by": {
        "type": [
          "string",
          "null"
        ],
        "format": "uuid"
      },
      "suggested_classification": {
        "enum": [
          "project_fact",
          "recommendation",
          "execution_rule",
          "improvement"
        ]
      },
      "change_type": {
        "enum": [
          "add",
          "revise",
          "merge",
          "simplify",
          "retire"
        ]
      },
      "replaces": {
        "type": "array",
        "maxItems": 10,
        "items": {
          "type": "object",
          "additionalProperties": false,
          "properties": {
            "id": {
              "type": "string",
              "format": "uuid"
            },
            "etag": {
              "type": "string",
              "minLength": 1,
              "maxLength": 200
            }
          },
          "required": [
            "id",
            "etag"
          ]
        }
      },
      "source": {
        "type": "object",
        "additionalProperties": false,
        "properties": {
          "retro_id": {
            "type": "string",
            "format": "uuid"
          },
          "revision": {
            "type": "integer",
            "minimum": 1
          },
          "sha256": {
            "type": "string",
            "pattern": "^[a-f0-9]{64}$"
          }
        },
        "required": [
          "retro_id",
          "revision",
          "sha256"
        ]
      },
      "provenance": {
        "type": "object",
        "additionalProperties": false,
        "properties": {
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
          "source": {
            "enum": [
              "owner_confirmed",
              "session_reported"
            ]
          }
        },
        "required": [
          "actor_id",
          "session_id",
          "source"
        ]
      },
      "state": {
        "enum": [
          "proposed",
          "approved",
          "rejected",
          "implemented",
          "retired"
        ]
      },
      "approval": {
        "anyOf": [
          {
            "type": "object",
            "additionalProperties": false,
            "properties": {
              "classification": {
                "anyOf": [
                  {
                    "enum": [
                      "project_fact",
                      "recommendation",
                      "execution_rule",
                      "improvement"
                    ]
                  },
                  {
                    "type": "null"
                  }
                ]
              },
              "decision": {
                "enum": [
                  "approve",
                  "reject"
                ]
              },
              "target": {
                "anyOf": [
                  {
                    "type": "object",
                    "additionalProperties": false,
                    "properties": {
                      "kind": {
                        "enum": [
                          "instruction",
                          "spec",
                          "repository"
                        ]
                      },
                      "document_id": {
                        "type": "string",
                        "format": "uuid"
                      }
                    },
                    "required": [
                      "kind",
                      "document_id"
                    ]
                  },
                  {
                    "type": "null"
                  }
                ]
              },
              "receipt": {
                "type": "string",
                "minLength": 1,
                "maxLength": 4000
              },
              "actor_id": {
                "type": "string",
                "format": "uuid"
              },
              "created_at": {
                "type": "string",
                "format": "date-time"
              }
            },
            "required": [
              "classification",
              "decision",
              "target",
              "receipt",
              "actor_id",
              "created_at"
            ]
          },
          {
            "type": "null"
          }
        ]
      },
      "implementation": {
        "type": "object",
        "additionalProperties": false,
        "properties": {
          "status": {
            "enum": [
              "not_approved",
              "pending",
              "applied_to_revision",
              "retired_original",
              "pending_external_verification",
              "ticket_created",
              "applied_to_completion"
            ]
          },
          "target": {
            "anyOf": [
              {
                "type": "object",
                "additionalProperties": false,
                "properties": {
                  "kind": {
                    "enum": [
                      "instruction",
                      "spec",
                      "repository"
                    ]
                  },
                  "document_id": {
                    "type": "string",
                    "format": "uuid"
                  }
                },
                "required": [
                  "kind",
                  "document_id"
                ]
              },
              {
                "type": "null"
              }
            ]
          },
          "baseline_revision": {
            "type": [
              "integer",
              "null"
            ],
            "minimum": 0
          },
          "baseline_sha256": {
            "type": [
              "string",
              "null"
            ],
            "maxLength": 64
          },
          "revision": {
            "type": [
              "integer",
              "null"
            ],
            "minimum": 1
          },
          "sha256": {
            "type": [
              "string",
              "null"
            ],
            "maxLength": 64
          },
          "excerpt": {
            "type": [
              "string",
              "null"
            ],
            "maxLength": 50000
          },
          "receipt": {
            "type": "string",
            "minLength": 0,
            "maxLength": 4000
          },
          "actor_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "recorded_at": {
            "type": [
              "string",
              "null"
            ],
            "format": "date-time"
          },
          "ticket_id": {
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
          "closure_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "repository_report": {
            "anyOf": [
              {
                "type": "object",
                "additionalProperties": false,
                "properties": {
                  "commit": {
                    "type": "string",
                    "pattern": "^[a-f0-9]{40,64}$"
                  },
                  "path": {
                    "type": "string",
                    "minLength": 1,
                    "maxLength": 2000
                  },
                  "evidence": {
                    "type": "string",
                    "minLength": 1,
                    "maxLength": 4000
                  }
                },
                "required": [
                  "commit",
                  "path",
                  "evidence"
                ]
              },
              {
                "type": "null"
              }
            ]
          }
        },
        "required": [
          "status",
          "target",
          "baseline_revision",
          "baseline_sha256",
          "revision",
          "sha256",
          "excerpt",
          "receipt",
          "actor_id",
          "recorded_at",
          "ticket_id",
          "completion_id",
          "closure_id",
          "repository_report"
        ]
      },
      "revision": {
        "type": "integer",
        "minimum": 1
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "updated_at": {
        "type": "string",
        "format": "date-time"
      }
    },
    "required": [
      "id",
      "etag",
      "project_id",
      "proposal_key",
      "title",
      "body",
      "future_use",
      "applicability",
      "evidence",
      "assumptions",
      "suggested_classification",
      "change_type",
      "replaces",
      "source",
      "provenance",
      "state",
      "approval",
      "implementation",
      "revision",
      "created_at",
      "updated_at"
    ]
  },
  "CandidateRevision": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string",
        "minLength": 1,
        "maxLength": 200
      },
      "candidate_id": {
        "type": "string",
        "format": "uuid"
      },
      "revision": {
        "type": "integer",
        "minimum": 1
      },
      "record": {
        "$ref": "KnowledgeCandidate#"
      },
      "provenance": {
        "type": "object",
        "additionalProperties": false,
        "properties": {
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
          "source": {
            "enum": [
              "owner_confirmed",
              "session_reported"
            ]
          }
        },
        "required": [
          "actor_id",
          "session_id",
          "source"
        ]
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      }
    },
    "required": [
      "id",
      "etag",
      "candidate_id",
      "revision",
      "record",
      "provenance",
      "created_at"
    ]
  },
  "RetrospectiveRevision": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "etag": {
        "type": "string",
        "minLength": 1,
        "maxLength": 200
      },
      "retro_id": {
        "type": "string",
        "format": "uuid"
      },
      "revision": {
        "type": "integer",
        "minimum": 1
      },
      "record": {
        "$ref": "Retrospective#"
      },
      "provenance": {
        "type": "object",
        "additionalProperties": false,
        "properties": {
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
          "source": {
            "enum": [
              "owner_confirmed",
              "session_reported"
            ]
          },
          "user_instruction": {
            "type": "string",
            "minLength": 1,
            "maxLength": 4000
          }
        },
        "required": [
          "actor_id",
          "session_id",
          "source",
          "user_instruction"
        ]
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      }
    },
    "required": [
      "id",
      "etag",
      "retro_id",
      "revision",
      "record",
      "provenance",
      "created_at"
    ]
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
    ]
  },
  "ExportToolManifestRevision": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "project_id": {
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
      "entries": {
        "type": "array",
        "maxItems": 1000,
        "items": {
          "$ref": "ToolEntry#"
        }
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "actor_id": {
        "type": "string",
        "format": "uuid"
      }
    },
    "required": [
      "project_id",
      "revision",
      "sha256",
      "entries",
      "created_at",
      "actor_id"
    ]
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
    }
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
    }
  },
  "ExportExecutionAcknowledgement": {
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
        "$ref": "ExportWorkspaceReport#"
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
    ]
  },
  "ExportTurnBinding": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "session_id": {
        "type": "string",
        "format": "uuid"
      },
      "turn_id": {
        "type": "string",
        "maxLength": 500
      },
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "assignment_epoch": {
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
      "turn_id",
      "ticket_id",
      "assignment_epoch",
      "snapshot_id"
    ]
  },
  "ExportHistoryObservation": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "session_id": {
        "type": "string",
        "format": "uuid"
      },
      "complete": {
        "type": "boolean"
      },
      "observed_at": {
        "type": "string",
        "format": "date-time"
      }
    },
    "required": [
      "session_id",
      "complete",
      "observed_at"
    ]
  },
  "ExportBindingHistory": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
      },
      "session_id": {
        "type": "string",
        "format": "uuid"
      },
      "thread_id": {
        "type": "string",
        "maxLength": 500
      },
      "directory_grant_id": {
        "type": "string",
        "format": "uuid"
      },
      "previous_thread_id": {
        "type": [
          "string",
          "null"
        ],
        "maxLength": 500
      },
      "reason": {
        "type": "string",
        "maxLength": 4000
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      }
    },
    "required": [
      "id",
      "session_id",
      "thread_id",
      "directory_grant_id",
      "previous_thread_id",
      "reason",
      "created_at"
    ]
  },
  "ExportHierarchyEvent": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "sequence": {
        "type": "integer",
        "minimum": 0
      },
      "project_id": {
        "type": "string",
        "format": "uuid"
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
          "parent_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "before_parent": {
            "type": [
              "string",
              "null"
            ],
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
          "session_id": {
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
          "snapshot_id": {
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
          "closure_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "dependency_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "descendant_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "progress_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "report_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "confirmation_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "new_session_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "task_version": {
            "type": "integer",
            "minimum": 0
          },
          "previous_task_version": {
            "type": "integer",
            "minimum": 0
          },
          "assignment_epoch": {
            "type": "integer",
            "minimum": 0
          },
          "reason": {
            "type": [
              "string",
              "null"
            ],
            "maxLength": 20000
          },
          "unblock_condition": {
            "type": [
              "string",
              "null"
            ],
            "maxLength": 20000
          },
          "next_step": {
            "type": [
              "string",
              "null"
            ],
            "maxLength": 20000
          },
          "handoff_text": {
            "type": [
              "string",
              "null"
            ],
            "maxLength": 20000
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
          "planning_reason": {
            "type": [
              "string",
              "null"
            ],
            "maxLength": 20000
          },
          "etag": {
            "type": "string",
            "maxLength": 200
          },
          "source_etag": {
            "type": [
              "string",
              "null"
            ],
            "maxLength": 200
          },
          "descendant_signature": {
            "type": "string",
            "maxLength": 200
          },
          "action": {
            "type": "string",
            "maxLength": 200
          },
          "from": {
            "type": "string",
            "maxLength": 200
          },
          "to": {
            "type": "string",
            "maxLength": 200
          },
          "dimension": {
            "type": "string",
            "maxLength": 200
          },
          "state": {
            "type": "string",
            "maxLength": 200
          },
          "actor_id": {
            "type": "string",
            "format": "uuid"
          },
          "source": {
            "enum": [
              "owner",
              "session"
            ]
          },
          "archived": {
            "type": "boolean"
          },
          "context_stale": {
            "type": "boolean"
          },
          "clear_assignee": {
            "type": "boolean"
          },
          "children": {
            "type": "array",
            "maxItems": 10000,
            "items": {
              "type": "string",
              "format": "uuid"
            }
          },
          "new_assignee": {
            "anyOf": [
              {
                "$ref": "PrincipalAssignment#"
              },
              {
                "type": "null"
              }
            ]
          },
          "revision": {
            "type": "integer",
            "minimum": 0
          },
          "instruction_revision": {
            "type": "integer",
            "minimum": 0
          },
          "sha256": {
            "type": "string",
            "pattern": "^[a-f0-9]{64}$"
          },
          "change_note": {
            "type": "string",
            "maxLength": 4000
          },
          "spec_id": {
            "type": [
              "string",
              "null"
            ],
            "format": "uuid"
          },
          "body_sha256": {
            "type": "string",
            "pattern": "^[a-f0-9]{64}$"
          },
          "lease_id": {
            "type": "string",
            "format": "uuid"
          },
          "receipt_id": {
            "type": "string",
            "format": "uuid"
          },
          "confirm_invalidated": {
            "type": "boolean"
          },
          "evidence": {
            "type": "string",
            "maxLength": 20000
          },
          "target_branch": {
            "type": "string",
            "maxLength": 200
          },
          "target_before": {
            "type": "string",
            "maxLength": 64
          },
          "receipt": {
            "$ref": "IntegrationReceipt#"
          },
          "record": {
            "$ref": "PullRequestRecord#"
          },
          "result_commit": {
            "type": "string",
            "maxLength": 64
          },
          "target_session_id": {
            "type": "string",
            "format": "uuid"
          },
          "criteria": {
            "type": "array",
            "maxItems": 200,
            "items": {
              "type": "object",
              "additionalProperties": false,
              "required": [
                "criterion_id",
                "status",
                "evidence"
              ],
              "properties": {
                "criterion_id": {
                  "type": "string",
                  "minLength": 1,
                  "maxLength": 200
                },
                "status": {
                  "enum": [
                    "pass",
                    "fail"
                  ]
                },
                "evidence": {
                  "type": "string",
                  "minLength": 1,
                  "maxLength": 20000
                }
              }
            }
          },
          "candidate": {
            "type": "object",
            "additionalProperties": false,
            "required": [
              "execution_id",
              "summary",
              "result"
            ],
            "properties": {
              "execution_id": {
                "type": "string",
                "format": "uuid"
              },
              "summary": {
                "type": "string",
                "minLength": 1,
                "maxLength": 20000
              },
              "result": {
                "$ref": "Result#"
              }
            }
          },
          "criterion_ids": {
            "type": "array",
            "maxItems": 200,
            "items": {
              "type": "string",
              "maxLength": 200
            }
          },
          "evidence_signature": {
            "type": "string",
            "pattern": "^[a-f0-9]{64}$"
          },
          "verification_source": {
            "enum": [
              "owner_confirmed",
              "session_reported"
            ]
          },
          "created_at": {
            "type": "string",
            "format": "date-time"
          },
          "code": {
            "type": "string",
            "maxLength": 200
          },
          "client_reported_at": {
            "type": "string",
            "format": "date-time"
          },
          "owner_decision": {
            "$ref": "OwnerDecisionAudit#"
          }
        },
        "required": []
      }
    },
    "required": [
      "sequence",
      "project_id",
      "object_id",
      "action",
      "actor_id",
      "created_at",
      "payload"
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
    ]
  },
  "OwnerDecisionAudit": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "ticket_id": {
        "type": "string",
        "format": "uuid"
      },
      "task_version": {
        "type": "integer",
        "minimum": 1
      },
      "before": {
        "type": "string",
        "maxLength": 20000
      },
      "snapshot_hash": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "evidence_signature": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "target_branch": {
        "anyOf": [
          {
            "type": "string",
            "maxLength": 20000
          },
          {
            "type": "null"
          }
        ]
      },
      "result_commit": {
        "anyOf": [
          {
            "type": "string",
            "maxLength": 20000
          },
          {
            "type": "null"
          }
        ]
      },
      "gates": {
        "type": "array",
        "items": {
          "type": "string",
          "maxLength": 20000
        }
      },
      "blockers": {
        "type": "array",
        "items": {
          "type": "object",
          "additionalProperties": false,
          "properties": {
            "ticket_id": {
              "type": "string",
              "format": "uuid"
            },
            "key": {
              "type": "string",
              "maxLength": 20000
            },
            "state": {
              "type": "string",
              "maxLength": 20000
            },
            "reason": {
              "type": "string",
              "maxLength": 20000
            },
            "explanation": {
              "type": "string",
              "maxLength": 20000
            },
            "action": {
              "type": "string",
              "maxLength": 20000
            }
          },
          "required": [
            "ticket_id",
            "key",
            "state",
            "reason",
            "explanation",
            "action"
          ]
        }
      },
      "waivers": {
        "type": "array",
        "items": {
          "type": "string",
          "maxLength": 20000
        }
      },
      "signature": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "reason": {
        "type": "string",
        "minLength": 1,
        "maxLength": 4000,
        "pattern": "\\S"
      },
      "delegate_session_id": {
        "anyOf": [
          {
            "type": "string",
            "format": "uuid"
          },
          {
            "type": "null"
          }
        ]
      },
      "owner_id": {
        "type": "string",
        "format": "uuid"
      },
      "grant_id": {
        "type": "string",
        "format": "uuid"
      },
      "agent_id": {
        "type": "string",
        "format": "uuid"
      },
      "expires_at": {
        "type": "string",
        "maxLength": 20000
      },
      "executor_id": {
        "type": "string",
        "format": "uuid"
      },
      "closure_id": {
        "type": "string",
        "format": "uuid"
      },
      "after": {
        "type": "string",
        "maxLength": 20000
      },
      "execution_id": {
        "anyOf": [
          {
            "type": "string",
            "format": "uuid"
          },
          {
            "type": "null"
          }
        ]
      }
    },
    "required": [
      "project_id",
      "ticket_id",
      "task_version",
      "before",
      "snapshot_hash",
      "evidence_signature",
      "target_branch",
      "result_commit",
      "gates",
      "blockers",
      "waivers",
      "signature",
      "reason",
      "delegate_session_id",
      "owner_id"
    ]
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
    ]
  },
  "ExportProviderEffect": {
    "oneOf": [
      {
        "type": "object",
        "additionalProperties": false,
        "properties": {
          "id": {
            "type": "string",
            "format": "uuid"
          },
          "session_id": {
            "type": "string",
            "format": "uuid"
          },
          "status": {
            "enum": [
              "saved",
              "sending",
              "accepted",
              "failed",
              "unknown"
            ]
          },
          "request_id": {
            "type": "string",
            "format": "uuid"
          },
          "actor_id": {
            "type": "string",
            "format": "uuid"
          },
          "idempotency_key": {
            "type": "string",
            "format": "uuid"
          },
          "input_sha256": {
            "type": "string",
            "pattern": "^[a-f0-9]{64}$"
          },
          "created_at": {
            "type": "string",
            "format": "date-time"
          },
          "updated_at": {
            "type": "string",
            "format": "date-time"
          },
          "error_code": {
            "type": [
              "string",
              "null"
            ],
            "maxLength": 100
          },
          "error_status": {
            "type": [
              "integer",
              "null"
            ],
            "minimum": 100,
            "maximum": 599
          },
          "kind": {
            "const": "binding"
          },
          "reply_request_id": {
            "type": "null"
          },
          "payload": {
            "$ref": "ExportBindingPayload#"
          },
          "response": {
            "anyOf": [
              {
                "$ref": "CollaborationSession#"
              },
              {
                "type": "null"
              }
            ]
          }
        },
        "required": [
          "id",
          "session_id",
          "status",
          "request_id",
          "actor_id",
          "idempotency_key",
          "input_sha256",
          "created_at",
          "updated_at",
          "error_code",
          "error_status",
          "kind",
          "reply_request_id",
          "payload",
          "response"
        ]
      },
      {
        "type": "object",
        "additionalProperties": false,
        "properties": {
          "id": {
            "type": "string",
            "format": "uuid"
          },
          "session_id": {
            "type": "string",
            "format": "uuid"
          },
          "status": {
            "enum": [
              "saved",
              "sending",
              "accepted",
              "failed",
              "unknown"
            ]
          },
          "request_id": {
            "type": "string",
            "format": "uuid"
          },
          "actor_id": {
            "type": "string",
            "format": "uuid"
          },
          "idempotency_key": {
            "type": "string",
            "format": "uuid"
          },
          "input_sha256": {
            "type": "string",
            "pattern": "^[a-f0-9]{64}$"
          },
          "created_at": {
            "type": "string",
            "format": "date-time"
          },
          "updated_at": {
            "type": "string",
            "format": "date-time"
          },
          "error_code": {
            "type": [
              "string",
              "null"
            ],
            "maxLength": 100
          },
          "error_status": {
            "type": [
              "integer",
              "null"
            ],
            "minimum": 100,
            "maximum": 599
          },
          "kind": {
            "const": "resume"
          },
          "reply_request_id": {
            "type": "null"
          },
          "payload": {
            "$ref": "SessionResume#"
          },
          "response": {
            "anyOf": [
              {
                "$ref": "CollaborationSession#"
              },
              {
                "type": "null"
              }
            ]
          }
        },
        "required": [
          "id",
          "session_id",
          "status",
          "request_id",
          "actor_id",
          "idempotency_key",
          "input_sha256",
          "created_at",
          "updated_at",
          "error_code",
          "error_status",
          "kind",
          "reply_request_id",
          "payload",
          "response"
        ]
      },
      {
        "type": "object",
        "additionalProperties": false,
        "properties": {
          "id": {
            "type": "string",
            "format": "uuid"
          },
          "session_id": {
            "type": "string",
            "format": "uuid"
          },
          "status": {
            "enum": [
              "saved",
              "sending",
              "accepted",
              "failed",
              "unknown"
            ]
          },
          "request_id": {
            "type": "string",
            "format": "uuid"
          },
          "actor_id": {
            "type": "string",
            "format": "uuid"
          },
          "idempotency_key": {
            "type": "string",
            "format": "uuid"
          },
          "input_sha256": {
            "type": "string",
            "pattern": "^[a-f0-9]{64}$"
          },
          "created_at": {
            "type": "string",
            "format": "date-time"
          },
          "updated_at": {
            "type": "string",
            "format": "date-time"
          },
          "error_code": {
            "type": [
              "string",
              "null"
            ],
            "maxLength": 100
          },
          "error_status": {
            "type": [
              "integer",
              "null"
            ],
            "minimum": 100,
            "maximum": 599
          },
          "kind": {
            "const": "send"
          },
          "reply_request_id": {
            "type": "null"
          },
          "payload": {
            "$ref": "SendRequest#"
          },
          "response": {
            "anyOf": [
              {
                "$ref": "Delivery#"
              },
              {
                "type": "null"
              }
            ]
          }
        },
        "required": [
          "id",
          "session_id",
          "status",
          "request_id",
          "actor_id",
          "idempotency_key",
          "input_sha256",
          "created_at",
          "updated_at",
          "error_code",
          "error_status",
          "kind",
          "reply_request_id",
          "payload",
          "response"
        ]
      },
      {
        "type": "object",
        "additionalProperties": false,
        "properties": {
          "id": {
            "type": "string",
            "format": "uuid"
          },
          "session_id": {
            "type": "string",
            "format": "uuid"
          },
          "status": {
            "enum": [
              "saved",
              "sending",
              "accepted",
              "failed",
              "unknown"
            ]
          },
          "request_id": {
            "type": "string",
            "format": "uuid"
          },
          "actor_id": {
            "type": "string",
            "format": "uuid"
          },
          "idempotency_key": {
            "type": "string",
            "format": "uuid"
          },
          "input_sha256": {
            "type": "string",
            "pattern": "^[a-f0-9]{64}$"
          },
          "created_at": {
            "type": "string",
            "format": "date-time"
          },
          "updated_at": {
            "type": "string",
            "format": "date-time"
          },
          "error_code": {
            "type": [
              "string",
              "null"
            ],
            "maxLength": 100
          },
          "error_status": {
            "type": [
              "integer",
              "null"
            ],
            "minimum": 100,
            "maximum": 599
          },
          "kind": {
            "const": "reply"
          },
          "reply_request_id": {
            "type": "string",
            "format": "uuid"
          },
          "payload": {
            "$ref": "ProviderReply#"
          },
          "response": {
            "anyOf": [
              {
                "$ref": "Delivery#"
              },
              {
                "type": "null"
              }
            ]
          }
        },
        "required": [
          "id",
          "session_id",
          "status",
          "request_id",
          "actor_id",
          "idempotency_key",
          "input_sha256",
          "created_at",
          "updated_at",
          "error_code",
          "error_status",
          "kind",
          "reply_request_id",
          "payload",
          "response"
        ]
      }
    ]
  },
  "ExportBindingPayload": {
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
    "additionalProperties": false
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
    "additionalProperties": false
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
    "additionalProperties": false
  },
  "ExportActivityBoundary": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "project_id": {
        "type": "string",
        "format": "uuid"
      },
      "sequence": {
        "type": "integer",
        "minimum": 0
      },
      "started_at": {
        "type": "string",
        "format": "date-time"
      }
    },
    "required": [
      "project_id",
      "sequence",
      "started_at"
    ]
  },
  "ExportToolAuthorization": {
    "type": "object",
    "additionalProperties": false,
    "properties": {
      "id": {
        "type": "string",
        "format": "uuid"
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
        "maxItems": 1000,
        "items": {
          "type": "string",
          "format": "uuid"
        }
      },
      "created_at": {
        "type": "string",
        "format": "date-time"
      },
      "actor_id": {
        "type": "string",
        "format": "uuid"
      },
      "original_revoked": {
        "type": "boolean"
      },
      "row_version": {
        "type": "integer",
        "minimum": 1
      },
      "historical_only": {
        "const": true
      }
    },
    "required": [
      "id",
      "project_id",
      "manifest_revision",
      "entry_ids",
      "created_at",
      "actor_id",
      "original_revoked",
      "row_version",
      "historical_only"
    ]
  },
  "ExportBundleResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "ExportBundle#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false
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
    "additionalProperties": false
  },
  "ImportPreviewRequest": {
    "$ref": "ExportBundle#"
  },
  "ImportApplyRequest": {
    "type": "object",
    "properties": {
      "preview_hash": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "import_bundle": {
        "$ref": "ImportPreviewRequest#"
      }
    },
    "additionalProperties": false,
    "required": [
      "preview_hash",
      "import_bundle"
    ]
  },
  "ImportPreview": {
    "type": "object",
    "properties": {
      "preview_hash": {
        "type": "string",
        "pattern": "^[a-f0-9]{64}$"
      },
      "schema_version": {
        "const": 2
      },
      "object_count": {
        "type": "integer",
        "minimum": 0
      },
      "warnings": {
        "type": "array",
        "items": {
          "type": "string"
        }
      },
      "can_apply": {
        "type": "boolean"
      }
    },
    "required": [
      "preview_hash",
      "schema_version",
      "object_count",
      "warnings",
      "can_apply"
    ],
    "additionalProperties": false
  },
  "ImportApplied": {
    "type": "object",
    "properties": {
      "schema_version": {
        "const": 2
      },
      "restored_objects": {
        "type": "integer",
        "minimum": 0
      },
      "sessions_unbound": {
        "type": "integer",
        "minimum": 0
      },
      "executions_stopped": {
        "type": "integer",
        "minimum": 0
      },
      "report_id": {
        "type": "string",
        "format": "uuid"
      }
    },
    "required": [
      "schema_version",
      "restored_objects",
      "sessions_unbound",
      "executions_stopped",
      "report_id"
    ],
    "additionalProperties": false
  },
  "ImportPreviewResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "ImportPreview#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false
  },
  "ImportAppliedResponse": {
    "type": "object",
    "properties": {
      "data": {
        "$ref": "ImportApplied#"
      },
      "meta": {
        "$ref": "Meta#"
      }
    },
    "required": [
      "data",
      "meta"
    ],
    "additionalProperties": false
  }
};

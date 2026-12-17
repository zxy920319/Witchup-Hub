package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"net/http"
	"strings"
)

const codexReviewModel = "Codex (OpenAI)"

func customModel(model string) bool { return strings.HasPrefix(model, "API · ") }

type assistantInput struct {
	Dispatch, Execution                                 uuid.UUID `json:",omitzero"`
	Phase, Tests                                        string    `json:",omitempty"`
	Sequence                                            int64     `json:",omitempty"`
	Agent                                               string    `json:",omitempty"`
	TicketVersion                                       int64     `json:",omitempty"`
	Development                                         bool      `json:",omitempty"`
	ConfirmDevelopment                                  bool      `json:",omitempty"`
	ConfirmEndpoint                                     string
	ConfirmCodex                                        bool
	TicketID, SnapshotID, ReviewID                      uuid.UUID
	Report                                              json.RawMessage
	ProjectID, DeviceID, InstanceID, RequestID, LeaseID uuid.UUID
	Action, Fingerprint, Provider, Model                string
	Generation, Version                                 int64
	Ready                                               bool
	Capabilities                                        []string
}
type assistantDevice struct {
	Development bool      `json:"development"`
	DeviceID    uuid.UUID `json:"deviceId"`
	LeaseID     uuid.UUID `json:"leaseId"`
	Model       string    `json:"model"`
	Available   bool      `json:"available"`
}

const assistantLive = "revoked_at IS NULL AND expires_at>clock_timestamp() AND model<>''"

func (s *ownerServer) assistant(w http.ResponseWriter, r *http.Request, owner uuid.UUID) {
	var in assistantInput
	if r.Method != "POST" || !readLimited(w, r, &in, 262144) || (in.ProjectID == uuid.Nil && (owner == uuid.Nil || in.Action != "presence")) {
		w.WriteHeader(400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	ctx, ws := r.Context(), s.store.Workspace
	tx, err := s.store.Pool.Begin(ctx)
	if err != nil {
		w.WriteHeader(503)
		return
	}
	defer tx.Rollback(ctx)
	p, d := in.ProjectID, in.DeviceID
	op := in.Action
	native := owner == uuid.Nil
	respond := func(value any) {
		if tx.Commit(ctx) != nil {
			w.WriteHeader(503)
			return
		}
		if op == "unregister" {
			w.WriteHeader(204)
			return
		}
		json.NewEncoder(w).Encode(value)
	}
	const key = "workspace_id=$1 AND project_id=$2 AND device_id=$3"
	if !native && op == "presence" {
		var rows json.RawMessage
		err = tx.QueryRow(ctx, `SELECT coalesce(jsonb_agg(jsonb_build_object(
   'project',p.id,'name',p.name,'device',d.device_id,'model',d.model,
   'online',coalesce(d.expires_at>clock_timestamp(),false)) ORDER BY p.name,d.device_id),'[]')
   FROM assistant_devices d JOIN projects p ON p.workspace_id=d.workspace_id AND p.id=d.project_id
   WHERE d.workspace_id=$1 AND d.revoked_at IS NULL AND NOT p.archived`, ws).Scan(&rows)
		if err != nil {
			w.WriteHeader(503)
			return
		}
		respond(rows)
		return
	}
	if !native && op == "list" {
		rows, e := tx.Query(ctx, "SELECT coalesce(development AND expires_at>clock_timestamp(),false),device_id,coalesce(lease_id,$3),model,coalesce("+assistantLive+",false) FROM assistant_devices WHERE workspace_id=$1 AND project_id=$2 AND revoked_at IS NULL ORDER BY device_id", ws, p, uuid.Nil)
		if e != nil {
			w.WriteHeader(503)
			return
		}
		list, e := pgx.CollectRows(rows, pgx.RowToStructByPos[assistantDevice])
		if e != nil {
			w.WriteHeader(503)
			return
		}
		respond(list)
		return
	}
	if !native && (op == "develop" || op == "cancelDevelopment") {
		s.dispatch(w, r, tx, in, owner)
		return
	}
	if !native && op == "history" {
		s.assistantReviews(w, r, tx, in, op)
		return
	}
	if d == uuid.Nil || in.RequestID == uuid.Nil {
		w.WriteHeader(400)
		return
	}
	if native {
		op = strings.TrimPrefix(r.URL.Path, "/assistant/v1/")
		if in.InstanceID == uuid.Nil || len(r.Header.Values("Authorization")) != 1 || len(r.Cookies()) != 0 {
			w.WriteHeader(403)
			return
		}
		secret, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || len(secret) != 64 {
			w.WriteHeader(403)
			return
		}
		hash := sha256.Sum256([]byte(secret))
		var valid bool
		if tx.QueryRow(ctx, "SELECT fingerprint=$4 AND revoked_at IS NULL FROM assistant_devices WHERE "+key+" FOR UPDATE", ws, p, d, hash[:]).Scan(&valid) != nil || !valid {
			w.WriteHeader(403)
			return
		}
		if op == "reserve" || op == "progress" || op == "dispatchStatus" {
			s.development(w, r, tx, in, op, respond)
			return
		}
		if op == "take" || op == "result" {
			s.assistantReviews(w, r, tx, in, op)
			return
		}
	} else if op == "review" {
		s.assistantReviews(w, r, tx, in, op)
		return
	} else if op == "pair" {
		fp, e := hex.DecodeString(in.Fingerprint)
		if e != nil || len(fp) != 32 {
			w.WriteHeader(400)
			return
		}
		_, err = tx.Exec(ctx, "INSERT INTO assistant_devices(workspace_id,project_id,device_id,fingerprint,approved_by) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING", ws, p, d, fp, owner)
		var ok bool
		if err != nil || tx.QueryRow(ctx, "SELECT fingerprint=$4 AND revoked_at IS NULL FROM assistant_devices WHERE "+key+" FOR UPDATE", ws, p, d, fp).Scan(&ok) != nil || !ok {
			w.WriteHeader(409)
			return
		}
	} else if op == "revoke" {
		if _, err = tx.Exec(ctx, "UPDATE assistant_devices SET revoked_at=coalesce(revoked_at,clock_timestamp()),model='' WHERE "+key, ws, p, d); err != nil {
			w.WriteHeader(503)
			return
		}
	} else {
		w.WriteHeader(400)
		return
	}
	data, _ := json.Marshal(in)
	digest := sha256.Sum256(append([]byte(op), data...))
	var prior json.RawMessage
	var same bool
	err = tx.QueryRow(ctx, "SELECT digest=$5,response FROM assistant_events WHERE "+key+" AND request_id=$4", ws, p, d, in.RequestID, digest[:]).Scan(&same, &prior)
	if err == nil {
		if !same {
			w.WriteHeader(409)
			return
		}
		respond(prior)
		return
	}
	if err != pgx.ErrNoRows {
		w.WriteHeader(503)
		return
	}
	out := map[string]any{"ok": true}
	if native {
		var gen int64
		var active, matches bool
		err = tx.QueryRow(ctx, "SELECT generation,coalesce(expires_at>clock_timestamp(),false),coalesce(instance_id=$4,false) FROM assistant_devices WHERE "+key, ws, p, d, in.InstanceID).Scan(&gen, &active, &matches)
		if err != nil {
			w.WriteHeader(503)
			return
		}
		switch op {
		case "reconcile":
			var pending json.RawMessage
			if tx.QueryRow(ctx, "SELECT coalesce(jsonb_agg(review_id),'[]') FROM assistant_reviews WHERE "+key+" AND taken_at IS NOT NULL AND report IS NULL AND NOT cancelled", ws, p, d).Scan(&pending) != nil {
				w.WriteHeader(503)
				return
			}
			out = map[string]any{"generation": gen, "pending": pending}
		case "register", "renew", "unregister":
			if in.Generation != gen || (op == "register" && active && !matches) {
				w.WriteHeader(409)
				return
			}
			lease := in.LeaseID
			if op == "register" {
				gen++
				lease = uuid.New()
			}
			validProvider := (in.Provider == "local" && in.Model != codexReviewModel && !customModel(in.Model)) || (in.Provider == "codex" && (!in.Ready || in.Model == codexReviewModel)) || (in.Provider == "api" && (!in.Ready || customModel(in.Model)))
			if op != "unregister" && (!validProvider || in.Version != 1 || len(in.Model) > 160 || (in.Ready && (strings.TrimSpace(in.Model) == "" || len(in.Capabilities) != 1 || in.Capabilities[0] != "ticket.review"))) {
				w.WriteHeader(400)
				return
			}
			if !in.Ready || op == "unregister" {
				in.Model = ""
			}
			tag, e := tx.Exec(ctx, "UPDATE assistant_devices SET generation=$4,instance_id=$5,lease_id=$6,expires_at=CASE WHEN $7 THEN NULL ELSE clock_timestamp()+interval '30 seconds' END,model=$8,development=$10 WHERE "+key+" AND ($9 OR (instance_id=$5 AND lease_id=$6 AND expires_at>clock_timestamp()))", ws, p, d, gen, in.InstanceID, lease, op == "unregister", in.Model, op == "register", in.Development && op != "unregister")
			if e != nil || tag.RowsAffected() != 1 {
				w.WriteHeader(409)
				return
			}
			out = map[string]any{"generation": gen, "leaseId": lease, "ttlSeconds": 30}
		default:
			w.WriteHeader(404)
			return
		}
	}
	_, err = tx.Exec(ctx, "INSERT INTO assistant_events(workspace_id,project_id,device_id,request_id,operation,digest,response) VALUES($1,$2,$3,$4,$5,$6,$7)", ws, p, d, in.RequestID, op, digest[:], out)
	if err != nil {
		w.WriteHeader(409)
		return
	}
	respond(out)
}

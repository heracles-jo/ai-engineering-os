// Package audit verifies the tenant's append-only audit chain and exports
// evidence without the raw action, actor, target or any customer text.
package audit

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"

	"github.com/jackc/pgx/v5"

	"github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

var ErrIntegrity = errors.New("audit: chain verification failed")

type Checkpoint struct {
	Tenant string `json:"tenant"`
	Count  int64  `json:"count"`
	Head   string `json:"head"`
}

type link struct {
	Sequence int64  `json:"sequence"`
	Row      string `json:"rowHash"`
	Digest   string `json:"digest"`
}

func next(previous [32]byte, seq int64, row []byte) [32]byte {
	data := binary.BigEndian.AppendUint64(previous[:], uint64(seq))
	return sha256.Sum256(append(data, row...))
}

// Export is an offline operator command. The DB login must be the table
// owner. Resolve a tenant owner from memberships, never a supplied actor.
// Read twice in one snapshot so a broken chain writes no output.
func Export(ctx context.Context, db tenant.Beginner, id tenant.ID, out io.Writer) (Checkpoint, error) {
	var cp Checkpoint
	err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ, READ ONLY"); err != nil {
			return err
		}
		var user tenant.ID
		err := tx.QueryRow(ctx, `SELECT user_id FROM public.memberships
    WHERE tenant_id=$1 AND role='owner'
    AND (SELECT relowner FROM pg_catalog.pg_class WHERE oid='public.audit_log'::regclass)=current_user::regrole
    ORDER BY user_id LIMIT 1`, id).Scan(&user)
		if err != nil {
			return errors.New("audit: migration owner and tenant with an owner required")
		}
		return tenant.InScope(ctx, tx, tenant.Scope{TenantID: id, UserID: user}, func(tx pgx.Tx) error {
			var count int64
			var head []byte
			err := tx.QueryRow(ctx, `SELECT seq,digest FROM public.audit_heads WHERE tenant_id=$1`, id).Scan(&count, &head)
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrIntegrity
			}
			if err != nil {
				return err
			}
			rows, err := tx.Query(ctx, `SELECT l.seq,public.audit_row_hash(a),l.digest
      FROM public.audit_log a LEFT JOIN public.audit_links l USING (tenant_id,id)
      WHERE a.tenant_id=$1 ORDER BY l.seq`, id)
			if err != nil {
				return err
			}
			defer rows.Close()
			var prev [32]byte
			var seq int64
			for rows.Next() {
				var n *int64
				var row, stored []byte
				if err := rows.Scan(&n, &row, &stored); err != nil {
					return err
				}
				seq++
				if n == nil || *n != seq || len(row) != 32 {
					return ErrIntegrity
				}
				prev = next(prev, seq, row)
				if !bytes.Equal(prev[:], stored) {
					return ErrIntegrity
				}
			}
			if err := rows.Err(); err != nil {
				return err
			}
			if seq == 0 || count != seq || !bytes.Equal(prev[:], head) {
				return ErrIntegrity
			}
			cp = Checkpoint{Tenant: tenant.FormatID(id), Count: seq, Head: hex.EncodeToString(head)}
			if out == nil {
				return nil
			}
			rows, err = tx.Query(ctx, `SELECT l.seq,encode(public.audit_row_hash(a),'hex'),encode(l.digest,'hex')
      FROM public.audit_links l JOIN public.audit_log a USING (tenant_id,id)
      WHERE l.tenant_id=$1 ORDER BY l.seq`, id)
			if err != nil {
				return err
			}
			defer rows.Close()
			enc := json.NewEncoder(out)
			for rows.Next() {
				var l link
				if err := rows.Scan(&l.Sequence, &l.Row, &l.Digest); err != nil {
					return err
				}
				if err := enc.Encode(l); err != nil {
					return err
				}
			}
			if err := rows.Err(); err != nil {
				return err
			}
			return enc.Encode(cp)
		})
	})
	if err != nil {
		return Checkpoint{}, err
	}
	return cp, nil
}

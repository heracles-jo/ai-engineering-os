package enrollment

import (
 "context"
 "crypto/sha256"
 "errors"
 "time"

 "github.com/jackc/pgx/v5"

 "github.com/heracles-jo/ai-engineering-os/internal/tenant"
)

// Update is the one durable delivery the Worker has not yet confirmed.
// It is part of the authenticated session, not an assignment or a lease.
type Update struct {
 Seq int64
 Pin, Next string
 Certificate []byte
}

var ErrCursor = errors.New("worker update cursor is out of range")

// Deliver uses stop-and-wait. A missing confirmation always replays the
// same payload. A new certificate can only be confirmed by using its key.
func (s *Service) Deliver(ctx context.Context,p Peer,epoch int64,acked uint64,csr,pin,nextPin string)(*Update,error){
 scope:=tenant.Scope{TenantID:p.TenantID,UserID:p.OwnerUserID}
 var out *Update
 err:=tenant.InScope(ctx,s.db,scope,func(tx pgx.Tx)error{
  if err:=setAuthHash(ctx,tx,p.Fingerprint[:]);err!=nil{return err}
  if err:=activeMember(ctx,tx,scope);err!=nil{return err}
  if _,err:=s.access(ctx,tx,scope);err!=nil{return err}
  var notAfter,now time.Time
  // Serialize with revoke and lock the current certificate. Never rely
  // on the caller's remaining lifetime or on a client-supplied identity.
  err:=tx.QueryRow(ctx,`SELECT c.not_after,now() FROM workers w JOIN worker_certificates c
   ON (w.tenant_id,w.id)=(c.tenant_id,c.worker_id)
   WHERE w.tenant_id=$1 AND w.id=$2 AND w.owner_user_id=$3 AND w.status='active'
     AND c.fingerprint=$4 AND c.revoked_at IS NULL AND c.not_after>now()
   FOR UPDATE OF w`,p.TenantID,p.WorkerID,p.OwnerUserID,p.Fingerprint[:]).Scan(&notAfter,&now)
  if errors.Is(err,pgx.ErrNoRows){return reject("it is revoked")}
  if err!=nil{return err}
  var u Update
  var parent []byte
  err=tx.QueryRow(ctx,`SELECT control_seq,control_pin,control_next,control_cert,control_parent
     FROM worker_sessions WHERE tenant_id=$1 AND worker_id=$2 AND cert_fingerprint=$3
     AND epoch=$4 AND disconnected_at IS NULL FOR UPDATE`,p.TenantID,p.WorkerID,p.Fingerprint[:],epoch).
     Scan(&u.Seq,&u.Pin,&u.Next,&u.Certificate,&parent)
  if errors.Is(err,pgx.ErrNoRows){return ErrSessionReplaced}
  if err!=nil{return err}
  if acked>uint64(u.Seq) || uint64(u.Seq)-acked>1{return ErrCursor}
  if acked<uint64(u.Seq){
   out=&u
   return nil
  }
  // The old certificate remains usable for retries until the replacement
  // actually opens a stream. Revoke it in the same transaction as the ACK.
  if len(parent)>0{
   issued:=sha256.Sum256(u.Certificate)
   if issued!=p.Fingerprint{return ErrCursor}
   if _,err=tx.Exec(ctx,`UPDATE worker_certificates SET revoked_at=now()
       WHERE tenant_id=$1 AND worker_id=$2 AND fingerprint=$3 AND revoked_at IS NULL`,p.TenantID,p.WorkerID,parent);err!=nil{return err}
   if err=tenant.Audit(ctx,tx,scope,"worker.certificate.activated","worker:"+tenant.FormatID(p.WorkerID));err!=nil{return err}
   if _,err=tx.Exec(ctx,`UPDATE worker_sessions SET control_cert=NULL,control_parent=NULL
    WHERE tenant_id=$1 AND worker_id=$2`,p.TenantID,p.WorkerID);err!=nil{return err}
   u.Certificate=nil
   parent=nil
  }
  if csr!="" && notAfter.Sub(now)<=24*time.Hour {
   req,err:=ParseRequest(csr)
   if err!=nil{return err}
   cert,err:=s.ca.issue(req,p.Identity,now)
   if err!=nil{return err}
   if !cert.NotAfter.After(notAfter){return reject("CA lifetime insufficient for renewal")}
   issuer:=s.ca.Fingerprint()
   _,err=tx.Exec(ctx,`INSERT INTO worker_certificates
     (fingerprint,tenant_id,worker_id,serial,public_key_hash,issuer_fingerprint,not_before,not_after)
     VALUES($1,$2,$3,$4,$5,$6,$7,$8)`,cert.Fingerprint[:],p.TenantID,p.WorkerID,cert.Serial,req.KeyHash[:],issuer[:],cert.NotBefore,cert.NotAfter)
   if err!=nil{return err}
   u.Certificate=cert.DER
   parent=p.Fingerprint[:]
   if err=tenant.Audit(ctx,tx,scope,"worker.certificate.renewed","worker:"+tenant.FormatID(p.WorkerID));err!=nil{return err}
  }else if u.Pin==pin && u.Next==nextPin{return nil}
  u.Seq++
  u.Pin,u.Next=pin,nextPin
  tag,err:=tx.Exec(ctx,`UPDATE worker_sessions SET control_seq=$3,control_pin=$4,control_next=$5,control_cert=$6,control_parent=$7
   WHERE tenant_id=$1 AND worker_id=$2`,p.TenantID,p.WorkerID,u.Seq,pin,nextPin,u.Certificate,parent)
  if err!=nil{return err}
  if tag.RowsAffected()!=1{return ErrSessionReplaced}
  out=&u
  return nil
 })
 if err!=nil{return nil,err}
 return out,nil
}

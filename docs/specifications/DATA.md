# 데이터 모델 및 저장소 설계
PG source state schema (conceptual). All scoped tables composite tenant_id,id; timestamps UTC, version bigint optimistic concurrency, immutable audit; indexes below. IDs UUID/ULID chosen P0 ADR. No secrets in business rows.
| Table | 핵심 속성 |
|---|---|
| tenants / memberships | id,type,status; tenant,user,role |
| projects / workspaces | scope,repoRef,classification,allowedWorkers |
| workers / credentials_ref | device cert fingerprint, capabilities, lastSeen; ref,owner,mode,allowedSurfaces |
| config_revisions / applied_revisions | parent,gitSHA,hash,scope; worker,revision,ackStatus |
| agent_templates / agent_instances | role,skillVersion,policyVersion; templateRef,lease,state |
| capabilities / models | runtime/version/model/options/discoveredAt/expiry/source |
| workflows / tasks / task_dependencies | workflowRef, specHash, status, priority, budget; predecessor |
| attempts / leases | task,seq,epoch,worker,runtime,model,effort,expiresAt,state |
| decisions / approvals | candidates,policyHash,chosen,reason; requestDigest,approver,expiry |
| budgets / reservations / usages | scope,period,currency,limit,amount,unknown,actual |
| artifacts / checkpoints | blobHash,repoSHA,patchHash,attempt,visibility,manifest |
| sources / memories / facts | originalRef,hash,scope,provenance,confidence,state,revision |
| eval_runs / candidates | datasetVersion,actualCost,metrics,policyGate; parentVersion,approval |
| events_outbox / inbox / audit | eventID,topic,seq,payloadHash,publishedAt; consumer,eventID; actor,action,decisionRef |
| plugins / releases | signed digest,version,permission manifest,compatibility |
Unique: tenant/idempotency key per endpoint; tenant/task/attempt; inbox consumer/eventID; one active lease per task validated txn; tenant/project/revision. Index tenant/status/created_at, tenant/worker/last_seen, retention expiry, outbox unpublished. Reservation transaction locks budget scope rows stable order; ledger append adjustment on reconcile. 
Git versioned config/skill/ADR/wiki; source blobs immutable content-addressed encrypted incl scoped metadata; Qdrant vector {tenant,scope,source,rev,embeddingModel,dim}; Neo4j {scope,typed entity,relationship,evidence,validFrom/To}; Redis optional TTL cache; no secrets. Delete tombstone propagated before projection cleanup; backups honor tombstone on restore. PG schema migrations expand→backfill→verify→contract, version and restore tested. API pagination keyset, no raw db IDs without scope check.

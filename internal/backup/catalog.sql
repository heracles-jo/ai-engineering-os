-- What a restore must reproduce besides the rows: one line of text per
-- fact, grouped in sections. Run with search_path = pg_catalog, so every
-- name outside pg_catalog is printed with its schema. Roles are printed
-- by name: the restored cluster needs the same names (ADR-026).
-- Sequences are read separately (they are not part of a snapshot).
-- Nothing here prints a value an operator may have stored as a secret:
-- the value of a custom setting (a name with a dot) is its SHA-256.
-- (The dump is another matter: it holds the settings made for this
-- database, values and all, as it holds every row.)
WITH RECURSIVE ns AS (
  SELECT oid, nspname, nspowner, coalesce(nspacl, acldefault('n', nspowner)) AS acl FROM pg_namespace
  WHERE nspname <> 'information_schema' AND nspname !~ '^pg_'
), rel AS (
  SELECT c.oid, n.nspname, c.relname, c.relkind, c.relowner, c.relpersistence, c.relreplident, c.relrowsecurity, c.relforcerowsecurity,
         coalesce(c.relacl, acldefault(CASE c.relkind WHEN 'S' THEN 's' ELSE 'r' END::"char", c.relowner)) AS acl
  FROM pg_class c JOIN ns n ON n.oid = c.relnamespace
  WHERE c.relkind IN ('r', 'p', 'v', 'm', 'S', 'f')
), fn AS (
  SELECT p.oid, p.oid::regprocedure::text AS name, p.prokind, p.proowner, p.prosrc,
         coalesce(p.proacl, acldefault('f', p.proowner)) AS acl
  FROM pg_proc p JOIN ns n ON n.oid = p.pronamespace
), granted(object, acl) AS (
  SELECT 'database', coalesce(datacl, acldefault('d', datdba)) FROM pg_database WHERE datname = current_database()
  -- Of the cluster: who may set a server parameter (session_replication_role turns triggers off).
  UNION ALL SELECT format('parameter %s', parname), paracl FROM pg_parameter_acl WHERE paracl IS NOT NULL
  UNION ALL SELECT format('schema %I', nspname), acl FROM ns
  UNION ALL SELECT format('relation %I.%I', nspname, relname), acl FROM rel
  UNION ALL SELECT format('column %I.%I.%I', c.nspname, c.relname, a.attname), a.attacl
    FROM rel c JOIN pg_attribute a ON a.attrelid = c.oid WHERE a.attnum > 0 AND NOT a.attisdropped AND a.attacl IS NOT NULL
  UNION ALL SELECT 'function ' || name, acl FROM fn
  UNION ALL SELECT format('default for %s in %s of %s', pg_get_userbyid(d.defaclrole),
      coalesce((SELECT nspname FROM pg_namespace n WHERE n.oid = d.defaclnamespace), '*'), d.defaclobjtype), d.defaclacl
    FROM pg_default_acl d
), grants AS (
  SELECT g.object, a.grantor, a.grantee, a.privilege_type, a.is_grantable FROM granted g, aclexplode(g.acl) a
  -- A parameter belongs to the bootstrap superuser, whose own entry says nothing.
  WHERE NOT (g.object LIKE 'parameter %' AND a.grantee = 10)
), stake(oid) AS (
  -- Roles that hold something in this database, the predefined roles,
  -- and, below, every role joined to one of them by membership. A setting
  -- made for a role in this database is in the dump: pg_restore --create
  -- fails when that role is missing.
  SELECT nspowner FROM ns UNION SELECT relowner FROM rel UNION SELECT proowner FROM fn
  UNION SELECT grantor FROM grants UNION SELECT grantee FROM grants
  UNION SELECT unnest(polroles) FROM pg_policy
  UNION SELECT datdba FROM pg_database WHERE datname = current_database()
  UNION SELECT evtowner FROM pg_event_trigger
  UNION SELECT defaclrole FROM pg_default_acl
  UNION SELECT setrole FROM pg_db_role_setting WHERE setdatabase = (SELECT oid FROM pg_database WHERE datname = current_database())
  UNION SELECT oid FROM pg_roles WHERE rolname ~ '^pg_'
), linked(oid) AS (
  SELECT oid FROM stake WHERE oid <> 0
  UNION SELECT CASE WHEN m.roleid = l.oid THEN m.member ELSE m.roleid END
    FROM linked l JOIN pg_auth_members m ON l.oid IN (m.roleid, m.member)
), facts(section, line) AS (
  SELECT 'relations', format('schema %I', nspname) FROM ns
  UNION ALL SELECT 'relations', format('%s %I.%I persistence=%s replica=%s', relkind, nspname, relname, relpersistence, relreplident) FROM rel
  UNION ALL SELECT 'relations', format('extension %I version=%s', extname, extversion) FROM pg_extension

  UNION ALL SELECT 'columns', format('%I.%I %s %I %s notnull=%s default=%s identity=%s generated=%s collation=%s', c.nspname, c.relname,
      row_number() OVER (PARTITION BY c.oid ORDER BY a.attnum), a.attname, format_type(a.atttypid, a.atttypmod),
      a.attnotnull, coalesce(pg_get_expr(d.adbin, d.adrelid), ''), a.attidentity, a.attgenerated,
      coalesce((SELECT o.collname FROM pg_collation o WHERE o.oid = a.attcollation), ''))
    FROM rel c JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum > 0 AND NOT a.attisdropped
    LEFT JOIN pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
    WHERE c.relkind <> 'S'
  UNION ALL SELECT 'columns', format('%I.%I constraint %I %s', c.nspname, c.relname, k.conname, pg_get_constraintdef(k.oid))
    FROM pg_constraint k JOIN rel c ON c.oid = k.conrelid
  UNION ALL SELECT 'columns', format('%s valid=%s ready=%s', pg_get_indexdef(i.indexrelid), i.indisvalid, i.indisready)
    FROM pg_index i JOIN rel c ON c.oid = i.indrelid

  UNION ALL SELECT 'owners', format('database %s', pg_get_userbyid(datdba)) FROM pg_database WHERE datname = current_database()
  UNION ALL SELECT 'owners', format('schema %I %s', nspname, pg_get_userbyid(nspowner)) FROM ns
  UNION ALL SELECT 'owners', format('relation %I.%I %s', nspname, relname, pg_get_userbyid(relowner)) FROM rel
  UNION ALL SELECT 'owners', format('function %s %s', name, pg_get_userbyid(proowner)) FROM fn

  UNION ALL SELECT 'row security', format('%I.%I enabled=%s forced=%s', nspname, relname, relrowsecurity, relforcerowsecurity)
    FROM rel WHERE relkind IN ('r', 'p')

  UNION ALL SELECT 'policies', format('%I.%I %I %s for=%s to=%s using=%s check=%s', c.nspname, c.relname, p.polname,
      CASE WHEN p.polpermissive THEN 'permissive' ELSE 'restrictive' END, p.polcmd,
      (SELECT string_agg(CASE WHEN r = 0 THEN 'PUBLIC' ELSE pg_get_userbyid(r) END, ',' ORDER BY r = 0, pg_get_userbyid(r) COLLATE "C")
         FROM unnest(p.polroles) r),
      coalesce(pg_get_expr(p.polqual, p.polrelid), ''), coalesce(pg_get_expr(p.polwithcheck, p.polrelid), ''))
    FROM pg_policy p JOIN rel c ON c.oid = p.polrelid

  UNION ALL SELECT 'privileges', format('%s: %s to %s by %s grantable=%s', object, privilege_type,
      CASE WHEN grantee = 0 THEN 'PUBLIC' ELSE pg_get_userbyid(grantee) END, pg_get_userbyid(grantor), is_grantable)
    FROM grants

  UNION ALL SELECT 'triggers', format('%s enabled=%s', pg_get_triggerdef(t.oid), t.tgenabled)
    FROM pg_trigger t JOIN rel c ON c.oid = t.tgrelid WHERE NOT t.tgisinternal
  -- The triggers that enforce a constraint (a foreign key has two on each
  -- side) carry an OID in their names: by constraint, and whether each fires.
  UNION ALL SELECT 'triggers', format('%I.%I enforces constraint %I enabled=%s', c.nspname, c.relname, k.conname,
      string_agg(t.tgenabled::text, '' ORDER BY t.tgenabled))
    FROM pg_trigger t JOIN rel c ON c.oid = t.tgrelid JOIN pg_constraint k ON k.oid = t.tgconstraint
    WHERE t.tgisinternal GROUP BY c.nspname, c.relname, k.conname
  -- What a new session starts with (postgresql.conf, ALTER SYSTEM), not what this one set.
  UNION ALL SELECT 'triggers', format('server session_replication_role=%s', reset_val) FROM pg_settings WHERE name = 'session_replication_role'
  UNION ALL SELECT 'triggers', format('event %I on=%s owner=%s function=%s enabled=%s tags=%s', evtname, evtevent,
      pg_get_userbyid(evtowner), evtfoid::regprocedure, evtenabled, coalesce(evttags::text, ''))
    FROM pg_event_trigger
  UNION ALL SELECT 'triggers', format('rule %s enabled=%s', pg_get_ruledef(r.oid), r.ev_enabled)
    FROM pg_rewrite r JOIN rel c ON c.oid = r.ev_class WHERE r.rulename <> '_RETURN'

  UNION ALL SELECT 'functions', format('%s kind=%s sha256=%s', name, prokind,
      encode(sha256(convert_to(CASE WHEN prokind IN ('f', 'p') THEN pg_get_functiondef(oid) ELSE prosrc END, 'UTF8')), 'hex'))
    FROM fn
  UNION ALL SELECT 'functions', format('view %I.%I sha256=%s', nspname, relname, encode(sha256(convert_to(pg_get_viewdef(oid), 'UTF8')), 'hex'))
    FROM rel WHERE relkind IN ('v', 'm')

  -- The name as quote_ident gives it: a role whose name needs quotes is
  -- refused (Inventory.valid), so every line names its roles in one way.
  UNION ALL SELECT 'roles', format('%s superuser=%s bypassrls=%s login=%s createrole=%s createdb=%s replication=%s inherit=%s',
      quote_ident(r.rolname), r.rolsuper, r.rolbypassrls, r.rolcanlogin, r.rolcreaterole, r.rolcreatedb, r.rolreplication, r.rolinherit)
    FROM pg_roles r JOIN linked l ON l.oid = r.oid
  UNION ALL SELECT 'roles', format('%s has member %s admin=%s inherit=%s set=%s', pg_get_userbyid(m.roleid), pg_get_userbyid(m.member),
      m.admin_option, m.inherit_option, m.set_option)
    FROM pg_auth_members m JOIN linked l ON l.oid = m.roleid
  UNION ALL SELECT 'roles', format('setting of %s in %s: %s', CASE WHEN s.setrole = 0 THEN 'every role' ELSE pg_get_userbyid(s.setrole) END,
      CASE WHEN s.setdatabase = 0 THEN 'every database' ELSE 'this database' END,
      CASE WHEN split_part(c.setting, '=', 1) LIKE '%.%'
        THEN split_part(c.setting, '=', 1) || ' sha256=' || encode(sha256(convert_to(substr(c.setting, strpos(c.setting, '=') + 1), 'UTF8')), 'hex')
        ELSE c.setting END)
    FROM pg_db_role_setting s, unnest(s.setconfig) AS c(setting)
    WHERE s.setdatabase IN (0, (SELECT oid FROM pg_database WHERE datname = current_database()))
      AND (s.setrole = 0 OR s.setrole IN (SELECT oid FROM linked))
)
SELECT section, line FROM facts

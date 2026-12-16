// Pipe to psql -X -v ON_ERROR_STOP=1 against a pre-00051 database.
import { readFileSync } from "node:fs";
const sql = readFileSync(new URL("../migrations/00051_ticket_keys.sql", import.meta.url), "utf8");
const plan = sql.split("-- Preview begin")[1].split("-- Preview end")[0].trim();
if (!plan.startsWith("CREATE VIEW ticket_number_plan AS")) throw Error("missing migration plan");
console.log(`BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY;
WITH plan AS (${plan.slice(plan.indexOf(" AS")+3,-1)})
SELECT p.project_key, count(t.id) total,
 count(*) FILTER(WHERE old_key=t.ticket_key) preserved,
 count(*) FILTER(WHERE t.id IS NOT NULL AND old_key IS DISTINCT FROM t.ticket_key) backfill,
 count(*) FILTER(WHERE valid AND occurrence>1) conflicts,
 count(*) FILTER(WHERE old_key IS NOT NULL AND NOT valid) malformed,
 count(*) FILTER(WHERE valid AND split_part(old_key,'-',1)<>p.project_key) other_prefix,
 count(*) FILTER(WHERE t.id IS NOT NULL AND born IS NULL AND old_key IS DISTINCT FROM t.ticket_key) missing_time,
 (array_agg(t.ticket_key ORDER BY born,t.id) FILTER(WHERE old_key IS DISTINCT FROM t.ticket_key))[1:3] examples,
 min(t.ticket_key) FILTER(WHERE old_key=t.ticket_key) existing_example
FROM projects p LEFT JOIN plan t ON t.project_id=p.id GROUP BY p.id,p.project_key ORDER BY p.project_key;
ROLLBACK;`);

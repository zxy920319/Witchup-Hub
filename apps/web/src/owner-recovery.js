// The signature binds this decision to the inspected ticket and evidence.
export function confirmedDecision(view, operation) {
  if (!operation || operation.path !== "/tickets/" + view.id + "/owner-decision") return false;
  const input = JSON.parse(operation.body);
  if (!input.signature || input.delegate_session_id || view.state !== "done" ||
      !view.closure_valid || view.assessment?.disposition !== "owner_completed") return false;
  const latest = view.history?.at(-1);
  return latest?.action === "owner.completed" &&
    latest.decision?.signature === input.signature &&
    latest.decision?.reason === input.reason;
}

export async function resolveDecision(api, operation, retry) {
  const read = async () => (await api.read(operation.path.replace(/owner-revoke$/, "owner-decision"))).data;
  if (retry) {
    const current = await read();
    if (confirmedDecision(current, operation)) return current;
  }
  try {
    await api.send(operation);
  } catch (error) {
    if (error.mutationResponse && error.status >= 400 && error.status < 500) throw error;
    const latest = await read();
    if (confirmedDecision(latest, operation)) return latest;
    throw error;
  }
  return read();
}

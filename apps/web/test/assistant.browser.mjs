import assert from "node:assert/strict";

// Run against a disposable, signed-in project containing a prior review.
// The caller supplies a fresh tab, one explicitly paired device and a synthetic ticket.
export async function assistantJourney(page, {origin,projectId,ticketId,deviceId,online}) {
  await page.goto(origin+"/app/#board?project="+projectId+"&ticket="+ticketId);
  const root=page.locator(".assistant-review");
  await root.waitFor();
  const button=root.getByRole("button",{name:"Review ticket"});
  assert.equal(await button.count(),0);
  await root.locator("select").selectOption(deviceId);
  const reports=root.getByText(/Review report/);
  await reports.first().waitFor();
  if(!online){
    assert.equal(await button.count(),0);
    return;
  }
  await button.waitFor();
  const previous=await reports.count();
  await button.click();
  await reports.nth(previous).waitFor({timeout:95000});
}

import assert from "node:assert/strict";

export async function checkPriority(page, projects, rows, mobile){
  const project=projects[0].ID;
  const task=rows[0][0];
  const click=async target=>mobile?target.tap():target.click();
  const button=(name)=>page.getByRole("button",{name,exact:true});
  await page.setViewportSize(mobile?{width:390,height:844}:{width:1440,height:940});
  let history=[],writes=[],moves=[],stops=[];
  await page.route("**/app/board/"+project+"/delivery",r=>r.fulfill({json:{Plans:{},Releases:{
    batch:{Product:"Hub",Version:"vTest",Target:{Environment:"RP4"},Tickets:[task.ID],Decision:"pending"}
  }}}));
  await page.route("**/app/board/workspace/reviews?*",r=>r.fulfill({json:history}));
  await page.route("**/app/board/workspace",r=>{
    const v=r.request().postDataJSON();
    if(v.Action==="stop"){
      stops.push(v);
      return r.fulfill({status:403});
    }
    if(v.Action!=="review")return r.fallback();
    writes.push(v);
    history.push({id:v.Key,note:v.Note,kind:v.Kind,version:1,at:new Date().toISOString()});
    return r.abort();
  });
  await page.route("**/app/board/edit",r=>{
    moves.push(r.request().postData());
    if(moves.length%2)return r.abort();
    task.State="in_progress";
    task.Version++;
    return r.fulfill({status:204});
  });
  for (const path of ["/app/","/app/classic/"]){
    const base="https://fixture.invalid"+path+"#board?project="+project;
    Object.assign(task,{State:"done",Version:1,Editable:true,CanStop:false,Preview:{ID:task.ID,FileCount:0}});
    history=[];writes=[];moves=[];stops=[];
    await page.goto(base);
    if(path==="/app/"){
      await click(page.locator(".next-tabs").getByText("交付",{exact:true}));
      await page.getByText("Hub · vTest · RP4").waitFor();
      await click(page.locator(".delivery-summary button").filter({hasText:task.Key}).first());
    } else {
      await page.locator("[data-card]").first().waitFor({state:"attached"});
      await page.locator("[data-card]").first().evaluate(c=>c.click());
    }
    const modal=page.locator("dialog[open]").last();
    await modal.getByText("相关记忆",{exact:true}).first().waitFor();
    assert.equal(await modal.getByText("相关记忆",{exact:true}).count(),1);
    await click(modal.getByText("成果历史与后续",{exact:true}));
    await modal.getByLabel("新任务标题").fill("独立需求");
    await click(button("另建任务"));
    await modal.getByText("已核对复核记录").waitFor();
    assert.equal(writes.length,1);
    assert.equal(await modal.getByText("相关记忆",{exact:true}).count(),1);
    await page.goto("about:blank");
    Object.assign(task,{State:"todo",CanStop:true,Scope:{items:[{id:"one",text:"尚需验证"}]}});
    await page.goto(base);
    if(path==="/app/")await click(page.locator(".next-tabs").getByText("看板",{exact:true}));
    const card=page.locator("[data-card]").first();
    await card.waitFor();
    if(path!=="/app/"){
      const menu=page.locator('.project-board button[aria-label="菜单"]');
      await click(menu);
      await click(page.getByRole("checkbox",{name:"任务树"}));
      if(await page.locator(".pop").isVisible())await click(menu);
      await click(page.locator(".outline summary").first());
      await card.waitFor();
    }
    const search=page.locator(".project-board .search input");
    await search.fill("同步");
    await page.getByText("搜索中…").waitFor({state:"hidden"});
    await search.fill("同");
    await page.getByText("搜索中…").waitFor();
    assert.ok(await card.isVisible());
    await search.fill("");
    await card.press("Alt+ArrowRight");
    await click(button("按原请求重试移动"));
    assert.equal(moves.length,2);
    assert.equal(moves[0],moves[1]);
    await page.locator('[data-lane="1"] [data-card]').first().waitFor();
    await click(card);
    await click(modal.getByText("按现状关闭",{exact:true}));
    await modal.getByText("尚需验证",{exact:true}).first().waitFor();
    const note=modal.getByLabel("说明（选填）");
    await note.fill("保留说明");
    await click(button("确认按现状关闭"));
    await modal.getByText("无权关闭任务").waitFor();
    assert.equal(await note.inputValue(),"保留说明");
    assert.equal(stops.length,1);
    await page.goto("about:blank");
    console.log(path, mobile?"touch":"desktop", "board, delivery, receipt, move and closure passed");
  }
}

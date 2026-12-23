// 交付物库：跨运行汇总 LOOP 产出的文件（GDD、美术需求、测试报告、发布说明……），
// 按需求分组，可直接预览或下载。数据来自 GET /api/deliverables。
const deliverablesState={items:[],projectId:'',query:'',loading:false};

function deliverableNodeLabel(item){
  const names={concept:'策划立项',art:'美术需求',tech:'技术方案',implement:'程序实现',qa:'测试验证',release:'发布打包'};
  return names[item.nodeId]||item.nodeId||'';
}

function deliverableGroups(items){
  const groups=new Map();
  for(const item of items){
    const key=item.issueId||('run:'+item.runId);
    if(!groups.has(key))groups.set(key,{title:item.issueTitle||item.workflowName||item.runId,issueId:item.issueId,items:[]});
    groups.get(key).items.push(item);
  }
  return [...groups.values()];
}

function deliverableMatches(item,q){
  if(!q)return true;
  return [item.name,item.path,item.issueTitle,item.workflowName,deliverableNodeLabel(item)].some(v=>String(v||'').toLowerCase().includes(q));
}

function renderDeliverableList(){
  const list=$('#deliverableList');
  if(!list)return;
  const q=deliverablesState.query.trim().toLowerCase();
  const items=deliverablesState.items.filter(item=>deliverableMatches(item,q));
  const stats=$('#deliverableStats');
  if(stats)stats.textContent=deliverablesState.loading?'加载中…':`共 ${items.length} 个文件`;
  if(!items.length){
    list.innerHTML=`<div class="empty-properties"><div>▤</div><b>${deliverablesState.loading?'加载中':'还没有交付物'}</b><p>LOOP 跑完的节点产出（如 gdd.md、test-report.md）会汇总在这里。</p></div>`;
    return;
  }
  const size=n=>{n=Number(n)||0;return n<1024?n+' B':n<1048576?(n/1024).toFixed(1)+' KB':(n/1048576).toFixed(1)+' MB'};
  const when=v=>typeof relativeTime==='function'?relativeTime(v):new Date(v).toLocaleString();
  list.innerHTML=deliverableGroups(items).map(group=>`
    <section class="panel deliverable-group">
      <header class="deliverable-group-head"><b>${escapeHTML(group.title)}</b><span class="muted">${group.items.length} 个文件</span></header>
      <ul class="deliverable-files">${group.items.map(item=>`
        <li class="deliverable-file">
          <div class="deliverable-file-main">
            <b>${escapeHTML(item.path||item.name)}</b>
            <span class="muted">${escapeHTML([deliverableNodeLabel(item),item.workflowName,item.attempt>1?`第 ${item.attempt} 次`:'' ,size(item.size),when(item.createdAt)].filter(Boolean).join(' · '))}</span>
          </div>
          <div class="deliverable-file-actions">
            <a class="button ghost" href="${escapeHTML(runArtifactURL(item.runId,item.id))}" target="_blank" rel="noopener">预览</a>
            <a class="button ghost" href="${escapeHTML(runArtifactURL(item.runId,item.id,{download:'1'}))}">下载</a>
            <button class="button ghost" type="button" data-deliverable-run="${escapeHTML(item.runId)}">运行记录</button>
          </div>
        </li>`).join('')}</ul>
    </section>`).join('');
  list.querySelectorAll('[data-deliverable-run]').forEach(btn=>btn.addEventListener('click',()=>{
    switchView('runs');
    if(typeof showRunDetail==='function')showRunDetail(btn.dataset.deliverableRun);
  }));
}

function renderDeliverableProjectFilter(){
  const sel=$('#deliverableProject');
  if(!sel)return;
  const projects=(state.data&&state.data.projects)||[];
  sel.innerHTML=`<option value="">全部项目</option>`+projects.map(p=>`<option value="${escapeHTML(p.id)}">${escapeHTML(p.name||p.id)}</option>`).join('');
  sel.value=deliverablesState.projectId;
}

async function refreshDeliverables(){
  deliverablesState.loading=true;
  renderDeliverableProjectFilter();
  renderDeliverableList();
  try{
    const qs=deliverablesState.projectId?`?projectId=${encodeURIComponent(deliverablesState.projectId)}`:'';
    deliverablesState.items=await api('/api/deliverables'+qs,{silent:true})||[];
  }catch(e){
    deliverablesState.items=[];
    if(typeof toast==='function')toast(e.message);
  }finally{
    deliverablesState.loading=false;
    renderDeliverableList();
  }
}

function bindDeliverablesView(){
  const sel=$('#deliverableProject');
  if(sel&&!sel.dataset.bound){sel.dataset.bound='1';sel.addEventListener('change',()=>{deliverablesState.projectId=sel.value;refreshDeliverables()})}
  const search=$('#deliverableSearch');
  if(search&&!search.dataset.bound){search.dataset.bound='1';search.addEventListener('input',()=>{deliverablesState.query=search.value;renderDeliverableList()})}
  const refresh=$('#refreshDeliverables');
  if(refresh&&!refresh.dataset.bound){refresh.dataset.bound='1';refresh.addEventListener('click',refreshDeliverables)}
}

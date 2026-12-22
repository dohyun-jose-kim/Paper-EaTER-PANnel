'use strict';
const data = JSON.parse(document.querySelector('#fixtures').textContent);
const $ = selector => document.querySelector(selector);
const esc = value => String(value).replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const papers = data.papers;
const blankPlan = () => ({scope:'',from:1,to:1,page:false,whole:false,repeats:'',concurrency:1,routes:[]});
function init(p) {
  p.items = p.id === 'tracts' ? data.items : [];
  p.answers = Object.fromEntries(p.items.filter(i => i.initial).map(i => [i.id,i.initial]));
  p.plan = blankPlan();
  p.history = [];
  p.index = 0;
  p.revision = p.status === 'applied' ? 1 : 0;
  if (p.status === 'running') { p.done = 3; p.total = 12; }
  if (p.revision) {
    p.record = {revision:1, approved:'12 Dec · 09:10',outcome:'Succeeded',name:p.file.replace('.pdf','.md'),responses:{},pending:[],settings:'3 repeats · codex · concurrency 1',processing:'Completed'};
    p.history.push(p.record);
  }
}
papers.forEach(init);
let layout = 'A', filter = 'all', query = '', importId = '', draftSerial = 0;
const pending = p => p.items.filter(i => !p.answers[i.id]);
const running = () => papers.filter(p => p.status === 'running' || p.rerunStage === 'running');
const waiting = () => papers.reduce((n,p) => n + (p.status === 'review' ? pending(p).length : 0),0);
const button = (label,action,cls='',more='') => '<button type="button" class="'+cls+'" data-do="'+action+'" '+more+'>'+label+'</button>';
const requested = new URLSearchParams(location.search).get('v');
const variant = ['1','2','3'].includes(requested) ? requested : '1';
document.body.dataset.variant = variant;
const mono = value => '<span class="mono">'+esc(value)+'</span>';
function table(headers, rows) {
 return '<table><thead><tr>'+headers.map(h=>'<th scope="col">'+h+'</th>').join('')+'</tr></thead><tbody>'+
   rows.map(row=>'<tr>'+row.map(cell=>'<td>'+cell+'</td>').join('')+'</tr>').join('')+'</tbody></table>';
}
const hash = () => location.hash.slice(1).split('/');
function route() {
  const [section,id,tab] = hash();
  const p = papers.find(p => p.id === id);
  return section === 'paper' && p ? {p,tab:['plan','review','confirm','result'].includes(tab)?tab:'plan'} : {tab:section==='import'?'import':'library'};
}
const go = path => {if(location.hash==='#'+path) render(); else location.hash=path;};
const href = (p,tab) => '#paper/'+p.id+'/'+tab;
const homeTab = p => ({review:'review',applied:'result',running:'plan'}[p.status] || 'plan');
const stateLabel = p => ({review:'Review waiting '+mono(pending(p).length),running:'Running '+mono(p.done)+'/'+mono(p.total),applied:'Applied',planned:'Planned',imported:'Imported',stopped:'Stopped'}[p.status]);
const pill = p => '<span class="status '+p.status+'">'+stateLabel(p)+'</span>';
function topbar() {
 const runs=running(), done=runs.reduce((n,p)=>n+p.done,0), total=runs.reduce((n,p)=>n+p.total,0);
 $('#bar').innerHTML='<div class="bar-inner"><a class="brand" href="#library">Paper-EaTER-PANnel</a><a href="#library">Library</a>'+
   button(total?mono(done)+' of '+mono(total)+' calls done':'No active runs','runs')+
   button(mono(waiting())+' reviews waiting','waiting')+button('Quit…','quit')+'</div>';
}
const activity = [{id:'tracts',text:'Review queue generated',time:'10:42'},{id:'places',text:'Run started',time:'10:38'},{id:'quantum',text:'Revision 1 applied',time:'09:10'}];
function library() {
 const statusOptions=['all','imported','planned','running','review','applied','stopped'].map(s=>
   '<option value="'+s+'" '+(filter===s?'selected':'')+'>'+(s==='all'?'All statuses':s==='review'?'Review waiting':s[0].toUpperCase()+s.slice(1))+'</option>').join('');
 const events=activity.slice(0,4).map(e=>{
   const p=papers.find(p=>p.id===e.id);
   return ['<time>'+esc(e.time)+'</time>','<a href="'+href(p,homeTab(p))+'">'+esc(e.text)+'</a>',mono(p.file)];
 });
 return '<div class="heading"><h1>Paper library</h1><a class="button primary" href="#import">Import paper</a></div>'+
   '<div class="collection-bar"><h2>Papers <small>'+mono(papers.length)+'</small></h2><div class="controls"><input id="search" aria-label="Search papers" placeholder="Search papers" value="'+esc(query)+'"><select id="filter" aria-label="Filter by status">'+statusOptions+'</select></div></div><div id="papers"></div>'+
   '<section class="activity"><h2>Recent activity</h2>'+(variant==='2'?table(['Time','Event','File'],events):'<ul>'+events.map(row=>'<li>'+row.join(' · ')+'</li>').join('')+'</ul>')+'</section>';
}
function paperList() {
 const list=papers.filter(p=>(filter==='all'||filter===p.status)&&(p.title+' '+p.file).toLowerCase().includes(query.toLowerCase()));
 const rows=list.map(p=>{
   const title='<a class="title-link" href="'+href(p,homeTab(p))+'">'+esc(p.title)+'</a>';
   const authors=esc(p.authors.join(' · '));
   const info='<div class="meta">'+authors+' · '+esc(p.series)+'</div>';
   if(variant==='2')return [mono(p.file)+title+info,pill(p),mono(p.pages)];
   return '<li class="entry"><div class="meta">'+mono(p.file)+' · '+pill(p)+'</div>'+title+info+'<span class="meta">'+mono(p.pages)+' pages</span></li>';
 });
 $('#papers').innerHTML=!list.length?'<p>No matching papers.</p>':variant==='2'?table(['Paper','Status','Pages'],rows):'<ul>'+rows.join('')+'</ul>';
}
function imports(){
 const f=data.papers.find(p=>p.id===importId);
 return '<a class="back" href="#library">Library</a><h1>Import paper</h1><div class="panel"><div class="drop" id="drop"><h2>Drop a PDF here</h2><p>Choose a sample below or drop its PDF.</p><select id="fixture" aria-label="Sample fixture"><option value="">Choose a sample PDF</option>'+papers.slice(0,3).map(p=>'<option value="'+p.id+'" '+(p.id===importId?'selected':'')+'>'+p.file+'</option>').join('')+'</select></div>'+(f?'<h2>Detected bibliography</h2><h3>'+esc(f.title)+'</h3><p>'+esc(f.authors.join(' · '))+'</p><p>'+mono(f.pages)+' pages · '+mono(f.file)+'</p><p>SHA-256 digest</p><code>'+f.digest+'</code>'+button('Plan run','import','primary'):'')+'</div>';
}
const opts=(values,sel,placeholder)=> (placeholder?'<option value="">'+placeholder+'</option>':'')+values.map(v=>'<option '+(String(v)===String(sel)?'selected':'')+'>'+esc(v)+'</option>').join('');
function estimate(p){
 const f=p.plan;
 const count=f.scope==='All pages'?p.pages:f.scope==='Page range'&&Number.isInteger(f.from)&&Number.isInteger(f.to)&&f.from>=1&&f.to>=f.from&&f.to<=p.pages?f.to-f.from+1:0;
 if(!count||!f.repeats||(!f.page&&!f.whole)||!Number.isInteger(f.concurrency)||f.concurrency<1)return null;
 const page=f.page?count*f.repeats:0,whole=f.whole?+f.repeats:0;
 const duration=k=>Math.ceil((Math.ceil(page/f.concurrency)*data.timing.page[k]+Math.ceil(whole/f.concurrency)*data.timing.whole[k])/60);
 return {calls:page+whole,p50:duration(0),p90:duration(1)};
}
const field=(label,control)=>'<label class="field">'+label+control+'</label>';
function plan(p){
 const f=p.plan,stage=p.rerunStage||p.status,locked=['planned','running'].includes(stage);
 if(locked)return '<section class="panel"><h2>'+ (stage==='planned'?'Approved plan':'Run progress')+'</h2>'+pill(p)+'<p>'+esc(p.settings||'Pages 1–4 · Page calls · 3 repeats · codex / gpt-6.1-terra · concurrency 1')+'</p><progress max="'+p.total+'" value="'+(p.done||0)+'"></progress><p>'+ mono(p.done||0)+' of '+mono(p.total)+' calls complete</p>'+button(stage==='planned'?'Start mock run':'Complete mock run',stage==='planned'?'start':'complete','primary')+'</section>';
 return '<div class="split"><section class="panel"><h2>Execution plan</h2>'+field('Scope','<select id="scope">'+opts(['All pages','Page range'],f.scope,'Choose scope')+'</select>')+(f.scope==='Page range'?'<div class="pair">'+['from','to'].map(k=>field(k==='from'?'First page':'Last page','<input type="number" id="'+k+'" min="1" max="'+p.pages+'" value="'+f[k]+'">')).join('')+'</div>':'')+'<fieldset><legend>Call kinds</legend>'+['page','whole'].map(k=>'<label><input type="checkbox" id="'+k+'" '+(f[k]?'checked':'')+'> '+(k==='page'?'Page calls':'Whole-paper calls')+'</label>').join(' ')+'</fieldset><div class="pair">'+field('Repeats','<select id="repeats">'+opts([1,3,5],f.repeats,'Choose repeats')+'</select>')+field('Concurrency','<input id="concurrency" type="number" min="1" value="'+f.concurrency+'">')+'</div>'+f.routes.map((r,i)=>'<div class="pair">'+field('Call '+(i+1)+' · CLI route','<select data-cli="'+i+'">'+opts(Object.keys(data.models),r.cli)+'</select>')+field('Model','<input data-model="'+i+'" value="'+esc(r.model)+'">')+'</div>').join('')+'</section><aside class="panel preview"><h2>Run preview</h2><div id="estimate"></div></aside></div>';
}
function preview(p){
 if(!$('#estimate'))return;
 const e=estimate(p);
 $('#estimate').innerHTML=table(['Run estimate','Value'],[
   ['Total calls',mono(e?e.calls:'—')],['Median time',mono(e?e.p50+' min':'—')],['90th percentile',mono(e?e.p90+' min':'—')]
 ])+'<h3>Mock benchmarks</h3>'+table(['Call','Median','90th percentile'],Object.entries(data.timing).map(([k,t])=>[k==='page'?'Page':'Whole paper',mono(t[0]+' s'),mono(t[1]+' s')]))+
 button('Approve plan','approve-plan','primary',e&&p.plan.routes.every(r=>r.model.trim())?'':'disabled');
}
const itemOf=p=>p.items[p.index];
const votes=c=>c.page+c.whole;
const available=i=>i.candidates.reduce((a,c)=>a+votes(c),0);
function queue(p){
 return '<h2>Item queue <small>'+mono(p.items.length)+'</small></h2>'+p.items.map((i,n)=>button('<span>'+String(n+1).padStart(2,'0')+'</span><div>'+esc(i.title)+'<small>'+ (p.answers[i.id]?'Response saved':i.kind)+'</small></div>','item','queue-item '+(p.index===n?'active':''),'data-n="'+n+'"')).join('');
}
function evidence(p,i){
 const [x,y,w,h]=i.region,src='assets/page-0'+i.page+'.png';
 const real=false; // page images removed 2026-12-22: no third-party paper pages in the public repository
 const style=layout==='C'?'aspect-ratio:'+w*612+'/'+h*792+';':'aspect-ratio:612/792;';
 const img=real?'<img alt="Original PDF, page '+i.page+'" src="'+src+'" style="'+(layout==='C'?'width:'+100/w+'%;left:'+(-100*x/w)+'%;top:'+(-100*y/h)+'%;':'')+'">':'<span>Sample source region</span>';
 return '<section class="panel evidence"><div class="section-head"><h2>Source '+(layout==='C'?'crop':'page')+'</h2><small>Page '+mono(i.page)+'</small></div><div class="paper-stage"><div class="sheet" style="'+style+'">'+img+(layout==='C'?'':'<i style="left:'+100*x+'%;top:'+100*y+'%;width:'+100*w+'%;height:'+100*h+'%"></i>')+'</div></div></section>';
}
function candidates(p,i){
 const majority=i.candidates.find(c=>votes(c)>i.planned/2);
 const selection=c=>button(p.answers[i.id]===c.text?'Selected':'Select','select','mini','data-n="'+i.candidates.indexOf(c)+'"');
 const card=(c,selectable)=>'<article class="candidate"><span class="votes">'+votes(c)+' / '+i.planned+' votes</span><p>'+esc(c.text)+'</p><small>'+[c.page&&c.page+' page',c.whole&&c.whole+' whole-paper'].filter(Boolean).join(' · ')+'</small> '+(selectable?selection(c):'')+'</article>';
 function group(cs, selectable) {
   return table(['Candidate','Page','Whole','Votes'],cs.map(c=>[esc(c.text)+(selectable?'<div>'+selection(c)+'</div>':''),mono(c.page),mono(c.whole),mono(votes(c)+'/'+i.planned)]));
 }
 function alternatives(renderGroup) {
   if(!majority)return renderGroup(i.candidates,true);
   const others=i.candidates.filter(c=>c!==majority);
   return renderGroup([majority],true)+(others.length?'<details><summary>Minority candidates</summary>'+renderGroup(others,false)+'</details>':'');
 }
 function candidateTable(){return alternatives(group);}
 function candidateList(){return alternatives((cs,selectable)=>cs.map(c=>card(c,selectable)).join(''));}
 return '<section class="panel"><h2>Candidates</h2><p class="muted">Current · '+esc(i.current)+'</p><p class="callout '+(available(i)<=i.planned/2?'error':'')+'">'+(available(i)<=i.planned/2?'Comparison failed with ':'Received ')+mono(available(i))+' of '+mono(i.planned)+' planned votes ('+mono(i.planned-available(i))+' missing).</p>'+(variant==='2'&&i.candidates.length?candidateTable():candidateList())+(!i.candidates.length?'<p>No candidate returned.</p>'+button('Select missing content','missing'):'')+(i.kind==='Near-match'?'<p>Near-match · '+mono('99.82%')+' similarity</p>'+button('Mark as same','same'):'')+'<hr><div class="controls">'+button('Edit','edit')+button('Request rerun','rerun')+'</div>'+(p.answers[i.id]?'<p class="saved">Saved response · '+esc(p.answers[i.id])+'</p>':'')+'</section>';
}
function review(p){
 if(!p.items.length||p.status==='applied')return '<section class="panel"><h2>'+ (p.status==='applied'?'Review completed':'No review items yet')+'</h2><a href="'+href(p,p.status==='applied'?'result':'plan')+'">'+(p.status==='applied'?'View result':'View execution plan')+'</a></section>';
 const i=itemOf(p);
 return '<div class="review-controls"><div><h2>'+esc(i.title)+'</h2><span class="status review">'+i.kind+'</span></div><fieldset class="toggle"><legend>Review layout</legend>'+['A','B','C'].map((l,n)=>button(l+' · '+['3-pane','Drawer','Card'][n],'layout',layout===l?'on':'','aria-pressed="'+(layout===l)+'" data-l="'+l+'"')).join('')+'</fieldset></div><div class="review-grid layout-'+layout+'">'+(layout==='A'?'<aside class="panel queue">'+queue(p)+'</aside>':'')+evidence(p,i)+candidates(p,i)+'</div><div class="review-foot"><div class="controls">'+(layout==='B'?button('Open queue','drawer'):'')+button('Previous','prev','',p.index===0?'disabled':'')+'<span>'+ mono(p.index+1)+' / '+mono(p.items.length)+'</span>'+button('Next','next','',p.index+1===p.items.length?'disabled':'')+'</div><a class="button" href="'+href(p,'confirm')+'">Inspect change set</a></div><p class="muted">Confirm shows all saved responses for this paper.</p>';
}
const proposedName=p=>p.file.replace('.pdf','-reviewed.md');
function confirmView(p){
 if(p.status!=='review')return '<section class="panel"><h2>No change set awaiting confirmation</h2></section>';
 const open=pending(p);
 const changes=p.items.filter(i=>p.answers[i.id]).map(i=>[esc(i.title),esc(i.current),esc(p.answers[i.id])]);
 changes.push(['Output name',mono(p.file.replace('.pdf','.md')),mono(proposedName(p))]);
 const diff=variant==='2'?table(['Field','Current','Proposed'],changes):changes.map(([name,before,after])=>
   '<div class="change"><h3>'+name+'</h3><dl><dt>Current</dt><dd>'+before+'</dd><dt>Proposed</dt><dd>'+after+'</dd></dl></div>').join('');

 return '<section class="panel"><h2>Confirm change set</h2>' +diff+(open.length?'<p class="callout">'+mono(open.length)+' items remain unresolved ('+open.map(i=>esc(i.title)).join(', ')+').</p><label><input id="override" type="checkbox"> Proceed with these items unresolved</label>':'')+'<details><summary>Mock Apply scenario</summary><label class="field">Simulated write outcome<select id="apply-scenario"><option>Succeeded</option><option>Failed</option></select></label></details><p>Yes approves the displayed content and name together for Apply. No returns to review and keeps your selections.</p><div class="controls">'+button('Yes','yes','',open.length?'disabled':'')+button('No','no')+'</div></section>';
}
function result(p){
 const r=p.record;
 if(!r)return '<section class="panel"><h2>No result yet</h2><p>The outcome record appears after final confirmation and Apply.</p></section>';
 return '<div class="split"><section class="panel"><h2>'+(p.revision?'Revision '+p.revision:'None published')+'</h2><code>'+esc(r.name)+'</code>'+(r.outcome==='Failed'?'<p class="callout error">The mock write failed.</p>':'')+'<h3>Outcome record</h3><dl>'+Object.entries({'Processing':r.processing,'Human review':Object.keys(r.responses).length+' recorded responses','Override':r.pending.length?r.pending.join(', '):'None','Approval':r.approved,'Apply outcome':r.outcome,'Run settings':r.settings}).map(([k,v])=>'<dt>'+k+'</dt><dd>'+esc(v)+'</dd>').join('')+'</dl>'+button('Download manual handoff','download','primary')+'</section><section class="panel"><h2>History</h2>'+p.history.slice().reverse().map(h=>'<details><summary>'+(h.revision?'Revision '+h.revision:'No revision')+' · '+esc(h.outcome)+' · <time>'+esc(h.approved)+'</time></summary><pre>'+esc(JSON.stringify(h,null,2))+'</pre></details>').join('')+'</section></div>';
}
function render(){
 const {p,tab}=route();document.body.dataset.screen=tab;topbar();
 document.title=(p?p.title:tab==='library'?'Paper library':'Import paper')+' · Paper-EaTER-PANnel';
 $('#main').innerHTML=p?'<a class="back" href="#library">Library</a><h1 class="paper-title">'+esc(p.title)+'</h1><div class="metadata">'+pill(p)+' <span>'+mono(p.file)+' · '+mono(p.pages)+' pages</span></div><nav class="tabs">'+['plan','review','confirm','result'].map(t=>'<a href="'+href(p,t)+'" '+(t===tab?'aria-current="page"':'')+'>'+t[0].toUpperCase()+t.slice(1)+(t==='review'?' <small>'+mono(p.status==='review'?pending(p).length:0)+'</small>':'')+'</a>').join('')+'</nav>'+({plan,review,confirm:confirmView,result}[tab])(p):tab==='import'?imports():library();
 if(tab==='library')paperList();
 if(p&&tab==='plan')preview(p);
}
function modal(title,body,cls=''){
 const d=$('#dialog');d.className=cls;d.setAttribute('aria-label',title);d.innerHTML='<div class="section-head"><h2>'+title+'</h2>'+button('Close','close','quiet','aria-label="Close"')+'</div>'+body;d.showModal();
}
function close(){if($('#dialog').open)$('#dialog').close();}
function notice(msg){$('#notice').textContent=msg;clearTimeout(notice.timer);notice.timer=setTimeout(()=>$('#notice').textContent='',3500);}
function log(p,text){activity.unshift({id:p.id,text,time:'Just now'});}
function save(p,value){p.answers[itemOf(p).id]=value;close();render();notice('Response saved');}
function startReview(p){
 // Reuse fixture-specific evidence only for the corresponding PDF.
 if(!p.items.length){
   p.items=p.file===papers[0].file?data.items:[{id:'title',title:'Paper title',kind:'Absent call',page:1,region:[.1,.1,.8,.12],current:p.title,planned:3,candidates:[{text:p.title,page:1,whole:0}]}];
 }
 p.status='review';log(p,'Review queue generated');go('paper/'+p.id+'/review');
}
document.addEventListener('click',e=>{
 const b=e.target.closest('[data-do]');if(!b)return;
 const action=b.dataset.do,{p}=route(),i=p&&itemOf(p);
 switch(action){
 case 'close':close();break;
 case 'runs':case 'waiting':{
  const list=action==='runs'?running():papers.filter(p=>p.status==='review'&&pending(p).length);
  modal(action==='runs'?'Active runs':'Reviews waiting',list.map(p=>'<p><a href="'+href(p,action==='runs'?'plan':'review')+'" data-do="close">'+esc(p.title)+'</a><br>'+pill(p)+'</p>').join('')||'<p>None currently.</p>');break;}
 case 'quit':modal('Quit workspace?',(running().length?'<p>Processing is active. Choose how to leave.</p>'+button('Stop and quit','stop')+button('Keep running in background','background'):button('Quit workspace','background'))+button('Don’t quit','close'));break;
 case 'stop':case 'background':close();if(action==='stop')running().forEach(p=>{if(p.rerunStage)p.rerunStage='';else p.status='stopped';});modal('Workspace closed','<p>'+ (running().length?'Mock runs continue in the background.':'The mock workspace is closed.')+'</p>'+button('Reopen workspace','reopen'));break;
 case 'reopen':close();go('library');break;
 case 'import':{
  const f=papers.find(p=>p.id===importId);if(!f)break;
  const copy={...f,rerunStage:'',id:'import-'+(++draftSerial),status:'imported',record:null,settings:'',done:0,total:0};init(copy);papers.push(copy);log(copy,'Paper imported');importId='';go('paper/'+copy.id+'/plan');break;}
 case 'approve-plan':{
  const f=p.plan,e=estimate(p);if(!e)break;
  p.total=e.calls;p.done=0;if(p.status==='review')p.rerunStage='planned';else p.status='planned';p.settings=[f.scope==='All pages'?f.scope:'Pages '+f.from+'–'+f.to,[f.page&&'page calls',f.whole&&'whole-paper calls'].filter(Boolean).join(' + '),f.repeats+' repeats',f.routes.map(r=>r.cli+' / '+r.model).join(', '),'concurrency '+f.concurrency].join(' · ');log(p,'Plan approved');render();break;}
 case 'start':if(p.rerunStage)p.rerunStage='running';else p.status='running';log(p,'Run started');render();break;
 case 'complete':p.done=p.total;if(p.rerunStage){p.rerunStage='';log(p,'Mock rerun completed');go('paper/'+p.id+'/review');}else startReview(p);break;
 case 'layout':layout=b.dataset.l;render();break;
 case 'drawer':modal('Review queue',queue(p),'drawer');break;
 case 'item':case 'prev':case 'next':p.index=action==='item'?Number(b.dataset.n):p.index+(action==='next'?1:-1);close();render();break;
 case 'select':save(p,i.candidates[+b.dataset.n].text);break;
 case 'same':save(p,'Marked same · '+i.candidates[0].text);break;
 case 'missing':save(p,'Proceed with missing content');break;
 case 'edit':modal('Edit '+esc(i.title),'<label class="field">Proposed text<textarea id="edited" rows="5">'+esc(p.answers[i.id]||i.current)+'</textarea></label>'+button('Save selection','save','primary'));break;
 case 'save':if($('#edited').value.trim())save(p,$('#edited').value.trim());break;
 case 'rerun':modal('Request rerun','<p>Prepare a new execution plan for '+esc(i.title)+'. Your selections stay with this paper.</p>'+button('Configure rerun','configure','primary'));break;
 case 'configure':close();if(!p.rerunStage)p.plan=blankPlan();go('paper/'+p.id+'/plan');break;
 case 'no':go('paper/'+p.id+'/review');break;
 case 'yes':{
  const unresolved=pending(p);if(unresolved.length&&!$('#override')?.checked)break;
  const outcome=$('#apply-scenario').value;if(outcome==='Succeeded')p.revision++;p.record={revision:p.revision,name:proposedName(p),approved:new Date().toLocaleString('en-US'),outcome,processing:p.items.some(i=>available(i)<=i.planned/2)?'Completed with failed comparisons':'Completed',settings:p.settings||'5 planned calls per comparison · mixed page and whole-paper calls',responses:{...p.answers},pending:unresolved.map(i=>i.title),evidence:p.items.map(i=>({item:i.title,planned:i.planned,available:available(i),page:i.page,candidates:i.candidates}))};p.history.push(p.record);if(outcome==='Succeeded')p.status='applied';log(p,outcome==='Succeeded'?'Revision '+p.revision+' applied':'Apply failed after approval');go('paper/'+p.id+'/result');break;}
 case 'download':{
  const url=URL.createObjectURL(new Blob([JSON.stringify({mock:true,source:p.file,record:p.record,history:p.history},null,2)],{type:'application/json'}));const a=document.createElement('a');a.href=url;a.download=p.id+'-mock-handoff.json';a.click();setTimeout(()=>URL.revokeObjectURL(url),1000);break;}
 }
});
document.addEventListener('input',e=>{
 const t=e.target,{p}=route();
 if(t.id==='search'){query=t.value;paperList();}
 if(p&&['from','to','concurrency'].includes(t.id)){p.plan[t.id]=Number(t.value);preview(p);}
 if(p&&t.dataset.model!==undefined){p.plan.routes[+t.dataset.model].model=t.value;preview(p);}
});
document.addEventListener('change',e=>{
 const t=e.target,{p}=route();
 if(t.id==='fixture'){importId=t.value;render();}
 if(t.id==='filter'){filter=t.value;paperList();}
 if(t.id==='override')document.querySelector('[data-do="yes"]').disabled=!t.checked;
 if(!p)return;
 const f=p.plan;
 if(t.id==='scope'){f.scope=t.value;render();}
 if(['page','whole'].includes(t.id)){f[t.id]=t.checked;preview(p);}
 if(t.id==='repeats'){f.repeats=t.value;f.routes=Array.from({length:+t.value},(_,i)=>f.routes[i]||{cli:'codex',model:data.models.codex});render();}
 if(t.dataset.cli!==undefined){f.routes[+t.dataset.cli]={cli:t.value,model:data.models[t.value]};render();}
});
document.addEventListener('dragover',e=>{if(e.target.closest('#drop'))e.preventDefault();});
document.addEventListener('drop',e=>{
 if(!e.target.closest('#drop'))return;e.preventDefault();
 const f=papers.slice(0,3).find(p=>p.file===e.dataTransfer.files[0]?.name);
 if(f){importId=f.id;render();}else notice('Choose one of the three sample PDFs for this mock.');
});
window.addEventListener('hashchange',()=>{close();render();window.scrollTo(0,0);});
render();

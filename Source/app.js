const $=id=>document.getElementById(id);
const icons={
 help:'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0M9 9a3 3 0 1 1 4.5 2.6c-1 .6-1.5 1.1-1.5 2.4M12 17v.2',
 refresh:'M20 10a8 8 0 0 0-14-4L3 9m0-5v5h5m-4 5a8 8 0 0 0 14 4l3-3m0 5v-5h-5',
 link:'M9 15l6-6m-4-3 2-2a5 5 0 0 1 7 7l-2 2m-5 5-2 2a5 5 0 0 1-7-7l2-2',
 power:'M12 2v10M6 5a9 9 0 1 0 12 0',
 report:'M3 5h18M3 12h18M3 19h18M8 3v4m8 3v4m-6 3v4',
 repeat:'M3 11V8a2 2 0 0 1 2-2h15m-4-4 4 4-4 4m5 3v3a2 2 0 0 1-2 2H4m4-4-4 4 4 4',
 list:'M4 5h.2M4 12h.2M4 19h.2M9 5h12M9 12h12M9 19h12',
 alert:'M10 4 2 18q-1 2 2 2h16q3 0 2-2L14 4q-2-3-4 0M12 9v4m0 3v.3',
 info:'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0M12 11v5m0-9v.1',
 terminal:'M4 5l7 7-7 7m9-1h7',
 bottom:'M12 3v13m-6-6 6 6 6-6M4 21h16',
 download:'M12 3v12m-5-5 5 5 5-5M4 15v5h16v-5',
 trash:'M3 6h18M9 6V3h6v3M6 6l1 15h10l1-15M10 10v7m4-7v7',
 head:'M4 4h16v6H4zM6 10v7m4-7v7m4-7v7m4-7v7M5 21h14',
 magnet:'M4 4v9a8 8 0 0 0 16 0V4h-5v9a3 3 0 0 1-6 0V4ZM4 9h5m6 0h5',
 heater:'M3 17h18v4H3ZM6 13c-4-4 4-5 0-10m6 10c-4-4 4-5 0-10m6 10c-4-4 4-5 0-10',
 shield:'M12 2 4 5v7q0 6 8 10 8-4 8-10V5Z',
 round:'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0M15 12a3 3 0 1 1-6 0 3 3 0 1 1 6 0M12 2v3m0 14v3M2 12h3m14 0h3',
 temp:'M9 13V5a3 3 0 0 1 6 0v8a5 5 0 1 1-6 0M12 9v9M18 6h3m-3 4h2',
 up:'M12 20V4m-7 7 7-7 7 7',down:'M12 4v16m-7-7 7 7 7-7',
 stop:'M7 3h10l4 4v10l-4 4H7l-4-4V7ZM9 9h6v6H9Z',
 save:'M5 3h11l3 3v15H5ZM8 3v5h7V3M8 21v-7h8v7',
 sim:'M4 4h16v12H4zM8 20h8m-4-4v4M10 8l4 2-4 2Z'
};
const ico=name=>'<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="'+icons[name]+'"/></svg>';
document.querySelectorAll('[data-icon]').forEach(n=>n.insertAdjacentHTML('afterbegin',ico(n.dataset.icon)));
const native=key!=='demo'&&typeof window.linkRequest==='function';
const labels={head:'Head',magnet:'Magnet',heater:'Heater',shield:'Shield',round:'Turntable',temp:'Temp'};
const order=['round','magnet','head','heater','shield'];
const faults=['','Unknown command','Head position error','Turntable position error','Magnet lift error','Heater lift error','Shield position error','Serial number already set','Invalid argument','Stored parameters lost','Address or protocol conflict','Internal error','Movement not allowed','Tip comb missing','Magnets missing','Command cannot be recorded','Insufficient memory'];
const msg=code=>code===100?'Timer expired':faults[code]||'Unknown instrument status';
let demo=!native,phase='off',tab='head',identified='',offsets=null,temps=null,lastTemp='',fault=0,scanning=false;
let pending=null,remaining=0,baseline='',fragment='',verify=null,saveTimer=null;
let entries=[],tx=0,rx=0,follow=true,dialogAction=null;
let scrollQueued=false;const historyLimit=5000;
// Saved offsets by instrument serial: {serial:{offsets:[5 numbers],saved:ISO time,identity}}.
let snapshots={},pendingSnapshots=null;
const clock=()=>{const now=new Date();return now.toTimeString().slice(0,8)+'.'+String(now.getMilliseconds()).padStart(3,'0')};
// The Abort command is a bare ESC character. Show it legibly in the log.
const shown=text=>text===commands.abort?'<ESC> Abort':text;
function log(kind,text){
 const item={time:clock(),kind,text,mode:demo?'SIM':'COM'};
 entries.push(item);
 if(kind==='TX') tx++;
 if(kind==='RX') rx++;
 if(entries.length>historyLimit){const expired=entries.shift();if($("log").firstChild?.record===expired)$("log").firstChild.remove()}
 append(item);
 $('counts').textContent='TX '+tx+'   •   RX '+rx;
}
function append(e){
 if($('filter').value && $('filter').value!==e.kind)return;
 const node=document.createElement('div');node.className="line";node.record=e;
 for(const [tag,val] of [['time',e.time],['b',e.kind],['span',e.text]]){
  const child=document.createElement(tag);child.textContent=val;
  if(tag==='b'||(tag==='span'&&e.kind==='ERR'))child.className=e.kind;
  node.append(child);
 }
 const pane=$('log');pane.append(node);
 if(pane.childElementCount>600)pane.firstChild.remove();
 if(follow&&!scrollQueued){scrollQueued=true;requestAnimationFrame(()=>{scrollQueued=false;if(follow)pane.scrollTop=pane.scrollHeight})}
}
function redraw(){
 $('log').replaceChildren();
 entries.filter(e=>!$('filter').value||$('filter').value===e.kind).slice(-600).forEach(append);
}
$('filter').onchange=redraw;
$('follow').onclick=()=>{follow=!follow;$('follow').setAttribute('aria-pressed',follow);if(follow)$('log').scrollTop=$('log').scrollHeight};
function notify(text=''){
 clearTimeout(saveTimer);
 $('notice').hidden=!text;$('notice').textContent=text;
}
function issue(text){log('ERR',text);notify(text)}
function modal(title,body,label,fn){
 $('title').textContent=title;$('content').innerHTML=body;
 $('cancel').textContent=label?'Cancel':'Close';
 $('ok').hidden=!label;$('ok').textContent=label||'';
 dialogAction=fn;$('dialog').showModal();$('cancel').focus();
}
$('cancel').onclick=()=>$('dialog').close();
$('ok').onclick=()=>{const fn=dialogAction;$('dialog').close();fn?.()};
$('clear').onclick=()=>modal('Clear the serial log?','Export first if you need a copy. This clears the local history and counters.','Clear log',()=>{entries=[];tx=rx=0;redraw();log('SYS','Log cleared.')});
$('export').onclick=()=>{
 const text='K-Link 2.0 | '+new Date().toISOString()+' | 9600 8N1 XON/XOFF\r\n'+entries.map(e=>[e.time,e.mode,e.kind,e.text].join('\t')).join('\r\n')+'\r\n';
 if(native){post({Op:'save',Text:text});return}
 const a=document.createElement('a');a.href=URL.createObjectURL(new Blob([text],{type:'text/plain'}));a.download='K-Link-simulator.txt';a.click();setTimeout(()=>URL.revokeObjectURL(a.href),1000);
};
$('help').onclick=()=>modal('Using K-Link', '<p><b>Connect</b> with the Flex idle and the correct serial port selected. K-Link opens the port and sends VER to enter computer control. Read offsets to inspect stored calibration.</p><p><b>Simulator</b> uses fictional replies and never sends serial traffic. Disconnect before changing modes.</p><p><b>Service controls</b> can move hardware, change heating or permanently alter offsets. Use only with training and the service manual. Disconnecting does not stop an instrument or turn off heating.</p><p><b>Abort</b> sends the instrument\'s immediate stop (Esc, service manual 7.1.11.1). It is not confirmed first. The Flex cancels the current command, drives the head and magnets up and the heater down, turns the turntable to position 1 and clears any error. It does not change the temperature setting.</p><p><b>Save / restore offsets</b> keeps one saved copy of the five calibration offsets per instrument serial number, on this computer. Restore puts the saved values back in one PAR 1 command and reads them back. Factory settings sets all five offsets to 0, the manufacturer\'s starting value, which leaves a calibrated instrument misaligned until it is recalibrated.</p><p><b>Serial log</b> shows the latest 600 matching entries. Export saves up to 5,000 entries across all filters. The log may include serial numbers.</p><p>KingFisher Flex Service Manual v1.1, sections 7.1 and 8.1.7.</p>');
const initialFields={head:'',heater:'',magnet:'+10',shield:'+10',round:'+10',plate:'1'};
const fields={...initialFields};
const button=(action,text,icon)=>'<button data-action="'+action+'">'+(icon?ico(icon):'')+text+'</button>';
const select=(id,options)=>'<select id="'+id+'">'+options.map(v=>'<option>'+v+'</option>').join('')+'</select>';
const steps=()=>select('amount',['+10','+20','+30','-10','-20','-30']);
const field=(label,id,body)=>'<div class="field"><label for="'+id+'">'+label+'</label>'+body+'</div>';
const actions=items=>'<div class="actions">'+items+'</div>';
const stack=items=>'<div class="actions stack">'+items+'</div>';
const nav=document.querySelector('nav');
for(const [id,name] of Object.entries(labels)){
 const b=document.createElement('button');b.innerHTML=ico(id)+name;
 b.dataset.tab=id;b.onclick=()=>{tab=id;render()};nav.append(b);
}
function render(){
 for(const b of nav.children)b.setAttribute('aria-pressed',b.dataset.tab===tab);
 let body,title=labels[tab]+' calibration',note='Offset changes add to the stored value and persist after power-off.';
 const offsetStep=action=>field('Offset change (steps)','amount',steps()+stack(button(action,'Apply offset','report')));
 if(['head','heater'].includes(tab)){
  const name=tab==='head'?'Raise head':'Lower heater';
  body=field('Offset change (steps)','amount','<input inputmode="numeric" id="amount" placeholder="Enter steps" autocomplete="off">'+actions(button(tab+'Up','Up','up')+button(tab+'Down','Down','down')))+
   '<div class="field"><label>Service actions</label>'+stack(button(tab+'Adjust',name,tab==='head'?'up':'down')+button('check','Read offsets','report'))+'</div>';
 }else if(tab==='magnet'||tab==='shield'){
  body=offsetStep(tab+'Move')+'<div class="field"><label>Service actions</label>'+stack(tab==='magnet'?button('magnetAdjust','Raise magnets','up')+button('check','Read offsets','report'):button('shieldIn','Shield in')+button('shieldOut','Shield out'))+'</div>';
 }else if(tab==='round'){
  title='Turntable';
  body=field('Plate position','plate',select('plate',[1,2,3,4,5,6,7,8])+stack(button('roundMove','Rotate to position','round')))+offsetStep('roundAdjust');
 }else{
  title='Temperature check';note='End check selects room temperature and stops reporting. Disconnecting leaves the setting unchanged.';
  body='<div class="temp">Heater<strong id="block"></strong></div><div class="temp">Ambient<strong id="ambient"></strong></div>';
 }
 $('workspace').innerHTML='<div class="caption"><h2>'+title+'</h2><span id="reading"></span></div><div class="values">'+body+'</div>'+(tab==='temp'?'<div class="actions thermal">'+button('tempStart','Start · 50 °C')+button('tempCool','Fan cool · set 15 °C')+button('tempEnd','End check')+'</div>':'');
 $('hint').innerHTML=ico('info')+note;
 for(const id of ['amount','plate']){
  const el=$(id);if(!el)continue;
  const fieldName=id==='amount'?tab:'plate'; el.value=fields[fieldName];
  el.oninput=()=>{fields[fieldName]=el.value;update()};
 }
 for(const el of document.querySelectorAll('[data-action]')){
  const a=el.dataset.action;
  el.onclick=()=>prepare(a,el.textContent);
 }
 update();
}
function preview(action){
 const template=commands[action],isOffset=template.startsWith('PAR ');
 const val=template.includes('#')?fields[action==='roundMove'?'plate':tab]:'';
 let line=template.replace('#',val),delta=null,next=null,valid=true;
 if(isOffset){
  if(['head','heater'].includes(tab))valid=/^[1-9]\d{0,4}$/.test(val)&&Number(val)<=32767;
  else valid=/^[+-](10|20|30)$/.test(val);
  delta=Number(line.split(' ')[order.indexOf(tab)+2]);
  next=offsets?offsets[order.indexOf(tab)]+delta:null;
  valid=valid&&next!==null&&Number.isInteger(next)&&next>=-32768&&next<=32767;
 }
 return {line,val,valid,isOffset,delta,next};
}
function update(){
 const off=phase==='off',ready=phase==='ready'&&!pending,allowed=ready&&!fault;
 const status={off:'Disconnected',opening:'Opening port',handshake:'Identifying',ready:'Connected',closing:'Disconnecting',locked:'Check connection'}[phase];
 $('status').textContent=(demo?'Simulator · ':'')+(fault?'Error '+fault:status);
 $('status').className=demo?'sim':fault||phase==='locked'?'wait':phase==='ready'?'online':'';
 $('mode').innerHTML=ico('sim')+(native?(demo?'Use hardware':'Simulator'):'Simulator only');
 $('mode').disabled=!off||!native||scanning;
 $('port').disabled=!off||scanning;$('scan').disabled=!off||scanning||demo;
 $('connect').innerHTML=ico(off?'link':'power')+(off?'Connect':'Disconnect');
 $('connect').disabled=phase==='closing'||phase==='opening'||pending?.id==='QIT'||(off&&(scanning||!$('port').value));
 $('connect').className=off?'primary':'';
 $('identity').textContent=identified||(demo?'No hardware connected':off?'Serial connection':$('port').value+' · '+status);
 for(const id of ['read','repeat','reports','backup'])$(id).disabled=!allowed;
 $('ack').disabled=!ready;
 $('abort').disabled=!canAbort();
 $('pending').textContent=pending?'Waiting for '+pending.id+' END':demo?'Simulated traffic':phase==='ready'?'Port open':'';
 if(tab==='temp'){
  $('reading').textContent=lastTemp?'Last report '+lastTemp:'Awaiting report';
  $('block').textContent=temps?temps[0]+' °C':'—';
  $('ambient').textContent=temps?temps[1]+' °C':'—';
 }else{
  $('reading').innerHTML='Stored offset &nbsp; <strong>'+(offsets?offsets[order.indexOf(tab)]:'—')+'</strong> steps';
 }
 for(const el of document.querySelectorAll('[data-action]')){
  const p=preview(el.dataset.action);
  el.disabled=!allowed||!p.valid;
  el.title=!p.valid?(!offsets?'Read offsets first':'Enter a valid change within the signed 16-bit range'):p.line;
 }
 if(tab!=='temp'){
  const invalid=allowed&&offsets&&fields[tab]&&Array.from(document.querySelectorAll('[data-action]')).some(btn=>!preview(btn.dataset.action).valid);
  $('hint').innerHTML=ico('info')+(!offsets?'Read offsets before adjusting calibration. Values are stored in steps.':invalid?'Check the step count. Both the change and result must fit a signed 16-bit integer.':'Offset changes add to the stored value and persist after power-off.');
 }
}
function prepare(action,title){
 if(phase!=='ready'||pending||(fault&&action!=='ack'))return;
 if(action==='check'){readOffsets();return}
 const p=preview(action);if(!p.valid)return;
 let detail='This command can move the instrument. Check clearance and follow the Flex service manual.';
 if(p.isOffset)detail='<b>'+labels[tab]+' offset</b> &nbsp; '+offsets[order.indexOf(tab)]+' → '+p.next+' steps.<br>This change is cumulative and persists after power-off. K-Link will read back the offsets.';
 if(action==='ack')detail='This clears the instrument error state. Confirm only after reviewing and addressing the error.';
 if(action==='magnetAdjust')detail='Moves the magnets to 0.1 mm below their top position. The Flex refuses a move to 0 unless the magnets start at a negative (tip-handling) position (service manual 7.1.10).';
 if(action.startsWith('temp'))detail=action==='tempEnd'?'Select room temperature and stop temperature reports. The block may still be hot.':action==='tempCool'?'The heating block cannot be cooled below room temperature. A 15 °C setpoint stops heating, and the heater fan runs while the block is more than 3 °C above ambient. Disconnecting does not cancel it.':'This changes the temperature setting. Disconnecting does not cancel it.';
 modal(title+'?',(demo?'<p class="warn">Simulation only</p>':'<p id="target" class="warn"></p>')+'<p>'+detail+'</p><code>'+p.line+'</code>',demo?'Simulate':'Send command',()=>{
  if(phase!=='ready'||pending||preview(action).line!==p.line)return;
  if(p.isOffset){verify=offsets.slice();verify[order.indexOf(tab)]=p.next;offsets=null}
  send(action,p.val,true);
 });
 if(!demo)$('target').textContent=$('port').value+' · '+identified;
}
$('ack').onclick=()=>prepare('ack','Acknowledge instrument error');
$('read').onclick=()=>readOffsets();
$('repeat').onclick=()=>readOffsets(5);
function readOffsets(count=1){remaining=count;baseline='';offsets=null;send('check')}
$('reports').onclick=()=>{
 modal('Instrument reports','<p>Choose a report to display in the serial log.</p>');
 for(const [a,name] of Object.entries({serial:'Serial number',name:'Instrument name',acceleration:'Motor accelerations',memory:'Memory and protocols'})){
  const b=document.createElement('button');b.innerHTML=name+'<code>'+commands[a]+'</code>';
  b.onclick=()=>{$('dialog').close();$('filter').value='';redraw();send(a)};$('content').append(b);
 }
};

// Offset snapshots. The VER identity ends with the serial number (service
// manual 8.1.7), which keys one saved copy per instrument.
const axisNames=['Turntable','Magnet','Head','Heater','Shield'];
const serialOf=()=>identified.trim().split(/\s+/).pop()||identified;
const signed=n=>n===0?'0':(n>0?'+':'')+n;
const sameOffsets=(a,b)=>a&&b&&a.join(' ')===b.join(' ');
function offsetTable(columns){
 return '<table><tr><th></th>'+columns.map(c=>'<th>'+c[0]+'</th>').join('')+'</tr>'+
  axisNames.map((name,i)=>'<tr><td>'+name+'</td>'+columns.map(c=>'<td>'+(c[1]?c[1][i]:'—')+'</td>').join('')+'</tr>').join('')+'</table>';
}
function persist(next,message){
 if(!native||demo){
  snapshots=next;try{localStorage.setItem('klink-offsets',JSON.stringify(next))}catch{}
  log('SYS',message+(demo?' (simulator only)':''));return;
 }
 pendingSnapshots={next,message};post({Op:'storeOffsets',Text:JSON.stringify(next,null,1)});
}
function saveOffsets(){
 const id=serialOf(),saved=snapshots[id],current=offsets.slice();
 const write=()=>{
  if(!sameOffsets(offsets,current))return;
  persist({...snapshots,[id]:{offsets:current,saved:new Date().toISOString(),identity:identified}},'Saved offsets for '+id+': '+current.join(' '));
 };
 if(!saved){write();return}
 modal('Replace the saved offsets?','<p>'+id+' already has saved offsets from '+new Date(saved.saved).toLocaleString()+'.</p>'+offsetTable([['Saved',saved.offsets],['Current',current]]),'Replace',write);
}
// Moves every stored offset to target in one PAR 1 command, then reads back.
function applyOffsets(target,title,warning){
 const before=offsets.slice(),changes=target.map((v,i)=>v-before[i]);
 if(changes.some(d=>!Number.isInteger(d)||d<-32768||d>32767)){issue('The change is too large for one PAR 1 command.');return}
 const value=changes.map(signed).join(' '),line=commands.restoreOffsets.replace('#',value);
 modal(title+'?',(demo?'<p class="warn">Simulation only</p>':'<p id="target" class="warn"></p>')+warning+offsetTable([['Now',before],['After',target]])+'<code>'+line+'</code>',demo?'Simulate':'Send command',()=>{
  if(phase!=='ready'||pending||fault||!sameOffsets(offsets,before))return;
  verify=target.slice();offsets=null;send('restoreOffsets',value,true);
 });
 if(!demo)$('target').textContent=$('port').value+' · '+identified;
}
$('backup').onclick=()=>{
 if(phase!=='ready'||pending||fault)return;
 const id=serialOf(),saved=snapshots[id];
 if(!offsets){modal('Save or restore offsets','<p>Read offsets first, so K-Link knows the values stored on the instrument now.</p>');return}
 modal('Save or restore offsets','<p>Instrument '+id+'. '+(saved?'Saved '+new Date(saved.saved).toLocaleString()+' on this computer.':'No offsets saved for this instrument yet.')+'</p>'+offsetTable([['Current',offsets],['Saved',saved?.offsets]]));
 const choices=[
  ['save','Save current offsets','Copy kept on this PC',false,saveOffsets],
  ['restore','Restore saved offsets',saved?'Back to saved values':'Nothing saved yet',!saved||sameOffsets(offsets,saved.offsets),
   ()=>applyOffsets(saved.offsets,'Restore saved offsets','<p>Sets all five offsets to the values saved '+new Date(saved.saved).toLocaleString()+'. The change is stored on the instrument and persists after power-off.</p>')],
  ['factory','Factory settings (all 0)','Clears calibration',offsets.every(v=>v===0),
   ()=>applyOffsets([0,0,0,0,0],'Reset offsets to factory settings','<p class="warn">This clears the instrument\'s calibration.</p><p>The manufacturer\'s starting value for every offset is 0 (service manual 7.1.11.11). A calibrated instrument is adjusted away from 0, so its parts will be misaligned until it is recalibrated with the section 8 procedures.'+(sameOffsets(offsets,saved?.offsets)?'':' <b>The current offsets are not saved.</b> Save them first if you may need them again.')+'</p>')],
 ];
 for(const [key,name,note,disabled,fn] of choices){
  const b=document.createElement('button');b.dataset.choice=key;b.disabled=disabled;
  b.innerHTML=name+'<code></code>';b.querySelector('code').textContent=note;
  b.onclick=()=>{$('dialog').close();fn()};$('content').append(b);
 }
};

// The transport is either an in-memory simulator or the embedded Windows host.
const simValues=[12,-4,24,-18,6];
let simTimer,simTemp,timeout,heatActive=false;
function simulate(line){
 const args=line.split(' '),id=args[0];
 log('TX',shown(line));pending.sent=true;
 if(line===commands.abort){simTimer=setTimeout(()=>receive('ABO END 0\r\n'),400);return}
 let payload=[];
 if(id==='VER')payload=['VER KingFisher Flex • DEMO'];
 if(id==='REP'){
  const data=['SIM-001',simValues.join(' '),'Virtual Flex','100 80 80 80 100','524276 492780 65000 512 512'];
  payload=['REP '+args[1]+' '+data[Number(args[1])]];
 }
 if(id==='PAR')simValues.forEach((v,i)=>simValues[i]=v+Number(args[i+2]));
 if(id==='TEM'){
  clearInterval(simTemp);
  payload=['TEM 23 22'];
  if(args[1]!=='0')simTemp=setInterval(()=>receive('TEM '+args[1]+' 22\r\n'),Number(args[2])*10);
 }
 const response=[id,...payload,id+' END 0'].join('\r\n')+'\r\n';
 simTimer=setTimeout(()=>{receive(response.slice(0,6));receive(response.slice(6))},170);
}
function post(r){
 if(demo&&r.Op!=='save'){
  if(r.Op==='open')handle({Kind:'open',Data:'Virtual Flex'});
  if(r.Op==='close')handle({Kind:'closed',Data:''});
  if(r.Op==='send')simulate(pending.line);
  return;
 }
 window.linkRequest(key,r).catch(err=>{
  scanning=false;
  if(r.Op==='open')phase='off';
  if(['send','close'].includes(r.Op))lock('Windows communication failed. '+err);
  else issue(String(err));
  update();
 });
}
function scan(){
 const port=$('port');
 if(demo){port.replaceChildren(new Option('Virtual Flex','SIM'));update();return}
 scanning=true;update();post({Op:'scan'});
}
function reset(){
 clearTimeout(simTimer);clearInterval(simTemp);clearTimeout(timeout);
 if(fragment)log('ERR','Incomplete line: '+fragment);
 fragment='';pending=null;remaining=0;baseline='';verify=null;identified='';fault=0;
 offsets=null;temps=null;lastTemp='';heatActive=false;phase='off';
 $('dialog').close();Object.assign(fields,initialFields);render();
}
function lock(text){
 clearTimeout(timeout);pending=null;remaining=0;verify=null;offsets=null;phase='locked';
 issue(text+' Check the instrument before reconnecting. No automatic retry.');update();
}
function closePort(){
 phase='closing';clearTimeout(timeout);pending=null;update();post({Op:'close'});
}
function disconnect(){
 if(phase==='ready'&&!pending&&!fault){send('quit');return}
 closePort();
}
$('connect').onclick=()=>{
 if(phase==='off'){
  if(!$('port').value||scanning)return;
  notify();phase='opening';update();post({Op:'open',Port:$('port').value});return;
 }
 if(!demo&&(pending||heatActive||phase==='locked'||fault)){
  modal('Disconnect from Flex?','The instrument may remain in computer control. Disconnecting does not stop movement or heating. Verify instrument state separately.','Disconnect',disconnect);
 }else disconnect();
};
$('mode').onclick=()=>{
 if(!native||phase!=='off')return;
 reset();demo=!demo;notify();log('SYS',demo?'Simulator on. All replies are fictional.':'Hardware mode. Choose the correct COM port.');scan();
};
$('scan').onclick=scan;
$('port').onchange=update;
function deadline(){
 clearTimeout(timeout);
 const wait=pending.id.startsWith('MO')||pending.id==='ABO'?30000:pending.id==='QIT'?3500:6000;
 timeout=setTimeout(()=>{
  if(!pending)return;
  const id=pending.id;
  if(id==='QIT'){issue('QIT not confirmed. Check computer control on the Flex.');closePort();return}
  lock('Timed out waiting for '+id+' END.'+(id==='VER'?' Check the selected port and confirm the Flex is idle.':''));
 },wait);
}
function send(action,value='',confirm=false){
 if(pending||!(phase==='ready'||(phase==='handshake'&&action==='version')))return;
 if(fault&&action!=='ack')return;
 const line=commands[action].replace('#',value);
 pending={id:line.slice(0,3),action,line,start:false,sent:false,values:null,identity:''};
 deadline();update();post({Op:'send',Action:action,Value:value,Confirm:confirm});
}
// Abort (ESC) is processed by the Flex ahead of everything else, even while
// another command runs or an error is pending, so it bypasses the one-command
// rule. Its only reply is "ABO END status", with no opening "ABO" line.
function canAbort(){return (phase==='ready'||phase==='locked')&&pending?.action!=='abort'&&pending?.id!=='QIT'}
function abort(){
 if(!canAbort())return;
 if(pending)log('SYS','Abort sent while waiting for '+pending.id+' END. That command may not complete.');
 clearTimeout(timeout);clearTimeout(simTimer);
 remaining=0;baseline='';verify=null;offsets=null;
 pending={id:'ABO',action:'abort',line:commands.abort,start:true,sent:false,values:null,identity:''};
 deadline();update();post({Op:'send',Action:'abort',Value:'',Confirm:true});
}
$('abort').onclick=abort;
function handle(e){
 const text=e.Data||'';
 switch(e.Kind){
 case 'ports':{
  scanning=false;
  const port=$('port'),old=port.value,ports=e.Ports||[];
  port.replaceChildren(new Option(ports.length?'Choose a port':'No ports found',''));
  for(const p of ports)port.add(new Option(p,p));
  if(ports.includes(old))port.value=old;
  else if(ports.length===1)port.value=ports[0];
  log('SYS',ports.length?'Available ports: '+ports.join(', '):'No serial ports found. Connect the cable and refresh.');
  break;
 }
 case 'scanError':scanning=false;$('port').replaceChildren(new Option('Scan failed',''));issue('Port scan failed. '+text);break;
 case 'open':
  if(phase!=='opening')return;
  phase='handshake';log('SYS',text+' open · 9600 baud · 8N1 · XON/XOFF');send('version');break;
 case 'closed':
  if(pending||heatActive)log('ERR','Check instrument state. Closing the port does not stop hardware.');
  reset();if(text)issue(text);else log('SYS','Port closed.');break;
 case 'tx':
  log('TX',shown(text));
  if(pending&&text===pending.line)pending.sent=true;
  // The command that Abort superseded may report its write after the click.
  else if(pending?.action==='abort'&&!pending.sent){}
  else if(pending)lock('Unexpected write acknowledgment.');
  break;
 case 'data':receive(text);return;
 case 'rejected':lock(text);break;
 case 'error':issue(text);break;
 case 'savedOffsets':
  try{const v=JSON.parse(text||'{}');if(!v||typeof v!=='object'||Array.isArray(v))throw Error();snapshots=v}
  catch{issue('The saved offsets file could not be read. Saving will replace it.')}
  break;
 case 'offsetsStored':
  if(pendingSnapshots){snapshots=pendingSnapshots.next;log('SYS',pendingSnapshots.message+' (saved to this computer)');pendingSnapshots=null}
  break;
 case 'storeError':pendingSnapshots=null;issue(text);break;
 case 'saved':
  log('SYS','Saved to '+text);
  if($('notice').hidden){notify('Saved to '+text);saveTimer=setTimeout(()=>notify(),5500)}
  break;
 }
 update();
}
if(native)window.onLinkEvent=handle;
function receive(chunk){
 fragment+=chunk;
 const list=fragment.split(/\r\n|\r|\n/);fragment=list.pop();
 for(const line of list){
  const s=line.trim();if(!s)continue;
  log('RX',line);
  const t=s.match(/^TEM\s+(-?\d+(?:\.\d+)?|<MIN|>MAX)\s+(-?\d+(?:\.\d+)?|<MIN|>MAX)$/);
  if(t){temps=t.slice(1);lastTemp=clock().slice(0,8);if(tab==='temp')update()}
  if(!pending?.sent)continue;
  const p=pending;
  if(s===p.id){if(p.start){lock('Duplicate '+p.id+' response.');continue}p.start=true;deadline();continue}
  if(!s.startsWith(p.id+' '))continue;
  const end=s.match(/^[A-Z]{3} +END +(\d{1,3})$/);
  if(end){
   if(!p.start&&Number(end[1])===0)continue;
   finish(p,Number(end[1]));continue;
  }
  if(!p.start)continue;
  if(p.action==='version'&&!s.startsWith('VER END'))p.identity=s.slice(4).trim();
  if(p.action==='check'){
   const data=s.match(/^REP +1 +([+-]?\d+) +([+-]?\d+) +([+-]?\d+) +([+-]?\d+) +([+-]?\d+)$/);
   if(data){
    if(p.values){lock('Duplicate offset report.');continue}
    const values=data.slice(1).map(Number);
    if(values.every(n=>Number.isInteger(n)&&n>=-32768&&n<=32767))p.values=values;
   }
  }
  deadline();
 }
 if(fragment.length>4096){fragment='';if(pending)lock('Oversized serial response.');else issue('Dropped oversized input line.')}
}
function finish(p,code){
 clearTimeout(timeout);pending=null;
 if(p.action==='quit'){
  if(code)issue('QIT returned '+code+'. Check the Flex control mode.');
  closePort();return;
 }
 if(p.action==='abort'){
  if(code){fault=code;issue('Abort sequence reported '+code+' · '+msg(code)+'. Review the fault before acknowledging.')}
  else{fault=0;notify();log('SYS','Abort complete. Errors cleared. Read offsets before adjusting.'+(phase==='locked'?' The connection is still locked. Disconnect and check the instrument.':''))}
  update();return;
 }
 if(code){
  remaining=0;verify=null;offsets=null;
  if(p.action==='version'){lock('VER returned '+code+'. '+msg(code)+'.');return}
  if(code!==100)fault=code;
  issue(p.id+' · '+code+' · '+msg(code)+(fault?'. Review the fault before acknowledging.':''));
  update();return;
 }
 switch(p.action){
  case 'version':
   if(!p.identity){lock('Missing instrument identity.');return}
   identified=p.identity;phase='ready';
   log('SYS',demo?'Simulator connected. All readings are fictional.':'Computer control enabled. Verify the displayed instrument identity.');
   break;
  case 'ack':
   fault=0;offsets=null;notify();log('SYS','Error acknowledged. Read offsets again.');break;
  case 'check':{
   if(!p.values){lock('Incomplete or invalid offset report.');return}
   const actual=p.values.join(' ');
   if(verify){
    if(verify.join(' ')!==actual){lock('Offset verification failed. Expected '+verify.join(' ')+', received '+actual+'.');return}
    log('SYS','Offset change verified by readback.');verify=null;
   }
   if(remaining>1||baseline){
    if(baseline&&baseline!==actual){lock('Offset readings changed during the stability check.');return}
    baseline=actual;
    if(--remaining>0){send('check');return}
    log('SYS','All five offset reports match.');baseline='';
   }
   remaining=0;offsets=p.values;
   log('SYS','Turntable '+offsets[0]+' · Magnet '+offsets[1]+' · Head '+offsets[2]+' · Heater '+offsets[3]+' · Shield '+offsets[4]);
   break;
  }
 }
 if(p.id==='PAR'){readOffsets();return}
 if(p.id==='TEM')heatActive=p.action!=='tempEnd';
 update();
}
if(native){
 for(const type of ['dragover','drop'])window.addEventListener(type,e=>e.preventDefault());
 window.addEventListener('keydown',e=>{if(e.key==='F5'||(e.ctrlKey&&e.key.toLowerCase()==='r'))e.preventDefault()});
}
render();
if(!native&&key!=='demo'){
 issue('Windows interface unavailable. Restart K-Link.');
 $('connect').disabled=true;
}else{
 log('SYS',demo?'Simulator ready. Connect to try the controls.':'K-Link ready. Connect only to an idle KingFisher Flex.');
 scan();
 if(native)post({Op:'loadOffsets'});
 else try{snapshots=JSON.parse(localStorage.getItem('klink-offsets')||'{}')||{}}catch{}
}

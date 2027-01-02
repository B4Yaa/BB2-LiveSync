'use strict';
const G=window.BB2StoryGuide,R=window.BB2SaveReader,I=window.BB2ItemAuto;
const bytes=h=>Uint8Array.from(h.match(/../g),x=>parseInt(x,16));
const word=(a,o)=>a[o]+256*a[o+1];const long=(a,o)=>word(a,o)+65536*word(a,o+2);
const bit=(a,i)=>!!(a[i>>>3]&(1<<(i&7)));
function decodeLive(x,known){
 const std=bytes(x.standard),rg=bytes(x.regional),rw=bytes(x.regionalWork),ext=bytes(x.flags),ew=bytes(x.extendedWork),dex=bytes(x.dex),misc=bytes(x.misc),pos=bytes(x.position),id=bytes(x.identity);
 let name='';for(let i=0;i<16;i+=2){const n=word(id,i);if(!n||n===65535)break;name+=String.fromCharCode(n);}
 const flags={},variables={};const bits=(a,start,n)=>{for(let i=0;i<n;i++)flags[start+i]=bit(a,i);};const words=(a,start,n)=>{for(let i=0;i<n;i++)variables[start+i]=word(a,i*2);};
 bits(std.subarray(0x35e),0,3064);bits(ext,0x3000,1024);bits(rg,0x3400,3072);
 words(std,0x4000,431);words(ew,0x5000,128);words(rw,0x5100,256);if(x.highWork)words(bytes(x.highWork),0x5080,64);
 const unys=[],johto=[];for(let i=1;i<=1271;i++){if(bit(std.subarray(0x35e),i+1520))unys.push(i);if(bit(rw,i+3096))johto.push(i);}
 const johtoMask=Array.from({length:8},(_,i)=>flags[0x3f62+i]?1<<i:0).reduce((a,b)=>a|b,0),unovaMask=misc[4];
 const m={unovaMask,johtoMask,firstLeague:flags[2400],ghetsis:flags[885],school:flags[12432],issues:[]};
 let n=0;while(n<8&&(unovaMask&(1<<n)))n++;m.unovaChapter=m.firstLeague?{status:unovaMask===255?'milestone-only':'inconsistent',chapter:unovaMask===255?'post-unova-league':null}:unovaMask!==((1<<n)-1)?{status:'inconsistent',chapter:null}:{status:'milestone-only',chapter:n===8?(m.ghetsis?'unova-league':'unova-final-plasma'):`unova-badge-${n+1}`};
 const state={flags,variables,issues:[]};const map=word(pos,4);const members=[...(x.party||[]),...(x.eggs||[]).filter(m=>m.box===0)].map(m=>({species:m.id,egg:!!m.egg,hp:m.hp||0,maxHp:m.maxHp||0,moves:m.moves||[]}));
 const complete=members.length===x.partyCount;
 const context={map:map<G.zones.length?map:null,members:complete?members:null,partyCount:complete?members.length:null,xerneas:complete?members.some(m=>m.species===1000&&!m.egg):null,battleReady:complete?members.filter(m=>!m.egg&&m.hp>0&&m.hp<=m.maxHp).length:null};
 const guide=G.inspectState(state,m,context);
 const vanilla=(x.vanillaDex||[]).map(bytes);
 const caught=[...known].filter(i=>i<=649&&vanilla.length===5?bit(vanilla[0],i-1):i<dex.length*8&&bit(dex,i));
 const seenArrays=(x.seenDex||[]).map(bytes);const seen=[...known].filter(i=>caught.includes(i)||(i<=649&&vanilla.length===5?vanilla.slice(1).some(a=>bit(a,i-1)):seenArrays.some(a=>i<a.length*8&&bit(a,i))));
 const itemData={itemReadRevision:I.revision,itemEventFlags:Object.keys(flags).filter(k=>flags[k]).map(Number),itemEventVars:variables,itemBagIds:x.itemBagIds||[],tmBagIds:x.tmBagIds||[],extraTmIds:x.extraTmIds||[],heldItemIds:[...(x.party||[]),...(x.boxes||[])].map(m=>m.heldItem).filter(Boolean)};
 return {name,identity:JSON.stringify([name,long(id,16),x.gender]),state,guide,unys,johto,caught,seen,unovaMask,johtoMask,species:x.species.filter(i=>known.has(i)),items:I.keys.filter(k=>I.isCollected(itemData,k)),bag:x.bag};
}
window.BB2LiveDecode=decodeLive;
// A reference is comparison-only. It is never unioned into live progress.
function compareReference(base,d,x){
 if(!base)return {ok:false,reason:'Aucune sauvegarde de référence.'};
 if(base.shadowIdentity!==d.identity)return {ok:false,reason:'Dresseur différent : référence ignorée.'};
 const t=base.playTime,seconds=t?t.hours*3600+t.minutes*60+t.seconds:null;
 const missing=(a,b)=>a.some(i=>!b.includes(i));
 if((x.playValid&&seconds!==null&&seconds>x.playSeconds+2)||missing(base.caught,d.caught)||missing(base.trainerWinsUnys||[],d.unys)||missing(base.trainerWinsJohto||[],d.johto)||((base.unysBadgeMask||0)&~d.unovaMask)||((base.johtoBadgeMask||0)&~d.johtoMask))return {ok:false,reason:'Référence potentiellement plus récente ou divergente : comparaison désactivée.'};
 return {ok:true,reason:`Référence : ${base.trainer} · ${base.caught.length} espèces capturées (comparaison uniquement)`};
}
window.BB2CompareReference=compareReference;
if(typeof document!=='undefined'){
 const $=id=>document.getElementById(id);const set=(id,v)=>$(id).textContent=v;
 let known,base=null,live=null,session=null,seq=0,resetNotice="",importGeneration=0;
 function clearReference(reason){base=null;importGeneration++;$('save').value='';resetNotice=reason||'';}
 function render(){if(!live){set('baseline',base?`Référence chargée : ${base.trainer} (en attente de connexion)`:(resetNotice||'Aucune sauvegarde de référence.'));return;}
  const {d,x}=live;const ref=compareReference(base,d,x);set('baseline',base?ref.reason:(resetNotice||ref.reason));
  set('trainer',d.name);set('wins',`${d.unys.length} / ${d.johto.length}`);set('items',d.items.length);set('caught',d.caught.length);set('seen',d.seen.length);
  const mons=[...x.party,...x.boxes].filter(m=>known.has(m.id));const current=new Set(mons.map(m=>m.id));const extra=[...current].filter(id=>!d.caught.includes(id));set('pending',extra.length);set('shiny',mons.filter(m=>m.shiny).length);set('forms',new Set(mons.filter(m=>m.form!==0).map(m=>`${m.id}-${m.form}`)).size);
  const pop=n=>n.toString(2).replace(/0/g,'').length;set('badges',`${pop(x.unovaBadgeMask)}/8 · ${pop(x.johtoBadgeMask)}/8`);set('league',`Ligues : Unys ${x.firstLeague?'✓':'—'} · Johto ${x.johtoLeague?'✓':'—'}`);set('tm',`${x.extraTmIds.length}/${['bb2-110-layout-v1','bb2-111-layout-v1'].includes(x.layout)?99:24}`);set('tmIds',x.extraTmIds.join(', ')||'—');
  set('money',x.moneyValid?x.money.toLocaleString('fr-FR'):'—');set('play',x.playValid?`${Math.floor(x.playSeconds/3600)} h ${Math.floor(x.playSeconds/60)%60} min ${x.playSeconds%60} s`:'—');
  set('storage',`${x.party.length} + ${x.boxes.length}`);set('readQuality',x.partyComplete&&x.invalidBoxSlots===0?'Lecture complète des enregistrements occupés.':`Lecture partielle : équipe ${x.partyComplete?'OK':'incomplète'}, ${x.invalidBoxSlots} emplacement(s) PC non décodé(s).`);set('eggs',`${x.eggs.filter(m=>m.box===0).length} équipe · ${x.eggs.filter(m=>m.box>0).length} PC`);
  set('boxSummary',`${x.boxesRead}/40 boîtes lues · ${x.boxesUnlocked??'—'}/40 débloquées · ${x.boxes.length} Pokémon hors œufs`);const grid=$('boxGrid');grid.replaceChildren();const counts=Array(40).fill(0),eggs=Array(40).fill(0);for(const m of x.boxes)if(m.box>=1&&m.box<=40)counts[m.box-1]++;for(const m of x.eggs)if(m.box>=1&&m.box<=40)eggs[m.box-1]++;
  for(let i=1;i<=40;i++){const e=document.createElement('div');const readable=i<=x.boxesRead,locked=x.boxesUnlocked!=null&&i>x.boxesUnlocked;e.className='pcbox'+(!readable?' unknown':locked?' locked':'');const title=document.createElement('span');title.textContent=`Boîte ${i}`;const value=document.createElement('strong');value.textContent=!readable?'—':locked&&counts[i-1]+eggs[i-1]===0?'Verrouillée':`${counts[i-1]+eggs[i-1]}/30`;e.append(title,value);if(eggs[i-1]){const n=document.createElement('small');n.textContent=`${eggs[i-1]} œuf(s)`;e.append(n);}grid.append(e);}
  const g=d.guide;set('mainquest',g.options?.map(o=>o.objective).join(' · ')|| (g.route==='complete'||g.status==='complete'?'Parcours principal terminé.':`État : ${g.status}`));const q=g.side.find(x=>x.id===$('quest').value);set('queststatus',q?(q.state===true?'Terminée':q.next||'En cours / état à vérifier'):'');
  $('steps').replaceChildren();for(const [i,s] of (q?.steps||[]).entries()){const e=document.createElement('div');e.className='step '+(s.status==='done'?'done':s.status==='current'?'current':'muted');e.textContent=`${s.status==='done'?'✓':i+1+'.'} ${s.text}${s.location?' — '+s.location:''}`;$('steps').append(e);}
  const diff=(a,b)=>a.filter(i=>!b.includes(i));set('changes',ref.ok?`Nouvelles espèces inscrites : ${diff(d.caught,base.caught).join(', ')||'—'} · Nouvelles victoires Unys : ${diff(d.unys,base.trainerWinsUnys||[]).join(', ')||'—'} · Johto : ${diff(d.johto,base.trainerWinsJohto||[]).join(', ')||'—'}`:ref.reason);
 }
 async function poll(){try{const r=await fetch('/api/live',{cache:'no-store',signal:AbortSignal.timeout(6000)});if(!r.ok)throw Error('HTTP '+r.status);const x=await r.json();if(x.status!=='live'){set('status',`En attente (${x.status}) ${x.message||''}`);$('data').hidden=true;live=null;render();return;}
 if(!['bb2-1010-layout-v1','bb2-110-layout-v1','bb2-111-layout-v1'].includes(x.layout))throw Error('Disposition RAM incompatible');
 if(x.session!==session||x.seq<seq){if(session!==null)clearReference(`${x.resetReason||'Nouvelle session'} : référence retirée.`);session=x.session;}seq=x.seq;const d=decodeLive(x,known);live={d,x};set('status',`Connecté · ${x.emulator||''} · lecture ${seq} · ${new Date().toLocaleTimeString()}`);$('data').hidden=false;render();}catch(e){set('status','Erreur de lecture : '+e.message);$('data').hidden=true;live=null;render();}finally{setTimeout(poll,2000);}}
 $('quest').addEventListener('change',render);$('save').addEventListener('change',async()=>{const gen=++importGeneration;try{const f=$('save').files[0];if(!f)return;const b=R.read(new Uint8Array(await f.arrayBuffer()),known);if(gen!==importGeneration)return;base=b;resetNotice='';render();}catch(e){if(gen!==importGeneration)return;base=null;set('baseline','Erreur : '+e.message);}});
 $('clearRef').addEventListener('click',()=>{clearReference('Référence retirée.');render();});
 async function pair(revoke){try{const r=await fetch('/api/pair'+(revoke?'?revoke=1':''),{method:'POST',headers:{'X-BB2-Pair':'1'},cache:'no-store'});if(!r.ok)throw Error('HTTP '+r.status);const x=await r.json();$('pairCode').value=x.token;set('pairStatus',revoke?'Accès révoqué.':'Code créé. Ne le partage pas.');}catch(e){set('pairStatus','Erreur : '+e.message);}}
 $('pair').addEventListener('click',()=>pair(false));$('revoke').addEventListener('click',()=>pair(true));$('copy').addEventListener('click',async()=>{try{if(!$('pairCode').value)return;await navigator.clipboard.writeText($('pairCode').value);set('pairStatus','Code copié.');}catch(e){$('pairCode').select();set('pairStatus','Copie manuellement le code sélectionné.');}});
 fetch('/known.json').then(r=>r.json()).then(ids=>{known=new Set(ids);for(const q of G.sideActivities){const o=document.createElement('option');o.value=q.id;o.textContent=q.title;$('quest').append(o);}$('quest').value='quest-lilie';poll();}).catch(e=>set('status',e.message));
}

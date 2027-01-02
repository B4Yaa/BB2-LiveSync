/* Future docs integration: in-memory token only; no localStorage, no cookies.
   Never persist snapshots or union observations across sessions. */
(function(root){
'use strict';
class BB2Bridge {
 constructor(token){if(!/^[a-f0-9]{64}$/.test(token))throw Error('Invalid pairing code');this.token=token;this.session=null;this.seq=0;this.generation=0;}
 disconnect(){this.token='';this.session=null;this.seq=0;this.generation++;}
 async read(){const gen=++this.generation;if(!this.token)throw Error('Not paired');const r=await fetch('http://127.0.0.1:8765/api/v1/live',{headers:{Authorization:'Bearer '+this.token},cache:'no-store',credentials:'omit',redirect:'error',signal:AbortSignal.timeout(6000)});if(gen!==this.generation)throw Error('Superseded request');if(!r.ok)throw Error('Live Sync HTTP '+r.status);const x=await r.json();if(gen!==this.generation)throw Error('Superseded request');if(x.status!=='live'){this.session=null;this.seq=0;return {status:x.status,message:x.message};}if(!['bb2-1010-layout-v1','bb2-110-layout-v1','bb2-111-layout-v1'].includes(x.layout)||!x.session||!Number.isInteger(x.seq))throw Error('Unsupported snapshot');const changed=x.session!==this.session||x.seq<this.seq;this.session=x.session;this.seq=x.seq;return {...x,changed};}
}
root.BB2Bridge=BB2Bridge;
})(typeof window==='undefined'?globalThis:window);

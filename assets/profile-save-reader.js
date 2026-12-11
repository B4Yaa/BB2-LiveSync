/* Read-only BB2 v1 extended Pokédex reader. Offsets verified on BB2 FR 1.09.
   Original Black 2 trainer fields: PKHeX PlayerData5 / Misc5 (format reference).
   Extension layout inferred from the user's raw SAV and matching DeSmuME DSV.
   Species flags are not evidence of a particular alternate form.
   PK5 record layout: standard Gen V 136-byte encrypted core; BB2 FR 1.09
   storage blocks checked against the supplied SAV/DSV (including 16 extra boxes). */
(function(root){
'use strict';
const RAW=0x100000, MAGIC='B2DEXEXT', FOOTER='|-DESMUME SAVE-|';
const ascii=(a,o,n)=>String.fromCharCode(...a.subarray(o,o+n));
const pop=x=>{let n=0;while(x){x&=x-1;n++;}return n;};
function crc(a,start,size){let c=0xffff;for(let i=start;i<start+size;i++){c^=a[i]<<8;for(let j=0;j<8;j++)c=((c<<1)^((c&0x8000)?0x1021:0))&65535;}return c;}

// PK5: four encrypted 32-byte blocks, arranged by the personality value.
const permutations=[];
(function perm(prefix,rest){
 if(!rest.length){permutations.push(prefix);return;}
 for(let i=0;i<rest.length;i++)perm([...prefix,rest[i]],rest.filter((_,j)=>j!==i));
})([],[0,1,2,3]);
// Same decoding as Low Priority's calc reader (fork f6e6eb9); `plain` and `battle` stay internal to this file.
function pokemon(v,o,isParty,allowEgg=false){
 const pid=v.getUint32(o,true),checksum=v.getUint16(o+6,true);
 if(!pid&&!checksum)return null;
 if(v.getUint16(o+4,true)!==0)return null;
 let seed=checksum,sum=0;
 const raw=new Uint8Array(128),r=new DataView(raw.buffer);
 for(let i=0;i<128;i+=2){
  seed=(Math.imul(seed,0x41c64e6d)+0x6073)>>>0;
  const word=v.getUint16(o+8+i,true)^(seed>>>16);
  sum=(sum+word)&65535;r.setUint16(i,word,true);
 }
 if(sum!==checksum)return null;
 const order=permutations[((pid>>>13)&31)%24];
 const plain=new Uint8Array(128);
 order.forEach((block,i)=>plain.set(raw.subarray(i*32,i*32+32),block*32));
 const d=new DataView(plain.buffer);
 const ivWord=d.getUint32(0x30,true);
 const egg=!!(ivWord&0x40000000);
 if(egg&&!allowEgg)return null; // unhatched egg
 const id=d.getUint16(0,true);
 if(!id)return null;
 // Gen V shiny test uses the Pokémon's own original trainer ID and PID.
 const shinyXor=d.getUint16(4,true)^d.getUint16(6,true)^(pid>>>16)^(pid&65535);
 // Boundless Black 2 ability extension: ASCII 'B2A' at plain[0x3C..0x3E] + high byte at plain[0x3F].
 const hasB2A=plain[0x3c]===0x42&&plain[0x3d]===0x32&&plain[0x3e]===0x41;
 const ability=hasB2A?((plain[0x3f]<<8)|plain[0x0d]):plain[0x0d];
 const form=plain[0x38]>>>3;
 const nature=plain[0x39];
 const exp=d.getUint32(0x08,true);
 // Output stat order: [HP, Atk, Def, SpA, SpD, Spe]
 const evs=[plain[0x10],plain[0x11],plain[0x12],plain[0x14],plain[0x15],plain[0x13]];
 const ivs=[ivWord&31,(ivWord>>>5)&31,(ivWord>>>10)&31,(ivWord>>>20)&31,(ivWord>>>25)&31,(ivWord>>>15)&31];
 const moves=[d.getUint16(0x20,true),d.getUint16(0x22,true),d.getUint16(0x24,true),d.getUint16(0x26,true)].filter(Boolean);
 let level=null,battle=null;
 if(isParty){
  let bseed=pid;
  const braw=new Uint8Array(84),br=new DataView(braw.buffer);
  for(let i=0;i<84;i+=2){
   bseed=(Math.imul(bseed,0x41c64e6d)+0x6073)>>>0;
   br.setUint16(i,v.getUint16(o+136+i,true)^(bseed>>>16),true);
  }
  level=braw[4];battle=br;
 }
 return {id,form,key:id+'-'+form,shiny:shinyXor<8,heldItem:d.getUint16(2,true),level,exp,nature,ability,ivs,evs,moves,plain,battle};
}
// Party Pokémon for the Team page: Low Priority's fields plus what the page shows.
// Offsets are PK5 offsets minus the 8-byte header; party battle data: level 4, HP 6, max HP 8, Atk 10, Def 12, Spe 14, SpA 16, SpD 18.
function partyMember({plain:p,battle:b,...mon},slot){
 const d=new DataView(p.buffer),u16=i=>d.getUint16(i,true),g=p[0x38];
 const text=(at,max)=>{let s='';for(let i=0;i<max;i++){const c=u16(at+i*2);if(c===0xffff||!c)break;s+=String.fromCharCode(c);}return s;};
 const used=[0,1,2,3].filter(i=>u16(0x20+i*2));   // same filter as mon.moves
 return {...mon,slot,nickname:d.getUint32(0x30,true)>>>31?text(0x40,11):null,
  hp:b.getUint16(6,true),stats:[8,10,12,16,18,14].map(i=>b.getUint16(i,true)),   // [HP, Atk, Def, SpA, SpD, Spe]
  hiddenAbility:!!(p[0x3a]&1),pp:used.map(i=>p[0x28+i]),ppUps:used.map(i=>p[0x2c+i]),
  gender:g&4?null:g&2?1:0,friendship:p[0x0c],
  ot:text(0x60,8),otGender:p[0x7c]>>>7,ball:p[0x7b],metLevel:p[0x7c]&0x7f,metLocation:u16(0x78),
  metDate:p[0x73]?[2000+p[0x73],p[0x74],p[0x75]]:null,pokerus:p[0x7a]};
}
function readForms(a,v,b,known){
 const present=new Set(),shinySpecies=new Set(),shinyForms=new Set(),heldItems=new Set();
 const partyMons=[],boxMons=[],boxEggs=[];
 let boxes=0,party=false,unrecognized=0;
 const add=(o,isParty,boxIdx,slotIdx)=>{
  const mon=pokemon(v,o,isParty,!isParty);
  if(!mon)return;
  if(!isParty&&(new DataView(mon.plain.buffer).getUint32(0x30,true)&0x40000000)){boxEggs.push({box:boxIdx,slot:slotIdx});return;}
  if(!known.has(mon.id)){unrecognized++;return;}
  if(mon.heldItem>0&&mon.heldItem<1536)heldItems.add(mon.heldItem);
  present.add(mon.key);
  if(mon.shiny){shinySpecies.add(mon.id);shinyForms.add(mon.key);}
  if(isParty)partyMons.push(partyMember(mon,slotIdx));
  else {const {plain,battle,...decoded}=mon;const d=new DataView(plain.buffer);let nickname='';if(d.getUint32(0x30,true)>>>31)for(let i=0;i<11;i++){const c=d.getUint16(0x40+i*2,true);if(!c||c===65535)break;nickname+=String.fromCharCode(c);}boxMons.push({...decoded,box:boxIdx,slot:slotIdx,nickname:nickname||null,hiddenAbility:!!(plain[0x3a]&1),gender:plain[0x38]&4?null:plain[0x38]&2?1:0});}
 };
 const u16=o=>v.getUint16(o,true);
 if(crc(a,b+0x18e00,0x534)===u16(b+0x19336)&&a[b+0x18e04]<=6){
  party=true;
  for(let i=0;i<a[b+0x18e04];i++)add(b+0x18e08+i*220,true,-1,i);
 }
 const box=(o,boxIdx)=>{
  if(crc(a,o,0xff0)!==u16(o+0xff2))return;
  boxes++;
  for(let j=0;j<30;j++)add(o+j*136,false,boxIdx,j);
 };
 for(let i=0;i<24;i++)box(b+0x400+i*0x1000,i);
 // BB2 extended navigation/storage signature and additional 16 PC blocks.
 // Their location and per-block CRC were verified on the supplied 1.09 save.
 if(ascii(a,0xc0000,8)==='B2DEXNAV'&&u16(0xc0008)===2)
  for(let i=0;i<16;i++)box(0xeaf00+i*0x1000,24+i);
 return {heldItemIds:[...heldItems],present:[...present],shinyForms:[...shinyForms],shinySpecies:[...shinySpecies].sort((a,b)=>a-b),partyMons,boxMons,boxEggs,boxesRead:boxes,partyRead:party,unrecognized};
}

// BB2 FR: gym victory scripts (NARC a/0/5/6) set flags 0x3F62..0x3F69.
// RGNF v1 is a 0x180-byte regional bitmap for 0x3400..0x3FFF.
// It follows EVNT v1 + TMHM v1 and precedes RGNV v1 + HVAR v1.
// In early saves the regional section is not serialized yet.
function readJohto(a,v,slot){
 const start=slot.offset+0x80,end=start+slot.length;
 const match=(o,tag,size)=>o>=start&&o+8+size<=end&&ascii(a,o,4)===tag&&v.getUint16(o+4,true)===1&&v.getUint16(o+6,true)===size;
 const evSize=0x188,tmSize=0x48,rgSize=0x188,rvSize=0x248,hvSize=0x88;
 // Regional section can end immediately after RGNV, or include HVAR.
 // Validate the entire contiguous section in either layout.
 const layouts=[];
 for(const suffix of [0,hvSize]){
  const r=end-suffix-rgSize-rvSize;
  if(match(r-evSize-tmSize,'EVNT',0x180)&&match(r-tmSize,'TMHM',0x40)&&
     match(r,'RGNF',0x180)&&match(r+rgSize,'RGNV',0x240)&&
     (!suffix||match(r+rgSize+rvSize,'HVAR',0x80))){
   layouts.push(r);
  }
 }
 const schoolAt=e=>!!(a[e+8+(0x90>>>3)]&(1<<(0x90&7)));
 if(layouts.length===1){
  const r=layouts[0];
  let mask=0;
  for(let i=0;i<8;i++){
   const bit=0x3f62+i-0x3400;
   if(a[r+8+(bit>>>3)]&(1<<(bit&7)))mask|=1<<i;
  }
  return {johtoBadgeMask:mask,johtoBadges:pop(mask),schoolBattlesComplete:schoolAt(r-evSize-tmSize)};
 }
 // Before the regional blocks are serialized, badges are absent.
 for(const suffix of [0,tmSize]){
  const e=end-evSize-suffix;
  if(match(e,'EVNT',0x180)&&(!suffix||match(e+evSize,'TMHM',0x40)))
   return {johtoBadgeMask:0,johtoBadges:0,schoolBattlesComplete:schoolAt(e)};
 }
 return {johtoBadgeMask:null,johtoBadges:null,schoolBattlesComplete:null};
}

/* Trainer victories — BB2 FR 1.09.
   Read-only, independent from manually tracked progression. */
function readTrainerWins(a,v,slot){
 const u16=o=>v.getUint16(o,true);
 const wins=(offset,length,delta)=>{
  const result=[];
  for(let id=1;id<=1271;id++){
   const flag=id+delta;
   const index=flag>>>3;
   if(index>=length)continue;
   if(a[offset+index]&(1<<(flag&7)))result.push(id);
  }
  return result;
 };

 // Select the latest valid standard EventWork block.
 // The local CRC covers the payload, not the save counter.
 const standard=[0,0x26000].filter(b=>
  crc(a,b+0x1ff00,0x4e0)===u16(b+0x203e2)
 );

 let active=standard[0];

 for(const b of standard.slice(1)){
  if(((u16(b+0x203e0)-u16(active+0x203e0))<<16>>16)>0)
   active=b;
 }

 let trainerWinsUnys=null;

 if(active!==undefined){
  trainerWinsUnys=wins(active+0x2025e,0x180,1520);
 }

 // Regional data must belong to the same active extension
 // already selected by the existing extended Pokedex reader.
 const start=slot.offset+0x80;
 const end=start+slot.length;

 const match=(o,tag,size)=>
  o>=start&&o+8+size<=end&&
  ascii(a,o,4)===tag&&
  u16(o+4)===1&&u16(o+6)===size;

 const regional=[];

 for(let p=start;p+0x248<=end;p++){
  if(a[p]!==0x52)continue;

  if(match(p,'RGNV',0x240)&&
     match(p-0x188,'RGNF',0x180)&&
     match(p-0x188-0x48,'TMHM',0x40)&&
     match(p-0x188-0x48-0x188,'EVNT',0x180)){
   regional.push(p+8);
  }
 }

 const trainerWinsJohto=regional.length===1
  ?wins(regional[0],0x240,3096)
  :null;

 // Story flags and variables belong to the same checked EventWork block.
 // 0x4000..0x41AE: 431 words, followed by 3064 packed flags.
 let storyEvents=null;
 if(active!==undefined){
  const flag=id=>!!(a[active+0x2025e+(id>>>3)]&(1<<(id&7)));
  const variable=id=>u16(active+0x1ff00+2*(id-0x4000));
  const ghetsis=flag(0x375), firstLeague=flag(0x960);
  storyEvents={
   rivalPavonnay:flag(0x2e9),
   rivalRanch:variable(0x40a7)>=1&&variable(0x40a7)<=5,
   rivalVaguelone:variable(0x40cd)===1,
   rivalVictoryRoad:variable(0x4124)===1,
   ghetsis,firstLeague,
   // Flocombe PP Plus pickup: flag 0x052B matches the item pickup in all five test saves.
   // By design, this proxy credits all three Shadow Triad fights.
   shadowItemCollected:flag(0x052b),
   plasmaFinal:ghetsis,
   colressFinal:variable(0x40f3)===3||ghetsis
  };
 }
 
 // Read only the explicit event indicators used by the trainer-rule catalog.
 // Standard EventWork is CRC checked; extension sections are matched by tag,
 // version, size and active-slot boundaries (not by a global byte search).
 const trainerEventFlags={},trainerEventVars={};
 let ev=-1,rg=-1;
 if(regional.length===1){
  const r=regional[0]-8;
  rg=r-0x188;
  ev=rg-0x48-0x188;
 }else{
  for(const suffix of [0,0x48]){
   const x=end-0x188-suffix;
   if(match(x,'EVNT',0x180)&&(!suffix||match(x+0x188,'TMHM',0x40))){ev=x;break;}
  }
 }
 const eventBit=(offset,index)=>!!(a[offset+(index>>>3)]&(1<<(index&7)));
 // Sprout Tower Li (Jehan), script 1501: reward completion flag 0x3476.
 for(const id of [0x3476,210, 307, 308, 309, 362, 377, 378, 406, 428, 438, 715, 757, 764, 849, 925, 926, 927, 2407, 2408, 2409, 2410, 2739, 2745, 2762, 2779, 2793, 2810, 12465, 12498, 12518, 12531, 12647, 12648, 12649, 12651, 12755, 12756, 12757, 13611, 13760, 13841, 13842, 13843, 13844, 16310]){
  if(id<0xc00&&active!==undefined)trainerEventFlags[id]=eventBit(active+0x2025e,id);
  else if(id>=0x3000&&id<0x3400&&ev>=0)trainerEventFlags[id]=eventBit(ev+8,id-0x3000);
  else if(id>=0x3400&&id<0x4000&&rg>=0)trainerEventFlags[id]=eventBit(rg+8,id-0x3400);
 }
 // EVNT: 128-byte extended flag bitmap, then 128 little-endian event words.
 // RGNV: regional event words precede the trainer-win bitmap.
 // Only read variables explicitly referenced by our rule catalog.
 for(const id of [16535, 16541, 16550, 16556, 16569, 16570, 16571, 16572, 16573, 16574, 16575, 16576, 16622, 16624, 16637, 16660, 16694, 16780, 20529, 20543, 20552, 20555, 20572, 20745, 20747, 20749, 20832, 20847, 20855, 20856, 20861, 20866, 20873, 20877]){
  if(id>=0x4000&&id<0x41af&&active!==undefined)
   trainerEventVars[id]=u16(active+0x1ff00+2*(id-0x4000));
  else if(id>=0x5000&&id<0x5080&&ev>=0)
   trainerEventVars[id]=u16(ev+8+0x80+2*(id-0x5000));
  else if(id>=0x5100&&id<0x5200&&regional.length===1)
   trainerEventVars[id]=u16(regional[0]+2*(id-0x5100));
 }
 // Hall of Fame is shared by Unova and Johto. The persistent Johto
 // victory flag is set by the post-Peter Hall of Fame exit script (1693).
 // Read the CRC-protected count and the latest valid position block.
 let hallCount=null,map=null;
 const hallCopies=[0x74000,0x75800].filter(o=>
  crc(a,o,0x155c)===u16(o+0x155e)
 );
 if(hallCopies.length){
  let o=hallCopies[0];
  for(const x of hallCopies.slice(1))
   if(((u16(x+0x155c)-u16(o+0x155c))<<16>>16)>0)o=x;
  const count=v.getUint32(o+0x1558,true);
  if(count<=65535)hallCount=count;
 }
 const positionCopies=[0,0x26000].filter(o=>
  crc(a,o+0x19500,0xa8)===u16(o+0x195aa)
 );
 if(positionCopies.length){
  let o=positionCopies[0];
  for(const x of positionCopies.slice(1))
   if(((u16(x+0x195a8)-u16(o+0x195a8))<<16>>16)>0)o=x;
  map=u16(o+0x19504);
 }
 if(storyEvents){
  const flags=trainerEventFlags;
  const peter=flags[0x352b]===true;
  const rooms=[0x967,0x968,0x969,0x96a];
  const allFour=rooms.every(id=>flags[id]===true);
  const insideUnova=map!==null&&map>=0x88&&map<=0x91;
  const firstClear=storyEvents.firstLeague===true;
  // Before any Johto clear, two Hall of Fame records prove an Unova rematch.
  // Once Peter has been defeated, the shared counter alone is ambiguous.
  // Require the four Unova room flags and an out-of-League save as
  // additional evidence; repeated Johto-only clears remain a limitation.
  const unovaOnly=flags[0x352b]===false||rg<0;
  const rematchComplete=firstClear&&hallCount!==null&&(
   (unovaOnly&&hallCount>=2)||
   (peter&&hallCount>=3&&allFour&&map!==null&&!insideUnova)
  );
  const inRematch=firstClear&&insideUnova&&hallCount!==null&&hallCount>=1;
  storyEvents.rematchAnis=rematchComplete||(inRematch&&flags[0x967]===true);
  storyEvents.rematchPieris=rematchComplete||(inRematch&&flags[0x968]===true);
  storyEvents.rematchKunz=rematchComplete||(inRematch&&flags[0x969]===true);
  storyEvents.rematchPercila=rematchComplete||(inRematch&&flags[0x96a]===true);
  storyEvents.rematchIris=rematchComplete;
  // The seasonal reward selector is already set after the FIRST battle.
  // Never use it as standalone proof of all three victories.
 }
 // Zone-item evidence, read from the same validated event blocks.
 // Only the catalog's actual pickup/reward flags are exposed.
 const itemEventFlags=[],itemEventVars={},extraTmIds=[];
 for(const id of [1028,1101,1102,1103,1104,1106,1107,1108,1110,1113,1114,1115,1116,1117,1118,1119,1120,1122,1131,1132,1133,1134,1135,1136,1137,1138,1140,1141,1142,1143,1144,1145,1146,1147,1149,1150,1151,1152,1153,1154,1155,1156,1157,1158,1159,1160,1161,1164,1167,1168,1169,1172,1173,1175,1177,1178,1179,1180,1182,1183,1184,1185,1186,1187,1188,1189,1190,1191,1192,1193,1194,1195,1196,1197,1198,1201,1203,1204,1205,1207,1208,1210,1211,1212,1213,1214,1216,1217,1218,1219,1221,1222,1223,1224,1225,1226,1227,1228,1229,1230,1232,1233,1234,1235,1237,1238,1243,1244,1246,1249,1250,1251,1252,1253,1256,1257,1258,1259,1260,1261,1262,1263,1264,1265,1266,1268,1269,1270,1271,1272,1273,1274,1275,1276,1277,1279,1280,1281,1282,1284,1285,1286,1294,1295,1297,1298,1299,1300,1301,1302,1305,1306,1307,1308,1309,1310,1311,1312,1313,1314,1315,1321,1322,1323,1324,1326,1327,1328,1329,1331,1332,1333,1334,1335,1336,1337,1338,1339,1340,1341,1343,1344,1347,1348,1349,1350,1352,1355,1356,1357,1358,1359,1360,1361,1363,1366,1367,1368,1369,1370,1372,1376,1380,1381,1382,1383,1385,1386,1388,1389,1390,1392,1393,1394,1396,1397,1398,1399,1400,1402,1403,1404,1405,1407,1408,1410,1411,1412,1413,1414,1417,1419,1420,1421,1422,1423,1424,1425,1426,1428,1429,1431,1432,1433,1434,1435,1436,1437,1444,1445,1472,1477,1480,1481,1482,1483,2820,2828,2832,2835,2841,2845,2848,2849,2850,2851,2852,2853,2854,2855,2856,2857,2858,2859,2860,2861,2862,2863,2864,2865,2866,2867,2868,2869,2870,2871,2872,2873,2874,2875,2876,2877,2878,2881,2882,2883,2884,2885,2886,2887,2888,2889,2890,2891,2892,2893,2894,2895,2896,2897,2898,2899,2900,2901,2902,2903,2904,2905,2906,2907,2908,2909,2910,2911,2912,2913,2914,2915,2916,2917,2918,2919,2920,2921,2922,2923,2924,2925,2926,2927,2928,2929,2930,2931,2932,2933,2934,2935,2936,2937,2938,2939,2940,2941,2942,2943,2944,2945,2946,2947,2948,2949,2950,2951,2952,2953,2954,2955,2956,2957,2958,2959,2960,2961,2962,2963,2964,2965,2966,2967,2969,2970,2971,2972,2973,2974,2975,2976,2977,2978,2979,2980,2981,2982,2983,2984,2985,2986,2987,2988,2989,2990,2991,2992,2993,2994,2995,2996,2997,2998,2999,3000,3001,3002,3003,3004,3005,3006,3007,3008,3009,3010,3011,3012,3013,3014,3015,3016,3017,3018,3021,3022,3023,3024,3025,3026,3027,3028,3029,3030,3031,12496,12497,12502,12503,12504,12505,12530,12536,12537,12542,12545,12552,12639,12640,12641,12644,12645,12646,12649,12652,12653,12654,12655,12656,12657,12658,12661,12662,12680,12682,12684,12699,12702,12705,12728,12730,12731,12733,12734,12735,12736,12737,12739,12741,12742,12743,12745,12746,12747,12748,12749,12750,12753,12754,12774,12775,12779,12781,14388,14422,14438,14585,14591,14600,16353,16373,16378,16380,16382]){
  if(id<0xc00&&active!==undefined&&eventBit(active+0x2025e,id))itemEventFlags.push(id);
  else if(id>=0x3000&&id<0x3400&&ev>=0&&eventBit(ev+8,id-0x3000))itemEventFlags.push(id);
  else if(id>=0x3400&&id<0x4000&&rg>=0&&eventBit(rg+8,id-0x3400))itemEventFlags.push(id);
 }
 for(const id of [20483,20533,20546,20572,20888]){
  if(id>=0x4000&&id<0x41af&&active!==undefined)itemEventVars[id]=u16(active+0x1ff00+2*(id-0x4000));
  else if(id>=0x5000&&id<0x5080&&ev>=0)itemEventVars[id]=u16(ev+8+0x80+2*(id-0x5000));
  else if(id>=0x5100&&id<0x5200&&regional.length===1)itemEventVars[id]=u16(regional[0]+2*(id-0x5100));
 }
 // BB2 extended permanent TMs CT96–119: bitmap starting at item ID 1024.
 const tm=ev>=0?ev+0x188:-1;
 if(match(tm,'TMHM',0x40))for(let id=1024;id<=1047;id++)
  if(eventBit(tm+8,id-1024))extraTmIds.push(id);
 return {trainerWinsUnys,trainerWinsJohto,storyEvents,trainerEventFlags,trainerEventVars,hallCount,trainerReadRevision:'20261211-celestial1',itemEventFlags,itemEventVars,extraTmIds,itemReadRevision:'20261205-items1'};
}

// Experimental Shadow Triad tracking, verified on five BB2 FR 1.09 saves.
// A single save cannot distinguish all three victories. Use consecutive
// observations, five matching record deltas and a prior observation at the event area.
// The destination may be outside Icirrus; stop the active chain after departure.
function readShadowSnapshot(a,v){
 const u16=o=>v.getUint16(o,true);
 const latest=(o,n)=>{
  const copies=[0,0x26000].filter(b=>crc(a,b+o,n)===u16(b+o+n+2));
  if(!copies.length)return null;
  let b=copies[0];
  for(const x of copies.slice(1))if(((u16(x+o+n)-u16(b+o+n))<<16>>16)>0)b=x;
  return b+o;
 };
 const pos=latest(0x19500,0xa8), rec=latest(0x1da00,0x1e0), ev=latest(0x1ff00,0x4e0);
 if(pos===null||rec===null||ev===null)return null;
 // Copy rather than decrypt in place (including when input is a Node Buffer).
 const raw=Uint8Array.from(a.subarray(rec,rec+0x1e0)),d=new DataView(raw.buffer);
 let seed=d.getUint32(0x1dc,true);
 for(let i=4;i<0x1dc;i+=2){
  seed=(Math.imul(seed,0x41c64e6d)+0x6073)>>>0;
  d.setUint16(i,d.getUint16(i,true)^(seed>>>16),true);
 }
 const record=i=>i<68?d.getUint32(4+i*4,true):d.getUint16(4+68*4+(i-68)*2,true);
 return {map:u16(pos+4),x:u16(pos+0x86),z:u16(pos+0x8e),work:u16(ev+0x318),
  flag196:!!(a[ev+0x390]&0x40),records:[3,5,24,83,87].map(record)};
}
const shadowZone=s=>s?.map===113&&s.x>=215&&s.x<=222&&s.z===195;
function advanceShadowTracker(decoded,old){
 const identity=decoded.shadowIdentity;
 // The full in-game trainer ID and name prevent mixing unrelated saves.
 const same=typeof identity==='string'&&old?.identity===identity;
 const bounded=n=>Number.isInteger(n)&&n>=0&&n<=3?n:0;
 let candidates=same?bounded(old.candidates):0;
 // A collected Flocombe item validates all three even on a fresh import.
 if(decoded.storyEvents?.shadowItemCollected===true)candidates=3;
 let chain=same?bounded(old.chain):0;
 const current=decoded.shadowSnapshot,prev=same?old.previous:null;
 const t=decoded.playTime,seconds=t?t.hours*3600+t.minutes*60+t.seconds:null;
 const seq=decoded.sequence;
 const forward=prev&&Number.isInteger(seq)&&Number.isInteger(old.sequence)&&
  ((seq-old.sequence)|0)>=0&&Number.isFinite(seconds)&&Number.isFinite(old.seconds)&&seconds>=old.seconds;
 if(!current||!identity||!forward||current.work===0)chain=0;
 if(current&&forward&&shadowZone(prev)&&current.work===4&&current.flag196&&
    Array.isArray(prev.records)&&prev.records.length===5){
  const d=current.records.map((n,i)=>n-prev.records[i]);
  const n=d[0],pattern=Number.isInteger(n)&&n>=1&&n<=3&&d[1]===n&&d[2]===6*n&&d[3]===6*n&&d[4]===n;
  if(prev.work===0&&!prev.flag196&&pattern){chain=n;candidates=Math.max(candidates,chain);}
  else if(prev.work===4&&prev.flag196&&chain>0&&pattern&&chain+n<=3){chain+=n;candidates=Math.max(candidates,chain);}
  else if(d.some(n=>n!==0))chain=0;
 }else if(current?.work!==0)chain=0;
 // Keep proven progress, but never extend the chain from an unrelated location.
 if(!shadowZone(current))chain=0;
 return {identity:identity||null,previous:current||null,sequence:seq,seconds,chain,candidates};
}
// Gen V inventory block, same CRC/counter selection as EventWork.
// The first two pockets are general and key items; the third holds TMs/HMs.
// Read only positive quantities; do not treat an occupied slot as a pickup flag.
function readItemBag(a,v){
 const u16=o=>v.getUint16(o,true);
 const copies=[0,0x26000].filter(b=>crc(a,b+0x18400,0x9ec)===u16(b+0x18dee));
 let b=copies[0];
 for(const x of copies.slice(1))if(((u16(x+0x18dec)-u16(b+0x18dec))<<16>>16)>0)b=x;
 if(b===undefined)return {itemBagIds:[],tmBagIds:[],itemBagRead:false};
 const pocket=(start,end)=>{
  const ids=new Set();
  for(let o=b+start;o<b+end;o+=4){
   const id=u16(o),qty=u16(o+2);
   if(id>0&&id<1536&&qty>0&&qty<=999)ids.add(id);
  }
  return [...ids];
 };
 return {itemBagIds:pocket(0x18400,0x18a24),tmBagIds:pocket(0x18a24,0x18bd8),itemBagRead:true};
}

function read(input,known){
 const a=input instanceof Uint8Array?input:new Uint8Array(input);
 if(a.length!==RAW&&(a.length!==RAW+122||ascii(a,a.length-16,16)!==FOOTER))
  throw Error('Format non reconnu : utilisez une sauvegarde BB2 (.sav de 1 Mio ou .dsv DeSmuME).');
 const v=new DataView(a.buffer,a.byteOffset,a.byteLength),u16=o=>v.getUint16(o,true),u32=o=>v.getUint32(o,true);
 const slots=[];
 for(const o of [0x80000,0xa0000]){
  // The serialized extension has a variable length, even within version 1.
  // Never compare it with the length of a particular player's save.
  if(ascii(a,o,8)!==MAGIC||u16(o+8)!==1||u16(o+10)!==0x80||u32(o+16)!==4096)continue;
  const length=u32(o+12),header=u16(o+10),slotCapacity=0x20000;
  // Five 4096-bit species bitsets are read below; the rest of the payload
  // is variable. Reject undersized and out-of-slot declarations.
  if(length<5*(4096/8)||length>slotCapacity-header)continue;
  const seen=[],caught=[];
  let invalid=false;
  for(let id=0;id<4096;id++){
   const off=o+0x80+(id>>>3),mask=1<<(id&7);
   const c=!!(a[off]&mask),s=!!((a[off+0x200]|a[off+0x400]|a[off+0x600]|a[off+0x800])&mask);
   if(c&&!s||((s||c)&&!known.has(id))){invalid=true;break;}
   if(s)seen.push(id);if(c)caught.push(id);
  }
  if(!invalid)slots.push({offset:o,length,sequence:u32(o+20),seen,caught});
 }
 if(!slots.length)throw Error('Pokédex étendu absent ou incompatible. Cette version prend en charge BB2 au format B2DEXEXT v1.');
 let slot=slots[0];for(const x of slots.slice(1)){if(((x.sequence-slot.sequence)|0)>0)slot=x;}
 const result={seen:slot.seen,caught:slot.caught,sequence:slot.sequence,slot:slot.offset,trainer:null,trainerId:null,gender:null,money:null,unysBadges:null,unysBadgeMask:null,playTime:null};
 Object.assign(result,readJohto(a,v,slot),readTrainerWins(a,v,slot),readItemBag(a,v));
 // Vanilla player block is read only after its local CRC passes.
 const bases=[0,0x26000].filter(b=>crc(a,b+0x19400,0xb0)===u16(b+0x194b2));
 let b=bases[0];for(const x of bases.slice(1)){if(((u16(x+0x194b0)-u16(b+0x194b0))<<16>>16)>0)b=x;}
 if(b!==undefined){
  const o=b+0x19400;let name='';
  for(let i=4;i<20;i+=2){const n=u16(o+i);if(n===0||n===65535)break;name+=String.fromCharCode(n);}
  if(name&&!/[\u0000-\u001f\u007f\ufffd]/.test(name))result.trainer=name;
  result.trainerId=u16(o+0x14);
  result.shadowIdentity=result.trainer?JSON.stringify([result.trainer,u32(o+0x14),a[o+0x21]]):null;
  if(a[o+0x21]<=1)result.gender=a[o+0x21];
  if(a[o+0x26]<60&&a[o+0x27]<60)result.playTime={hours:u16(o+0x24),minutes:a[o+0x26],seconds:a[o+0x27]};
  if(crc(a,b+0x21100,0xf0)===u16(b+0x211f2)){
   result.unysBadgeMask=a[b+0x21104];
   result.unysBadges=pop(result.unysBadgeMask);
   const money=u32(b+0x21100);if(money<=9999999)result.money=money;
  }
 }
 result.shadowSnapshot=result.shadowIdentity?readShadowSnapshot(a,v):null;
 // Mandatory story prerequisites, not optional extra ROM-hack battles.
 if(result.storyEvents){
  const badge=i=>Number.isInteger(result.unysBadgeMask)&&!!(result.unysBadgeMask&(1<<i));
  const league=result.storyEvents.firstLeague;
  Object.assign(result.storyEvents,{
   sewers:badge(2)||league,
   driftveilFrigate:badge(5)||league,
   lacunos:badge(6)||league,
   opelucid:badge(7)||league
  });
 }
 if(b!==undefined)Object.assign(result,readForms(a,v,b,known));
 else Object.assign(result,{present:[],shinyForms:null,shinySpecies:null,partyMons:[],boxMons:[],boxesRead:0,partyRead:false,unrecognized:0});
 return result;
}
root.BB2SaveReader={read,advanceShadowTracker,version:'20261211-celestial1'};
})(typeof window==='undefined'?globalThis:window);

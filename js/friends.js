// Friends, the devices' side (synchome/friends.go is the server's). Needs sync.js. Everything a friend may see is
// copied, locked again, into a share that only that friend can open; they can read it and never change it.
//
//   const f=Friends({sync,net,peek,changed})
//     peek(path,rev)   the bytes of one of the person's own things if this device has that very version, or null (may be left out)
//     changed          called when the list, or somebody's request, is different
//   await f.start()          makes or fetches the person's key; f.code is their friend code. Throws .why='old' when the server is too old
//   await f.look()           fetches requests and answers; call it now and then
//   f.list()                 [{code,name,state:'asked'|'friend',sees:{'neptune/<id>':1},here}]  here: is their side still there?
//   f.requests()             [{code,name}]: people who ask
//   f.name, await f.rename(name)     what friends see
//   await f.add(code), f.accept(code), f.decline(code), f.remove(code)
//   await f.show(code,book,on)       lets one friend see one book: 'neptune/<id>', 'tempest/<id>', 'plutonia/<id>',
//                                  'pallas/<id>', 'profile/me', 'log/<app>' or 'drop/<their code>' (files sent to them)
//   await f.mirror()         brings the shares up to date with the person's own things. Several devices may do it at once
//   await f.open(code)       the friend's share, as Sync.open() gives it: changes() and get() with the paths the friend's apps use
//
// What never goes along: Neptune's notes, cards, people, places, ideas and scrap paper; what's marked private in Plutonia.
const Friends=({sync,net,peek=async()=>null,changed=()=>{}})=>{
  const C=crypto.subtle,te=new TextEncoder,td=new TextDecoder,oops=(why,m)=>Object.assign(Error(m||why),{why}),{b64,un64,lock,unlock}=Sync,F=sync.friends;
  const B32='ABCDEFGHIJKLMNOPQRSTUVWXYZ234567',P={name:'ECDH',namedCurve:'P-256'};
  let key=null,pub=null,code='',data={v:1,name:'',friends:{}},rev=0,asks=new Map(),here=new Set(),busy=null;
  const codeOf=async raw=>{const h=new Uint8Array(await C.digest('SHA-256',new Uint8Array([...te.encode('solless friend\n'),...raw])));let s='',n=0,b=0;for(const x of h){n=n<<8|x;b+=8;while(b>=5&&s.length<12){b-=5;s+=B32[n>>b&31]}n&=255}return s.replace(/(.{4})(?=.)/g,'$1-')};
  const tidyCode=c=>{const s=String(c).toUpperCase().replace(/[^A-Z2-7]/g,'');return s.length===12?s.replace(/(.{4})(?=.)/g,'$1-'):''};
  const secret=()=>b64(crypto.getRandomValues(new Uint8Array(32))),J=o=>te.encode(JSON.stringify(o)),un=b=>JSON.parse(td.decode(b));
  // one key for the two of us, the same from either side
  const between=async theirs=>{const raw=await C.deriveBits({name:'ECDH',public:await C.importKey('raw',theirs,P,false,[])},key,256);return C.deriveKey({name:'HKDF',hash:'SHA-256',salt:new Uint8Array(32),info:te.encode('solless letter 1')},await C.importKey('raw',raw,'HKDF',false,['deriveKey']),{name:'AES-GCM',length:256},false,['encrypt','decrypt'])};
  const load=async()=>{const g=await sync.get('friends/list');if(g){data=un(g.bytes);rev=g.rev}else rev=0};
  // every change is made to the newest list, also when another device was just faster
  async function edit(f){for(let i=0;i<8;i++){const next=structuredClone(data);f(next);const r=await sync.put('friends/list',J(next),rev);if(r.ok){data=next;rev=r.rev;changed();return}if(r.bytes){data=un(r.bytes);rev=r.rev}else rev=0}throw oops('server','The list kept changing.')}
  async function start(){
    if(!await F.state())throw oops('old');
    let g=await sync.get('friends/key');
    if(!g){const k=await C.generateKey(P,true,['deriveBits']),r=await sync.put('friends/key',J({jwk:await C.exportKey('jwk',k.privateKey)}),0);g=r.ok?await sync.get('friends/key'):r}
    const j=un(g.bytes).jwk;key=await C.importKey('jwk',j,P,false,['deriveBits']);const {d,key_ops,...open}=j;pub=new Uint8Array(await C.exportKey('raw',await C.importKey('jwk',{...open,key_ops:[]},P,true,[])));
    code=await F.me(pub);await load();
    // a server that was put back from a backup has forgotten letters and shares
    for(const [c,f] of Object.entries(data.friends))await write(c,f);
    await look()}
  async function write(c,f){await F.share(f.secret);return F.send(c,await lock(await between(un64(f.pub)),J({name:data.name,read:await Sync.readOf(f.secret)}),code+'>'+c))}
  async function look(){
    const s=await F.state();await load();const found=new Map(),news=new Map();here=new Set();
    for(const m of s.mail)try{const p=un64(m.pub);if(await codeOf(p)!==m.from)continue;const l=un(await unlock(await between(p),un64(m.box),m.from+'>'+code)),f=data.friends[m.from],name=String(l.name||'').slice(0,60);if(typeof l.read!=='string')continue;
      here.add(m.from);if(!f)found.set(m.from,{code:m.from,name,pub:m.pub,read:l.read});else if(f.state!=='friend'||f.name!==name||f.read!==l.read)news.set(m.from,{name,read:l.read})}catch(e){console.warn('friends: a letter that can’t be read')}
    asks=found;if(news.size)await edit(d=>{for(const [c,n] of news)if(d.friends[c])Object.assign(d.friends[c],n,{state:'friend'})});else changed()}
  async function add(c){
    c=tidyCode(c);if(!c)throw oops('code');if(c===code)throw oops('self');if(asks.has(c))return accept(c);if(data.friends[c])throw oops('known');
    const p=await F.who(c);if(!p)throw oops('nobody');if(await codeOf(p)!==c)throw oops('nobody','The server gave a key that doesn’t belong to that code.');
    const f={name:'',pub:b64(p),state:'asked',secret:secret(),sees:{},at:Date.now()};await edit(d=>{d.friends[c]=f});await write(c,f)}
  async function accept(c){const a=asks.get(c);if(!a)throw oops('nobody');const f={name:a.name,pub:a.pub,read:a.read,state:'friend',secret:secret(),sees:{},at:Date.now()};await edit(d=>{d.friends[c]=f});asks.delete(c);await write(c,f);changed()}
  async function decline(c){asks.delete(c);await F.drop(c);changed()}
  async function remove(c){const f=data.friends[c];if(!f)return;await F.unshare(f.secret);await F.withdraw(c);await F.drop(c);here.delete(c);await edit(d=>{delete d.friends[c]})}
  async function show(c,book,on){await edit(d=>{const f=d.friends[c];if(f){if(on)f.sees[book]=1;else delete f.sees[book]}});await mirror()}
  async function rename(name){await edit(d=>{d.name=name.slice(0,60)});for(const [c,f] of Object.entries(data.friends))await write(c,f)}

  // ---- what a friend gets to see of a book: path -> {tag, make(bytes)}. The tag says which version it was made from
  const seen=new Map(),read=async(p,rev)=>{const h=seen.get(p);if(h?.rev===rev)return h.v;const b=await peek(p,rev)||(await sync.get(p))?.bytes;const v=b?un(b):null;seen.set(p,{rev,v});return v};
  const pool=async(list,f,n=6)=>{const l=[...list];let bad;await Promise.all(Array.from({length:n},async()=>{while(l.length&&!bad)try{await f(l.shift())}catch(e){bad||=e}}));if(bad)throw bad};
  const RULES={
    async neptune(at,own){const w=new Map(),r=own.get(at+'/n'),n=r&&await read(at+'/n',r);if(!n||n.gone)return w;const scenes=new Set((n.chapters||[]).flatMap(c=>c.scenes));
      w.set(at+'/n',{tag:r,make:async()=>J({id:n.id,title:n.title,chapters:(n.chapters||[]).map(c=>({id:c.id,name:c.name,scenes:c.scenes}))})});
      for(const s of scenes){const p=at+'/s-'+s,v=own.get(p);if(v)w.set(p,{tag:v,make:async b=>{const o=un(b);return J({name:o.name,text:o.text})}})}return w},
    async tempest(at,own){const w=new Map(),r=own.get(at+'/book'),b=r&&await read(at+'/book',r);if(!b||b.gone)return w;
      for(const [p,v] of own)if(p.startsWith(at+'/')&&/^\/(book$|page\/|files\/|pics\/)/.test(p.slice(at.length)))w.set(p,{tag:v,make:async b=>b});return w},
    async plutonia(at,own){const w=new Map(),r=own.get(at+'/b'),b=r&&await read(at+'/b',r);if(!b||b.gone)return w;const items=[],away=b.hidden||[],hid=f=>away.some(h=>f===h||f.startsWith(h+'/'));
      await pool([...own].filter(([p])=>p.startsWith(at+'/p-')),async([p,v])=>{const i=await read(p,v);if(i&&!i.gone&&!i.private&&!hid(i.folder||''))items.push([p,v,i])});
      // pictures go along only when a page that's shown has them on it
      const text=items.filter(x=>x[2].kind==='page').map(x=>x[2].text+'\n'+(x[2].cover||'')).join('\n').toLowerCase(),used=i=>text.includes(i.title.toLowerCase())||text.includes(i.file);
      w.set(at+'/b',{tag:r+'.'+items.length,make:async()=>{const {hidden,...o}=b;return J({...o,folders:(o.folders||[]).filter(f=>!hid(f))})}});
      for(const [p,v,i] of items){const pic=i.kind==='picture';if(pic&&!used(i)&&i.file!==b.cover)continue;w.set(p,{tag:v,make:async()=>{const {from,seed,private:_,...o}=i;return J(o)}});
        if(i.file){const f=pic&&own.has(at+'/v-'+i.file)?at+'/v-'+i.file:at+'/f-'+i.file;if(own.has(f))w.set(f,{tag:'x',make:async b=>b})}}return w}};
  // made for friends by the app itself, so there's nothing to leave out: a profile, notes made by speaking, a help log, files that were sent
  for(const k of ['profile','pallas','log','drop'])RULES[k]=async(at,own)=>new Map([...own].filter(([p])=>p.startsWith(at+'/')).map(([p,v])=>[p,{tag:v,make:async b=>b}]));
  async function mirror(){
    if(busy){await busy.catch(()=>{})}
    return busy=(async()=>{
      const to=Object.values(data.friends).filter(f=>f.state==='friend');if(!to.length)return;
      const own=new Map((await sync.changes(0)).items.filter(i=>!i.gone).map(i=>[i.path,i.rev])),books=new Map;
      for(const p of [...seen.keys()])if(!own.has(p))seen.delete(p);
      for(const f of to){
        const s=await Sync.open({address:sync.address,net,share:{owner:f.secret}}),have=new Map((await s.changes(0)).items.filter(i=>!i.gone).map(i=>[i.path,i])),want=new Map;
        for(const at of Object.keys(f.sees)){const rule=RULES[at.split('/')[0]];if(!rule||!/^[a-z]+\/[A-Za-z0-9-]{1,40}$/.test(at))continue;if(!books.has(at))books.set(at,await rule(at,own));for(const [p,x] of books.get(at))want.set(p,x)}
        // first what they may no longer see
        await pool([...have].filter(([p])=>!want.has(p)),([p,i])=>s.remove(p,i.rev));
        const todo=[...want].filter(([p,x])=>have.get(p)?.tag!==x.tag);
        const send=async([p,x])=>{const h=await peek(p,own.get(p))||(await sync.get(p))?.bytes;if(!h)return;const out=await x.make(h),r=await s.put(p,out,have.get(p)?.rev||0,x.tag);if(!r.ok&&r.rev)await s.put(p,out,r.rev,x.tag)};
        const big=([p])=>/\/(f-|v-|files\/|pics\/)/.test(p);
        await pool(todo.filter(t=>!big(t)),send);await pool(todo.filter(big),send,2)}
    })().finally(()=>busy=null)}
  const open=c=>{const f=data.friends[c];if(!f?.read)throw oops('nobody');return Sync.open({address:sync.address,net,share:{read:f.read}})};
  return{start,look,add,accept,decline,remove,show,rename,mirror,open,tidyCode,get code(){return code},get name(){return data.name},requests:()=>[...asks.values()].map(({code,name})=>({code,name})),
    list:()=>Object.entries(data.friends).map(([code,f])=>({code,name:f.name,state:f.state,sees:{...f.sees},here:here.has(code)})).sort((a,b)=>a.name.localeCompare(b.name))};
};

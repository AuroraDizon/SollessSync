// node library.js path/to/solless-sync : the library, through the real server and sync.js
const fs=require('fs'),os=require('os'),path=require('path'),crypto=require('crypto'),{spawn}=require('child_process');let bad=0;
const Sync=new Function(fs.readFileSync(__dirname+'/words.js')+''+fs.readFileSync(__dirname+'/sync.js')+';return Sync')();
const is=(n,a,b)=>{const g=JSON.stringify(a)===JSON.stringify(b);if(!g)bad++;console.log(g?'ok  ':'FAIL',n,g?'':JSON.stringify(a)+' wanted '+JSON.stringify(b))};
const seen=[],net=async q=>{const r=await fetch(q.url,{method:q.method,headers:q.headers,body:q.body}),b=Buffer.from(await r.arrayBuffer());seen.push(q.url+b.toString('latin1'));return{status:r.status,headers:Object.fromEntries(r.headers),bytes:new Uint8Array(b)}};
const d=fs.mkdtempSync(path.join(os.tmpdir(),'slib-')),L=d+'/lib',A='127.0.0.1:47996';fs.mkdirSync(L+'/Boox/.hid',{recursive:true});const big=crypto.randomBytes(9e6);fs.writeFileSync(L+'/Boox/Tides é & #1.pdf',big);fs.writeFileSync(L+'/copy.PDF',big);fs.writeFileSync(L+'/secret-name.pdf','secret-words');fs.writeFileSync(L+'/x.docx','x');fs.writeFileSync(L+'/Boox/.hid/y.pdf','y');
const p=spawn(process.argv[2],['-data',d+'/data','-listen',A,'-library',L]);
const wait=ms=>new Promise(r=>setTimeout(r,ms));
(async()=>{await new Promise(r=>p.stdout.once('data',r));const code=fs.readFileSync(d+'/data/server-code.txt')+'',o={address:A,net},a=await Sync.open({...o,words:Sync.newWords()}),b=await Sync.open({...o,words:Sync.newWords()});await a.start(code);await b.start(code);
let l;for(let i=0;i<40;i++){l=await a.library();if(l.ready)break;await wait(300)}is('files',[l.files.map(f=>f.p),l.other,l.ready],[['Boox/Tides é & #1.pdf','copy.PDF','secret-name.pdf'],1,true]);
const[x,y,z]=l.files;is('same contents, same sum',[x.h===y.h,x.h!==z.h,x.h],[true,true,crypto.createHash('sha256').update(big).digest('hex').slice(0,32)]);
is('a piece',Buffer.from(await a.piece(x,5e6,3e6)).equals(big.subarray(5e6,8e6)),true);is('the end',Buffer.from(await a.piece(x,9e6-10,10)).equals(big.subarray(-10)),true);
const no=async f=>{try{return await f()}catch(e){return e.message}};is('past the end',await no(()=>a.piece(x,9e6-5,10)),'no such piece');is('too much',await no(()=>a.piece(x,0,5e6)),'no such piece');is('unknown',await a.piece({i:'../../key',v:'1'},0,1).catch(e=>e.message),'Nothing here.'.length?await no(()=>a.piece({i:'../../key',v:'1'},0,1)):'');
await a.piece(z,0,12);is('nothing readable on the wire',['secret-name','secret-words'].filter(w=>seen.join('').includes(w)),[]);
is('not for other words',await no(()=>b.library()),'not your library');is('nor a piece',await no(()=>b.piece(x,0,5)),'not your library');
fs.writeFileSync(L+'/secret-name.pdf','changed!');is('changed meanwhile',await a.piece(z,0,5),null);fs.rmSync(L+'/copy.PDF');is('gone',await a.piece(y,0,5),null);

const ls=()=>fs.readdirSync(L,{recursive:true}).map(f=>f.replace(/\\/g,'/')).sort(),pdf=t=>new Blob(['%PDF-1.4 '+t]),before=fs.readFileSync(L+'/secret-name.pdf')+'';is('says it can add',(await a.library()).add,true);
is('added',await a.add(pdf('one'),{name:'../../Ev:il*.pdf',folder:'../Flexcil'}),{had:false,p:'Added from my devices/Flexcil/Ev il.pdf'});is('the same name, another file',(await a.add(pdf('two'),{name:'Ev il.pdf',folder:'Flexcil'})).p,'Added from my devices/Flexcil/Ev il (2).pdf');is('neither was replaced',fs.readFileSync(L+'/Added from my devices/Flexcil/Ev il.pdf')+'','%PDF-1.4 one');
const huge=Buffer.concat([Buffer.from('%PDF-1.7\n'),crypto.randomBytes(9.5e6)]);let told=0;const h1=await a.add(new Blob([huge]),{name:'Huge.pdf'},x=>told=x);is('a large one, in pieces',[fs.readFileSync(L+'/'+h1.p).equals(huge),told],[true,1]);for(let i=0;i<20&&!(await a.library()).ready;i++)await wait(300);await wait(5200);for(let i=0;i<20&&!(await a.library()).ready;i++)await wait(300);is('known already',await a.add(new Blob([huge]),{name:'Other.pdf'}),{had:true,p:h1.p});
is('not a program',await no(()=>a.add(new Blob(['MZ..']),{name:'x.pdf'})).then(m=>/isn't a PDF/.test(m)),true);is('not by others',await no(()=>b.add(pdf('x'),{name:'x.pdf'})),'not your library');is('nothing else changed, nothing left over',[fs.readFileSync(L+'/secret-name.pdf')+''===before,ls().filter(f=>/solless/.test(f)),fs.readdirSync(d+'/data/adding')],[true,[],[]]);
fs.renameSync(L,L+'-away');await wait(5200);is('disk away',await no(()=>a.library()),'library away');
const k=await a.backup();is('backup told',[k.at>Date.now()-6e4,k.bad,k.apart],[true,false,false]);
p.kill();await wait(300);fs.rmSync(d,{recursive:true,force:true});console.log(bad?bad+' failed':'all passed');process.exit(bad?1:0)})().catch(e=>{console.log('FAIL',e);p.kill();process.exit(1)});

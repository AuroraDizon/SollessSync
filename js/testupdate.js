// A real update from the home server on Windows, a broken one, and one that isn't signed:
//   node testupdate.js solless-sync publish KEY tempest|neptune OLD.exe NEW.exe NEWVERSION
const {chromium}=require('playwright'),fs=require('fs'),path=require('path'),os=require('os'),{spawn,spawnSync,execFileSync}=require('child_process');const [,,srv,pub,key,app,oldExe,newExe,version]=process.argv;let bad=0,last;
const is=(n,a,b=true)=>{const g=JSON.stringify(a)===JSON.stringify(b);if(!g)bad++;console.log(g?'ok  ':'FAIL',n,g?'':JSON.stringify(a)+' wanted '+JSON.stringify(b))},wait=ms=>new Promise(r=>setTimeout(r,ms));
const until=async(n,f,ms=25000)=>{const t=Date.now();let v;while(Date.now()-t<ms){try{v=await f()}catch{v=0}if(v){console.log('ok  ',n);return v}await wait(150)}bad++;console.log('FAIL',n)};
const next=version.replace(/\d+$/,n=>+n+1),O=fs.mkdtempSync(path.join(os.tmpdir(),'upd-')),PORT=app==='tempest'?47987:47988,at='http://127.0.0.1:'+PORT,exe=O+'/app/'+app+'.exe',tempest=app==='tempest';fs.mkdirSync(O+'/app');fs.copyFileSync(oldExe,exe);
const publish=(v,f)=>spawnSync(pub,['-key',key,'-app',app,'-version',v,'-to','127.0.0.1:'+PORT,'-exe',f],{encoding:'utf8'});
const mine=()=>execFileSync('powershell',['-NoProfile','-Command',`Get-Process | Where-Object { $_.Path -and $_.Path.StartsWith('${path.resolve(O)}') } | ForEach-Object { $_.Id }`],{encoding:'utf8'}).split(/\s+/).filter(Boolean); // only what this test started
(async()=>{const s=spawn(srv,['-data',O+'/srv','-listen','127.0.0.1:'+PORT]);await wait(900);const code=fs.readFileSync(O+'/srv/server-code.txt','utf8').trim(),b=await chromium.launch();
try{
 is('nothing there yet',await(await fetch(at+'/v1/apps')).json(),{apps:{}});
 is('not signed: refused',(await fetch(`${at}/v1/apps/${app}/windows.exe`,{method:'PUT',body:'x',headers:{'X-List':btoa(JSON.stringify({app,version:'99.0.0',files:{'windows.exe':'0'.repeat(64)}})),'X-Sig':btoa('x'.repeat(64))}})).status,403);
 const p1=publish(version,newExe);is('published',p1.status,0);if(p1.status)console.log(p1.stderr);is('an older one is refused',publish('1.0.0',newExe).status,1);
 const args=tempest?['-data',O+'/d','-copies',O+'/docs','-no-window']:['-data',O+'/d','-documents',O+'/docs','-no-window'],k=spawn(exe,args),url=await new Promise(r=>k.stdout.once('data',x=>r((''+x).trim())));
 const p=await(await b.newContext({viewport:{width:1100,height:900}})).newPage();p.setDefaultTimeout(8000);p.on('pageerror',e=>{bad++;console.log('FAIL error',e.message)});p.on('console',m=>/update/.test(m.text())&&console.log('     ',m.text()));await p.goto(url);await p.waitForSelector('body[data-ready]');
 const now=()=>p.evaluate(async()=>(await fetch('/_update')).json()),offered=()=>p.isVisible('#toast button:text("Update")');
 // it syncs with the server, and something is being written
 if(tempest){await p.click('#sync');await p.click('.list button:text("First device")');await p.fill('#saddr','127.0.0.1:'+PORT);await p.fill('#scode',code);await p.click('#ask .fill');await p.waitForSelector('.secret');await p.click('#ask .fill')}
 else{await p.click('[data-hi=sync]');await p.click('[data-sync=first]');await p.fill('#saddr','127.0.0.1:'+PORT);await p.fill('#scode',code);await p.click('[data-sync=start]')}
 await until('the new version is offered by itself',offered);is('and checked and waiting',(await now()).ready,version);
 if(tempest){await p.click('#fresh');await p.fill('#newname','Kept');await p.click('#ask .fill');await p.waitForTimeout(300);await p.click('#t-pen');await p.mouse.move(400,300);await p.mouse.down();await p.mouse.move(600,340,{steps:8});await p.mouse.up();await p.click('#toast button:text("Update")')}
 else{await p.click('#page');await p.keyboard.type('Written just before the update.');await p.click('#toast button:text("Update")')}
 await until('the new one runs in its place',async()=>(last=await now()).now===version);console.log('     ',JSON.stringify(last));await until('and the page is the new one',async()=>await p.evaluate(()=>document.body.dataset.ready!==undefined)&&await p.evaluate(v=>(typeof VERSION==='undefined'||VERSION===v),version));await until('the old program has stopped',()=>k.exitCode!==null);
 await wait(1200);if(tempest){is('the notebook is open again',await p.inputValue('#name'),'Kept');const n=fs.readdirSync(O+'/d/notebooks').map(x=>O+'/d/notebooks/'+x+'/pages/').flatMap(x=>fs.readdirSync(x).map(y=>JSON.parse(fs.readFileSync(x+y)).length));is('with its last stroke',Math.max(...n),1)}
 else is('with the last words',(await p.textContent('#page')).includes('just before the update'));
 await until('nothing left lying about',()=>fs.readdirSync(O+'/app').join()===app+'.exe');
 // one that can't start: the old one comes back
 fs.writeFileSync(O+'/broken.exe',Buffer.concat([fs.readFileSync(newExe).subarray(0,4000),Buffer.alloc(5000)]));is('a broken one, signed all the same',publish(next,O+'/broken.exe').status,0);
 await p.evaluate(a=>fetch('/_update?do=look&at='+encodeURIComponent(a),{method:'POST'}).then(r=>r.json()),at);is('is offered',(await now()).ready,next);await p.evaluate(()=>fetch('/_update?do=now',{method:'POST'}).then(r=>r.status));await until('it didn’t start: the one before goes on',async()=>{const s=await now();last=s;return s.now===version&&/put back/.test(s.error||'')});
 await p.evaluate(a=>fetch('/_update?do=look&at='+encodeURIComponent(a),{method:'POST'}).then(r=>r.json()),at);is('and it isn’t offered again',(await now()).ready??null,null);is('still works',await p.evaluate(async()=>(await fetch('/_data/settings.json')).ok));
}catch(e){bad++;console.log('FAIL',e.message.slice(0,500));for(const c of b.contexts())for(const q of c.pages())await q.screenshot({path:app+'-stuck.png'}).catch(()=>{})}
await b.close();s.kill();for(const id of mine())try{process.kill(+id)}catch{}
console.log(bad?bad+' failed':'all passed');process.exit(bad?1:0)})();

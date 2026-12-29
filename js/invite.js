// One message that connects two people, for every app that uses Gravity. It holds the secret of a share
// (synchome/friends.go) and the addresses of the server it is on. Whoever has it can read and change what is
// in that share, and nothing else on the server; they need no server code and no secret words.
//
//   Invite.write({id,secret,at:[addresses],name})   text that can be pasted anywhere; secret as Sync has it, name: who invites
//   Invite.read(text)                               the same back from a message, also one that a chat broke into lines; or null
//   await Sync.open({address,net,share:{owner:secret}})   then opens it, for both people alike
//
// The one who invites first does: await own.friends.share(secret), with own opened by their own words. In it:
//   who/<person>    the tag is {"name"}; here/<person>  the tag is {"on","n","s","i","at"}: the novel, scene and paragraph they're in
//   neptune/...     what the two write together (Neptune's together.js). Another app keeps to paths that begin with its own name
const Invite=(()=>{
  const MARK='solless-invite.',b64u=b=>Sync.b64(b).replace(/\+/g,'-').replace(/\//g,'_').replace(/=+$/,''),un=s=>Sync.un64(s.replace(/-/g,'+').replace(/_/g,'/'));
  return{
    write:({id,secret,at,name})=>MARK+b64u(new TextEncoder().encode(JSON.stringify({v:1,i:id,s:b64u(Sync.un64(secret)),a:at,n:name}))),
    read(text){const m=/solless-invite\.([\w-]{20,4000})/.exec(String(text).replace(/\s+/g,''));if(!m)return null;
      try{const o=JSON.parse(new TextDecoder().decode(un(m[1]))),s=un(o.s);if(o.v!==1||!/^[A-Za-z0-9-]{1,36}$/.test(o.i)||s.length!==32||!Array.isArray(o.a)||!o.a.length)return null;return{id:o.i,secret:Sync.b64(s),at:o.a.slice(0,12).map(x=>String(x).slice(0,200)),name:String(o.n??'').slice(0,40)}}catch{return null}}};
})();

// Generoi kotivalikkokuvakkeet (icon-512.png, icon-192.png, apple-touch-icon.png) pelin kansioon.
// Käyttö: node tools/icon.js   (vaatii Playwrightin ja Chromiumin)
const {chromium}=require('playwright');
(async()=>{const b=await chromium.launch();const p=await b.newPage();
for(const sz of[512,192,180]){
 const data=await p.evaluate((sz)=>{const c=document.createElement('canvas');c.width=c.height=sz;const g=c.getContext('2d');
  const gr=g.createRadialGradient(sz/2,sz*.45,sz*.05,sz/2,sz/2,sz*.72);gr.addColorStop(0,'#5a0a08');gr.addColorStop(1,'#0a0406');g.fillStyle=gr;g.fillRect(0,0,sz,sz);
  const M=['....HHHHHHHH....','...HHHHHHHHHH...','..HSSSSSSSSSSH..','..SSSSSSSSSSSS..','..SSSSSSSSSSSS..','..BBBBBBBBBBBB..','..SEESSSSSSEES..','..SEESSSSSSEES..','..SSSSSDDSSSSS..','..SSSSSDDSSSSS..','...SMMMMMMMMS...','...SMTMTMTMMS...','....SSSSSSSS....','.....SSSSSS.....'];
  const C={H:'#2e3226',S:'#7f9a68',B:'#e01a1a',E:'#ff2a1a',D:'#4a5a3a',M:'#300404',T:'#e8e0c8'};
  const u=sz/20,ox=sz/2-8*u,oy=sz*.17;g.imageSmoothingEnabled=false;
  M.forEach((r,y)=>[...r].forEach((ch,x)=>{if(ch==='.')return;g.fillStyle=C[ch];g.fillRect(ox+x*u,oy+y*u,u+.5,u+.5);}));
  g.globalCompositeOperation='lighter';for(const ex of[3.5,12.5]){const gx=ox+ex*u,gy=oy+7*u,rg=g.createRadialGradient(gx,gy,0,gx,gy,u*3);rg.addColorStop(0,'rgba(255,60,30,.9)');rg.addColorStop(1,'rgba(255,0,0,0)');g.fillStyle=rg;g.fillRect(gx-u*3,gy-u*3,u*6,u*6);}
  g.globalCompositeOperation='source-over';g.fillStyle='#8a0008';for(const[x,l]of[[4,3],[7,5],[11,2],[13,4]])g.fillRect(ox+x*u,oy+14*u,u*.8,l*u);
  return c.toDataURL('image/png');},sz);
 require('fs').writeFileSync(require('path').resolve(__dirname,'..')+'/'+(sz===180?'apple-touch-icon.png':'icon-'+sz+'.png'),Buffer.from(data.split(',')[1],'base64'));}
await b.close();})();

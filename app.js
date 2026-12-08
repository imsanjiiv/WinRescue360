'use strict';
const tools = [
['My PC is slow or freezing','Performance','Check CPU, RAM, storage and startup apps; clean old temporary files with consent.',['Check CPU and memory','Review storage and startup apps','Offer safe temporary-file cleanup']],
['Internet or Wi-Fi not working','Internet & Wi-Fi','Refresh DNS cache and check DNS and HTTPS connectivity to Microsoft.',['Check network connectivity','Refresh DNS cache','Review connection results']],
['Printer is not working','Printer repair','Review printer configuration and queue; start or restart the print spooler with consent.',['Inspect installed printers','Check print spooler','Suggest a test page']],
['Cannot cast screen to TV','Wireless display','Check Wi-Fi drivers and wireless display compatibility.',['Check wireless display support','Review driver information','Suggest Win + K and TV mirroring']],
['Windows keeps crashing','Windows repair','Attempt a verified recovery checkpoint, then run DISM, SFC and an online disk scan.',['Verify recovery checkpoint','Repair Windows components','Scan system files and disk']],
['Check my PC','PC health check','Read-only diagnostics for system, network, printers, displays, disk and recent crashes.',['Collect system diagnostics','Check connected devices','Review recent errors']],
['Restart Wi-Fi','Wi-Fi recovery','Restart the wireless service with permission. This can disconnect active connections.',['Request confirmation','Restart wireless service','Reconnect to Wi-Fi']],
['Scan for viruses','Virus scan','Request a Microsoft Defender quick scan and review Windows Security findings.',['Check Defender availability','Request quick scan','Review Windows Security findings']],
['Create restore point','System recovery','Check recovery prerequisites, request enabling System Protection with consent and verify a new checkpoint.',['Check recovery prerequisites','Request System Protection if needed','Verify restore point']]];
const list=document.querySelector('#feature-list'), opts=document.querySelector('#demo-options');
function make(tag,txt,cls){const el=document.createElement(tag);if(txt)el.textContent=txt;if(cls)el.className=cls;return el;}
function picture(i){const img=make('img');img.src='assets/'+i+'.png';img.alt='';img.width=42;img.height=42;return img;}
function select(i){document.querySelectorAll('.demo-btn').forEach((b,j)=>b.setAttribute('aria-pressed',String(i===j)));document.querySelector('#demo-title').textContent=tools[i][0];document.querySelector('#demo-text').textContent=tools[i][2];const steps=document.querySelector('#demo-steps');steps.replaceChildren(...tools[i][3].map(t=>{const row=make('div');row.append(make('span','○'),document.createTextNode(t));return row;}));}
tools.forEach((t,i)=>{const card=make('article',null,'feature');card.append(picture(i),make('h3',t[1]),make('p',t[2]));list.append(card);const button=make('button',null,'demo-btn');button.type='button';button.append(picture(i),make('span',t[1]));button.addEventListener('click',()=>select(i));opts.append(button);});select(0);
document.querySelector('#copy').addEventListener('click',async()=>{const status=document.querySelector('#copy-status');try{await navigator.clipboard.writeText(document.querySelector('#digest').textContent);status.textContent='Checksum copied.';}catch{status.textContent='Select and copy the checksum above manually.';}});

// Light is the default. Remember explicit user selection when storage is available.
const themeToggle = document.querySelector('#theme-toggle');
function syncTheme(){
  const dark = document.documentElement.dataset.theme === 'dark';
  themeToggle.setAttribute('aria-pressed', String(dark));
  themeToggle.setAttribute('aria-label', dark ? 'Switch to light mode' : 'Switch to dark mode');
  themeToggle.title = dark ? 'Switch to light mode' : 'Switch to dark mode';
  document.querySelector('#theme-label').textContent = dark ? 'Light mode' : 'Dark mode';
  document.querySelector('meta[name="theme-color"]').content = dark ? '#0b1221' : '#ffffff';
}
themeToggle.addEventListener('click',()=>{
  const next = document.documentElement.dataset.theme === 'dark' ? 'light' : 'dark';
  document.documentElement.dataset.theme = next;
  try { localStorage.setItem('winrescue360-theme',next); } catch(e) { /* Theme still works for this page. */ }
  syncTheme();
});
syncTheme();

// Discover newer published previews or stable builds (the latest endpoint ignores previews).
// Keep the verified pinned release when offline, rate-limited, or assets are incomplete.
async function refreshRelease(){
 try {
  const response=await fetch('https://api.github.com/repos/imsanjiiv/WinRescue360/releases?per_page=10',{headers:{Accept:'application/vnd.github+json'}});
  if(!response.ok)return;
  const releases=await response.json();if(!Array.isArray(releases))return;
  for(const release of releases){
   if(release.draft||!Array.isArray(release.assets))continue;
   const exe=release.assets.find(a=>/^WinRescue360(?:-v[\w.-]+)?\.exe$/i.test(a.name)&&a.state==='uploaded');
   if(!exe||!/^sha256:[a-f0-9]{64}$/i.test(exe.digest||''))continue;
   const prefix='https://github.com/imsanjiiv/WinRescue360/releases/download/';
   if(!exe.browser_download_url.startsWith(prefix))continue;
   document.querySelectorAll('[data-release-download]').forEach(a=>a.href=exe.browser_download_url);
   document.querySelector('[data-release-version]').textContent=release.tag_name+(release.prerelease?' Public Preview':'');
   document.querySelector('[data-release-size]').textContent=(exe.size/1e6).toFixed(2)+' MB';
   document.querySelector('#digest').textContent=exe.digest.slice(7);
   const checksum=release.assets.find(a=>/sha256.*\.txt$/i.test(a.name)&&a.browser_download_url.startsWith(prefix));
   const link=document.querySelector('#checksum-file');if(checksum)link.href=checksum.browser_download_url;else{link.href='https://github.com/imsanjiiv/WinRescue360/releases';link.textContent='Release assets ↗';}
   return;
  }
 }catch{/* keep pinned release */}
}
refreshRelease();

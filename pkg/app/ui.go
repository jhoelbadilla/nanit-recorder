package app

const loginHTML = `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Sign in · Nanit Archive</title><link rel="stylesheet" href="/assets/app.css"></head><body class="auth-page"><main class="login-card"><div class="brand-mark">N</div><p class="eyebrow">NANIT ARCHIVE</p><h1>Welcome back</h1><p class="muted">Sign in to view your live feed and recordings.</p><form method="post" action="/login"><label>Username<input name="username" autocomplete="username" required autofocus></label><label>Password<input name="password" type="password" autocomplete="current-password" required></label><button class="primary wide" type="submit">Sign in <span>→</span></button></form></main></body></html>`

const loginHTMLWithError = `<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Sign in · Nanit Archive</title><link rel="stylesheet" href="/assets/app.css"></head><body class="auth-page"><main class="login-card"><div class="brand-mark">N</div><p class="eyebrow">NANIT ARCHIVE</p><h1>Try again</h1><p class="error-note">That username or password didn’t match.</p><form method="post" action="/login"><label>Username<input name="username" autocomplete="username" required autofocus></label><label>Password<input name="password" type="password" autocomplete="current-password" required></label><button class="primary wide" type="submit">Sign in <span>→</span></button></form></main></body></html>`

const dashboardHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <title>Nanit Archive</title>
  <link rel="stylesheet" href="/assets/app.css">
  <script src="https://cdn.jsdelivr.net/npm/hls.js@1"></script>
  <script defer src="/assets/app.js"></script>
</head>
<body>
<div class="shell">
  <header>
    <a class="brand" href="#live"><span class="brand-mark">N</span><span>Nanit <b>Archive</b></span></a>
    <nav aria-label="Main navigation">
      <button data-view="live" class="nav active">Live</button>
      <button data-view="recordings" class="nav">Recordings</button>
      <button data-view="clips" class="nav">Clips</button>
    </nav>
    <div class="header-actions">
      <span id="connection" class="status"><i></i> Connecting</span>
      <button id="open-settings" class="icon-button" aria-label="Settings">⚙</button>
      <form method="post" action="/logout"><button class="icon-button" aria-label="Log out">⇥</button></form>
    </div>
  </header>
  <main>
    <section id="live" class="view active">
      <div class="section-heading"><div><p class="eyebrow">LIVE VIEW</p><h1 id="camera-name">Camera</h1></div><span id="live-pill" class="live-pill"><i></i> LIVE</span></div>
      <div id="live-player" class="video-card"><video id="live-video" controls autoplay muted playsinline></video><div class="video-overlay"><span>Camera feed</span><span id="live-clock"></span></div><div id="live-offline" class="availability-message" hidden><div><b>Camera is offline</b><span>Live video will resume when the camera comes back online.</span></div></div></div>
      <p id="live-helper" class="helper">Live video is muted by default. Use the video controls to enable sound.</p>
    </section>

    <section id="recordings" class="view">
      <div class="section-heading">
        <div><p class="eyebrow">ARCHIVE</p><h1>Recordings</h1><p class="muted">Choose a day, scrub by time of day, or select a moment to save.</p></div>
        <button id="refresh-days" class="secondary">↻ Refresh</button>
      </div>
      <div class="recording-layout">
        <aside class="days-panel">
          <div class="panel-title"><span>Days</span><span id="day-count" class="badge"></span></div>
          <div id="days" class="days-list"><div class="empty">Loading recordings…</div></div>
        </aside>
        <div class="recording-main">
          <div id="recording-empty" class="empty-state"><div class="empty-icon">◷</div><h2>Select a day</h2><p>Your recordings will appear here as they are indexed.</p></div>
          <div id="recording-editor" hidden>
            <div id="recording-player" class="video-card compact recording-player">
              <video id="recording-video" playsinline preload="metadata"></video>
              <div class="video-overlay"><span id="selected-date">—</span><span id="playback-time">—</span></div>
              <div id="recording-gap" class="availability-message" hidden><div><b>No data at this time</b><span>The camera was offline or no recording was available.</span></div></div>
              <div class="recording-controls">
                <div class="player-progress">
                  <div class="progress-track"></div>
                  <div id="recording-availability" class="recording-availability"></div>
                  <div id="play-progress" class="play-progress"></div>
                  <div id="clip-selection" class="clip-selection" hidden></div>
                  <input id="recording-scrubber" class="player-range" type="range" min="0" value="0" step="0.1" aria-label="Recording time">
                  <input id="clip-range-start" class="clip-range clip-range-start" type="range" min="0" value="0" step="0.1" aria-label="Clip start" hidden>
                  <input id="clip-range-end" class="clip-range clip-range-end" type="range" min="0" value="0" step="0.1" aria-label="Clip end" hidden>
                </div>
                <div class="time-scale"><span id="recording-start-time">—</span><strong id="recording-current-time">—</strong><span id="recording-end-time">—</span></div>
                <div id="clip-range-summary" class="clip-range-summary" hidden><span><b>Start</b><strong id="clip-start-label">—</strong></span><span><b>End</b><strong id="clip-end-label">—</strong></span><span><b>Length</b><strong id="clip-duration-label">—</strong></span></div>
                <div class="player-actions">
                  <button id="recording-play" class="control-button" aria-label="Play recording">▶</button>
                  <button id="recording-volume" class="control-button" aria-label="Mute recording">🔊</button>
                  <button id="create-clip" class="clip-action">✂ Create clip</button>
                  <button id="favorite" class="favorite">☆ <span>Favorite</span></button>
                  <button id="recording-fullscreen" class="control-button" aria-label="Full screen">⛶</button>
                </div>
                <div id="clip-form" class="inline-clip-form" hidden>
                  <label>Clip name<input id="clip-name" maxlength="120" placeholder="e.g. First smile" autocomplete="off"></label>
                  <div class="clip-form-actions"><button id="cancel-clip" class="secondary">Cancel</button><button id="save-clip" class="primary">Save clip <span>→</span></button></div>
                  <p id="clip-feedback" class="feedback" aria-live="polite"></p>
                </div>
              </div>
            </div>
            <p id="recording-feedback" class="feedback recording-feedback" aria-live="polite"></p>
          </div>
        </div>
      </div>
    </section>

    <section id="clips" class="view">
      <div class="section-heading"><div><p class="eyebrow">SAVED MOMENTS</p><h1>Clips</h1><p class="muted">Watch or download moments saved from your recordings.</p></div></div>
      <div id="clips-list" class="clips-grid"><div class="empty">Loading clips…</div></div>
    </section>
  </main>
</div>

<dialog id="settings-modal">
  <form id="settings-form" method="dialog">
    <div class="modal-heading"><div><p class="eyebrow">ARCHIVE SETTINGS</p><h2>Storage & retention</h2></div><button value="cancel" class="icon-button">×</button></div>
    <p class="muted">Favorite days are never removed automatically.</p>
    <label>Keep recordings for<input id="retention-days" type="number" min="1" max="3650" required><span class="input-suffix">days</span></label>
    <label class="toggle-row"><span><b>Automatic cleanup</b><small>Remove non-favorite recordings after the retention period.</small></span><input id="purge-enabled" type="checkbox"><i></i></label>
    <label>Archive time zone<input id="time-zone" required placeholder="America/Toronto"></label>
    <div class="modal-actions"><button value="cancel" class="secondary">Cancel</button><button id="save-settings" class="primary" value="default">Save changes</button></div>
    <p id="settings-feedback" class="feedback"></p>
  </form>
</dialog>
</body>
</html>`

const dashboardCSS = `
:root{--bg:#0b0812;--surface:#15101f;--surface2:#1d162a;--line:#302440;--text:#f6f1ff;--muted:#a79db8;--purple:#a855f7;--purple2:#7c3aed;--pink:#ec4899;--green:#4ade80;--danger:#fb7185;font-family:Inter,ui-sans-serif,system-ui,-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;color-scheme:dark}
*{box-sizing:border-box}body{margin:0;background:radial-gradient(ellipse 70% 45% at 50% -15%,#281447 0%,var(--bg) 65%);color:var(--text);min-height:100vh}button,input{font:inherit}button{cursor:pointer;border:0;color:inherit}button:focus-visible,input:focus-visible{outline:2px solid #c084fc;outline-offset:2px}.shell{max-width:1440px;margin:auto;padding:0 28px}
header{height:78px;border-bottom:1px solid rgba(190,150,255,.13);display:flex;align-items:center;gap:42px}.brand{display:flex;gap:11px;align-items:center;color:var(--text);text-decoration:none;font-size:17px;letter-spacing:-.3px}.brand b{color:#c9a3ff;font-weight:600}.brand-mark{display:grid;place-items:center;width:31px;height:31px;border-radius:10px;background:linear-gradient(135deg,var(--purple),var(--pink));font-weight:800;font-size:17px;box-shadow:0 8px 26px #a855f766}nav{display:flex;gap:5px}.nav{background:transparent;color:var(--muted);padding:9px 13px;border-radius:8px;font-size:14px}.nav.active,.nav:hover{color:#fff;background:#2b1b40}.header-actions{margin-left:auto;display:flex;align-items:center;gap:11px}.header-actions form{margin:0}.status{font-size:12px;color:#c5bdd1;display:flex;gap:7px;align-items:center}.status i,.live-pill i{display:block;width:7px;height:7px;border-radius:50%;background:var(--green);box-shadow:0 0 0 3px #4ade8022}.icon-button{width:34px;height:34px;background:transparent;border-radius:9px;color:var(--muted);font-size:20px}.icon-button:hover{background:var(--surface2);color:#fff}
main{padding:46px 0 72px}.view{display:none}.view.active{display:block}.section-heading{display:flex;justify-content:space-between;gap:20px;align-items:start;margin-bottom:25px}.eyebrow{margin:0 0 7px;color:#b986ff;font-size:11px;font-weight:750;letter-spacing:.13em}h1,h2,p{margin-top:0}h1{font-size:32px;letter-spacing:-1px;margin-bottom:7px}h2{font-size:18px;letter-spacing:-.3px;margin-bottom:4px}.muted,.helper{color:var(--muted);font-size:14px;margin-bottom:0}.secondary{padding:10px 14px;border:1px solid var(--line);background:var(--surface);border-radius:9px;font-size:13px}.secondary:hover{background:#251a34}.primary{background:linear-gradient(135deg,var(--purple),var(--purple2));padding:11px 15px;border-radius:9px;font-weight:700;font-size:13px;box-shadow:0 10px 22px #7c3aed3d}.primary:hover{filter:brightness(1.12)}.primary span{padding-left:7px}
.video-card{position:relative;background:#050408;border:1px solid #37244e;border-radius:17px;overflow:hidden;aspect-ratio:16/8.7;box-shadow:0 24px 70px #0007}.video-card.compact{aspect-ratio:16/8.8}.video-card video{width:100%;height:100%;object-fit:contain;display:block}.video-overlay{position:absolute;z-index:2;pointer-events:none;top:0;inset-inline:0;display:flex;justify-content:space-between;padding:16px 18px;background:linear-gradient(#0008,transparent);font-size:12px;font-weight:600}.availability-message{position:absolute;z-index:4;inset:0;display:grid;place-items:center;text-align:center;background:radial-gradient(circle at 50% 38%,#2b183faa,#060409f2);padding:24px;pointer-events:none}.recording-player .availability-message{bottom:140px}.availability-message div{display:grid;gap:7px}.availability-message b{font-size:20px}.availability-message span{color:#c9bed5;font-size:13px}.video-card.is-unavailable video{visibility:hidden}.helper{margin-top:12px}.live-pill{font-size:11px;color:#e7dbff;font-weight:700;letter-spacing:.08em;background:#281a3b;border:1px solid #4a3068;padding:8px 10px;border-radius:100px;display:flex;align-items:center;gap:7px}.live-pill.offline{color:#ffd2da;background:#351723;border-color:#703044}.live-pill.offline i{background:var(--danger);box-shadow:0 0 0 3px #fb718522}
.recording-layout{display:grid;grid-template-columns:260px minmax(0,1fr);gap:24px}.days-panel,.clip-card{background:linear-gradient(145deg,#171120,#110d18);border:1px solid var(--line);border-radius:14px}.days-panel{padding:14px;align-self:start}.panel-title{display:flex;justify-content:space-between;font-size:13px;font-weight:700;padding:3px 4px 12px}.badge{font-size:11px;background:#2c1a42;color:#cda7ff;padding:2px 7px;border-radius:10px}.days-list{display:grid;gap:5px;max-height:600px;overflow:auto}.day{width:100%;text-align:left;border-radius:10px;padding:12px;background:transparent;color:#c7bdcf}.day:hover,.day.active{background:#2a1b3e;color:#fff}.day-top{display:flex;justify-content:space-between;font-size:13px;font-weight:650}.day-sub{font-size:11px;color:var(--muted);margin-top:5px}.recording-main{min-width:0}.empty-state{min-height:420px;display:grid;place-content:center;text-align:center;background:#120d1a;border:1px dashed #403052;border-radius:14px;color:var(--muted)}.empty-icon{font-size:34px;color:#b475ff;margin-bottom:10px}.empty-state h2{color:#e5dcec}
.recording-player video{cursor:pointer}.recording-controls{position:absolute;z-index:3;inset:auto 0 0;padding:58px 22px 18px;background:linear-gradient(transparent,rgba(5,3,9,.94) 42%)}.player-progress{height:30px;position:relative;display:flex;align-items:center}.progress-track,.recording-availability,.play-progress,.clip-selection{position:absolute;left:0;right:0;height:5px;border-radius:99px}.progress-track{background:#5a526580}.recording-availability{pointer-events:none}.recording-availability span{position:absolute;height:100%;border-radius:99px;background:linear-gradient(90deg,#7e3bb5,#a855f7);box-shadow:0 0 8px #a855f744}.play-progress{right:auto;width:0;background:linear-gradient(90deg,#a855f7,#d946ef)}.clip-selection{right:auto;background:#c084fc80;border-block:1px solid #e9d5ff}.player-range,.clip-range{position:absolute;inset:0;width:100%;height:30px;appearance:none;background:transparent;margin:0}.player-range::-webkit-slider-thumb{appearance:none;width:13px;height:13px;border-radius:50%;background:#fff;border:2px solid #a855f7;box-shadow:0 2px 10px #000}.player-range::-moz-range-thumb{width:10px;height:10px;border-radius:50%;background:#fff;border:2px solid #a855f7}.clip-range{pointer-events:none}.clip-range::-webkit-slider-thumb{appearance:none;width:18px;height:27px;border-radius:6px;background:#f5edff;border:3px solid #a855f7;box-shadow:0 2px 12px #000;pointer-events:auto}.clip-range::-moz-range-thumb{width:13px;height:22px;border-radius:5px;background:#f5edff;border:3px solid #a855f7;pointer-events:auto}.recording-player.clip-mode .player-range{visibility:hidden}.time-scale{display:grid;grid-template-columns:1fr auto 1fr;align-items:center;color:#d6cbdf;font-size:11px;margin-top:-3px}.time-scale strong{text-align:center;color:#fff;font-size:12px}.time-scale span:last-child{text-align:right}.player-actions{display:flex;align-items:center;gap:8px;margin-top:10px}.control-button{width:34px;height:34px;border-radius:9px;background:#ffffff12}.control-button:hover{background:#ffffff22}.clip-action{margin-left:auto;background:#6d28d9;padding:9px 13px;border-radius:9px;font-size:12px;font-weight:700}.clip-action:hover{background:#7c3aed}.favorite{background:#271a35;color:#e8d9ff;border:1px solid #4e3765;border-radius:8px;padding:8px 10px;font-size:12px}.favorite.active{color:#ffd36a}.clip-range-summary{display:flex;gap:20px;margin:9px 0 4px;padding:9px 11px;border-radius:9px;background:#120c1dbd}.clip-range-summary span{display:grid;gap:2px}.clip-range-summary b{font-size:9px;letter-spacing:.1em;text-transform:uppercase;color:#9d91a9}.clip-range-summary strong{font-size:12px}.inline-clip-form{display:grid;grid-template-columns:minmax(180px,1fr) auto;gap:10px;align-items:end;margin-top:10px;padding-top:11px;border-top:1px solid #ffffff1c}.inline-clip-form label{gap:5px}.clip-form-actions{display:flex;gap:7px}.inline-clip-form .feedback{grid-column:1/-1;margin:0}.recording-feedback{margin:10px 2px 0;min-height:18px}
label{display:grid;gap:6px;font-size:12px;color:#cdc2d8}input{color:#f7f1ff;background:#0e0a14;border:1px solid #453154;border-radius:8px;padding:10px;width:100%}input:focus{border-color:#a855f7}.feedback{font-size:12px;min-height:16px;color:#bca8d5;margin:11px 0 0}.feedback.success{color:#86efac}.feedback.error{color:var(--danger)}
.clips-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(320px,1fr));gap:18px}.clip-card{overflow:hidden}.clip-preview{aspect-ratio:16/9;background:#050408}.clip-preview video{width:100%;height:100%;display:block;object-fit:contain}.clip-body{padding:16px}.clip-card h2{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.clip-card p{font-size:12px;color:var(--muted);margin:4px 0 15px}.clip-footer{display:flex;justify-content:space-between;align-items:center;gap:10px}.clip-footer a{font-size:12px;color:#d8b4fe;text-decoration:none;font-weight:700}.delete{font-size:12px;padding:6px 8px;color:#fbb6c2;background:#331722;border-radius:7px}.clip-pending{aspect-ratio:16/9;display:grid;place-content:center;text-align:center;color:var(--muted);background:#0b0810}.clip-pending b{color:#c084fc;font-size:24px;margin-bottom:8px}.empty{padding:18px;color:var(--muted);font-size:13px}
.auth-page{display:grid;place-items:center;padding:24px;background:radial-gradient(circle at 50% 0,#351257,#0b0812 55%)}.login-card{width:min(100%,400px);background:#15101f;border:1px solid #3c2854;border-radius:19px;padding:38px;box-shadow:0 35px 100px #0008}.login-card .brand-mark{margin-bottom:26px;width:42px;height:42px;font-size:22px}.login-card h1{font-size:28px}.login-card form{display:grid;gap:16px;margin-top:27px}.wide{width:100%;margin-top:4px}.error-note{padding:10px;border-radius:8px;background:#3b1725;color:#fbb6c2;font-size:13px}
dialog{background:#171120;border:1px solid #4d3268;color:var(--text);border-radius:16px;width:min(100% - 32px,450px);box-shadow:0 30px 100px #000c;padding:0}dialog::backdrop{background:#050308aa;backdrop-filter:blur(3px)}dialog form{padding:23px;display:grid;gap:16px}.modal-heading{display:flex;justify-content:space-between}.modal-heading h2{font-size:22px}.toggle-row{grid-template-columns:1fr auto;align-items:center}.toggle-row small{display:block;color:var(--muted);font-size:11px;margin-top:4px}.toggle-row input{display:none}.toggle-row i{width:42px;height:24px;background:#332441;border-radius:99px;position:relative}.toggle-row i:after{content:"";position:absolute;width:18px;height:18px;top:3px;left:3px;background:#ddd;border-radius:50%;transition:.2s}.toggle-row input:checked+i{background:var(--purple)}.toggle-row input:checked+i:after{left:21px;background:#fff}.input-suffix{position:absolute;right:13px;bottom:11px;color:var(--muted);font-size:12px}.modal-actions{display:flex;justify-content:end;gap:9px;margin-top:4px}
@media(max-width:720px){.shell{padding:0 16px}header{height:66px;gap:13px}.brand{font-size:0}.brand-mark{font-size:17px}.header-actions{gap:4px}.status{display:none}nav{margin-left:auto}.nav{padding:8px 9px;font-size:12px}main{padding-top:28px}.section-heading h1{font-size:27px}.recording-layout{grid-template-columns:1fr}.days-panel{max-height:220px}.days-list{grid-template-columns:repeat(2,minmax(0,1fr));max-height:164px}.video-card,.video-card.compact{aspect-ratio:16/11}.recording-controls{padding:48px 12px 10px}.player-actions{gap:5px}.clip-action{padding:9px;margin-left:auto}.favorite span{display:none}.inline-clip-form{grid-template-columns:1fr}.clip-form-actions{justify-content:flex-end}.clips-grid{grid-template-columns:1fr}.clip-range-summary{gap:10px;justify-content:space-between}.modal-actions{flex-wrap:wrap}.modal-actions button{flex:1}}
`

const dashboardJS = `(()=>{
const $=s=>document.querySelector(s);
let cameras=[],camera,activeDay,timeline,csrf,hlsLive,hlsRecording,timelineMap=[],mediaDuration=0,wallDuration=86400,dayStart=0,clipMode=false,wasPlaying=false,clipWindow,liveLoaded=false;
const state={};
const api=async(u,o={})=>{o.headers=Object.assign({},o.headers||{});if(o.method&&o.method!=="GET")o.headers["X-CSRF-Token"]=csrf;const r=await fetch(u,o);if(!r.ok)throw Error(await r.text());return r.headers.get("content-type")?.includes("json")?r.json():r};
const fmtDate=d=>new Date(d+"T12:00:00").toLocaleDateString([],{weekday:"short",month:"short",day:"numeric"});
const clockOptions=()=>Object.assign({hour:"numeric",minute:"2-digit",second:"2-digit"},timeline?.timeZone?{timeZone:timeline.timeZone}:{});
const fmtTime=d=>new Date(d).toLocaleTimeString([],clockOptions());
const fmtLength=s=>{s=Math.max(0,Math.round(s));const m=Math.floor(s/60),r=s%60;return m?m+":"+String(r).padStart(2,"0"):r+" sec"};
const escapeHTML=v=>{const d=document.createElement("div");d.textContent=v;return d.innerHTML};

function playHLS(video,url,which){
  const old=which==="live"?hlsLive:hlsRecording;if(old)old.destroy();
  if(video.canPlayType("application/vnd.apple.mpegurl")){video.src=url;return}
  if(!window.Hls)return;
  const h=new Hls({liveSyncDurationCount:1,liveMaxLatencyDurationCount:3,maxLiveSyncPlaybackRate:1.5,highBufferWatchdogPeriod:2,nudgeOffset:.2});
  h.on(Hls.Events.ERROR,(_,data)=>{if(!data.fatal)return;if(which==="live"){refreshLiveStatus();return}if(data.type===Hls.ErrorTypes.NETWORK_ERROR)h.startLoad(-1);else if(data.type===Hls.ErrorTypes.MEDIA_ERROR)h.recoverMediaError()});
  h.on(Hls.Events.LEVEL_UPDATED,()=>{if(which==="live"&&h.liveSyncPosition&&video.currentTime<h.liveSyncPosition-8)video.currentTime=h.liveSyncPosition});
  h.loadSource(url);h.attachMedia(video);if(which==="live")hlsLive=h;else hlsRecording=h;
}

function setLiveState(online){
  const card=$("#live-player"),offline=$("#live-offline"),pill=$("#live-pill"),connection=$("#connection");
  card.classList.toggle("is-unavailable",!online);offline.hidden=online;pill.classList.toggle("offline",!online);
  pill.innerHTML=online?"<i></i> LIVE":"<i></i> OFFLINE";connection.innerHTML=online?"<i></i> Camera online":"<i></i> Camera offline";
  $("#live-helper").textContent=online?"Live video is muted by default. Use the video controls to enable sound.":"The last recorded video is available in Recordings while the camera is offline.";
}
function stopLiveStream(){
  if(hlsLive){hlsLive.destroy();hlsLive=null}const video=$("#live-video");video.pause();video.removeAttribute("src");video.load();liveLoaded=false;
}
async function refreshLiveStatus(){
  if(!camera)return;try{const status=await api("/api/v1/cameras/"+camera.id+"/live-status");setLiveState(status.online);if(status.online&&!liveLoaded){liveLoaded=true;playHLS($("#live-video"),"/api/v1/cameras/"+camera.id+"/live.m3u8","live");if($("#live").classList.contains("active"))$("#live-video").play().catch(()=>{})}if(!status.online&&liveLoaded)stopLiveStream()}catch(_){setLiveState(false);stopLiveStream()}}

function showView(id){
  document.querySelectorAll(".view").forEach(x=>x.classList.toggle("active",x.id===id));
  document.querySelectorAll(".nav").forEach(x=>x.classList.toggle("active",x.dataset.view===id));
  if(id!=="live")$("#live-video").pause();else $("#live-video").play().catch(()=>{});
  if(id!=="recordings")$("#recording-video").pause();
  if(id!=="clips")document.querySelectorAll(".clip-preview video").forEach(v=>v.pause());
}

async function loadDays(){
  const days=await api("/api/v1/cameras/"+camera.id+"/days");state.days=days;$("#day-count").textContent=days.length;
  $("#days").innerHTML=days.length?days.map(d=>"<button class=\"day "+(activeDay?.date===d.date?"active":"")+"\" data-day=\""+d.date+"\"><span class=day-top><span>"+fmtDate(d.date)+"</span><span>"+(d.favorite?"★":"")+"</span></span><span class=day-sub>"+Math.round(d.durationSeconds/60)+" min recorded</span></button>").join(""):"<div class=empty>No recordings yet.</div>";
  document.querySelectorAll(".day").forEach(b=>b.onclick=()=>selectDay(b.dataset.day));
}

function buildTimelineMap(){
  dayStart=new Date(timeline.dayStart).getTime();const dayEnd=new Date(timeline.dayEnd).getTime();wallDuration=(dayEnd-dayStart)/1000;let offset=0;
  timelineMap=timeline.segments.map(s=>{const started=new Date(s.startedAt).getTime(),ended=started+Math.max(0,+s.durationSeconds)*1000,wallStart=Math.max(started,dayStart),wallEnd=Math.min(ended,dayEnd),duration=Math.max(0,(wallEnd-wallStart)/1000),item={mediaStart:offset,mediaEnd:offset+duration,wallStart,wallEnd};offset+=duration;return item}).filter(x=>x.mediaEnd>x.mediaStart);mediaDuration=offset;renderAvailability();
}
function renderAvailability(){const bar=$("#recording-availability");bar.innerHTML=timelineMap.map(x=>"<span style=\"left:"+((x.wallStart-dayStart)/1000/wallDuration*100)+"%;width:"+((x.wallEnd-x.wallStart)/1000/wallDuration*100)+"%\"></span>").join("")}
function mediaToWall(seconds){
  if(!timelineMap.length)return dayStart;const value=Math.max(0,Math.min(mediaDuration,+seconds||0));const item=timelineMap.find((x,index)=>value<x.mediaEnd||index===timelineMap.length-1)||timelineMap[timelineMap.length-1];return item.wallStart+Math.max(0,value-item.mediaStart)*1000;
}
function wallToMedia(seconds){const wall=dayStart+Math.max(0,Math.min(wallDuration,+seconds||0))*1000;const item=timelineMap.find(x=>wall>=x.wallStart&&wall<=x.wallEnd);return item?{available:true,media:item.mediaStart+(wall-item.wallStart)/1000,wall,item}:{available:false,wall}}
function wallToDate(seconds){return new Date(dayStart+Math.max(0,Math.min(wallDuration,+seconds||0))*1000)}
function setRecordingGap(gap){$("#recording-gap").hidden=!gap;$("#recording-player").classList.toggle("is-unavailable",gap)}
function availableRun(seconds){const point=wallToMedia(seconds);if(!point.available)return null;let first=timelineMap.indexOf(point.item),last=first;while(first>0&&timelineMap[first].wallStart-timelineMap[first-1].wallEnd<=1100)first--;while(last<timelineMap.length-1&&timelineMap[last+1].wallStart-timelineMap[last].wallEnd<=1100)last++;return {start:(timelineMap[first].wallStart-dayStart)/1000,end:(timelineMap[last].wallEnd-dayStart)/1000}}
function updatePlaybackUI(){
  const video=$("#recording-video"),value=Math.min(mediaDuration,video.currentTime||0),wall=(mediaToWall(value)-dayStart)/1000,pct=wallDuration?wall/wallDuration*100:0;
  if(!clipMode)$("#recording-scrubber").value=wall;$("#play-progress").style.width=pct+"%";setRecordingGap(false);
  const clock=fmtTime(mediaToWall(value));$("#recording-current-time").textContent=clock;$("#playback-time").textContent=clock;$("#recording-play").textContent=video.paused?"▶":"❚❚";
}
function seekRecording(value){const point=wallToMedia(value),video=$("#recording-video");$("#recording-scrubber").value=Math.max(0,Math.min(wallDuration,+value||0));$("#recording-current-time").textContent=fmtTime(point.wall);$("#playback-time").textContent=fmtTime(point.wall);$("#play-progress").style.width=((+value||0)/wallDuration*100)+"%";if(!point.available){video.pause();setRecordingGap(true);return}setRecordingGap(false);video.currentTime=Math.max(0,Math.min(mediaDuration,point.media));updatePlaybackUI()}

function updateClipRange(changed){
  let start=+$("#clip-range-start").value,end=+$("#clip-range-end").value;
  const bounds=clipWindow||{start:0,end:wallDuration};start=Math.max(bounds.start,Math.min(bounds.end-1,start));end=Math.max(bounds.start+1,Math.min(bounds.end,end));if(start>end-1){if(changed==="start")start=Math.max(bounds.start,end-1);else end=Math.min(bounds.end,start+1)}
  $("#clip-range-start").value=start;$("#clip-range-end").value=end;
  $("#clip-selection").style.left=(start/wallDuration*100)+"%";$("#clip-selection").style.width=((end-start)/wallDuration*100)+"%";
  $("#clip-start-label").textContent=fmtTime(wallToDate(start));$("#clip-end-label").textContent=fmtTime(wallToDate(end));$("#clip-duration-label").textContent=fmtLength(end-start);
  seekRecording(changed==="end"?end:start);
}
function enterClipMode(){
  const video=$("#recording-video"),wall=(mediaToWall(video.currentTime||0)-dayStart)/1000;clipWindow=availableRun(wall);if(!clipWindow){$("#recording-feedback").className="feedback recording-feedback error";$("#recording-feedback").textContent="Choose a time with recorded video before creating a clip.";return}wasPlaying=!video.paused;video.pause();clipMode=true;$("#recording-player").classList.add("clip-mode");
  const start=Math.max(clipWindow.start,Math.min(clipWindow.end-1,wall)),end=Math.min(clipWindow.end,start+60);
  ["#clip-range-start","#clip-range-end"].forEach(x=>{$(x).min=clipWindow.start;$(x).max=clipWindow.end;$(x).hidden=false});$("#clip-range-start").value=start;$("#clip-range-end").value=end;
  $("#clip-selection").hidden=false;$("#clip-range-summary").hidden=false;$("#clip-form").hidden=false;$("#create-clip").hidden=true;$("#clip-feedback").textContent="";updateClipRange("start");setTimeout(()=>$("#clip-name").focus(),0);
}
function exitClipMode(resume){
  clipMode=false;clipWindow=null;$("#recording-player").classList.remove("clip-mode");["#clip-range-start","#clip-range-end","#clip-selection","#clip-range-summary","#clip-form"].forEach(x=>$(x).hidden=true);$("#create-clip").hidden=false;if(resume&&wasPlaying)$("#recording-video").play().catch(()=>{});updatePlaybackUI();
}

async function selectDay(date){
  if(clipMode)exitClipMode(false);activeDay=state.days.find(x=>x.date===date);timeline=await api("/api/v1/cameras/"+camera.id+"/days/"+date+"/timeline");if(!timeline.segments.length)return;
  buildTimelineMap();$("#recording-empty").hidden=true;$("#recording-editor").hidden=false;$("#selected-date").textContent=fmtDate(date);$("#favorite").classList.toggle("active",activeDay.favorite);$("#favorite span").textContent=activeDay.favorite?"Favorited":"Favorite";
  const firstRecordedSecond=(timelineMap[0].wallStart-dayStart)/1000;
  $("#recording-scrubber").max=wallDuration;$("#recording-scrubber").value=firstRecordedSecond;$("#recording-start-time").textContent=fmtTime(dayStart);$("#recording-end-time").textContent=fmtTime(dayStart+wallDuration*1000);$("#recording-feedback").textContent="";
  playHLS($("#recording-video"),"/api/v1/cameras/"+camera.id+"/days/"+date+"/index.m3u8","recording");seekRecording(firstRecordedSecond);loadDays();
}

async function clips(){
  const list=await api("/api/v1/clips?cameraId="+camera.id);
  $("#clips-list").innerHTML=list.length?list.map(c=>{const complete=c.status==="complete",preview=complete?"<div class=clip-preview><video controls playsinline preload=metadata src=\"/api/v1/clips/"+c.id+"/stream\"></video></div>":"<div class=clip-pending><b>◷</b><span>"+escapeHTML(c.status==="failed"?"Clip failed":"Preparing clip…")+"</span></div>";return "<article class=clip-card>"+preview+"<div class=clip-body><p class=eyebrow>"+escapeHTML(c.status.toUpperCase())+"</p><h2>"+escapeHTML(c.name)+"</h2><p>"+new Date(c.startedAt).toLocaleString()+" · "+fmtLength((new Date(c.endedAt)-new Date(c.startedAt))/1000)+"</p><div class=clip-footer>"+(complete?"<a href=\"/api/v1/clips/"+c.id+"/download\">Download ↗</a>":"<span>"+escapeHTML(c.error||"Processing…")+"</span>")+"<button class=delete data-delete=\""+c.id+"\">Delete</button></div></div></article>"}).join(""):"<div class=empty>No saved clips yet.</div>";
  document.querySelectorAll("[data-delete]").forEach(b=>b.onclick=async()=>{if(confirm("Delete this clip?")){await api("/api/v1/clips/"+b.dataset.delete,{method:"DELETE"});clips()}});
}

async function saveClip(){
  const feedback=$("#clip-feedback"),button=$("#save-clip");try{button.disabled=true;feedback.className="feedback";feedback.textContent="Saving…";const start=+$("#clip-range-start").value,end=+$("#clip-range-end").value,name=$("#clip-name").value.trim()||"Untitled clip";await api("/api/v1/clips",{method:"POST",headers:{"content-type":"application/json"},body:JSON.stringify({cameraId:camera.id,name,startedAt:wallToDate(start).toISOString(),endedAt:wallToDate(end).toISOString()})});$("#clip-name").value="";exitClipMode(true);const message=$("#recording-feedback");message.className="feedback recording-feedback success";message.textContent="Clip saved and is being prepared. You can watch it from Clips when ready.";clips()}catch(e){feedback.className="feedback error";feedback.textContent=e.message}finally{button.disabled=false}
}
async function settings(){const s=await api("/api/v1/settings");$("#retention-days").value=s.retentionDays;$("#purge-enabled").checked=s.purgeEnabled;$("#time-zone").value=s.timeZone;$("#settings-modal").showModal()}
async function init(){csrf=(await api("/api/v1/csrf")).token;cameras=await api("/api/v1/cameras");camera=cameras[0];if(!camera)return;$("#camera-name").textContent=camera.name;await refreshLiveStatus();loadDays();clips();setInterval(()=>$("#live-clock").textContent=new Date().toLocaleTimeString([],{hour:"numeric",minute:"2-digit"}),1000);setInterval(refreshLiveStatus,5000)}

document.querySelectorAll(".nav").forEach(b=>b.onclick=()=>showView(b.dataset.view));
$("#refresh-days").onclick=loadDays;
$("#recording-video").onclick=()=>{if(!$("#recording-gap").hidden)return;$("#recording-video").paused?$("#recording-video").play():$("#recording-video").pause()};
$("#recording-video").ontimeupdate=updatePlaybackUI;$("#recording-video").onplay=updatePlaybackUI;$("#recording-video").onpause=updatePlaybackUI;
$("#recording-scrubber").oninput=e=>seekRecording(e.target.value);
$("#recording-play").onclick=()=>{if(!$("#recording-gap").hidden)return;$("#recording-video").paused?$("#recording-video").play():$("#recording-video").pause()};
$("#recording-volume").onclick=()=>{const v=$("#recording-video");v.muted=!v.muted;$("#recording-volume").textContent=v.muted?"🔇":"🔊"};
$("#recording-fullscreen").onclick=()=>$("#recording-player").requestFullscreen?.();
$("#create-clip").onclick=enterClipMode;$("#cancel-clip").onclick=()=>exitClipMode(true);$("#save-clip").onclick=saveClip;
$("#clip-range-start").oninput=()=>updateClipRange("start");$("#clip-range-end").oninput=()=>updateClipRange("end");
$("#favorite").onclick=async()=>{activeDay.favorite=!activeDay.favorite;await api("/api/v1/cameras/"+camera.id+"/days/"+activeDay.date+"/favorite",{method:"PATCH",headers:{"content-type":"application/json"},body:JSON.stringify({favorite:activeDay.favorite})});$("#favorite").classList.toggle("active",activeDay.favorite);$("#favorite span").textContent=activeDay.favorite?"Favorited":"Favorite";loadDays()};
$("#open-settings").onclick=settings;
$("#settings-form").addEventListener("submit",async e=>{e.preventDefault();const f=$("#settings-feedback");try{await api("/api/v1/settings",{method:"PATCH",headers:{"content-type":"application/json"},body:JSON.stringify({retentionDays:+$("#retention-days").value,purgeEnabled:$("#purge-enabled").checked,timeZone:$("#time-zone").value})});$("#settings-modal").close();f.textContent=""}catch(e){f.className="feedback error";f.textContent=e.message}});
init().catch(e=>{$("#connection").textContent="Unable to load archive";console.error(e)});
})();`

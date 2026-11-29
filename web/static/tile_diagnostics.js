// Embedded only in the server-verified administrator report. Read-only
// inspection of Leaflet 1.9.4's actual tile elements, not a synthetic grid.
function tileDiagnosticIdentity(tile, layer) {
  const coords = tile.coords;
  const image = tile.el;
  const match = (image.currentSrc || image.src || '').match(/\/(\d+)\/(\d+)\/(\d+)\.png(?:[?#].*)?$/);
  const requested = match ? match.slice(1).join('/') : 'request unknown';
  const level = [coords.z, coords.x, coords.y].join('/');
  const status = !image.complete ? 'loading' : image.naturalWidth > 0 ? 'loaded' : 'error';
  const retained = Number.isFinite(layer._tileZoom) && coords.z !== layer._tileZoom;
  const frameMatch = (image.currentSrc || image.src || '').match(/ridge::USCOMP-N0Q-(\d{12})\//);
  const radarFrame = frameMatch ? frameMatch[1] : '';
  return {requested, level, status, retained, radarFrame};
}

function installTileDiagnostics(map, container, sources) {
  const panel = document.querySelector('#map-overlays-menu .map-overlays-panel');
  if (!panel) return;
  const group = document.createElement('details');
  group.className = 'map-overlay-group';
  group.id = 'tile-diag-group';
  group.innerHTML = '<summary>Tile Diagnostics (admin)</summary><div class="map-overlay-group-body"></div>';
  const body = group.lastElementChild;
  function option(key, label, checked) {
    const row = document.createElement('label');
    row.className = 'map-overlay-toggle';
    const input = document.createElement('input');
    input.type = 'checkbox';
    input.id = 'tile-diag-' + key;
    input.checked = checked;
    row.append(input, document.createTextNode(' ' + label));
    body.appendChild(row);
    return input;
  }
  const enabled = option('enabled', 'Enable Tile Diagnostics', false);
  const osm = option('osm', 'Street Map — blue solid', true);
  const iem = option('iem', 'Weather Radar — magenta dashed', true);
  const noaa = option('noaa', 'Nautical Chart — amber dotted', false);
  const labels = option('labels', 'Show tile identifiers', true);
  const outlines = option('outlines', 'Show tile boundaries', true);
  const statuses = option('status', 'Show loading / retained status', false);
  const geometry = option('geometry', 'Show tile geometry details', false);
  const options = [osm, iem, noaa, labels, outlines, statuses, geometry];
  const note = document.createElement('div');
  note.setAttribute('role', 'status');
  body.appendChild(note);
  const detail = document.createElement('pre');
  detail.style.cssText = 'white-space:pre-wrap;overflow-wrap:anywhere;max-height:180px;overflow:auto;font-size:11px';
  body.appendChild(detail);
  panel.appendChild(group);
  const svgNS = 'http://www.w3.org/2000/svg';
  const styles = {
    OSM: {control: osm, color:'#1765bd', dash:'', inset:0, pos:0},
    IEM: {control: iem, color:'#a51b86', dash:'6 4', inset:3, pos:1},
    NOAA:{control: noaa,color:'#9c5805', dash:'2 4', inset:6, pos:2}
  };
  let overlay = null, frame = 0, heartbeat = 0, serial = 0, pending = null, last = 0, signature = '';
  let revoked = false;
  function svg(tag, attrs, text) {
    const node = document.createElementNS(svgNS, tag);
    Object.entries(attrs).forEach(([key,value]) => node.setAttribute(key, String(value)));
    if (text !== undefined) node.textContent = text;
    return node;
  }
  function stop() {
    serial++;
    if (pending) { pending.abort(); pending = null; }
    if (frame) cancelAnimationFrame(frame);
    if (heartbeat) clearInterval(heartbeat);
    frame = heartbeat = 0;
    if (overlay) overlay.remove();
    overlay = null;
    signature = '';
    enabled.checked = false;
    options.forEach(input => { input.disabled = true; });
    note.textContent = '';
    detail.textContent = '';
    detail.hidden = true;
  }
  function revoke() {
    revoked = true;
    stop();
    group.hidden = true;
  }
  function draw(now) {
    if (!overlay) return;
    frame = requestAnimationFrame(draw);
    if (now - last < 80) return;
    last = now;
    const viewport = container.getBoundingClientRect();
    const x0 = viewport.left + container.clientLeft;
    const y0 = viewport.top + container.clientTop;
    const width = container.clientWidth, height = container.clientHeight;
    const zoom = map.getZoom();
    const rows = [];
    for (const {source, layer: fixedLayer, getLayer} of sources) {
      const layer = getLayer ? getLayer() : fixedLayer;
      const style = styles[source];
      if (!layer || !style.control.checked || !map.hasLayer(layer)) continue;
      for (const tile of Object.values(layer._tiles || {})) {
        const image = tile.el;
        if (!image || !image.isConnected || !tile.coords) continue;
        const r = image.getBoundingClientRect();
        const x = r.left-x0, y = r.top-y0, w = r.width, h = r.height;
        if (w<=0 || h<=0 || x+w<=0 || y+h<=0 || x>=width || y>=height) continue;
        const id = tileDiagnosticIdentity(tile, layer);
        const computed = getComputedStyle(image);
        const parent = image.parentElement && getComputedStyle(image.parentElement);
        if (computed.display === 'none' || computed.visibility === 'hidden') continue;
        rows.push({source, x,y,w,h, id, natural: image.naturalWidth+'×'+image.naturalHeight,
          opacity:computed.opacity, levelOpacity:parent && parent.opacity, transform:parent && parent.transform});
      }
    }
    note.textContent = 'Map zoom '+zoom+' · DPR '+window.devicePixelRatio+' · '+rows.length+' visible-footprint tiles. IEM labels include composite UTC time when present.';
    const key = JSON.stringify([width,height,rows,labels.checked,outlines.checked,statuses.checked,geometry.checked]);
    if (key === signature) return;
    signature = key;
    overlay.setAttribute('viewBox','0 0 '+width+' '+height);
    overlay.replaceChildren();
    const descriptions = [];
    for (const row of rows) {
      const {source,x,y,w,h,id}=row, style=styles[source];
      const inset=style.inset;
      if (outlines.checked && w>2*inset && h>2*inset) {
        overlay.appendChild(svg('rect',{x:x+inset,y:y+inset,width:w-2*inset,height:h-2*inset,fill:'none',stroke:style.color,
          'stroke-width':1.5,'stroke-dasharray':style.dash}));
      }
      if (labels.checked) {
        let label=source+' '+id.requested;
        if (source==='IEM' && id.radarFrame) label+=' · '+id.radarFrame.slice(0,8)+' '+id.radarFrame.slice(8,10)+':'+id.radarFrame.slice(10)+'Z';
        if (statuses.checked) label+=' · '+id.status+(id.retained?' / prior level':'');
        const tx=style.pos===1 ? x+w-8 : x+8;
        const ty=style.pos===1 ? y+h-8 : y+16+style.pos*12;
        overlay.appendChild(svg('text',{x:tx,y:ty,fill:'white',stroke:style.color,'stroke-width':4,
          'paint-order':'stroke','stroke-linejoin':'round','font-size':11,'font-weight':700,
          'text-anchor':style.pos===1?'end':'start'},label));
      }
      if (geometry.checked) descriptions.push(source+' '+id.requested+(id.radarFrame?' | UTC composite '+id.radarFrame:'')+' | grid '+id.level+' | '+id.status+(id.retained?' prior level':'')+
        ' | rect '+[x,y,w,h].map(v=>v.toFixed(2)).join(', ')+' CSS px | PNG '+row.natural+
        ' | opacity '+row.opacity+' / level '+row.levelOpacity+' | level transform '+row.transform);
    }
    detail.hidden = !geometry.checked;
    detail.textContent = descriptions.join('\n');
  }
  async function verify() {
    if (pending || revoked || !enabled.checked) return;
    const generation=serial, controller=new AbortController();
    pending=controller;
    const timeout=setTimeout(()=>controller.abort(),5000);
    let authorized=false;
    try {
      const response=await fetch('/api/map/tile-diagnostics',{credentials:'same-origin',cache:'no-store',signal:controller.signal});
      authorized=response.status===204;
    } catch (_) { /* fail closed */ }
    finally { clearTimeout(timeout); if (pending===controller) pending=null; }
    if (generation!==serial || !enabled.checked || revoked) return;
    if (!authorized) { revoke(); return; }
    if (overlay) return;
    overlay=svg('svg',{'aria-hidden':'true'});
    overlay.style.cssText='position:absolute;inset:0;width:100%;height:100%;pointer-events:none;z-index:650;overflow:hidden';
    container.appendChild(overlay);
    options.forEach(input=>{input.disabled=false;});
    last=-Infinity;
    frame=requestAnimationFrame(draw);
    heartbeat=setInterval(verify,60000);
  }
  function focusCheck() { if (enabled.checked) void verify(); }
  stop();
  enabled.addEventListener('change',()=>{
    if (!enabled.checked) stop();
    else if (!revoked) { note.textContent='Verifying administrator…'; void verify(); }
  });
  window.addEventListener('sailing-tile-diagnostics-revoke',revoke);
  window.addEventListener('pagehide',stop);
  window.addEventListener('focus',focusCheck);
  map.on('unload',()=>{
    stop();
    window.removeEventListener('sailing-tile-diagnostics-revoke',revoke);
    window.removeEventListener('pagehide',stop);
    window.removeEventListener('focus',focusCheck);
    group.remove();
  });
}

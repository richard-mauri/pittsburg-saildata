// One immutable IEM composite per visible radar layer. Only a fully loaded
// candidate replaces the displayed frame; never use the mutable latest alias.
function radarFrameTime(frame) {
  if (typeof frame !== 'string' || !/^\d{12}$/.test(frame)) return NaN;
  const year=+frame.slice(0,4), month=+frame.slice(4,6), day=+frame.slice(6,8);
  const hour=+frame.slice(8,10), minute=+frame.slice(10,12);
  if (minute%5 || minute>59 || hour>23) return NaN;
  const t=Date.UTC(year,month-1,day,hour,minute);
  const d=new Date(t);
  return d.getUTCFullYear()===year && d.getUTCMonth()===month-1 &&
    d.getUTCDate()===day ? t : NaN;
}
function radarFrameURL(frame) {
  if (!Number.isFinite(radarFrameTime(frame))) throw Error('invalid radar frame');
  return 'https://mesonet.agron.iastate.edu/c/tile.py/1.0.0/ridge::USCOMP-N0Q-'+frame+'/{z}/{x}/{y}.png';
}
function createRadarFrameController(map,L,status,onChange) {
  let enabled=false, moving=false, displayed=null, candidate=null, wanted=null;
  let request=null, poll=null, generation=0, message='';
  const maxAge=30*60*1000;
  function age(frame) { return Date.now()-radarFrameTime(frame); }
  function report(note) {
    if (note!==undefined) message=note;
    if (!enabled) {status('',false);return;}
    if (!displayed) {status('Weather radar: '+(message||'loading composite…'),true);return;}
    const t=radarFrameTime(displayed.frame);
    const minutes=Math.max(0,Math.floor(age(displayed.frame)/60000));
    const stale=minutes>=15;
    status('Radar composite: '+new Date(t).toLocaleString()+' ('+minutes+' min old)'+
      (stale?' — delayed':'')+(message?' · '+message:''),stale||!!message);
  }
  function remove(entry) {
    if (!entry) return;
    clearTimeout(entry.deadline); clearTimeout(entry.settle);
    entry.layer.off('tileerror',entry.error);
    entry.layer.off('loading',entry.loading);
    entry.layer.off('load',entry.loaded);
    if (map.hasLayer(entry.layer)) map.removeLayer(entry.layer);
  }
  function cancelCandidate() {
    const old=candidate;candidate=null;remove(old);
  }
  function clearDisplayed() {
    const old=displayed;displayed=null;remove(old);onChange(null);
  }
  function expire() {
    if (displayed && age(displayed.frame)>maxAge) {
      clearDisplayed();report('recent composite unavailable');
    }
  }
  function stage() {
    if (!enabled||moving||!wanted||candidate||age(wanted)>maxAge||
        (displayed&&wanted<=displayed.frame)) return;
    const entry={frame:wanted,layer:L.tileLayer(radarFrameURL(wanted),{
      maxZoom:18,maxNativeZoom:12,opacity:0,pane:'radarOverlayPane',
      attribution:'NWS NEXRAD radar via Iowa State IEM'
    }),errors:0,deadline:null,settle:null};
    candidate=entry;
    function fail() {
      if (candidate!==entry) return;
      cancelCandidate();report(displayed?'new frame incomplete; retaining prior composite':'composite tiles unavailable');
    }
    entry.loading=()=>{entry.errors=0;clearTimeout(entry.settle);};
    entry.error=()=>{
      entry.errors++;
      if (displayed===entry) report('some radar tiles unavailable in this view');
    };
    entry.loaded=()=>{
      if (displayed===entry) {
        report(entry.errors?'some radar tiles unavailable in this view':'');
        return;
      }
      if (candidate!==entry||moving||!enabled) return;
      if (entry.errors) {fail();return;}
      clearTimeout(entry.settle);
      // Leaflet 1.9's individual tile fade completes in 200ms. Keep the
      // candidate container transparent throughout its initial loading.
      entry.settle=setTimeout(()=>{
        if (candidate!==entry||moving||!enabled) return;
        if (entry.errors||entry.layer.isLoading()||age(entry.frame)>maxAge) {fail();return;}
        clearTimeout(entry.deadline);
        candidate=null;
        clearDisplayed();
        displayed=entry;
        entry.layer.setOpacity(0.72);
        entry.layer.bringToFront();
        onChange(entry.layer);
        report('');
        stage(); // a newer publication may have arrived during loading
      },250);
    };
    entry.layer.on('loading',entry.loading).on('tileerror',entry.error).on('load',entry.loaded);
    entry.deadline=setTimeout(fail,15000);
    report(displayed?'loading new composite':'loading composite…');
    entry.layer.addTo(map);
  }
  async function refresh() {
    if (!enabled||request) return;
    expire();report();
    const token=generation,controller=new AbortController();
    request=controller;
    const timeout=setTimeout(()=>controller.abort(),12000);
    try {
      const response=await fetch('/api/map/radar-frame',{cache:'no-store',credentials:'same-origin',signal:controller.signal});
      if (!response.ok) throw Error('frame metadata unavailable');
      const result=await response.json();
      const t=radarFrameTime(result.frame);
      if (!Number.isFinite(t)||t!==Date.parse(result.validTime)||age(result.frame)<-60000||age(result.frame)>maxAge)
        throw Error('invalid frame metadata');
      if (!enabled||token!==generation) return;
      if (!wanted||result.frame>wanted) wanted=result.frame;
      if (displayed&&wanted===displayed.frame&&!displayed.errors) report('');
      stage();
    } catch (_) {
      if (enabled&&token===generation) {
        report(displayed?'frame metadata unavailable; retaining prior composite':'composite metadata unavailable');
      }
    } finally {
      clearTimeout(timeout);
      if (request===controller) request=null;
    }
  }
  function setVisible(value) {
    if (!!value===enabled) return;
    enabled=!!value;generation++;
    if (enabled) {
      moving=false;message='loading composite…';report();
      void refresh();
      poll=setInterval(refresh,60000);
    } else {
      if (request) request.abort();
      request=null;
      clearInterval(poll);poll=null;wanted=null;
      cancelCandidate();clearDisplayed();report('');
    }
  }
  function startMove() {moving=true;cancelCandidate();}
  function endMove() {moving=false;if(enabled){expire();stage();}}
  function focus() {if(enabled) void refresh();}
  function destroy() {
    setVisible(false);
    map.off('movestart zoomstart',startMove);
    map.off('moveend zoomend',endMove);
    window.removeEventListener('focus',focus);
  }
  map.on('movestart zoomstart',startMove);
  map.on('moveend zoomend',endMove);
  map.on('unload',destroy);
  window.addEventListener('focus',focus);
  return {setVisible};
}

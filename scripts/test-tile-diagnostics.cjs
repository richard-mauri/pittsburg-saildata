'use strict';
const assert=require('node:assert/strict');
const fs=require('node:fs');
const vm=require('node:vm');
const script=fs.readFileSync('web/static/tile_diagnostics.js','utf8');
const ctx=vm.createContext({});
vm.runInContext(script,ctx);
const tile={coords:{z:7,x:-1,y:48},el:{src:'https://a.tile.openstreetmap.org/7/127/48.png',complete:true,naturalWidth:256}};
let id=ctx.tileDiagnosticIdentity(tile,{_tileZoom:7});
assert.equal(id.requested,'7/127/48');
assert.equal(id.level,'7/-1/48');
assert.equal(id.status,'loaded');
assert.equal(id.retained,false);
assert.equal(ctx.tileDiagnosticIdentity(tile,{_tileZoom:8}).retained,true);
tile.el.complete=false;
assert.equal(ctx.tileDiagnosticIdentity(tile,{_tileZoom:7}).status,'loading');
tile.el.complete=true;tile.el.naturalWidth=0;
assert.equal(ctx.tileDiagnosticIdentity(tile,{_tileZoom:7}).status,'error');
const radar={coords:{z:12,x:1,y:2},el:{src:'https://mesonet.agron.iastate.edu/cache/tile.py/1.0.0/ridge::USCOMP-N0Q-0/12/1/2.png',complete:true,naturalWidth:256}};
assert.equal(ctx.tileDiagnosticIdentity(radar,{_tileZoom:12}).requested,'12/1/2');
assert.equal(ctx.tileDiagnosticIdentity(radar,{_tileZoom:12}).retained,false);
radar.el.src='https://mesonet.agron.iastate.edu/c/tile.py/1.0.0/ridge::USCOMP-N0Q-202611291430/12/1/2.png';
assert.equal(ctx.tileDiagnosticIdentity(radar,{_tileZoom:12}).radarFrame,'202611291430');
assert.equal(ctx.tileDiagnosticIdentity({coords:radar.coords,el:{src:'',complete:false}},{_tileZoom:12}).requested,'request unknown');
assert.ok(script.includes("OSM: {control: osm") && script.includes("IEM: {control: iem") && script.includes("NOAA:{control: noaa"));
assert.ok(script.includes("if (frame) cancelAnimationFrame(frame)") && script.includes("if (heartbeat) clearInterval(heartbeat)"));
assert.ok(script.includes("authorized=response.status===204"));
assert.ok(!script.includes('localStorage') && !script.includes('sessionStorage'));
console.log('Tile diagnostic identity and lifecycle contracts passed');

async function exerciseLifecycle() {
  const frames=new Map(),intervals=new Map(),events={},mapEvents={};
  let seq=0, requests=0, status=204;
  class Element {
    constructor(tag) { this.tag=tag; this.children=[]; this.attrs={}; this.style={}; this.listeners={}; this.id=''; this.checked=false; this.disabled=false; this.hidden=false; }
    set innerHTML(s) { this.children=[new Element('summary'),new Element('div')]; }
    get lastElementChild(){return this.children.at(-1);}
    appendChild(n){this.children.push(n);n.parent=this;return n;}
    append(...ns){ns.forEach(n=>this.appendChild(n));}
    setAttribute(k,v){this.attrs[k]=v;}
    addEventListener(k,fn){this.listeners[k]=fn;}
    replaceChildren(){this.children=[];}
    remove(){if(this.parent)this.parent.children=this.parent.children.filter(n=>n!==this);}
    getBoundingClientRect(){return {left:0,top:0,width:512,height:512};}
  }
  const panel=new Element('panel'), container=new Element('map');
  Object.assign(container,{clientLeft:0,clientTop:0,clientWidth:512,clientHeight:512});
  const document={querySelector:()=>panel,createElement:t=>new Element(t),createElementNS:(ns,t)=>new Element(t),createTextNode:t=>({textContent:t})};
  const window={devicePixelRatio:2,addEventListener:(n,fn)=>events[n]=fn,removeEventListener:n=>delete events[n]};
  const context=vm.createContext({document,window,AbortController,setTimeout,clearTimeout,
    requestAnimationFrame:fn=>{frames.set(++seq,fn);return seq;},cancelAnimationFrame:id=>frames.delete(id),
    setInterval:fn=>{intervals.set(++seq,fn);return seq;},clearInterval:id=>intervals.delete(id),
    fetch:async(path,opts)=>{assert.equal(path,'/api/map/tile-diagnostics');assert.equal(opts.cache,'no-store');requests++;return {status};},
    getComputedStyle:()=>({opacity:'1',transform:'none',display:'block',visibility:'visible'})});
  vm.runInContext(script,context);
  const image=(src)=>({src,isConnected:true,complete:true,naturalWidth:256,naturalHeight:256,getBoundingClientRect:()=>({left:0,top:0,width:256,height:256}),parentElement:{}});
  const layer=(src)=>({_tileZoom:7,_tiles:{a:{coords:{z:7,x:20,y:47},el:image(src)}}});
  const street=layer('https://a.tile.openstreetmap.org/7/20/47.png'),radar=layer('https://example.invalid/7/20/47.png'),nautical=layer('/api/charts/tiles/7/20/47.png');
  context.installTileDiagnostics({hasLayer:()=>true,getZoom:()=>7,on:(n,fn)=>mapEvents[n]=fn},container,[{source:'OSM',layer:street},{source:'IEM',getLayer:()=>radar},{source:'NOAA',layer:nautical}]);
  const group=panel.children[0],body=group.lastElementChild;
  const find=k=>body.children.flatMap(n=>n.children).find(n=>n.id==='tile-diag-'+k);
  const toggle=(k,v)=>{const input=find(k);input.checked=v;if(input.listeners.change)input.listeners.change();};
  const tick=async()=>{await new Promise(resolve=>setImmediate(resolve));};
  const draw=(now)=>{const [key,fn]=frames.entries().next().value;frames.delete(key);fn(now);};
  const labels=()=>container.children[0].children.filter(n=>n.tag==='text').map(n=>n.textContent);
  assert.equal(find('enabled').checked,false);assert.equal(requests,0);assert.equal(frames.size,0);assert.equal(intervals.size,0);
  toggle('enabled',true);await tick();assert.equal(requests,1);assert.equal(frames.size,1);assert.equal(intervals.size,1);
  draw(100);assert.deepEqual(labels(),['OSM 7/20/47','IEM 7/20/47']);
  toggle('iem',false);toggle('noaa',true);draw(200);assert.deepEqual(labels(),['OSM 7/20/47','NOAA 7/20/47']);
  toggle('labels',false);draw(300);assert.equal(labels().length,0);assert.equal(container.children[0].children.length,2);
  toggle('outlines',false);draw(400);assert.equal(container.children[0].children.length,0);
  toggle('enabled',false);assert.equal(container.children.length,0);assert.equal(frames.size,0);assert.equal(intervals.size,0);events.focus();assert.equal(requests,1);
  toggle('enabled',true);await tick();assert.equal(container.children.length,1);assert.equal(requests,2);
  status=403;await [...intervals.values()][0]();assert.equal(container.children.length,0);assert.equal(group.hidden,true);assert.equal(frames.size,0);assert.equal(intervals.size,0);
  mapEvents.unload();assert.equal(panel.children.length,0);
}
exerciseLifecycle().then(()=>console.log('Tile diagnostic toggle, source filters, cleanup and denied role recheck passed')).catch(error=>{console.error(error);process.exitCode=1;});

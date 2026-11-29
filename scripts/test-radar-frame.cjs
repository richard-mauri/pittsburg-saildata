'use strict';
const assert=require('node:assert/strict');
const fs=require('node:fs');
const vm=require('node:vm');
const source=fs.readFileSync('web/static/radar_frame.js','utf8');
let now=Date.parse('2026-11-29T14:33:00Z');
class Clock extends Date {static now(){return now;}}
const timers=new Map(),intervals=new Map(),events={},windowEvents={},layers=new Set(),created=[],requests=[];
let seq=0,active=null,status='';
const map={
  on(names,fn){for(const name of names.split(' '))events[name]=fn;return this;},
  off(names,fn){for(const name of names.split(' '))if(events[name]===fn)delete events[name];},
  hasLayer:l=>layers.has(l),
  removeLayer:l=>layers.delete(l)
};
const L={tileLayer(url,options){
  const handlers={};
  const layer={url,options,opacity:options.opacity,loading:true,
    on(name,fn){handlers[name]=fn;return this;},
    off(name,fn){if(handlers[name]===fn)delete handlers[name];return this;},
    addTo(m){layers.add(this);return this;},
    setOpacity(v){this.opacity=v;return this;},bringToFront(){return this;},
    isLoading(){return this.loading;},
    fire(name){if(name==='load')this.loading=false;if(name==='loading')this.loading=true;if(handlers[name])handlers[name]();}
  };
  created.push(layer);return layer;
}};
const context=vm.createContext({Date:Clock,AbortController,
  window:{addEventListener:(n,f)=>windowEvents[n]=f,removeEventListener:n=>delete windowEvents[n]},
  setTimeout:(fn,ms)=>{const id=++seq;timers.set(id,{fn,ms});return id;},clearTimeout:id=>timers.delete(id),
  setInterval:(fn,ms)=>{const id=++seq;intervals.set(id,{fn,ms});return id;},clearInterval:id=>intervals.delete(id),
  fetch:(path,opts)=>{assert.equal(path,'/api/map/radar-frame');assert.equal(opts.credentials,'same-origin');return new Promise(resolve=>requests.push({resolve,signal:opts.signal}));}
});
vm.runInContext(source,context);
assert.ok(context.radarFrameURL('202611291430').endsWith('ridge::USCOMP-N0Q-202611291430/{z}/{x}/{y}.png'));
for(const f of ['0','202611291433','202602301430','202611292460','<invalid>'])assert.throws(()=>context.radarFrameURL(f));
const ctl=context.createRadarFrameController(map,L,(s)=>status=s,l=>{active=l;});
const flush=()=>new Promise(r=>setImmediate(r));
async function respond(frame,ok=true){
  const req=requests.at(-1);
  const validTime=Number.isFinite(context.radarFrameTime(frame))?new Date(context.radarFrameTime(frame)).toISOString():'invalid';
  req.resolve({ok,json:async()=>({frame,validTime})});await flush();
}
function settle(){
  for(const [id,item] of [...timers])if(item.ms===250){timers.delete(id);item.fn();}
}
function visible(){return [...layers].filter(l=>l.opacity>0);}
function tick(){return [...intervals.values()][0].fn();}
(async()=>{
  assert.equal(requests.length,0);
  ctl.setVisible(true);await respond('202611291430');
  const a=created.at(-1);assert.equal(a.opacity,0);assert.equal(active,null);
  a.fire('load');settle();assert.equal(active,a);assert.deepEqual(visible(),[a]);assert.match(status,/Radar composite/);
  now+=5*60000;void tick();await respond('202611291435');
  const b=created.at(-1);assert.equal(b.opacity,0);assert.deepEqual(visible(),[a]);
  b.fire('tileerror');b.fire('load');settle();assert.deepEqual(visible(),[a]);assert.match(status,/retaining prior composite/);
  void tick();await respond('202611291435');const c=created.at(-1);
  events.movestart();c.fire('load');settle();assert.equal(layers.has(c),false);assert.deepEqual(visible(),[a]);
  events.moveend();const d=created.at(-1);assert.notEqual(d,c);
  d.fire('load');settle();assert.equal(active,d);assert.deepEqual(visible(),[d]);assert.equal(layers.has(a),false);
  void tick();await respond('202611291430');assert.equal(created.at(-1),d);assert.deepEqual(visible(),[d]);
  d.fire('loading');d.fire('tileerror');d.fire('load');assert.match(status,/some radar tiles unavailable/);
  void tick();await respond('invalid',false);assert.deepEqual(visible(),[d]);assert.match(status,/metadata unavailable/);
  void tick();const outstanding=requests.at(-1);ctl.setVisible(false);assert.ok(outstanding.signal.aborted);
  await respond('202611291435');assert.equal(layers.size,0);assert.equal(active,null);assert.equal(intervals.size,0);assert.equal(status,'');
  ctl.setVisible(true);await respond('202611291435');const e=created.at(-1);e.fire('load');settle();assert.equal(active,e);
  now+=31*60000;void tick();assert.equal(active,null);assert.equal(layers.size,0);await respond('invalid',false);
  ctl.setVisible(false);assert.equal(timers.size,0);assert.equal(intervals.size,0);
  console.log('Pinned radar frame lifecycle: atomic replacement, movement, errors, rollback, age and disable passed');
})().catch(e=>{console.error(e);process.exitCode=1;});

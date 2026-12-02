'use strict';
const assert=require('node:assert/strict');
const fs=require('node:fs');
const vm=require('node:vm');
const source=fs.readFileSync('web/templates/sailing.html','utf8');
const begin=source.indexOf('  function screenSpaceMarkerGroups(');
const end=source.indexOf('  function openAlertCaliforniaClusterList(',begin);
assert.ok(begin>=0&&end>begin);
const code=source.slice(begin,end);
const group=vm.runInNewContext(code+'\nscreenSpaceMarkerGroups');
const items=[{x:0,y:0},{x:29,y:0},{x:58,y:0},{x:100,y:0},{x:100,y:0}];
const sizes=(input,on,threshold)=>Array.from(group(input,on,threshold),g=>g.length);
assert.deepEqual(sizes(items,true,40),[3,2],'transitive and coincident');
assert.deepEqual(sizes(items,false,40),[1,1,1,1,1]);
assert.deepEqual(sizes(items,true,20),[1,1,1,2]);
assert.deepEqual(sizes([],true,40),[]);
assert.deepEqual(sizes([{x:-10,y:-10},{x:5,y:5}],true,40),[2]);
assert.deepEqual(sizes([{x:0,y:0},{x:40,y:0}],true,40),[1,1]);
assert.ok(source.includes('screenSpaceMarkerGroups(items,clusterMapMarkers,40)'));
assert.ok(source.includes('screenSpaceMarkerGroups(items,clusterMapMarkers,options.threshold)'));
assert.ok(source.includes('saildroneItems.forEach(function(item)'));
assert.ok(source.includes('id="map-cluster-markers" type="checkbox" checked'));
assert.ok(!source.includes('id="map-alertcalifornia-mode"'));
// Exercise actual shared layer renderer with a small deterministic Leaflet/DOM stand-in.
const attached=new Set();
function element(tag){return {tag,children:[],scrollTop:0,appendChild(child){this.children.push(child)},replaceChildren(){this.children=[]}};}
const dialog=element('dialog'),title=element('h2'),members=element('div');
dialog.open=false;dialog.showModal=function(){this.open=true;};
const nodes={'map-cluster-dialog':dialog,'map-cluster-title':title,'map-cluster-members':members};
function marker(kind,coords,options){return {kind,coords,options,
 bindPopup(content,opts){this.popup=content;this.popupOptions=opts;return this;},
 on(name,handler){this[name]=handler;return this;},
 addTo(layer){layer.markers.push(this);return this;}};}
const L={layerGroup(){return {markers:[],addTo(map){attached.add(this);return this;}}},
 circleMarker(coords,options){return marker('individual',coords,options)},
 marker(coords,options){return marker('cluster',coords,options)},
 divIcon(options){return options}};
const map={containerPointToLatLng(coords){return coords},hasLayer(layer){return attached.has(layer)},removeLayer(layer){attached.delete(layer)}};
const context=vm.createContext({L,map,document:{createElement:element,getElementById:id=>nodes[id]},clusterMapMarkers:true});
vm.runInContext(code,context);
const testItems=[{key:1,x:0,y:0,lat:0,lon:0,category:'marinas',color:'#126b91',name:'Marina',popup:()=>element('div')},
 {key:2,x:1,y:1,lat:1,lon:1,category:'fuel_docks',color:'#347a4b',name:'Fuel',popup:()=>element('div')}];
const opts={radius:9,weight:2.5,fillOpacity:.98,threshold:40,label:'marine places'};
let result=context.renderSharedMarkerLayer(testItems,null,null,opts);
assert.equal(result.layer.markers.length,1);
assert.equal(result.layer.markers[0].kind,'cluster');
assert.ok(result.layer.markers[0].options.icon.html.includes('#526471'));
assert.equal(result.layer.markers[0].popup,undefined,'cluster cannot be clipped by an anchored popup');
assert.equal(members.children.length,0,'member details are constructed only on click');
result.layer.markers[0].click({});
assert.equal(dialog.open,true);
assert.equal(title.textContent,'2 marine places');
assert.equal(members.children.length,2,'each member accessible');
assert.equal(members.children[0].children[0].textContent,'Marina');
const longList=Array.from({length:100},(_,i)=>({...testItems[0],name:'Place '+i}));
members.scrollTop=500;
context.openSharedClusterDialog(longList,'marine places');
assert.equal(title.textContent,'100 marine places');
assert.equal(members.children.length,100);
assert.equal(members.children[99].children[0].textContent,'Place 99');
assert.equal(members.scrollTop,0,'reopening resets scroll position');
const css=fs.readFileSync('web/static/theme.css','utf8');
assert.ok(css.includes('.shared-cluster-dialog[open]'));
assert.ok(css.includes('max-height:calc(100dvh - 32px)'));
assert.ok(css.includes('min-height:0;overflow-y:auto'));
assert.ok(css.includes('color:var(--ink);background:var(--panel)'));
assert.ok(source.includes('id="map-cluster-members" class="shared-cluster-members" tabindex="0"'));
assert.ok(source.includes('<form method="dialog">'));
const original=result.layer;
result=context.renderSharedMarkerLayer(testItems,result.layer,result.signature,opts);
assert.equal(result.layer,original,'unchanged grouping preserves existing popup and layer');
context.clusterMapMarkers=false;
result=context.renderSharedMarkerLayer(testItems,result.layer,result.signature,opts);
assert.equal(result.layer.markers.length,2);
assert.equal(result.layer.markers[0].options.fillColor,'#126b91');
assert.equal(result.layer.markers[0].popupOptions.className,'shared-marker-popup');
assert.ok(css.includes('.shared-marker-popup .leaflet-popup-content-wrapper'));
assert.ok(css.includes('.shared-marker-popup .leaflet-popup-tip'));
assert.ok(css.includes('.shared-marker-meta { color:var(--muted); }'));
const popupStart=source.indexOf('  function saildroneNumber(');
const popupEnd=source.indexOf('  function redrawSaildroneMarkers(',popupStart);
assert.ok(popupStart>=0&&popupEnd>popupStart);
const popupCode=source.slice(popupStart,popupEnd);
assert.ok(popupCode.includes("class='shared-marker-meta'"));
assert.ok(!popupCode.includes('#5f7380'));
assert.equal(attached.has(original),false);
const individualLayer=result.layer;
result=context.renderSharedMarkerLayer([],result.layer,result.signature,opts);
assert.equal(result.layer.markers.length,0);
assert.equal(attached.has(individualLayer),false,'disabled categories leave no visible stale markers');
console.log('Shared marker grouping, rendering and Settings wiring passed');

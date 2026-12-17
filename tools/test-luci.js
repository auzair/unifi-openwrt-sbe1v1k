// SPDX-License-Identifier: GPL-2.0-or-later
// Lightweight regression checks without an OpenWrt browser session.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const {execFileSync} = require('node:child_process');
const root = path.join(__dirname, '../packaging/luci');
const views = path.join(root, 'htdocs/luci-static/resources/view/unifi-openwrt');
const acl = JSON.parse(fs.readFileSync(path.join(root, 'root/usr/share/rpcd/acl.d/luci-app-unifi-openwrt.json')));
const methods = JSON.parse(execFileSync('sh', [path.join(root, 'root/usr/libexec/rpcd/luci.unifi-openwrt'), 'list'], {encoding:'utf8'}));
assert.deepEqual(Object.keys(methods).sort(), ['diagnostics','logs','models','status']);
assert.deepEqual(Object.keys(acl['luci-app-unifi-openwrt'].read.ubus), ['luci.unifi-openwrt']);
assert.deepEqual(acl['luci-app-unifi-openwrt'].write, {uci:['unifi-openwrt']});

const values = {};
const form = {Map: function() { this.section = () => ({tab(){},taboption(tab, type, key){ const o={choices:[],dependencies:[],depends(v){this.dependencies.push(v);},value(k,v){this.choices.push([k,v]);}};values[key]=o;return o; }}); this.render = () => values; }};
const E = (tag, attrs, children) => ({tag,attrs,children});
const view = {extend: obj => obj};
String.prototype.format = function(s) { return this.replace('%s', String(s)); };
function make(name, response, fail=false) {
	const rpc = {declare: () => () => fail ? Promise.reject(new Error('test failure')) : Promise.resolve(response)};
	const uci = {load: () => Promise.resolve(), get: (pkg, section, key) => key === 'inform_url' ? 'https://test:secret@192.0.2.1:8080/inform?token=hidden' : '10'};
	const L = {url: p => '/cgi-bin/luci/' + p};
	return new Function('view','form','rpc','E','_','poll','dom','uci','L', fs.readFileSync(path.join(views,name+'.js'),'utf8'))(view,form,rpc,E,s=>s,{add(){}},{content(){}},uci,L);
}
(async () => {
	const settings = make('settings', {text:'U7IW  UniFi AP-AC-In Wall  Wi-Fi 5  ng+na\nUHDIW  UniFi HD In Wall  Wi-Fi 5 ng+na\nU6IW  UniFi U6 In Wall  Wi-Fi 6 ng+na'});
	settings.render(await settings.load());
	assert.equal(values.model.choices.length,3);
	assert.equal(values.apply.default, '0');
	assert.equal(values.apply.readonly, true);
	assert.equal(values.portal_listen.readonly, true);
	assert.equal(values.ft_relay.default, '0');
	assert.equal(values.manage_neighbors.default, '0');
	for (const key of ['manage_neighbors', 'background_scan', 'scan_min_memory_mib', 'led_locate', 'led_blackout', 'led_mapping', 'plan_verbose']) {
		assert.ok(!values[key].readonly);
		assert.deepEqual(values[key].dependencies, []);
	}
	const devSettings = make('settings', {management_build:true, text:'U7PRO U7 Pro'});
	devSettings.render(await devSettings.load());
	assert.equal(values.apply.default, '0');
	assert.equal(values.apply.readonly, false);
	for (const key of ['portal_listen', 'ft_relay', 'mesh_uplink', 'apply_snmp', 'snmp_temperature']) {
		assert.equal(values[key].readonly, false);
		assert.deepEqual(values[key].dependencies, [{apply:'1'}]);
	}
	assert.deepEqual(values.mesh_downlink.dependencies, [{mesh_uplink:'0'}]);
	assert.ok(values.ssh_port && values.led_locate && values.profile_caps && values.ft_verbose);
	assert.equal(values.wlan_vlan_map.rows, 7);
	const status = make('status', {status:JSON.stringify({running:true,adopted:true,provisioning:'preview',updated:new Date().toISOString(),system_uptime_seconds:47898})});
	const rendered = JSON.stringify(status.render(await status.load()));
	assert.match(rendered,/Running/);
	assert.match(rendered,/13 h 18 min 18 s/);
	assert.match(rendered,/Preview only/);
	assert.match(rendered,/Runtime commands and configuration preview/);
	assert.match(rendered,/https:\/\/192\.0\.2\.1:8080\/inform/);
	assert.doesNotMatch(rendered,/secret|hidden|Proposed operations/);
	assert.doesNotMatch(rendered,/View uow logs|unifi-openwrt\/logs/);
	const cached = make('status', {status:JSON.stringify({running:true,updated:new Date().toISOString(),
		last_sample:'2025-01-01T00:00:00Z',sample_cached:true,mem_available_kib:-1})});
	const sample = JSON.stringify(cached.render(await cached.load()));
	assert.match(sample, /Cached after a collection error/);
	assert.doesNotMatch(sample, /-1 KiB/);
	const partial = make('status', {status:JSON.stringify({running:true,provisioning:'partial',updated:new Date().toISOString()})});
	assert.match(JSON.stringify(partial.render(await partial.load())),/Ethernet port profiles pending/);
	const stopped = make('status', {status:JSON.stringify({running:false,updated:'2020-01-01T00:00:00Z'})});
	assert.match(JSON.stringify(stopped.render(await stopped.load())),/Stopped/);
	const failed = make('status', {}, true);
	assert.match(JSON.stringify(failed.render(await failed.load())),/Cannot read runtime status/);
	const noStatus = make('status', {status:''});
	assert.match(JSON.stringify(noStatus.render(await noStatus.load())),/No runtime status/);
	const diag = make('diagnostics',{hardware:'test hardware',packages:'wpad-basic',preview:'PASS'});
	assert.match(JSON.stringify(diag.render(await diag.load())),/wpad-basic/);
	// A slow LuCI mount must not cancel the first pending response.
	const pendingView = make('diagnostics', {hardware:'finished', packages:'wpad'});
	let refresh;
	global.window = {setTimeout(fn) { refresh = fn; }};
	const panel = pendingView.render({pending:true});
	assert.equal(typeof refresh, 'function');
	let completed;
	panel.replaceChildren = node => { completed = node; };
	refresh();
	await new Promise(resolve => setImmediate(resolve));
	assert.match(JSON.stringify(completed), /finished/);
	delete global.window;
	const logs = make('logs',{text:'test log'});
	assert.match(JSON.stringify(logs.render(await logs.load())),/test log/);
	console.log('LuCI view and RPC contract regression checks passed');
})().catch(err => { console.error(err); process.exitCode = 1; });

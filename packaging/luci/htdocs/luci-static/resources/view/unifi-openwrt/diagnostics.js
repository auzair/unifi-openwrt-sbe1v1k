'use strict';
'require view';
'require rpc';

var read = rpc.declare({ object: 'luci.unifi-openwrt', method: 'diagnostics', expect: { '': {} }, reject: true });

return view.extend({
	load: function() { return read().catch(function(err) { return {error: String(err)}; }); },
	render: function(data) {
		if (data.pending) {
			var panel = E('div', {}, [E('h2', {}, _('Hardware and provisioning diagnostics')),
				E('p', {}, _('Collecting diagnostics…'))]);
			var self = this, deadline = Date.now() + 120000;
			function show(result) {
				panel.replaceChildren(self.render(result));
			}
			function refresh() {
				read().then(function(result) {
					if (!result.pending) show(result);
					else if (Date.now() >= deadline) show({error: _('Collection took longer than two minutes. Check uow -doctor over SSH.')});
					else window.setTimeout(refresh, 2000);
				}).catch(function(err) { show({error: String(err)}); });
			}
			window.setTimeout(refresh, 2000);
			return panel;
		}
		if (data.error) return E('p', {'class':'alert-message warning'}, _('Diagnostic RPC failed: %s').format(data.error));
		function section(title, text) { return E('div', {}, [E('h3', {}, title), E('pre', {style:'white-space:pre-wrap;overflow-wrap:anywhere'}, String(text || _('No data')))]); }
		return E('div', {}, [E('h2', {}, _('Hardware and provisioning diagnostics')),
			E('p', {}, _('Wireless configuration comes from UniFi. This page checks actual local radio, hostapd and optional package support. No packages or network settings are changed.')),
			section(_('Hardware and capabilities'),data.hardware),
			section(_('Installed wireless and optional packages'),data.packages),
			E('p', {}, _('When comparing traffic with UniFi, use the physical uplink counters for traffic crossing that link. On hardware switches, a wired client can send traffic through the uplink without passing through the Linux LAN bridge. WLAN and port counters can observe the same packets at different points.')),
			section(_('Provisioning preflight (read-only)'),data.preview),
			E('p', {}, _('Use the normal OpenWrt Software page to install optional packages. Replace a basic wpad package only over a wired management connection. Refresh this page after changes.'))]);
	},
	handleSave: null,
	handleSaveApply: null,
	handleReset: null
});

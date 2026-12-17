'use strict';
'require view';
'require rpc';
'require dom';
'require poll';

var read = rpc.declare({ object: 'luci.unifi-openwrt', method: 'logs', expect: { '': {} }, reject: true });
function fetchLogs() { return read().then(function(result) { return result.text || _('No matching log messages.'); }).catch(function(err) { return _('Log RPC failed: %s').format(String(err)); }); }

return view.extend({
	load: fetchLogs,
	render: function(text) {
		var refreshing = false;
		var output = E('pre', {style:'max-height:60vh;overflow:auto;white-space:pre-wrap;overflow-wrap:anywhere'}, text);
		var auto = E('input', {type:'checkbox'});
		var search = E('input', {type:'search', placeholder:_('Filter log lines'), 'aria-label':_('Filter log lines'), 'input':renderLines});
		function renderLines() {
			var term = search.value.trim().toLowerCase();
			var lines = term ? text.split('\n').filter(function(line) { return line.toLowerCase().indexOf(term) >= 0; }).join('\n') : text;
			dom.content(output, document.createTextNode(lines || _('No lines match the filter.')));
		}
		function refresh() {
			if (refreshing) return Promise.resolve();
			refreshing = true;
			return fetchLogs().then(function(next) {
				if (!output.isConnected || document.hidden || text === next) return;
				text = next;
				renderLines();
			}).finally(function() { refreshing = false; });
		}
		poll.add(function() { return auto.checked && output.isConnected && !document.hidden ? refresh() : Promise.resolve(); }, 10);
		return E('div', {}, [E('h2', {}, _('UniFi OpenWrt logs')),
			E('p', {}, _('Last 100 matching lines, limited to 16 KiB, from OpenWrt’s existing system log. No persistent log file is created. Review private identifiers before sharing.')),
			E('div', {style:'display:flex;align-items:center;gap:1em;flex-wrap:wrap'}, [
				E('button', {'class':'btn cbi-button cbi-button-action', 'type':'button', 'click':refresh}, _('Refresh')),
				E('label', {}, [auto, ' ', _('Refresh every 10 seconds')]),
				search
			]),
			output]);
	},
	handleSave: null,
	handleSaveApply: null,
	handleReset: null
});

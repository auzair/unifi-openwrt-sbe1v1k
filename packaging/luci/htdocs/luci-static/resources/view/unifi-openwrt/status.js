'use strict';
'require view';
'require rpc';
'require poll';
'require dom';
'require uci';

function duration(seconds) {
	if (!Number.isFinite(seconds) || seconds < 0) return _('Unknown');
	var remaining = Math.floor(seconds), parts = [];
	[[86400, _('%s d')], [3600, _('%s h')], [60, _('%s min')], [1, _('%s s')]].forEach(function(unit) {
		var count = Math.floor(remaining / unit[0]);
		remaining %= unit[0];
		if (count) parts.push(unit[1].format(count));
	});
	return parts.length ? parts.slice(0, 3).join(' ') : _('0 s');
}

function endpoint(value) {
	try {
		var url = new URL(value);
		if (url.protocol === 'http:' || url.protocol === 'https:') return url.origin + url.pathname;
	} catch (err) { /* A missing or invalid endpoint is shown as unavailable. */ }
	return _('Unavailable');
}

function configurationStatus(phase) {
	return {
		preview: _('Preview only'),
		validating: _('Checking controller settings'),
		'in-sync': _('Up to date'),
		applying: _('Applying changes'),
		confirmed: _('Changes applied and verified'),
		partial: _('Supported changes applied. Ethernet port profiles pending.'),
		blocked: _('Blocked by preflight'),
		'previously-refused': _('Blocked after an earlier failed apply'),
		'plan-error': _('Unable to prepare changes'),
		'apply-error': _('Apply failed'),
		'confirm-error': _('Could not confirm changes'),
		'low-memory': _('Waiting for available memory'),
		rollback: _('Restoring previous settings')
	}[phase] || _('Waiting for controller settings');
}

function renderStatus(s) {
	if (s && s.error) return E('p', { 'class': 'alert-message warning' }, s.error);
	if (!s || !s.updated) return E('p', {}, _('No runtime status is available. Enable the daemon in Settings.'));
	var updated = Date.parse(s.updated), age = isNaN(updated) ? null : Math.max(0, Math.round((Date.now() - updated) / 1000));
	var interval = Number(uci.get('unifi-openwrt', 'main', 'inform_every'));
	var stale = age === null || age > Math.max(90, (interval || 0) * 2);
	var daemon = s.running
		? (stale ? [_('Status stale'), '#78350f', '#fef3c7'] : [_('Running'), '#14532d', '#dcfce7'])
		: [_('Stopped'), '#7f1d1d', '#fee2e2'];
	var badge = E('span', {style: 'display:inline-block;padding:.15em .6em;border-radius:.4em;font-weight:600;color:' + daemon[1] + ';background:' + daemon[2]}, daemon[0]);
	var inform = Date.parse(s.last_successful_inform);
	var sample = Date.parse(s.last_sample);
	var sampled = Number.isFinite(sample) && sample > 0 ? new Date(sample).toLocaleString() : _('Unknown');
	var rows = [
		[_('Daemon'), badge],
		[_('Adopted'), s.adopted ? _('Yes') : _('No')],
		[_('Configured inform URL'), endpoint(uci.get('unifi-openwrt', 'main', 'inform_url'))],
		[_('Configuration mode'), s.apply ? _('Apply UniFi configuration') : _('Runtime commands and configuration preview')],
		[_('Controller settings'), configurationStatus(s.provisioning)],
		[_('Last successful inform'), Number.isFinite(inform) && inform > 0 ? new Date(inform).toLocaleString() : _('None yet')],
		[_('Last AP reading'), s.sample_cached ? _('Cached after a collection error (%s)').format(sampled) : sampled],
		[_('Consecutive inform errors'), String(s.consecutive_inform_errors || 0)],
		[_('System uptime'), duration(s.system_uptime_seconds)],
		[_('Available memory'), typeof s.mem_available_kib === 'number' && s.mem_available_kib >= 0 ? _('%s KiB').format(s.mem_available_kib) : _('Unknown')],
		[_('Boot recovery'), s.recovery_ready ? _('Ready') : _('Unavailable or not reported')],
		[_('Rollback pending'), s.rollback_pending ? _('Yes — check provisioning') : _('No')],
		[_('Status age'), duration(age)]
	];
	if (s.unresolved_rate_limits > 0) rows.push([_('Unresolved WLAN rate limits'), String(s.unresolved_rate_limits)]);
	return E('table', { 'class': 'table' }, rows.map(function(row) {
		return E('tr', { 'class': 'tr' }, [E('td', { 'class': 'td left' }, row[0]), E('td', { 'class': 'td left' }, row[1])]);
	}));
}

var callStatus = rpc.declare({ object: 'luci.unifi-openwrt', method: 'status', expect: { '': {} }, reject: true });

function readStatus() {
	return callStatus().then(function(result) {
		if (!result || typeof result.status !== 'string') return {error: _('Invalid response from the UniFi status RPC service.')};
		return result.status ? JSON.parse(result.status) : null;
	}).catch(function(err) { return {error: _('Cannot read runtime status: %s').format(String(err))}; });
}

return view.extend({
	load: function() {
		return Promise.all([readStatus(), uci.load('unifi-openwrt').catch(function() {})]).then(function(results) { return results[0]; });
	},
	render: function(s) {
		var panel = E('div', {}, [renderStatus(s)]);
		var pending;
		function visible() { return panel.isConnected && !document.hidden; }
		poll.add(function() {
			if (!visible()) return Promise.resolve();
			if (pending) return pending;
			pending = readStatus().then(function(next) {
				if (!visible()) return;
				var current = panel.firstElementChild, updated = renderStatus(next);
				if (current && current.isEqualNode(updated)) return;
				// Preserve the table and focus on stable rows. Neither table has handlers.
				if (current && current.tagName === 'TABLE' && updated.tagName === 'TABLE' &&
				    current.rows.length === updated.rows.length) {
					Array.from(updated.rows).forEach(function(row, i) {
						if (!current.rows[i].isEqualNode(row)) current.rows[i].replaceWith(row);
					});
				} else {
					dom.content(panel, updated);
				}
			}).finally(function() { pending = null; });
			return pending;
		}, 10);
		return E('div', {}, [E('h2', {}, _('UniFi OpenWrt status')),
			panel]);
	},
	handleSave: null,
	handleSaveApply: null,
	handleReset: null
});

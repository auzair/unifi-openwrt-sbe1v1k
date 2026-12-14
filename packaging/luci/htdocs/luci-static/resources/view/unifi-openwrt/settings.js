'use strict';
'require view';
'require form';
'require rpc';

var callModels = rpc.declare({ object: 'luci.unifi-openwrt', method: 'models', expect: { '': {} }, reject: true });

return view.extend({
	load: function() { return callModels().catch(function() { return {}; }); },
	render: function(catalog) {
		var m = new form.Map('unifi-openwrt', _('UniFi OpenWrt'),
			_('Telemetry mode leaves OpenWrt in control. Management requires a development build and explicit opt-in.'));
		var s = m.section(form.NamedSection, 'main', 'unifi', _('Local settings'));
		s.tab('general', _('General'));
		s.tab('features', _('Features'));
		s.tab('wireless', _('Wireless'));
		s.tab('advanced', _('Advanced'));
		var management = catalog && catalog.management_build === true;
		var control = ['apply','portal_listen','apply_snmp','snmp_temperature','ft_relay','mesh_uplink','mesh_downlink','background_scan','scan_min_memory_mib','force_11k','ft_verbose','locate_beep','led_idle','led_locate','led_blackout','led_mapping','legacy_port_profiles','legacy_auto_trunk','wlan_vlan_map','plan_verbose'];
		function restrict(f, key) { if (control.indexOf(key) >= 0) { f.readonly = !management; f.depends(key === 'mesh_downlink' ? {telemetry_only: '0', mesh_uplink: '0'} : {telemetry_only: '0'}); } return f; }
		function flag(tab, key, title, description, initial) {
			var f = s.taboption(tab, form.Flag, key, title, description);
			f.default = initial ? '1' : '0'; f.rmempty = false;
			return restrict(f, key);
		}
		function value(tab, key, title, description, initial) {
			var f = s.taboption(tab, form.Value, key, title, description);
			if (initial != null) f.default = initial;
			return restrict(f, key);
		}
		flag('general', 'enabled', _('Enable daemon'), _('Allow this device to inform the UniFi controller.'), false);
		var u = value('general', 'inform_url', _('Inform URL'), _('Controller inform endpoint, including port and /inform.'), null);
		u.placeholder = 'http://192.0.2.1:8080/inform';
		u.rmempty = false;
		u.validate = function(section_id, v) {
			try { var url = new URL(v); return (url.protocol === 'http:' || url.protocol === 'https:') && url.hostname && !url.username && !url.password ? true : _('Enter an HTTP or HTTPS inform URL without credentials.'); }
			catch (e) { return _('Enter a valid inform URL.'); }
		};
		var model = value('general', 'model', _('Adopted model'), _('Existing adopted devices should retain their model. A different model may require adoption again.'), 'U7PRO');
		var count = 0;
		String(catalog && catalog.text || '').split('\n').forEach(function(line) {
			var match = line.match(/^([A-Za-z0-9]+)\s+(.+)$/);
			if (match) { model.value(match[1], match[1] + ' — ' + match[2].replace(/\s+/g, ' ')); count++; }
		});
		if (!count) { model.description = _('Model catalogue unavailable. Enter an existing model code; verify the RPC service in Diagnostics.'); model.value('U7PRO', 'U7PRO'); }
		value('general', 'hostname', _('Local device name'), _('Optional name before the controller assigns one.'), null);
		var telemetry = flag('general', 'telemetry_only', _('Telemetry only'), _('Report hardware and clients while preserving OpenWrt configuration.'), true); telemetry.readonly = !management;
		value('general', 'wlan_ids', _('WLAN ID mapping'), _('Optional SSID=ID pairs for existing WLANs.'), null);
		value('advanced', 'state_dir', _('Agent state directory'), _('Private adoption state and controller replies.'), '/etc/unifi-openwrt/state');
		flag('general', 'apply', _('Apply UniFi configuration'), _('Leave this off to keep reporting to UniFi while you review proposed changes in Diagnostics. Turn it on to let UniFi update supported OpenWrt settings such as WLANs, radio settings and VLAN bridges. Applying changes can briefly interrupt Wi-Fi or network access. Use a wired management connection.'), false);
		value('features', 'portal_listen', _('Guest portal listener'), _('Optional redirect endpoint, for example :8882. Requires Apply UniFi configuration.'), null);
		flag('features', 'apply_snmp', _('Manage SNMP independently'), _('Requires an installed SNMP agent and explicit controller credentials.'), false);
		flag('features', 'snmp_temperature', _('SNMP temperature extension'), _('Expose available hardware temperature sensors via the optional SNMP extension.'), false);
		flag('wireless', 'profile_caps', _('Report adopted model capabilities'), _('UniFi uses the selected model’s advertised capabilities to decide which controls to show. Enabling this can expose additional Wi-Fi or radio settings. OpenWrt still applies only settings supported by its radios and software. Use the default unless you are troubleshooting missing or misleading controller options.'), true);
		flag('wireless', 'ft_relay', _('Fast roaming relay'), _('Supports compatible 802.11r configuration. See Diagnostics for hostapd capabilities.'), false);
		flag('wireless', 'mesh_uplink', _('Mesh Connect'), _('Allows this AP to connect to a compatible UniFi Mesh Parent over Wi-Fi when Ethernet is unavailable. Also enable Mesh Connect for this AP in UniFi Network.'), false);
		var parentMesh = flag('wireless', 'mesh_downlink', _('Mesh Parent (experimental)'), _('Keep this AP connected by Ethernet. Enable site meshing and Mesh Parent for this AP in UniFi Network. Turn off Mesh Connect here. When UniFi sends a mesh downlink configuration, the provisioning preview lists a hidden 5 GHz network. Applying that configuration lets a test AP connect to the native LAN over WDS. For this test, connect the child and its clients to the native LAN.'), false);
		flag('wireless', 'background_scan', _('Background RF scanning'), _('Periodically looks for nearby access points to populate Wi-Fi neighbour reports. Background scans skip radios serving clients or a mesh uplink and pause when available RAM falls below the configured limit.'), true);
		var scanMemory = value('wireless', 'scan_min_memory_mib', _('Minimum available RAM for background scans (MiB)'), _('Leave at 16 MiB for normal operation. Lower this only if background scans are repeatedly skipped and the AP is stable under load. A value of 0 disables the memory check for background scans. The separate provisioning memory check still applies.'), '16');
		scanMemory.datatype = 'uinteger';
		flag('wireless', 'force_11k', _('802.11k on every WLAN'), _('Neighbour reports even when the controller leaves them off. Needs the full wpad.'), false);
		flag('wireless', 'ft_verbose', _('Fast roaming trace'), _('Temporary detailed roaming logs.'), false);
		flag('features', 'locate_beep', _('Locate beep'), _('Only supported on devices with a speaker.'), true);
		var idle = value('features', 'led_idle', _('Idle LED effect'), _('Rainbow is supported only on compatible RGB hardware.'), null); idle.value('', _('Default')); idle.value('rainbow', _('Rainbow'));
		var loc = value('features', 'led_locate', _('Locate LEDs'), _('All, status only, or comma-separated sysfs LED names.'), 'all');
		loc.value('all', _('All supported LEDs')); loc.value('status', _('Status LEDs only'));
		value('features', 'led_blackout', _('LED blackout'), _('Use all or comma-separated activity LED names; empty leaves activity LEDs alone.'), null);
		value('advanced', 'led_mapping', _('Status LED mapping'), _('Optional comma-separated sysfs names. Empty selects automatically.'), null);
		flag('advanced', 'legacy_port_profiles', _('Apply legacy Ethernet VLAN profiles'), _('Apply explicit native and tagged VLANs to identified downlink ports. Requires automatic legacy VLAN trunks.'), false);
		flag('advanced', 'legacy_auto_trunk', _('Automatic legacy VLAN trunks'), _('Opt in only after checking upstream tagged VLAN allowance. Existing management membership is preserved.'), false);
		var map = s.taboption('advanced', form.TextValue, 'wlan_vlan_map', _('Explicit WLAN VLAN mapping'), _('Optional JSON array of id, ssid and vlan (0 means native). Use only when controller bridge memberships are ambiguous.'));
		restrict(map, 'wlan_vlan_map');
		map.rows = 7;
		map.validate = function(section_id, v) {
			if (!v) return true;
			try { var rows = JSON.parse(v), ids = Object.create(null); if (!Array.isArray(rows)) throw 0; for (var i = 0; i < rows.length; i++) { var r = rows[i]; if (!r || typeof r.id !== 'string' || !r.id || typeof r.ssid !== 'string' || !r.ssid || !Number.isInteger(r.vlan) || r.vlan < 0 || r.vlan > 4094 || Object.prototype.hasOwnProperty.call(ids, r.id)) throw 0; ids[r.id] = true; } return true; }
			catch (e) { return _('Enter a valid JSON WLAN mapping with unique IDs and VLANs from 0 to 4094.'); }
		};
		value('advanced', 'uplink_port', _('Uplink override'), _('Physical management uplink on the SBE1V1K.'), 'wan');
		var ssh = value('advanced', 'ssh_port', _('Adoption SSH responder port'), _('The controller uses this dedicated port for adoption.'), '2222'); ssh.datatype = 'port';
		var console = value('advanced', 'console', _('Additional adoption source'), _('Optional additional controller source address.'), null); console.datatype = 'ip4addr';
		var hw = value('advanced', 'hw_caps', _('Hardware capability override'), _('Advanced model capability bitmap; 0 uses model defaults.'), '0'); hw.datatype = 'uinteger';
		var h = value('advanced', 'history_keep', _('Configuration history'), _('Retained historical controller configurations, capped at 256 KiB.'), '3'); h.datatype = 'range(0,20)';
		var interval = value('advanced', 'inform_every', _('Maximum normal inform interval'), _('Seconds, or 0 to follow the controller. Lower values consume more resources.'), '0'); interval.datatype = 'range(0,300)';
		flag('advanced', 'plan_verbose', _('Verbose provisioning logs'), _('Enable temporarily for diagnostics.'), false);
		flag('advanced', 'inform_trace', _('Inform timing trace'), _('Enable temporarily for diagnostics.'), false);
		return m.render();
	}
});

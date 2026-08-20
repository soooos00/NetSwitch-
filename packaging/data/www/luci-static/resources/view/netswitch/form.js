'use strict';
'require view';
'require form';
'require fs';

return view.extend({
	render: function() {
		var m, s, o;

		m = new form.Map('netswitch', _('校园网自动认证'), _('NetSwitch 校园网认证守护进程：当网络断开时自动进行校园网登录认证。'));

		s = m.section(form.TypedSection, 'main', _('基本设置与运行状态'));
		s.anonymous = true;
		s.addremove = false;

		o = s.option(form.DummyValue, '_status', _('服务运行状态'));
		o.rawhtml = true;
		o.load = function(section_id) {
			return L.resolveDefault(fs.read('/tmp/netswitch.status'), '{}').then(function(t) {
				var st = {};
				try { st = JSON.parse(t); } catch(e) {}
				var rows = [
					['启用自动认证', st.enabled ? '是' : '否'],
					['WAN 口状态', st.wan_up ? '上线' : '下线'],
					['网络连接', st.connected ? '正常' : '断开'],
					['最近检查', st.last_check || '-'],
					['最近认证', st.last_auth || '-']
				];
				var html = '<div style="margin:4px 0">';
				for (var i = 0; i < rows.length; i++) {
					html += '<div style="padding:3px 0;white-space:nowrap">'
						+ '<span style="display:inline-block;width:120px;opacity:0.7">' + rows[i][0] + '</span>'
						+ '<b>' + rows[i][1] + '</b>'
						+ '</div>';
				}
				html += '</div>';
				return html;
			});
		};

		o = s.option(form.Flag, 'enabled', _('启用自动认证'));
		o.optional = false;
		o.default = '0';

		o = s.option(form.Value, 'username', _('校园网账号'));
		o.optional = true;
		o.rmempty = true;

		o = s.option(form.Value, 'password', _('校园网密码'));
		o.optional = true;
		o.password = true;
		o.rmempty = true;

		return m.render();
	}
});

# SPDX-License-Identifier: GPL-2.0-or-later
#
# OpenWrt SDK recipe for the Askey SBE1V1K UniFi service.
# Use UOW_SRC_DIR to point at the checkout when building from a feed.

include $(TOPDIR)/rules.mk

PKG_NAME:=unifi-openwrt-sbe1v1k
PKG_VERSION:=0.3.1
PKG_RELEASE:=1

PKG_MAINTAINER:=
PKG_LICENSE:=GPL-2.0-or-later
PKG_LICENSE_FILES:=LICENSE

PKG_BUILD_DEPENDS:=golang/host
PKG_BUILD_PARALLEL:=1
PKG_BUILD_FLAGS:=no-mips16

GO_PKG:=github.com/auzair/unifi-openwrt-sbe1v1k
GO_PKG_BUILD_PKG:=github.com/auzair/unifi-openwrt-sbe1v1k/cmd/uow

UOW_SRC_DIR?=$(realpath $(CURDIR)/../../..)

include $(INCLUDE_DIR)/package.mk
include $(TOPDIR)/feeds/packages/lang/golang/golang-package.mk

define Package/unifi-openwrt-sbe1v1k
  SECTION:=net
  CATEGORY:=Network
  SUBMENU:=Wireless
  TITLE:=UniFi integration for the Askey SBE1V1K
  URL:=https://github.com/auzair/unifi-openwrt-sbe1v1k
  CONFLICTS:=unifi-openwrt
  DEPENDS:=$(GO_ARCH_DEPENDS) @TARGET_qualcommbe_ipq95xx +lldpd +ethtool +rpcd-mod-iwinfo +jsonfilter
endef

define Package/unifi-openwrt-sbe1v1k/description
  Report Askey SBE1V1K radios, stations and Ethernet ports to UniFi Network.
  Disabled by default. Once enabled, runtime commands are active even in preview.
endef

define Package/unifi-openwrt-sbe1v1k/conffiles
/etc/config/unifi-openwrt
/etc/unifi-openwrt/
endef

ifeq ($(PKG_SOURCE_PROTO),)
define Build/Prepare
	$(INSTALL_DIR) $(PKG_BUILD_DIR)/packaging
	$(CP) $(UOW_SRC_DIR)/go.mod $(UOW_SRC_DIR)/go.sum \
		$(UOW_SRC_DIR)/cmd $(UOW_SRC_DIR)/internal $(PKG_BUILD_DIR)/
	$(CP) $(UOW_SRC_DIR)/packaging/files $(PKG_BUILD_DIR)/packaging/
	-$(CP) $(UOW_SRC_DIR)/LICENSE $(PKG_BUILD_DIR)/
endef
endif

define Package/unifi-openwrt-sbe1v1k/install
	$(INSTALL_DIR) $(1)/usr/bin $(1)/etc/init.d $(1)/etc/config
	$(INSTALL_BIN) $(GO_PKG_BUILD_BIN_DIR)/uow $(1)/usr/bin/uow
	$(INSTALL_BIN) $(PKG_BUILD_DIR)/packaging/files/etc/init.d/unifi-openwrt $(1)/etc/init.d/
	$(INSTALL_BIN) $(PKG_BUILD_DIR)/packaging/files/etc/init.d/unifi-openwrt-recover $(1)/etc/init.d/
	$(INSTALL_DIR) $(1)/usr/libexec
	$(INSTALL_BIN) $(PKG_BUILD_DIR)/packaging/files/usr/libexec/uow-rollback $(1)/usr/libexec/
	$(INSTALL_CONF) $(PKG_BUILD_DIR)/packaging/files/etc/config/unifi-openwrt $(1)/etc/config/
endef

define Package/unifi-openwrt-sbe1v1k/preinst
#!/bin/sh
[ -z "$${IPKG_INSTROOT}" ] || exit 0
[ -f /etc/config/unifi-openwrt ] || exit 0
[ ! -e /etc/unifi-openwrt/rollback/pending ] || { echo 'unifi-openwrt: persistent rollback pending' >&2; exit 1; }
for f in /tmp/unifi-rollback-*.sh; do
	[ -f "$$f" ] || continue
	id=$${f#/tmp/unifi-rollback-}; id=$${id%.sh}
	[ -f "/tmp/unifi-ok-$$id" ] || { echo 'unifi-openwrt: provisioning rollback pending; retry after it finishes' >&2; exit 1; }
done
uci set unifi-openwrt.main.apply=0 || exit 1
uci -q delete unifi-openwrt.main.telemetry_only || true
for key in mesh_uplink mesh_downlink ft_relay apply_snmp snmp_temperature; do uci set "unifi-openwrt.main.$$key=0" || exit 1; done
uci -q delete unifi-openwrt.main.portal_listen || true
uci commit unifi-openwrt || exit 1
if [ -x /etc/init.d/unifi-openwrt ] && pidof uow >/dev/null 2>&1; then
	/etc/init.d/unifi-openwrt stop || true
fi
for i in 1 2 3 4 5; do
	pidof uow >/dev/null 2>&1 || exit 0
	sleep 1
done
echo 'unifi-openwrt: daemon still running; stop it and retry upgrade' >&2
exit 1
endef

# Also used by tools/mkapk.sh.
define Package/unifi-openwrt-sbe1v1k/postinst
#!/bin/sh
[ -z "$${IPKG_INSTROOT}" ] || exit 0
case "$$(/usr/bin/uow -capabilities 2>/dev/null)" in
  *'"management_build":true'*) /etc/init.d/unifi-openwrt-recover enable || exit 1;;
esac
if [ "$$(uci -q get unifi-openwrt.main.enabled)" = 1 ]; then
	/etc/init.d/unifi-openwrt restart
else
	echo 'Set the inform URL, WLAN IDs and enabled flag in /etc/config/unifi-openwrt.'
fi
exit 0
endef

define Package/unifi-openwrt-sbe1v1k/postrm
#!/bin/sh
[ -n "$${IPKG_INSTROOT}" ] || [ ! -d /etc/unifi-openwrt ] || echo 'Retained private state in /etc/unifi-openwrt.'
exit 0
endef

$(eval $(call GoBinPackage,unifi-openwrt-sbe1v1k))
$(eval $(call BuildPackage,unifi-openwrt-sbe1v1k))

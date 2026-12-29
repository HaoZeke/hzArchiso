#!/usr/bin/env bash
# shellcheck disable=SC2034

iso_name="hzlinux"
iso_label="HZLIN_$(date --date="@${SOURCE_DATE_EPOCH:-$(date +%s)}" +%Y%m)"
iso_publisher="HaoZeke <https://github.com/HaoZeke>"
iso_application="HaoZeke Arch Linux Live/Rescue ISO"
iso_version="$(date --date="@${SOURCE_DATE_EPOCH:-$(date +%s)}" +%Y.%m.%d)"
install_dir="arch"
buildmodes=('iso')
bootmodes=('bios.syslinux' 'uefi.systemd-boot')
arch="x86_64"
pacman_conf="pacman.conf"
airootfs_image_type="squashfs"
airootfs_image_tool_options=('-comp' 'zstd' '-Xcompression-level' '19' '-b' '1M')
bootstrap_tarball_compression=('zstd' '-c' '-T0' '--auto-threads=logical' '--long' '-19')
file_permissions=(
  ["/etc/shadow"]="0:0:400"
  ["/etc/sudoers.d/hz-live"]="0:0:440"
  ["/root"]="0:0:750"
  ["/root/.automated_script.sh"]="0:0:755"
  ["/root/customize_airootfs.sh"]="0:0:755"
  ["/etc/systemd/scripts/choose-mirror"]="0:0:755"
  ["/usr/local/bin/hz-install"]="0:0:755"
  ["/usr/local/bin/hz-install-tui"]="0:0:755"
  ["/usr/local/lib/hzarchiso/linux-rg-archiso-profile"]="0:0:755"
  ["/usr/local/lib/hzarchiso/hz-luks-discard"]="0:0:755"
  ["/usr/local/lib/hzarchiso/hz-drop-hzlinuxrg-repo"]="0:0:755"
  ["/usr/local/bin/hz-private-bootstrap"]="0:0:755"
  ["/usr/local/bin/hz-persist-ctl"]="0:0:755"
  ["/etc/systemd/system-generators/hz-persist-generator"]="0:0:755"
  ["/usr/local/bin/choose-mirror"]="0:0:755"
  ["/usr/local/bin/Installation_guide"]="0:0:755"
  ["/usr/local/bin/livecd-sound"]="0:0:755"
)

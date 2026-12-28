#!/bin/bash

set -e -u

USER=hzlinarch

sed -i 's/#\(en_US\.UTF-8\)/\1/' /etc/locale.gen
locale-gen

ln -sf /usr/share/zoneinfo/UTC /etc/localtime

usermod -s /usr/bin/zsh root
cp -aT /etc/skel/ /root/
chmod 700 /root

sed -i "s/#Server/Server/g" /etc/pacman.d/mirrorlist
sed -i 's/#\(Storage=\)auto/\1volatile/' /etc/systemd/journald.conf

sed -i 's/#\(HandleSuspendKey=\)suspend/\1ignore/' /etc/systemd/logind.conf
sed -i 's/#\(HandleHibernateKey=\)hibernate/\1ignore/' /etc/systemd/logind.conf
sed -i 's/#\(HandleLidSwitch=\)suspend/\1ignore/' /etc/systemd/logind.conf

# Make a user. useradd leaves the password locked, and it stays that way: the
# consoles and the greeter log in by themselves, and sshd takes keys only.
if ! id "$USER" >/dev/null 2>&1; then
  useradd -m -g users -G \
    "video,wheel,adm,audio,floppy,log,network,rfkill,scanner,storage,optical,power,wheel" \
    -s /usr/bin/zsh "$USER"
fi
if ! id greeter >/dev/null 2>&1; then
  useradd -r -M -G video -s /usr/bin/nologin greeter
fi
cp -aT /etc/skel/ "/home/$USER"
chmod -R 751 "/home/$USER"
chown -R "$USER" "/home/$USER"

systemctl enable pacman-init.service choose-mirror.service

# Added
systemctl enable NetworkManager.service \
    greetd.service \
    nftables.service \
    thermald.service \
    udisks2.service

systemctl set-default graphical.target

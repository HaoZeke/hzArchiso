##
# Builder
#
# @file
# @version 0.1

# Makefile Variables

buildDir=hzLinux
workDir=work
outDir=out
installerDir=installer/hz-install-tui
tuiBin=$(buildDir)/airootfs/usr/local/bin/hz-install-tui
repoDir=/repo/hzarchiso


.PHONY: check
check:
	./scripts/hzarchiso-profile-check $(buildDir)
	./scripts/hz-profile-select-selftest
	./scripts/hz-install-selftest
	./scripts/hz-luks-discard-selftest
	./scripts/hzarchiso-usability-selftest $(buildDir)
	./scripts/hzarchiso-profile-check-selftest
	./scripts/hzarchiso-aur-repo-check-selftest
	./scripts/hzarchiso-aur-repo-build-selftest
	./scripts/hz-persist-selftest
	./scripts/hzarchiso-linux-rg-selftest
	./scripts/hzarchiso-live-selftest $(buildDir)

# Formats loopback images, so it needs root, loop devices and dm-crypt.
.PHONY: persist-check
persist-check:
	sudo ./scripts/hz-persist-selftest --live

.PHONY: aur-repo
aur-repo:
	./scripts/hzarchiso-aur-repo-build $(repoDir)

.PHONY: repo-check
repo-check:
	./scripts/hzarchiso-aur-repo-check $(repoDir) aurpkgs.txt

.PHONY: tui
tui:
	cd $(installerDir) && go build -buildvcs=false -trimpath -ldflags="-s -w" -o ../../$(tuiBin) .

.PHONY: tui-test
tui-test:
	cd $(installerDir) && go test ./...

.PHONY: tui-check
tui-check: tui-test tui
	./scripts/hz-install-tui-selftest

# HZARCHISO_LINUX_RG_DIR adds linux-rg as an optional second live kernel.
.PHONY: build
build: tui check repo-check
	./scripts/hzarchiso-mkarchiso $(buildDir) $(workDir) $(outDir)

.PHONY: install
install: build

.PHONY: clean
clean:
	sudo rm -rf -- $(workDir) $(outDir)

# end

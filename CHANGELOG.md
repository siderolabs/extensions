## [Talos System Extensions 1.15.0](https://github.com/siderolabs/extensions/releases/tag/v1.15.0) (2026-12-23)

Welcome to the v1.15.0 release of Talos System Extensions!

See [Talos Linux documentation](https://docs.siderolabs.com/talos/v1.14/build-and-extend-talos/custom-images-and-development/system-extensions) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### EROFS

New `erofs` extension provides the kernel module for the [EROFS](https://erofs.docs.kernel.org/) (Enhanced Read-Only File System) filesystem.
Only the kernel driver is shipped, userspace tools (`erofs-utils`) are not included.


### NVIDIA LTS Branch

NVIDIA LTS was updated to 620.x, which removes nonfree build of the NVIDIA drivers.
Image Factory on upgrade from previous versions of Talos will replace the nonfree-LTS extension with open-source-LTS extension, which is the only supported variant of the LTS branch.
Starting with driver 620, NVIDIA Fabric Manager has a standalone version (2.0.x), so `nvidia-fabricmanager-lts` now bundles
Fabric Manager 2.0.0.rel106 together with the `libnvidia-fmdrv` library from the 620.70.06 driver, as described in the
[Fabric Manager User Guide](https://docs.nvidia.com/datacenter/tesla/fabric-manager-user-guide/index.html).


### NVIDIA New Feature Branch

New `nvidia-open-gpu-kernel-modules-new-feature`, `nvidia-container-toolkit-new-feature` and `nvidia-fabricmanager-new-feature`
extensions track the NVIDIA "new feature" driver branch (615.x), in addition to the existing `lts` and `production` variants.
Only the open-source kernel modules are provided for this branch, as NVIDIA does not ship a proprietary build of 615.x.


### Component Updates

acr-credential-provider: 1.37.6
ceph: 21.3.0
cloud-provider-aws: v1.37.5
cloudflared: 2026.12.0
crun: 1.31
ctr: 2.3.9
drbd: 9.3.5
ecr-credential-provider: 1.37.1
fuse: 3.18.3
gvisor: 20261207.1
hailort v5: 5.5.0
harbor-credential-provider: 0.2.0
hyperv-guest-agent: 7.3
Intel u-code: 20261110
kata-containers: 4.4.0
libvirt: 12.10.0
libxml2: 2.15.4
Linux firmware: 20261124
metal-agent: 0.1.7
nebula: 1.12.0
netbird: 0.85.0
newt: 1.22.1
NVIDIA gdrdrv: 2.7
NVIDIA LTS: 620.70.10
NVIDIA Production: 595.112.13
NVIDIA New Feature: 615.71.10
Open-iSCSI: 2.1.13
px-fuse: d87193e0eeaff563426c79de5dabdedfcbc98633
qemu: 11.1.4
qemu-guest-agent: 11.1.4
spin: 0.28.0
stargz-snapshotter: 0.19.1
tailscale: 1.106.4
tenstorrent: 2.12.0
youki: 0.8.0
xdma-driver: a918c51
zfs: 2.4.5


### Contributors

* Andrey Smirnov
* Noel Georgi
* Maja Bojarska
* Mateusz Urbanek
* Alexander Schwankner
* Justin Garrison
* Angelos Petheriotis
* Dennis Docter
* Dmitrii Sharshakov
* Joakim Nohlgård
* Kendall Tauser
* Mateusz Urbanek
* Max Makarov
* Utku Ozdemir
* saguila
* Ben
* Calin Stefan
* Christian A. Jacobsen
* Christoph Engelbert (noctarius)
* Clément Péron
* Coffee☕️
* Etienne Perot
* Evan Champion
* Fred Heinecke
* GitBluub
* Jake Watson
* Jarrad S
* Jiri Tyr
* Johan Thomsen
* Joni Virtanen
* Licia Seiker
* Matthew Kelch
* Maxime Louet
* Neil Levien
* Pranav Patil
* Prasanth Baskar
* Rijul Gupta
* Rokoucha
* Ruk Doe
* Ryuki Maruyama
* Sacha Weatherstone
* Scott Vandiver
* Simon Ostendorf
* Steffen Windoffer
* Steve Wills
* Steven Kreitzer
* Tom Plant
* domitoridesu
* nahsi
* usman.malik_ext
* zavermax

### Changes
<details><summary>106 commits</summary>
<p>

* [`7fd70d13`](https://github.com/siderolabs/extensions/commit/7fd70d134bce07a8289cc6449a56e6c1276ff47f) chore: rekres the makefile
* [`3545d583`](https://github.com/siderolabs/extensions/commit/3545d583f3ac69f658692740816b97d62c542260) feat: sync pkgs, ctr 2.3.9
* [`0bc4d75e`](https://github.com/siderolabs/extensions/commit/0bc4d75ec0eee3c4b0e5e6713d01e1a9821efddf) feat: add in aws-neuron kernel module
* [`f54464a9`](https://github.com/siderolabs/extensions/commit/f54464a904510418c499e2317211f8735bac6869) chore: move util-linux-tools, nfs-utils and multipath-tools to core
* [`5809fa99`](https://github.com/siderolabs/extensions/commit/5809fa993a1ae673b1135188a5b46127b4c0488e) fix: make fabric manager 2.0 libraries loadable in the container
* [`8e29109d`](https://github.com/siderolabs/extensions/commit/8e29109dc80536448d010db731df2f4d7e30d2c2) test: verify shared library resolution in fabric manager containers
* [`4124e3dc`](https://github.com/siderolabs/extensions/commit/4124e3dcf80487ad3fe7f8ecb4c575ce22235ff6) fix(netbird): include iptables tooling in service rootfs
* [`ed232f40`](https://github.com/siderolabs/extensions/commit/ed232f4000fe0d5ee92ef1fe25dd54cae7e9dc0b) chore: don't ship kernel module index files in module extensions
* [`c2749803`](https://github.com/siderolabs/extensions/commit/c2749803254769b6532bfcb7fd25e0c2614aebf5) chore: sync pkgs
* [`ab191212`](https://github.com/siderolabs/extensions/commit/ab191212ae6e492effc092bf4165516c55deefd2) release(v1.15.0-rc.0): prepare release
* [`715b3dd9`](https://github.com/siderolabs/extensions/commit/715b3dd97f780f2775b6a2ad2e69ef1f77da9e1b) feat: update dependencies
* [`de85b134`](https://github.com/siderolabs/extensions/commit/de85b1344c79900cf69bc98dc6ad2f50068505ca) feat: update ZFS to 2.4.5
* [`c115d2ae`](https://github.com/siderolabs/extensions/commit/c115d2ae33c46e9cf52a6e7f321e13cf2df6b20c) fix: serialize glibc install
* [`281ffb93`](https://github.com/siderolabs/extensions/commit/281ffb93e388fafd154f8afd74edc8475cb16d38) feat: bump dependencies
* [`94fed20b`](https://github.com/siderolabs/extensions/commit/94fed20b69f3419b38faabea90c2eeeadd5b5937) feat: add nvidia-tegra-nvgpu extension for Jetson Orin
* [`b71e42d1`](https://github.com/siderolabs/extensions/commit/b71e42d1b0bbbff77728d2b8a9cfb4a9dc5bc548) feat: add erofs extension
* [`3875764d`](https://github.com/siderolabs/extensions/commit/3875764d7b37f44c83ad3e8c1968a5d954d59466) feat: build qemu with libpng
* [`16272bcb`](https://github.com/siderolabs/extensions/commit/16272bcbffeeff7bb054e73ae451bcfe3e67e0f4) release(v1.15.0-beta.1): prepare release
* [`c9b99b92`](https://github.com/siderolabs/extensions/commit/c9b99b920e43afa67814afae2e02e045df5de881) feat: update Linux firmware 20261124
* [`3bee0aed`](https://github.com/siderolabs/extensions/commit/3bee0aede3a170c890a78375660c9ae554a2b6c2) feat: update pkgs and tools
* [`53d36380`](https://github.com/siderolabs/extensions/commit/53d363801e3724cb22da0aeb0407a33a62561839) feat: update dependencies
* [`5151cf34`](https://github.com/siderolabs/extensions/commit/5151cf34df83128ce1618cb13b0f91c75b8f49e3) feat: uodate DRBD to 9.3.5
* [`b224ff45`](https://github.com/siderolabs/extensions/commit/b224ff4509761edcb726b1aa787376e919b24409) fix(ci): grype scan and reproducibility targets
* [`bd31d87c`](https://github.com/siderolabs/extensions/commit/bd31d87cb9a50d3f7b33ea42395c500cef336034) feat: update Intel u-code to 20261110
* [`29618ada`](https://github.com/siderolabs/extensions/commit/29618ada740b9c39b180817e064325a11eeafb3b) feat: sync with latest pkgs
* [`f52218c0`](https://github.com/siderolabs/extensions/commit/f52218c0f7482d0b5bcf26b031270b683a63c753) fix: nvidia fabric manager build with Go 1.27.4
* [`3ebc2b47`](https://github.com/siderolabs/extensions/commit/3ebc2b47dc729d809e1d8939f7e07a475f431dfb) fix: build of soci-snapshotter with Go 1.26.11
* [`52d96faa`](https://github.com/siderolabs/extensions/commit/52d96faaeea091f655cb8ae0ab3c1038578ae153) feat: update Go to 1.27.4
* [`b24d69ee`](https://github.com/siderolabs/extensions/commit/b24d69ee70361e081990672bf10aa4691e500058) fix(gvisor): install the official release binaries
* [`8db133ae`](https://github.com/siderolabs/extensions/commit/8db133ae509f67480f6973f302eab062b8a3b3d6) release(v1.15.0-beta.0): prepare release
* [`70bdada8`](https://github.com/siderolabs/extensions/commit/70bdada873ce16a6591d02c37cefa30643384b7d) chore: sync pkgs & tools
* [`d1acc64e`](https://github.com/siderolabs/extensions/commit/d1acc64eebe20b3caa6704872af9e7fa17d10221) feat: update tools/pkgs
* [`d66154d8`](https://github.com/siderolabs/extensions/commit/d66154d882d8e683151cd126b89e42beda785711) fix: add one more sidecar to gvisor build
* [`e5a1af71`](https://github.com/siderolabs/extensions/commit/e5a1af7154daf85207878b0b2ebe24c235b70e85) fix: install amd-npu firmware under the names the driver requests
* [`224af5b7`](https://github.com/siderolabs/extensions/commit/224af5b7d88a37b26979388e6795cb1bde68babd) feat: update virtualization components
* [`4910f07b`](https://github.com/siderolabs/extensions/commit/4910f07bf82fff52e0a95126b6e0f1e187c44e99) feat: update backportable dependencies
* [`af5a9f72`](https://github.com/siderolabs/extensions/commit/af5a9f7230b012934c02a16849694ef73047aa38) feat: add ACR credential provider
* [`ae2e4ed5`](https://github.com/siderolabs/extensions/commit/ae2e4ed566b99bc59ab0f74a8c1c753675e5e3b6) feat: add kubelet-credential-provider-vault extension
* [`0ebe9e31`](https://github.com/siderolabs/extensions/commit/0ebe9e3191a60697dc3071068972b2859972ff24) feat: add amd-npu extension
* [`8f31f100`](https://github.com/siderolabs/extensions/commit/8f31f100b24c652c693ef85f72790f5100e820a7) feat(nfs-server): honor non-port daemon configuration
* [`7ab5c88f`](https://github.com/siderolabs/extensions/commit/7ab5c88fa0b318bb284f27f30a24767908a0f78e) fix(nfs-server): wait for declared export backing mounts
* [`305535ad`](https://github.com/siderolabs/extensions/commit/305535ad647d18ab19dae037f9e32377bf08b269) feat: add dvb-usb-dvbsky extension for DVBSky USB DVB devices
* [`863e9079`](https://github.com/siderolabs/extensions/commit/863e90798a881eda4425827bad3d4ddea90e76e9) feat: update backportable dependencies
* [`2c96f83d`](https://github.com/siderolabs/extensions/commit/2c96f83d634710ea1c6a0c19137708c535a2c426) feat: update libvirt to 12.8.0
* [`6cc55966`](https://github.com/siderolabs/extensions/commit/6cc5596605851748cae34dcf1d232c43fdb7afbb) feat: catch up with pkgs/tools updates
* [`578c50a1`](https://github.com/siderolabs/extensions/commit/578c50a1a90d14f149e6aa663746aee6760184d4) feat: update NVIDIA drivers
* [`8f2dc1bb`](https://github.com/siderolabs/extensions/commit/8f2dc1bb42190f36abee9ededdfc0a6fd5d8051a) feat: update Linux firmware to 20261019
* [`6efe6205`](https://github.com/siderolabs/extensions/commit/6efe62057e8ec45953805983ff317340eb89d400) fix(stargz-snapshotter): add correct config, paths and mounts for estargz
* [`e455ac03`](https://github.com/siderolabs/extensions/commit/e455ac03c2c6d8f0cb161eda4559f751273916d8) release(v1.15.0-alpha.2): prepare release
* [`6b216763`](https://github.com/siderolabs/extensions/commit/6b2167636f28e03bec012b05e511133374a44eef) chore: sync pkgs
* [`523354d9`](https://github.com/siderolabs/extensions/commit/523354d9b4912adef2c288e02f4dc945e4b4ef9a) fix: harden kata-containers allowed pod annotations
* [`9baa6fa0`](https://github.com/siderolabs/extensions/commit/9baa6fa09e9ea31caddfe524f38c5e5fdecf29fe) feat: update kata containers to 4.3.1
* [`a4198e25`](https://github.com/siderolabs/extensions/commit/a4198e2560a8e8f5e12673908b64c6c4a52e8ae6) fix: generate kata-containers config from the upstream one
* [`1c8a4086`](https://github.com/siderolabs/extensions/commit/1c8a408648be949ec207ceffe90cb894bf23770b) feat: adapt to the kTLS changes
* [`9f2aa1d4`](https://github.com/siderolabs/extensions/commit/9f2aa1d47747b86b9c2697eb0308932c57b33513) feat: add new extensions for NVIDIA 'new feature' branch
* [`80d66960`](https://github.com/siderolabs/extensions/commit/80d66960d6d22e8dd3e8d3707a91eae60739109b) feat: update to Linux 7.3
* [`6e96d793`](https://github.com/siderolabs/extensions/commit/6e96d79367783e1c93f4aa5ed5bc7641a9a6604f) fix(multipathd): move statedir path from /etc to /var/lib
* [`776e232e`](https://github.com/siderolabs/extensions/commit/776e232ebe821f961ead4ccd4ec9aa315fdaa6f2) fix(soci-snapshotter): remove hardcoded debug log level
* [`9a265f4e`](https://github.com/siderolabs/extensions/commit/9a265f4e76f5d909cbcb0e79d26baeb40c65143f) chore: update pixman mirror
* [`3bb9a06e`](https://github.com/siderolabs/extensions/commit/3bb9a06e5078665c91e9854fceb14e494ade5dcd) fix: skip transient domains during shutdown
* [`502ca481`](https://github.com/siderolabs/extensions/commit/502ca481e91385baee4a7573c946c1717846ab47) fix: build glibc libgcc for fabric manager
* [`b0c76552`](https://github.com/siderolabs/extensions/commit/b0c76552144c8407543efe881a4e62772f36691d) fix: dereference hailo firmware symlinks
* [`02310d43`](https://github.com/siderolabs/extensions/commit/02310d439997c85f50e7a02d200bc357e9c59d8c) fix(gvisor): ship sidecar binaries in gvisor-bin
* [`2d54d361`](https://github.com/siderolabs/extensions/commit/2d54d3616fef021262b490db547465aee3461d45) chore: use bldr 0.6.5 and shortened tag
* [`5e2b32e0`](https://github.com/siderolabs/extensions/commit/5e2b32e0afceadcf21bd193de752cc84ff74cfe2) release(v1.15.0-alpha.1): prepare release
* [`e93d2424`](https://github.com/siderolabs/extensions/commit/e93d24249f04bcd949d626158e7a203935937c50) fix: replace lsscsi mirror
* [`c62786da`](https://github.com/siderolabs/extensions/commit/c62786da405476dfe11765ede9217891079998bc) feat: bump deps
* [`140de060`](https://github.com/siderolabs/extensions/commit/140de060968b28b17ef118808fb993e7a5332e8d) feat: add hailo v5 system extension
* [`7d75c4be`](https://github.com/siderolabs/extensions/commit/7d75c4be16b3e6455363a2e826a147d0de2c6761) feat: add qaic extension
* [`e17bf6f6`](https://github.com/siderolabs/extensions/commit/e17bf6f6a208888c1f424d02eb3b6ed4471d4a03) fix: switch to correct chrdev lock dir
* [`378217d9`](https://github.com/siderolabs/extensions/commit/378217d9733c05e0b6dce324f71941738dcbdf39) feat: update harbor-credential-provider to v0.2.0
* [`993f14ab`](https://github.com/siderolabs/extensions/commit/993f14ab1a9c3a3fe88c06f28692a226ac58f916) feat: add libnl to libvirt
* [`fdd57579`](https://github.com/siderolabs/extensions/commit/fdd5757940ece58052eadbcfc253bfe8b65ea4f9) fix(libvirtd): allow block device behind emulator TPM state
* [`5f08d0c1`](https://github.com/siderolabs/extensions/commit/5f08d0c19d52d1a705966bf822ffae455574a9d9) chore: bump metal-agent version to v0.1.7
* [`e3b52eb4`](https://github.com/siderolabs/extensions/commit/e3b52eb428fd75e97dab5a505eee492e791d3cbe) feat: add software TPM support to libvirtd
* [`f585712f`](https://github.com/siderolabs/extensions/commit/f585712f408131e66be55dc307880c508cde341d) chore: sync pkgs/tools with the latest
* [`6d4c0349`](https://github.com/siderolabs/extensions/commit/6d4c03499f32364e1814a1e54b736784b2809d5b) feat: update DRBD to 9.3.4 & Linux firmware
* [`1d78a28c`](https://github.com/siderolabs/extensions/commit/1d78a28c322eb4030142990662fc143d195a7cf0) feat(nfsrahead): read config from /etc/nfs.conf
* [`62074ae1`](https://github.com/siderolabs/extensions/commit/62074ae1a111e464df9fb616d4fe31504e4df16d) fix: point to non-existent dbus path for virtstoraged
* [`0a16e7d8`](https://github.com/siderolabs/extensions/commit/0a16e7d8f25b9990d565663c6af1f06df092739a) chore: switch Ceph mirror
* [`e3769b44`](https://github.com/siderolabs/extensions/commit/e3769b44b73be40dc1a40e042f5715b2326343c4) chore: downgrade to go 1.26.8
* [`bfa89ca4`](https://github.com/siderolabs/extensions/commit/bfa89ca41ba1240edc8c6c28722e254b955425f7) chore: bump tools, pkgs, go-tools
* [`083f238c`](https://github.com/siderolabs/extensions/commit/083f238cf28fde8aeb4a2017e7f33d526a31f69a) chore: update go to 1.27.1, direct dep updates
* [`baf12744`](https://github.com/siderolabs/extensions/commit/baf12744408e18749e98d5a1d21444b77c1bbd30) chore: component updates (2026-09-10)
* [`2a2873c1`](https://github.com/siderolabs/extensions/commit/2a2873c10156f62c8e144ea43523127fbc065d8a) feat: add dvb-pt3 extension
* [`acb82c6b`](https://github.com/siderolabs/extensions/commit/acb82c6b89030ff50e60020316955989f9ecfce1) feat: add Intel HD audio system extension
* [`7d8b5c9f`](https://github.com/siderolabs/extensions/commit/7d8b5c9fe72e669592e0a6cfb37d5d3fda00bba0) release(v1.15.0-alpha.0): prepare release
* [`cf7ad2b7`](https://github.com/siderolabs/extensions/commit/cf7ad2b75d812d8ad2ea5b6affb7640eddb2cdc1) fix(nfs-server): harden bind mounts with nodev,noexec,nosuid
* [`1df903bd`](https://github.com/siderolabs/extensions/commit/1df903bda0092bf0f6eee1b82dc22b84373f23ee) docs: multipathd
* [`777096f9`](https://github.com/siderolabs/extensions/commit/777096f9d71ae2fc284af3f522dc27b74d2e5cf5) feat: update to containerd 2.3.5
* [`cc0c57c5`](https://github.com/siderolabs/extensions/commit/cc0c57c56ab6b024cc62f79e9c912d06db2192b7) feat: add NFS server extension
* [`e9498f6a`](https://github.com/siderolabs/extensions/commit/e9498f6ade0b203b0e274512e1eeb6457b81c48c) feat: switch to nri for nvidia
* [`508c918b`](https://github.com/siderolabs/extensions/commit/508c918b131fac713b4bd0ae4ed47047c98441d3) feat: replace wolfi build roots with stagex
* [`d804199f`](https://github.com/siderolabs/extensions/commit/d804199fbf9b1e22bd25ac9a681be611ef77690c) feat: update glibc to 2.44
* [`09b2b40c`](https://github.com/siderolabs/extensions/commit/09b2b40c7ff800d647cc255a9369882a9b59a6a7) fix: avoid virtqemud reconnect deadlock
* [`1097ccd2`](https://github.com/siderolabs/extensions/commit/1097ccd279389f733ae6a91313d3104798097c34) feat: add libvirtd
* [`678bf422`](https://github.com/siderolabs/extensions/commit/678bf4223262a25691f78c1fa3a46085a0c207b3) fix: nvidia vulkan paths
* [`a0f602c5`](https://github.com/siderolabs/extensions/commit/a0f602c58248ca9c108e521dbc847ec9abe4e560) feat: add kata-containers-nvidia-gpu-snp extension
* [`f0d89142`](https://github.com/siderolabs/extensions/commit/f0d891421506d226a335f7d05bf1d3345120a047) fix: wait for multipath configuration
* [`631db053`](https://github.com/siderolabs/extensions/commit/631db053516f27e7df265110af763b4a59c17a40) fix: update multipath-tools to 0.14.3
* [`eac6c72a`](https://github.com/siderolabs/extensions/commit/eac6c72a44f2850e375a041f184eedb6a3cdac4a) fix: update CRI configs for version 4
* [`ba4b2750`](https://github.com/siderolabs/extensions/commit/ba4b2750047bc067aa006ecc163816a1d2c9d700) feat: update OpenZFS to 2.4.4
* [`26822f5c`](https://github.com/siderolabs/extensions/commit/26822f5c95ab96da26eedfeb83c5a035b48670a4) chore: update Go to 1.26.7
* [`853c219b`](https://github.com/siderolabs/extensions/commit/853c219b1e5e5ded915c6237d97d4bc2826af927) fix: drop multipath dependency on cri
* [`85f5bfbf`](https://github.com/siderolabs/extensions/commit/85f5bfbf3c49e7d9504b251f4f9cd4c063b67df8) docs: update broken talos.dev URLs to docs.siderolabs.com
* [`f2c879a7`](https://github.com/siderolabs/extensions/commit/f2c879a7c5ab806063b6a48d347ae0d78df91b28) feat: add cachefilesd extension
</p>
</details>

### Changes since v1.15.0-rc.0
<details><summary>9 commits</summary>
<p>

* [`7fd70d1`](https://github.com/siderolabs/extensions/commit/7fd70d134bce07a8289cc6449a56e6c1276ff47f) chore: rekres the makefile
* [`3545d58`](https://github.com/siderolabs/extensions/commit/3545d583f3ac69f658692740816b97d62c542260) feat: sync pkgs, ctr 2.3.9
* [`0bc4d75`](https://github.com/siderolabs/extensions/commit/0bc4d75ec0eee3c4b0e5e6713d01e1a9821efddf) feat: add in aws-neuron kernel module
* [`f54464a`](https://github.com/siderolabs/extensions/commit/f54464a904510418c499e2317211f8735bac6869) chore: move util-linux-tools, nfs-utils and multipath-tools to core
* [`5809fa9`](https://github.com/siderolabs/extensions/commit/5809fa993a1ae673b1135188a5b46127b4c0488e) fix: make fabric manager 2.0 libraries loadable in the container
* [`8e29109`](https://github.com/siderolabs/extensions/commit/8e29109dc80536448d010db731df2f4d7e30d2c2) test: verify shared library resolution in fabric manager containers
* [`4124e3d`](https://github.com/siderolabs/extensions/commit/4124e3dcf80487ad3fe7f8ecb4c575ce22235ff6) fix(netbird): include iptables tooling in service rootfs
* [`ed232f4`](https://github.com/siderolabs/extensions/commit/ed232f4000fe0d5ee92ef1fe25dd54cae7e9dc0b) chore: don't ship kernel module index files in module extensions
* [`c274980`](https://github.com/siderolabs/extensions/commit/c2749803254769b6532bfcb7fd25e0c2614aebf5) chore: sync pkgs
</p>
</details>

### Changes from siderolabs/pkgs
<details><summary>116 commits</summary>
<p>

* [`5d965ca`](https://github.com/siderolabs/pkgs/commit/5d965caf48f547123b3fa4932cd29be6f9aae35b) feat: update containerd to 2.3.9
* [`f42f23d`](https://github.com/siderolabs/pkgs/commit/f42f23d507ad44a83f699ab5cea7b9e64504920b) feat: update Linux to 7.3.10
* [`e9648a2`](https://github.com/siderolabs/pkgs/commit/e9648a272b6746e1308ef2997105d8f28c9eb06b) feat: update runc to 1.6.1
* [`1bebe23`](https://github.com/siderolabs/pkgs/commit/1bebe2371d3549ba81ec5cc12fa04d7a698b6ec6) feat: enable I2C char dev
* [`bd7ffbe`](https://github.com/siderolabs/pkgs/commit/bd7ffbe5dffafcd0ef5779b37bb130afb428cbf8) chore: update rust toolchain
* [`0ab4778`](https://github.com/siderolabs/pkgs/commit/0ab477827a7b64c6d8913e8b3db382df5ded66a5) fix: use a different mirror for xfsprogs
* [`762107a`](https://github.com/siderolabs/pkgs/commit/762107a80f42b1aed86d2f475d3ddfff24bbcc31) fix: build runc with libpathrs on arm64
* [`9906a38`](https://github.com/siderolabs/pkgs/commit/9906a38648ab9e1eb9e3be21de2733afa618f0c0) feat: update Linux to 7.3.9
* [`62c4814`](https://github.com/siderolabs/pkgs/commit/62c4814fe2beacf283cbf6db5a17fe6b49969a94) feat: enable asus-wmi and int340x thermal drivers
* [`4068eb5`](https://github.com/siderolabs/pkgs/commit/4068eb563619858e24317eebec9fbbcb1dfdb2e1) fix: drop a copy of modules database from third-party modules
* [`7be543a`](https://github.com/siderolabs/pkgs/commit/7be543a6ac7bfdbf7b3080494b9681a426d0eaec) feat: add aws-neuron-driver module
* [`9465f99`](https://github.com/siderolabs/pkgs/commit/9465f9927445b6f8cac0ecad04d50d518350eacf) feat: update Go to 1.27.5
* [`46a27b4`](https://github.com/siderolabs/pkgs/commit/46a27b4196f2955495491b2b3864bac3824d8cee) feat: enable CONFIG_AMD_PMF on amd64
* [`d0ff02b`](https://github.com/siderolabs/pkgs/commit/d0ff02ba17bc3acaf127a842a18f9377faeb477a) feat: enable acpi ffh address space handler on arm64
* [`d1b8832`](https://github.com/siderolabs/pkgs/commit/d1b8832fd386e2cd718ccaf0d0b486f52b5c518f) feat: add SBOMs for the pkgs used by Image Factory
* [`8aedc6d`](https://github.com/siderolabs/pkgs/commit/8aedc6de7e75e0041f5aecc14e0382fd8783f8ba) feat: update to ZFS 2.4.5
* [`0a76edb`](https://github.com/siderolabs/pkgs/commit/0a76edb3c1f405f9a2a83ae3ff5f26043cbd6cd5) feat: update containerd to 2.3.8
* [`49664f6`](https://github.com/siderolabs/pkgs/commit/49664f6c183e9027b1e953fbeab74f9177437cfb) feat: update dependencies
* [`9c6314a`](https://github.com/siderolabs/pkgs/commit/9c6314aae6455f3d6e12601686c67490cbcc2b27) feat: enable NXP i.MX8QM support on arm64
* [`bb45d57`](https://github.com/siderolabs/pkgs/commit/bb45d579cbf3825f85ba54ee1be6ad1942ccb3fe) feat: bump dependencies
* [`341d061`](https://github.com/siderolabs/pkgs/commit/341d061f93e1f90dda3dcbad9cb14a64021e68e7) feat: ship the GA10B firmware with the Tegra GPU modules
* [`21ac37e`](https://github.com/siderolabs/pkgs/commit/21ac37ea535b377406c6f925167be2821604d250) feat: enable CONFIG_EROFS_FS in kernel config
* [`7251b52`](https://github.com/siderolabs/pkgs/commit/7251b52b56d4b9e5cbaf0261c21682fa779b7f8e) feat: update the Tegra GPU modules to jetson_39.2.2
* [`5a8e2a3`](https://github.com/siderolabs/pkgs/commit/5a8e2a3602fd3b5ec710f2667f9fcf70860e269e) feat: add Tegra GPU kernel modules for Jetson Orin
* [`a317fbe`](https://github.com/siderolabs/pkgs/commit/a317fbe7e4842450952efe254f9be7cb023253f7) fix: restore silicon platform detection on Tegra234
* [`888015c`](https://github.com/siderolabs/pkgs/commit/888015c380cf61ae8eefcfa4a86009920dba59f0) feat: update gdrcopy 2.7
* [`6544d75`](https://github.com/siderolabs/pkgs/commit/6544d756ef1b9e84ac37a5c84d55f93ef15431cc) feat: update dependencies
* [`7d55c70`](https://github.com/siderolabs/pkgs/commit/7d55c709688479e015ac3fd4f1caa873e8c0fa35) feat: update Linux firmware to 20261124
* [`9e21a45`](https://github.com/siderolabs/pkgs/commit/9e21a45ad85e8685f8fffafe28f7d4af51ec8c26) fix: update iPXE to fix TLS 1.3 handshake
* [`479951b`](https://github.com/siderolabs/pkgs/commit/479951b9679b7fbce91fae445f7cb2b7e9018ed9) feat: update Linux to 7.3.6
* [`ca22d30`](https://github.com/siderolabs/pkgs/commit/ca22d3026c11dbd290329fbe2ce4c49796c96aeb) feat: update libseccomp to 2.6.2
* [`359dfab`](https://github.com/siderolabs/pkgs/commit/359dfab7bbbd699ced5f2483755fb5263fc5b41f) feat: enable MEMORY_FAILURE
* [`8862835`](https://github.com/siderolabs/pkgs/commit/8862835e0607d289a7110b428f3ebae8eba08a87) feat: enable DCB support in the i40e driver
* [`71bc2c8`](https://github.com/siderolabs/pkgs/commit/71bc2c8bd889fd82d4219c6ab99916659a1d83ab) feat: bump dependencies
* [`1b52e75`](https://github.com/siderolabs/pkgs/commit/1b52e7597c15f4e83597c6a2077dc7f5462e0daa) feat: update DRBD to 9.3.5
* [`c5413ba`](https://github.com/siderolabs/pkgs/commit/c5413bad8389cebe13f5530908157ca23cc44e0f) fix: backport virtio UDP tunnel GSO outer protocol validation
* [`68f3256`](https://github.com/siderolabs/pkgs/commit/68f32565a8db022abe791e50f1a64b0ec4086c1f) fix: add azure nvme udev rules
* [`aca5710`](https://github.com/siderolabs/pkgs/commit/aca57105787e480fa257d3be103ccb6b750cfc5b) feat: bump dependencies
* [`12e7ca8`](https://github.com/siderolabs/pkgs/commit/12e7ca8ffbae080d2431962d3702fb49f3c509a8) feat: enable HP WMI sensors hwmon driver on amd64
* [`d94b9da`](https://github.com/siderolabs/pkgs/commit/d94b9da8b5467b9b71c0bbe090804173ee6ed273) feat: update Linux to 7.3.4
* [`17fdd33`](https://github.com/siderolabs/pkgs/commit/17fdd3333e028525c10cbd90197c4958c03936da) feat: enable cost-based cgroup IO controller
* [`711a307`](https://github.com/siderolabs/pkgs/commit/711a307c2e24d205d704693cbd964896bd6282c3) feat: enable NTSYNC module
* [`af6b1f8`](https://github.com/siderolabs/pkgs/commit/af6b1f86ce2f174d6bc40207d57d4f0b5b7273ee) feat: enable AMD Pensando ionic and ionic_rdma
* [`eb9b5dd`](https://github.com/siderolabs/pkgs/commit/eb9b5ddaf49d9786f0e79334bc6bb85ec1c70e7d) feat: enable EFI vars pstore and dynamic netconsole
* [`8359f7f`](https://github.com/siderolabs/pkgs/commit/8359f7f7e6a7bfa71963405b8e99cac35a3ac9c5) feat: bump dependencies
* [`33486c9`](https://github.com/siderolabs/pkgs/commit/33486c9b94bc677f1e13ea1f24a231006895efc4) feat: enable arm64 SMMUv3 SVA for ATS (NVIDIA Grace Hopper)
* [`5c111c8`](https://github.com/siderolabs/pkgs/commit/5c111c8079a8e0114aeecdf61131ce45fd5897b0) fix: enable BROADCOM PHY on amd64
* [`c827b30`](https://github.com/siderolabs/pkgs/commit/c827b30043a504beee23ec951132cceb48622c2e) feat: update dependencies
* [`ff868eb`](https://github.com/siderolabs/pkgs/commit/ff868eb6cc7dd5180ad4c994db2b0d57e2dc89d7) feat: bump remaining dependencies
* [`bfdc8ae`](https://github.com/siderolabs/pkgs/commit/bfdc8ae6c75a57623fd22c66a748e98476bd6e72) feat: update NVIDIA drivers
* [`4451182`](https://github.com/siderolabs/pkgs/commit/4451182794b44a05862a31f8d300b9243ac90ee0) feat: update backportable dependencies
* [`e406ef2`](https://github.com/siderolabs/pkgs/commit/e406ef2a80e82fe75b7c6aace6c8bf3cf569d9d4) feat: enable arm64 ff-a tpm crb support
* [`6e225ae`](https://github.com/siderolabs/pkgs/commit/6e225ae6d52833b6981d396e032d3759ea326df5) feat: enable applesmc on amd64
* [`2c33dc1`](https://github.com/siderolabs/pkgs/commit/2c33dc199ae794acafe493d9634817036526cdad) feat: enable EDAC_10NM kernel option
* [`5a48570`](https://github.com/siderolabs/pkgs/commit/5a48570db39ebf82a762a7e8f265437b3e03185f) feat: enable kTLS device offload (CONFIG_TLS_DEVICE, CONFIG_MLX5_EN_TLS)
* [`b4b1cec`](https://github.com/siderolabs/pkgs/commit/b4b1cecfcf3d27cfd00ecd7b8284469fd8d09d5a) feat: add new flavor of NVIDIA 'new feature' for 615.x
* [`9b40a60`](https://github.com/siderolabs/pkgs/commit/9b40a60e5b7ad6fec3eda0adf6f243f0b41d8730) feat: update Linux to 7.3
* [`641c033`](https://github.com/siderolabs/pkgs/commit/641c033581593597d60351fe497e8d2f08a6ed71) fix: restore ACPI power button
* [`8eab26a`](https://github.com/siderolabs/pkgs/commit/8eab26a6a03e61ceecdd7947b84acd17ad94d254) chore: update DRBD compat
* [`3890840`](https://github.com/siderolabs/pkgs/commit/389084023a15ce0abf09c3314b73dd5945a386b6) feat: update Linux to 6.18.57
* [`465612a`](https://github.com/siderolabs/pkgs/commit/465612a4410cce94a793f19b3c4f4b555d8df977) feat: update to containerd 2.3.7
* [`cbcef4d`](https://github.com/siderolabs/pkgs/commit/cbcef4d69709d5f40ebe68d827ea83d0abe93634) feat: update Linux to 6.18.56
* [`7bb6d79`](https://github.com/siderolabs/pkgs/commit/7bb6d79be1c6c2478fc18a92e84f7dd1af948ed2) feat: bump deps
* [`305b1b6`](https://github.com/siderolabs/pkgs/commit/305b1b6422ceb1d4e753302f7a7b6fc0afcc5e5e) feat: bump deps
* [`2a7769e`](https://github.com/siderolabs/pkgs/commit/2a7769ed74b945f6b019514692101bd521b551db) feat: enable bhyve guest support on amd64
* [`ce4bafb`](https://github.com/siderolabs/pkgs/commit/ce4bafbaa8752613a0a2f2107bfc4150d77e3641) feat: enable CONFIG_DRM_ACCEL_AMDXDNA on amd64
* [`8f7ce6c`](https://github.com/siderolabs/pkgs/commit/8f7ce6c9e4be02161ae3287695f6a6a1b09cf692) feat: enable CONFIG_MOTORCOMM_PHY on arm64
* [`fa71c34`](https://github.com/siderolabs/pkgs/commit/fa71c34e441d4b7426658c70b0073fdb917404ca) feat: enable pNFS block and SCSI layouts in nfsd
* [`f6b8411`](https://github.com/siderolabs/pkgs/commit/f6b8411d0c6fd17c273bbf46a42e18a12587e0e0) feat: add hailort v5 package
* [`64af669`](https://github.com/siderolabs/pkgs/commit/64af6690ae487a9d8b8e0344035ccf09c00e3fca) feat: enable Qualcomm Cloud AI 100 (QAIC) driver
* [`518972a`](https://github.com/siderolabs/pkgs/commit/518972a578a09b2bee7a6ba45546f844747bcb57) fix: add a patch to fix booting on Apple hardware
* [`2b782b6`](https://github.com/siderolabs/pkgs/commit/2b782b61997c1dfc4aa12c02cabc18b7d6bea2e6) feat: update Linux to 6.18.54, runc to 1.5.2
* [`4871c10`](https://github.com/siderolabs/pkgs/commit/4871c10ff33a9ad588efb2401187fb3429e08475) feat: enable CONFIG_CRYPTO_ECC, CONFIG_CRYPTO_ECDH on arm64 to match amd64
* [`b4cb94c`](https://github.com/siderolabs/pkgs/commit/b4cb94c75af8e3255eb9e14fd157a77e8f85dd97) feat: enable CONFIG_BLK_WBT
* [`6868054`](https://github.com/siderolabs/pkgs/commit/686805431e59ac4853c51c05d766c81f74e2c451) feat: update containerd to 2.3.6
* [`55806c6`](https://github.com/siderolabs/pkgs/commit/55806c609ddd629616d8e84a35106628e1bf2ec8) feat: update systemd to v262
* [`a2b57ee`](https://github.com/siderolabs/pkgs/commit/a2b57eea7abc028701e39a5a5960e75d61d9416e) fix: add missing sboms for swtpm
* [`12b29b3`](https://github.com/siderolabs/pkgs/commit/12b29b3a1b09c185c8c09651caca89026b3ab57c) feat: update Linux to 6.18.53
* [`6868000`](https://github.com/siderolabs/pkgs/commit/686800055f2ef93adf254abb7ae339f5cb33627f) feat: bump dependencies
* [`bed8e18`](https://github.com/siderolabs/pkgs/commit/bed8e185ade6f90e911b02f515a0ed4106c69c24) feat: add swtpm
* [`777c95f`](https://github.com/siderolabs/pkgs/commit/777c95fb11e6c2a32927b152c80a4723a7394a70) feat: enable CONFIG_MACSEC in the kernel
* [`99ec357`](https://github.com/siderolabs/pkgs/commit/99ec35767254e1785b730f923166b2a61f242ba7) feat: update DRBD & Linux firmware
* [`a51429b`](https://github.com/siderolabs/pkgs/commit/a51429b07a01e3494df91a1bbf2048e52ab839ec) feat(kernel): enable CONFIG_NO_HZ_FULL
* [`b39d2c3`](https://github.com/siderolabs/pkgs/commit/b39d2c385802da6f4001520fb3107b52c7f152f9) feat: update Linux to 6.18.52
* [`69ed550`](https://github.com/siderolabs/pkgs/commit/69ed550370d9ab9935fdef4fba5f90705aa97922) feat: update Linux to 6.18.51
* [`f380535`](https://github.com/siderolabs/pkgs/commit/f3805354497f17d96a774e5b5622b1fbdbf45ae1) chore: rekres
* [`05913b5`](https://github.com/siderolabs/pkgs/commit/05913b5a67e09da6713fec4310488602b7214d02) chore: updates 2026-09-10
* [`1a28bfb`](https://github.com/siderolabs/pkgs/commit/1a28bfb9dfa24b0b1cf69020f62781cc23153529) chore: update tools, toolchain, rustc
* [`e7b09e2`](https://github.com/siderolabs/pkgs/commit/e7b09e28164e85ab448e47e073864ee6fef09975) feat: enable earth-pt3 dvb driver
* [`5096469`](https://github.com/siderolabs/pkgs/commit/5096469b3d563ff043d23146bcc5d2252e31323c) feat: update libpathrs to 0.2.6
* [`43e533c`](https://github.com/siderolabs/pkgs/commit/43e533c8387a9b2751b0036bf19351291556306e) feat: update Linux to 6.18.50
* [`977b61f`](https://github.com/siderolabs/pkgs/commit/977b61fb151992e74cbd89a4dcd921f91dc30ac8) feat: update containerd to 2.3.5
* [`43e6298`](https://github.com/siderolabs/pkgs/commit/43e6298f76423318f9d8aa4469ed171271dd24a4) fix: add a kernel patch for EFI SecureBoot integrity lockdown
* [`a8b682b`](https://github.com/siderolabs/pkgs/commit/a8b682b77160d065c4662dd9f06f31c38a298ac6) feat: add kernel modules to enable Intel HD audio
* [`ff111ff`](https://github.com/siderolabs/pkgs/commit/ff111ff2db66442544a8dc97871f6eba44f1481e) feat: enable Apple Silicon platform drivers
* [`e68eeb5`](https://github.com/siderolabs/pkgs/commit/e68eeb5a2c78f4dedad087e33a87a272f060d8ef) feat: enable VIRTIO_INPUT as built-in for amd64/arm64
* [`381fc2d`](https://github.com/siderolabs/pkgs/commit/381fc2d45303a4909f65196c9875063e8010a009) feat: bump kernel to 6.18.49
* [`5394321`](https://github.com/siderolabs/pkgs/commit/539432102f629aaaac3467052d88c1c8c092e2bd) feat: enable CONFIG_USB_LAN78XX and CONFIG_MICROCHIP_PHY on amd64
* [`4b9bf36`](https://github.com/siderolabs/pkgs/commit/4b9bf36f402384842238f2f191451ba90e7bc3ef) fix: preserve symlinks for libudev
* [`50bf09f`](https://github.com/siderolabs/pkgs/commit/50bf09fe4bc7cbc7e09d015d891506a6f30032d5) fix: update OpenSSL to 3.6.4
* [`f2b7acf`](https://github.com/siderolabs/pkgs/commit/f2b7acf132341319c8e0f309487f5b714857c968) feat: update kernel to 6.18.48
* [`73327ff`](https://github.com/siderolabs/pkgs/commit/73327ff97cac2cf3d544cbc3d8f417ee46e694f9) feat: bump kernel to 6.18.47
* [`b6b2843`](https://github.com/siderolabs/pkgs/commit/b6b284315268fa0bd4d5d9067ebaf35c3488fcd5) feat: enable CONFIG_XFRM_INTERFACE in the kernel
* [`696fa3c`](https://github.com/siderolabs/pkgs/commit/696fa3c27c4d2928d3cbf9fcaf89d3b7db1de47b) feat: expose more software as pkgs
* [`aa069d3`](https://github.com/siderolabs/pkgs/commit/aa069d3df40ad2150e7db3ba7b677441b33f8ac6) chore: update OpenZFS to 2.4.4
* [`c1837b6`](https://github.com/siderolabs/pkgs/commit/c1837b630397e1b331876e99f9dbe7ab1c8ce52e) feat: bump kernel to 6.18.46
* [`28f5f23`](https://github.com/siderolabs/pkgs/commit/28f5f23ccf05ac8633e9f85146e47f27bbbae99f) feat: enable SPD5118 sensor driver
* [`bc45b69`](https://github.com/siderolabs/pkgs/commit/bc45b690bd6008343a99df03c516e22f73e30fce) feat: backport aes256k support (Ceph)
* [`b914c26`](https://github.com/siderolabs/pkgs/commit/b914c261a6141b40d6fc93514c458985467b1585) feat: update Go to 1.26.7
* [`caac515`](https://github.com/siderolabs/pkgs/commit/caac51549df4350dda473edd848166b2ce1b8a39) feat: update Linux to 6.18.45
* [`ada230a`](https://github.com/siderolabs/pkgs/commit/ada230ad41a2c869c558f2a0b4241e4f4c4c1a2a) feat: enable IPSec offload and dma-buf heaps
* [`33d14e0`](https://github.com/siderolabs/pkgs/commit/33d14e0e8432917a3404ab7ac2b8339dbdff8818) feat(kernel): enable CONFIG_MLX5_VFIO_PCI
* [`107b628`](https://github.com/siderolabs/pkgs/commit/107b62874966d6acab1a0509c89f68e6015552af) feat: kernel: enable MPTCP, sched_ext
* [`c9173bb`](https://github.com/siderolabs/pkgs/commit/c9173bb3fa60ae23ad8f2c6e8cee0499a8c45077) feat: move IPVS into modules
* [`d418aa7`](https://github.com/siderolabs/pkgs/commit/d418aa74ca7237ea573f4580f469d9ece839c7fb) feat: update containerd to 2.3.4
* [`c4a6a61`](https://github.com/siderolabs/pkgs/commit/c4a6a61a1a6ea195e67fe9e5d4cb6984c90b50b0) feat: update Go to 1.26.6
</p>
</details>

### Changes from siderolabs/tools
<details><summary>26 commits</summary>
<p>

* [`f1bb749`](https://github.com/siderolabs/tools/commit/f1bb7498d0c6443c5537eaf2e2db3ecfced14328) feat: update Go to 1.27.5
* [`6f52176`](https://github.com/siderolabs/tools/commit/6f52176b3912a46056c2547ee853d741a1057754) feat: bump dependencies
* [`2717cc7`](https://github.com/siderolabs/tools/commit/2717cc71c088568de5c79b4de3b10fad33fb02c7) feat: add SBOMs for the remaining tools images
* [`d69eecb`](https://github.com/siderolabs/tools/commit/d69eecb460962a06519446d4e305612f7c6544c6) feat: add SBOMs for cpio, ca-certificates and squashfs-tools
* [`e490133`](https://github.com/siderolabs/tools/commit/e4901331eaa615773e23f5b38e64783190f6a482) feat: bump dependencies
* [`8bb1115`](https://github.com/siderolabs/tools/commit/8bb11156d5d1d7f6bc8a0115804d121977a29555) feat: bump dependencies
* [`ddb73ab`](https://github.com/siderolabs/tools/commit/ddb73ab7551dbf4d54fd7d1889b62e5f1d939ab2) fix: revert flex to 2.6.4
* [`f3fc2ad`](https://github.com/siderolabs/tools/commit/f3fc2ad255123ba43c6318bdb74c8d15e4e0978b) feat: update Go to 1.27.4
* [`960cf75`](https://github.com/siderolabs/tools/commit/960cf75b9925c59c2ccb695c13a1d30a028c7985) feat: update dependencies
* [`54f72f9`](https://github.com/siderolabs/tools/commit/54f72f992fe7dcc1c038c5d6435fba6cfd4768d5) feat: update dependencies
* [`2d70a26`](https://github.com/siderolabs/tools/commit/2d70a26416b84373885c755ce628d62542cb0a5c) feat: update Go to 1.27.3
* [`151acc5`](https://github.com/siderolabs/tools/commit/151acc57e11886110bffcf89cb4e7a6a59da4cf5) feat: update dependencies
* [`e952d34`](https://github.com/siderolabs/tools/commit/e952d347780c0b72ccc1191f3804be11e4ccd8cf) feat: update llvm to 23.1.3
* [`32e115c`](https://github.com/siderolabs/tools/commit/32e115c36cbc94cc7cfb0299497bbb4bd6b1b1e4) fix: restore llvm 22 for rust compatibility
* [`47166ad`](https://github.com/siderolabs/tools/commit/47166adc2b76ff4ead4843fbe0ad5b42e54ec520) feat: bump deps
* [`d40b203`](https://github.com/siderolabs/tools/commit/d40b203821b63da62f9b04aab6c116b500bc0327) feat: update tools components
* [`19bb4b7`](https://github.com/siderolabs/tools/commit/19bb4b7facf4cb83f7f0c979422ae4642bc1a4c9) chore: downgrade llvm to major 22
* [`b28aa66`](https://github.com/siderolabs/tools/commit/b28aa66476f19f3449a9651edfdca6900a325537) chore: bump util-linux 2.42.3
* [`1023701`](https://github.com/siderolabs/tools/commit/1023701f7b0a51dbb67d03fb204313151c095ba9) chore: update dependencies 2026-09-08
* [`c3165c7`](https://github.com/siderolabs/tools/commit/c3165c77d1f7cecce410d49aad533b9e2af546fe) chore: update toolchain image
* [`09ccc74`](https://github.com/siderolabs/tools/commit/09ccc74617a534838109bc64bb663f7c7c40fcd2) feat: bump go to 1.26.8
* [`35fab51`](https://github.com/siderolabs/tools/commit/35fab513ae40e9532a9db17bdaace50d4578a470) fix: update OpenSSL to 3.6.4
* [`e033f2a`](https://github.com/siderolabs/tools/commit/e033f2af700a81a4199188cefced8b43e94487ff) feat: move more packages into separate images
* [`d102f15`](https://github.com/siderolabs/tools/commit/d102f15b6ce95fb526a964a3eb8908bc235d1989) feat: update Go to 1.26.7
* [`fd531a3`](https://github.com/siderolabs/tools/commit/fd531a36b8f9668316e1dd1f7938ef26e36df77e) feat: update Go to 1.26.6
* [`5eabe31`](https://github.com/siderolabs/tools/commit/5eabe31f240b3f80df0956f53651df706e0dbf4e) chore: rekres 2026-08-12
</p>
</details>

### Dependency Changes

* **github.com/siderolabs/pkgs**   v1.14.0-15-g2f03590 -> v1.15.0-11-g5d965ca
* **github.com/siderolabs/tools**  v1.14.0-5-g87316ca -> v1.15.0

Previous release can be found at [v1.14.0](https://github.com/siderolabs/extensions/releases/tag/v1.14.0)

## [Talos System Extensions 1.15.0-rc.0](https://github.com/siderolabs/extensions/releases/tag/v1.15.0-rc.0) (2026-12-09)

Welcome to the v1.15.0-rc.0 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://docs.siderolabs.com/talos/v1.14/build-and-extend-talos/custom-images-and-development/system-extensions) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### EROFS

New `erofs` extension provides the kernel module for the [EROFS](https://erofs.docs.kernel.org/) (Enhanced Read-Only File System) filesystem.
Only the kernel driver is shipped, userspace tools (`erofs-utils`) are not included.


### NVIDIA LTS Branch

NVIDIA LTS was updated to 620.x, which removes nonfree build of the NVIDIA drivers.
Image Factory on upgrade from previous versions of Talos will replace the nonfree-LTS extension with open-source-LTS extension, which is the only supported variant of the LTS branch.
Starting with driver 620, NVIDIA Fabric Manager has a standalone version (2.0.x), so `nvidia-fabricmanager-lts` now bundles
Fabric Manager 2.0.0.rel106 together with the `libnvidia-fmdrv` library from the 620.70.06 driver, as described in the
[Fabric Manager User Guide](https://docs.nvidia.com/datacenter/tesla/fabric-manager-user-guide/index.html).


### NVIDIA New Feature Branch

New `nvidia-open-gpu-kernel-modules-new-feature`, `nvidia-container-toolkit-new-feature` and `nvidia-fabricmanager-new-feature`
extensions track the NVIDIA "new feature" driver branch (615.x), in addition to the existing `lts` and `production` variants.
Only the open-source kernel modules are provided for this branch, as NVIDIA does not ship a proprietary build of 615.x.


### Component Updates

acr-credential-provider: 1.37.6
ceph: 21.3.0
cloud-provider-aws: v1.37.5
cloudflared: 2026.12.0
crun: 1.31
ctr: 2.3.8
drbd: 9.3.5
ecr-credential-provider: 1.37.1
fuse: 3.18.3
gvisor: 20261207.1
hailort v5: 5.5.0
harbor-credential-provider: 0.2.0
hyperv-guest-agent: 7.3
Intel u-code: 20261110
kata-containers: 4.4.0
libvirt: 12.10.0
libxml2: 2.15.4
Linux firmware: 20261124
metal-agent: 0.1.7
nebula: 1.12.0
netbird: 0.85.0
newt: 1.22.1
NVIDIA gdrdrv: 2.7
NVIDIA LTS: 620.70.10
NVIDIA Production: 595.112.13
NVIDIA New Feature: 615.71.10
Open-iSCSI: 2.1.13
px-fuse: d87193e0eeaff563426c79de5dabdedfcbc98633
qemu: 11.1.4
qemu-guest-agent: 11.1.4
spin: 0.28.0
stargz-snapshotter: 0.19.1
tailscale: 1.106.4
tenstorrent: 2.12.0
youki: 0.8.0
xdma-driver: a918c51
zfs: 2.4.5


### Contributors

* Andrey Smirnov
* Noel Georgi
* Maja Bojarska
* Mateusz Urbanek
* Alexander Schwankner
* Justin Garrison
* Angelos Petheriotis
* Dennis Docter
* Dmitrii Sharshakov
* Joakim Nohlgård
* Mateusz Urbanek
* Max Makarov
* Utku Ozdemir
* saguila
* Ben
* Calin Stefan
* Christian A. Jacobsen
* Christoph Engelbert (noctarius)
* Clément Péron
* Coffee☕️
* Etienne Perot
* Evan Champion
* Fred Heinecke
* GitBluub
* Jake Watson
* Jarrad S
* Jiri Tyr
* Johan Thomsen
* Licia Seiker
* Matthew Kelch
* Maxime Louet
* Neil Levien
* Pranav Patil
* Prasanth Baskar
* Rokoucha
* Ruk Doe
* Ryuki Maruyama
* Sacha Weatherstone
* Scott Vandiver
* Simon Ostendorf
* Steffen Windoffer
* Steve Wills
* Steven Kreitzer
* Tom Plant
* domitoridesu
* nahsi
* usman.malik_ext
* zavermax

### Changes
<details><summary>96 commits</summary>
<p>

* [`715b3dd9`](https://github.com/siderolabs/extensions/commit/715b3dd97f780f2775b6a2ad2e69ef1f77da9e1b) feat: update dependencies
* [`de85b134`](https://github.com/siderolabs/extensions/commit/de85b1344c79900cf69bc98dc6ad2f50068505ca) feat: update ZFS to 2.4.5
* [`c115d2ae`](https://github.com/siderolabs/extensions/commit/c115d2ae33c46e9cf52a6e7f321e13cf2df6b20c) fix: serialize glibc install
* [`281ffb93`](https://github.com/siderolabs/extensions/commit/281ffb93e388fafd154f8afd74edc8475cb16d38) feat: bump dependencies
* [`94fed20b`](https://github.com/siderolabs/extensions/commit/94fed20b69f3419b38faabea90c2eeeadd5b5937) feat: add nvidia-tegra-nvgpu extension for Jetson Orin
* [`b71e42d1`](https://github.com/siderolabs/extensions/commit/b71e42d1b0bbbff77728d2b8a9cfb4a9dc5bc548) feat: add erofs extension
* [`3875764d`](https://github.com/siderolabs/extensions/commit/3875764d7b37f44c83ad3e8c1968a5d954d59466) feat: build qemu with libpng
* [`16272bcb`](https://github.com/siderolabs/extensions/commit/16272bcbffeeff7bb054e73ae451bcfe3e67e0f4) release(v1.15.0-beta.1): prepare release
* [`c9b99b92`](https://github.com/siderolabs/extensions/commit/c9b99b920e43afa67814afae2e02e045df5de881) feat: update Linux firmware 20261124
* [`3bee0aed`](https://github.com/siderolabs/extensions/commit/3bee0aede3a170c890a78375660c9ae554a2b6c2) feat: update pkgs and tools
* [`53d36380`](https://github.com/siderolabs/extensions/commit/53d363801e3724cb22da0aeb0407a33a62561839) feat: update dependencies
* [`5151cf34`](https://github.com/siderolabs/extensions/commit/5151cf34df83128ce1618cb13b0f91c75b8f49e3) feat: uodate DRBD to 9.3.5
* [`b224ff45`](https://github.com/siderolabs/extensions/commit/b224ff4509761edcb726b1aa787376e919b24409) fix(ci): grype scan and reproducibility targets
* [`bd31d87c`](https://github.com/siderolabs/extensions/commit/bd31d87cb9a50d3f7b33ea42395c500cef336034) feat: update Intel u-code to 20261110
* [`29618ada`](https://github.com/siderolabs/extensions/commit/29618ada740b9c39b180817e064325a11eeafb3b) feat: sync with latest pkgs
* [`f52218c0`](https://github.com/siderolabs/extensions/commit/f52218c0f7482d0b5bcf26b031270b683a63c753) fix: nvidia fabric manager build with Go 1.27.4
* [`3ebc2b47`](https://github.com/siderolabs/extensions/commit/3ebc2b47dc729d809e1d8939f7e07a475f431dfb) fix: build of soci-snapshotter with Go 1.26.11
* [`52d96faa`](https://github.com/siderolabs/extensions/commit/52d96faaeea091f655cb8ae0ab3c1038578ae153) feat: update Go to 1.27.4
* [`b24d69ee`](https://github.com/siderolabs/extensions/commit/b24d69ee70361e081990672bf10aa4691e500058) fix(gvisor): install the official release binaries
* [`8db133ae`](https://github.com/siderolabs/extensions/commit/8db133ae509f67480f6973f302eab062b8a3b3d6) release(v1.15.0-beta.0): prepare release
* [`70bdada8`](https://github.com/siderolabs/extensions/commit/70bdada873ce16a6591d02c37cefa30643384b7d) chore: sync pkgs & tools
* [`d1acc64e`](https://github.com/siderolabs/extensions/commit/d1acc64eebe20b3caa6704872af9e7fa17d10221) feat: update tools/pkgs
* [`d66154d8`](https://github.com/siderolabs/extensions/commit/d66154d882d8e683151cd126b89e42beda785711) fix: add one more sidecar to gvisor build
* [`e5a1af71`](https://github.com/siderolabs/extensions/commit/e5a1af7154daf85207878b0b2ebe24c235b70e85) fix: install amd-npu firmware under the names the driver requests
* [`224af5b7`](https://github.com/siderolabs/extensions/commit/224af5b7d88a37b26979388e6795cb1bde68babd) feat: update virtualization components
* [`4910f07b`](https://github.com/siderolabs/extensions/commit/4910f07bf82fff52e0a95126b6e0f1e187c44e99) feat: update backportable dependencies
* [`af5a9f72`](https://github.com/siderolabs/extensions/commit/af5a9f7230b012934c02a16849694ef73047aa38) feat: add ACR credential provider
* [`ae2e4ed5`](https://github.com/siderolabs/extensions/commit/ae2e4ed566b99bc59ab0f74a8c1c753675e5e3b6) feat: add kubelet-credential-provider-vault extension
* [`0ebe9e31`](https://github.com/siderolabs/extensions/commit/0ebe9e3191a60697dc3071068972b2859972ff24) feat: add amd-npu extension
* [`8f31f100`](https://github.com/siderolabs/extensions/commit/8f31f100b24c652c693ef85f72790f5100e820a7) feat(nfs-server): honor non-port daemon configuration
* [`7ab5c88f`](https://github.com/siderolabs/extensions/commit/7ab5c88fa0b318bb284f27f30a24767908a0f78e) fix(nfs-server): wait for declared export backing mounts
* [`305535ad`](https://github.com/siderolabs/extensions/commit/305535ad647d18ab19dae037f9e32377bf08b269) feat: add dvb-usb-dvbsky extension for DVBSky USB DVB devices
* [`863e9079`](https://github.com/siderolabs/extensions/commit/863e90798a881eda4425827bad3d4ddea90e76e9) feat: update backportable dependencies
* [`2c96f83d`](https://github.com/siderolabs/extensions/commit/2c96f83d634710ea1c6a0c19137708c535a2c426) feat: update libvirt to 12.8.0
* [`6cc55966`](https://github.com/siderolabs/extensions/commit/6cc5596605851748cae34dcf1d232c43fdb7afbb) feat: catch up with pkgs/tools updates
* [`578c50a1`](https://github.com/siderolabs/extensions/commit/578c50a1a90d14f149e6aa663746aee6760184d4) feat: update NVIDIA drivers
* [`8f2dc1bb`](https://github.com/siderolabs/extensions/commit/8f2dc1bb42190f36abee9ededdfc0a6fd5d8051a) feat: update Linux firmware to 20261019
* [`6efe6205`](https://github.com/siderolabs/extensions/commit/6efe62057e8ec45953805983ff317340eb89d400) fix(stargz-snapshotter): add correct config, paths and mounts for estargz
* [`e455ac03`](https://github.com/siderolabs/extensions/commit/e455ac03c2c6d8f0cb161eda4559f751273916d8) release(v1.15.0-alpha.2): prepare release
* [`6b216763`](https://github.com/siderolabs/extensions/commit/6b2167636f28e03bec012b05e511133374a44eef) chore: sync pkgs
* [`523354d9`](https://github.com/siderolabs/extensions/commit/523354d9b4912adef2c288e02f4dc945e4b4ef9a) fix: harden kata-containers allowed pod annotations
* [`9baa6fa0`](https://github.com/siderolabs/extensions/commit/9baa6fa09e9ea31caddfe524f38c5e5fdecf29fe) feat: update kata containers to 4.3.1
* [`a4198e25`](https://github.com/siderolabs/extensions/commit/a4198e2560a8e8f5e12673908b64c6c4a52e8ae6) fix: generate kata-containers config from the upstream one
* [`1c8a4086`](https://github.com/siderolabs/extensions/commit/1c8a408648be949ec207ceffe90cb894bf23770b) feat: adapt to the kTLS changes
* [`9f2aa1d4`](https://github.com/siderolabs/extensions/commit/9f2aa1d47747b86b9c2697eb0308932c57b33513) feat: add new extensions for NVIDIA 'new feature' branch
* [`80d66960`](https://github.com/siderolabs/extensions/commit/80d66960d6d22e8dd3e8d3707a91eae60739109b) feat: update to Linux 7.3
* [`6e96d793`](https://github.com/siderolabs/extensions/commit/6e96d79367783e1c93f4aa5ed5bc7641a9a6604f) fix(multipathd): move statedir path from /etc to /var/lib
* [`776e232e`](https://github.com/siderolabs/extensions/commit/776e232ebe821f961ead4ccd4ec9aa315fdaa6f2) fix(soci-snapshotter): remove hardcoded debug log level
* [`9a265f4e`](https://github.com/siderolabs/extensions/commit/9a265f4e76f5d909cbcb0e79d26baeb40c65143f) chore: update pixman mirror
* [`3bb9a06e`](https://github.com/siderolabs/extensions/commit/3bb9a06e5078665c91e9854fceb14e494ade5dcd) fix: skip transient domains during shutdown
* [`502ca481`](https://github.com/siderolabs/extensions/commit/502ca481e91385baee4a7573c946c1717846ab47) fix: build glibc libgcc for fabric manager
* [`b0c76552`](https://github.com/siderolabs/extensions/commit/b0c76552144c8407543efe881a4e62772f36691d) fix: dereference hailo firmware symlinks
* [`02310d43`](https://github.com/siderolabs/extensions/commit/02310d439997c85f50e7a02d200bc357e9c59d8c) fix(gvisor): ship sidecar binaries in gvisor-bin
* [`2d54d361`](https://github.com/siderolabs/extensions/commit/2d54d3616fef021262b490db547465aee3461d45) chore: use bldr 0.6.5 and shortened tag
* [`5e2b32e0`](https://github.com/siderolabs/extensions/commit/5e2b32e0afceadcf21bd193de752cc84ff74cfe2) release(v1.15.0-alpha.1): prepare release
* [`e93d2424`](https://github.com/siderolabs/extensions/commit/e93d24249f04bcd949d626158e7a203935937c50) fix: replace lsscsi mirror
* [`c62786da`](https://github.com/siderolabs/extensions/commit/c62786da405476dfe11765ede9217891079998bc) feat: bump deps
* [`140de060`](https://github.com/siderolabs/extensions/commit/140de060968b28b17ef118808fb993e7a5332e8d) feat: add hailo v5 system extension
* [`7d75c4be`](https://github.com/siderolabs/extensions/commit/7d75c4be16b3e6455363a2e826a147d0de2c6761) feat: add qaic extension
* [`e17bf6f6`](https://github.com/siderolabs/extensions/commit/e17bf6f6a208888c1f424d02eb3b6ed4471d4a03) fix: switch to correct chrdev lock dir
* [`378217d9`](https://github.com/siderolabs/extensions/commit/378217d9733c05e0b6dce324f71941738dcbdf39) feat: update harbor-credential-provider to v0.2.0
* [`993f14ab`](https://github.com/siderolabs/extensions/commit/993f14ab1a9c3a3fe88c06f28692a226ac58f916) feat: add libnl to libvirt
* [`fdd57579`](https://github.com/siderolabs/extensions/commit/fdd5757940ece58052eadbcfc253bfe8b65ea4f9) fix(libvirtd): allow block device behind emulator TPM state
* [`5f08d0c1`](https://github.com/siderolabs/extensions/commit/5f08d0c19d52d1a705966bf822ffae455574a9d9) chore: bump metal-agent version to v0.1.7
* [`e3b52eb4`](https://github.com/siderolabs/extensions/commit/e3b52eb428fd75e97dab5a505eee492e791d3cbe) feat: add software TPM support to libvirtd
* [`f585712f`](https://github.com/siderolabs/extensions/commit/f585712f408131e66be55dc307880c508cde341d) chore: sync pkgs/tools with the latest
* [`6d4c0349`](https://github.com/siderolabs/extensions/commit/6d4c03499f32364e1814a1e54b736784b2809d5b) feat: update DRBD to 9.3.4 & Linux firmware
* [`1d78a28c`](https://github.com/siderolabs/extensions/commit/1d78a28c322eb4030142990662fc143d195a7cf0) feat(nfsrahead): read config from /etc/nfs.conf
* [`62074ae1`](https://github.com/siderolabs/extensions/commit/62074ae1a111e464df9fb616d4fe31504e4df16d) fix: point to non-existent dbus path for virtstoraged
* [`0a16e7d8`](https://github.com/siderolabs/extensions/commit/0a16e7d8f25b9990d565663c6af1f06df092739a) chore: switch Ceph mirror
* [`e3769b44`](https://github.com/siderolabs/extensions/commit/e3769b44b73be40dc1a40e042f5715b2326343c4) chore: downgrade to go 1.26.8
* [`bfa89ca4`](https://github.com/siderolabs/extensions/commit/bfa89ca41ba1240edc8c6c28722e254b955425f7) chore: bump tools, pkgs, go-tools
* [`083f238c`](https://github.com/siderolabs/extensions/commit/083f238cf28fde8aeb4a2017e7f33d526a31f69a) chore: update go to 1.27.1, direct dep updates
* [`baf12744`](https://github.com/siderolabs/extensions/commit/baf12744408e18749e98d5a1d21444b77c1bbd30) chore: component updates (2026-09-10)
* [`2a2873c1`](https://github.com/siderolabs/extensions/commit/2a2873c10156f62c8e144ea43523127fbc065d8a) feat: add dvb-pt3 extension
* [`acb82c6b`](https://github.com/siderolabs/extensions/commit/acb82c6b89030ff50e60020316955989f9ecfce1) feat: add Intel HD audio system extension
* [`7d8b5c9f`](https://github.com/siderolabs/extensions/commit/7d8b5c9fe72e669592e0a6cfb37d5d3fda00bba0) release(v1.15.0-alpha.0): prepare release
* [`cf7ad2b7`](https://github.com/siderolabs/extensions/commit/cf7ad2b75d812d8ad2ea5b6affb7640eddb2cdc1) fix(nfs-server): harden bind mounts with nodev,noexec,nosuid
* [`1df903bd`](https://github.com/siderolabs/extensions/commit/1df903bda0092bf0f6eee1b82dc22b84373f23ee) docs: multipathd
* [`777096f9`](https://github.com/siderolabs/extensions/commit/777096f9d71ae2fc284af3f522dc27b74d2e5cf5) feat: update to containerd 2.3.5
* [`cc0c57c5`](https://github.com/siderolabs/extensions/commit/cc0c57c56ab6b024cc62f79e9c912d06db2192b7) feat: add NFS server extension
* [`e9498f6a`](https://github.com/siderolabs/extensions/commit/e9498f6ade0b203b0e274512e1eeb6457b81c48c) feat: switch to nri for nvidia
* [`508c918b`](https://github.com/siderolabs/extensions/commit/508c918b131fac713b4bd0ae4ed47047c98441d3) feat: replace wolfi build roots with stagex
* [`d804199f`](https://github.com/siderolabs/extensions/commit/d804199fbf9b1e22bd25ac9a681be611ef77690c) feat: update glibc to 2.44
* [`09b2b40c`](https://github.com/siderolabs/extensions/commit/09b2b40c7ff800d647cc255a9369882a9b59a6a7) fix: avoid virtqemud reconnect deadlock
* [`1097ccd2`](https://github.com/siderolabs/extensions/commit/1097ccd279389f733ae6a91313d3104798097c34) feat: add libvirtd
* [`678bf422`](https://github.com/siderolabs/extensions/commit/678bf4223262a25691f78c1fa3a46085a0c207b3) fix: nvidia vulkan paths
* [`a0f602c5`](https://github.com/siderolabs/extensions/commit/a0f602c58248ca9c108e521dbc847ec9abe4e560) feat: add kata-containers-nvidia-gpu-snp extension
* [`f0d89142`](https://github.com/siderolabs/extensions/commit/f0d891421506d226a335f7d05bf1d3345120a047) fix: wait for multipath configuration
* [`631db053`](https://github.com/siderolabs/extensions/commit/631db053516f27e7df265110af763b4a59c17a40) fix: update multipath-tools to 0.14.3
* [`eac6c72a`](https://github.com/siderolabs/extensions/commit/eac6c72a44f2850e375a041f184eedb6a3cdac4a) fix: update CRI configs for version 4
* [`ba4b2750`](https://github.com/siderolabs/extensions/commit/ba4b2750047bc067aa006ecc163816a1d2c9d700) feat: update OpenZFS to 2.4.4
* [`26822f5c`](https://github.com/siderolabs/extensions/commit/26822f5c95ab96da26eedfeb83c5a035b48670a4) chore: update Go to 1.26.7
* [`853c219b`](https://github.com/siderolabs/extensions/commit/853c219b1e5e5ded915c6237d97d4bc2826af927) fix: drop multipath dependency on cri
* [`85f5bfbf`](https://github.com/siderolabs/extensions/commit/85f5bfbf3c49e7d9504b251f4f9cd4c063b67df8) docs: update broken talos.dev URLs to docs.siderolabs.com
* [`f2c879a7`](https://github.com/siderolabs/extensions/commit/f2c879a7c5ab806063b6a48d347ae0d78df91b28) feat: add cachefilesd extension
</p>
</details>

### Changes since v1.15.0-beta.1
<details><summary>7 commits</summary>
<p>

* [`715b3dd`](https://github.com/siderolabs/extensions/commit/715b3dd97f780f2775b6a2ad2e69ef1f77da9e1b) feat: update dependencies
* [`de85b13`](https://github.com/siderolabs/extensions/commit/de85b1344c79900cf69bc98dc6ad2f50068505ca) feat: update ZFS to 2.4.5
* [`c115d2a`](https://github.com/siderolabs/extensions/commit/c115d2ae33c46e9cf52a6e7f321e13cf2df6b20c) fix: serialize glibc install
* [`281ffb9`](https://github.com/siderolabs/extensions/commit/281ffb93e388fafd154f8afd74edc8475cb16d38) feat: bump dependencies
* [`94fed20`](https://github.com/siderolabs/extensions/commit/94fed20b69f3419b38faabea90c2eeeadd5b5937) feat: add nvidia-tegra-nvgpu extension for Jetson Orin
* [`b71e42d`](https://github.com/siderolabs/extensions/commit/b71e42d1b0bbbff77728d2b8a9cfb4a9dc5bc548) feat: add erofs extension
* [`3875764`](https://github.com/siderolabs/extensions/commit/3875764d7b37f44c83ad3e8c1968a5d954d59466) feat: build qemu with libpng
</p>
</details>

### Changes from siderolabs/pkgs
<details><summary>105 commits</summary>
<p>

* [`9465f99`](https://github.com/siderolabs/pkgs/commit/9465f9927445b6f8cac0ecad04d50d518350eacf) feat: update Go to 1.27.5
* [`46a27b4`](https://github.com/siderolabs/pkgs/commit/46a27b4196f2955495491b2b3864bac3824d8cee) feat: enable CONFIG_AMD_PMF on amd64
* [`d0ff02b`](https://github.com/siderolabs/pkgs/commit/d0ff02ba17bc3acaf127a842a18f9377faeb477a) feat: enable acpi ffh address space handler on arm64
* [`d1b8832`](https://github.com/siderolabs/pkgs/commit/d1b8832fd386e2cd718ccaf0d0b486f52b5c518f) feat: add SBOMs for the pkgs used by Image Factory
* [`8aedc6d`](https://github.com/siderolabs/pkgs/commit/8aedc6de7e75e0041f5aecc14e0382fd8783f8ba) feat: update to ZFS 2.4.5
* [`0a76edb`](https://github.com/siderolabs/pkgs/commit/0a76edb3c1f405f9a2a83ae3ff5f26043cbd6cd5) feat: update containerd to 2.3.8
* [`49664f6`](https://github.com/siderolabs/pkgs/commit/49664f6c183e9027b1e953fbeab74f9177437cfb) feat: update dependencies
* [`9c6314a`](https://github.com/siderolabs/pkgs/commit/9c6314aae6455f3d6e12601686c67490cbcc2b27) feat: enable NXP i.MX8QM support on arm64
* [`bb45d57`](https://github.com/siderolabs/pkgs/commit/bb45d579cbf3825f85ba54ee1be6ad1942ccb3fe) feat: bump dependencies
* [`341d061`](https://github.com/siderolabs/pkgs/commit/341d061f93e1f90dda3dcbad9cb14a64021e68e7) feat: ship the GA10B firmware with the Tegra GPU modules
* [`21ac37e`](https://github.com/siderolabs/pkgs/commit/21ac37ea535b377406c6f925167be2821604d250) feat: enable CONFIG_EROFS_FS in kernel config
* [`7251b52`](https://github.com/siderolabs/pkgs/commit/7251b52b56d4b9e5cbaf0261c21682fa779b7f8e) feat: update the Tegra GPU modules to jetson_39.2.2
* [`5a8e2a3`](https://github.com/siderolabs/pkgs/commit/5a8e2a3602fd3b5ec710f2667f9fcf70860e269e) feat: add Tegra GPU kernel modules for Jetson Orin
* [`a317fbe`](https://github.com/siderolabs/pkgs/commit/a317fbe7e4842450952efe254f9be7cb023253f7) fix: restore silicon platform detection on Tegra234
* [`888015c`](https://github.com/siderolabs/pkgs/commit/888015c380cf61ae8eefcfa4a86009920dba59f0) feat: update gdrcopy 2.7
* [`6544d75`](https://github.com/siderolabs/pkgs/commit/6544d756ef1b9e84ac37a5c84d55f93ef15431cc) feat: update dependencies
* [`7d55c70`](https://github.com/siderolabs/pkgs/commit/7d55c709688479e015ac3fd4f1caa873e8c0fa35) feat: update Linux firmware to 20261124
* [`9e21a45`](https://github.com/siderolabs/pkgs/commit/9e21a45ad85e8685f8fffafe28f7d4af51ec8c26) fix: update iPXE to fix TLS 1.3 handshake
* [`479951b`](https://github.com/siderolabs/pkgs/commit/479951b9679b7fbce91fae445f7cb2b7e9018ed9) feat: update Linux to 7.3.6
* [`ca22d30`](https://github.com/siderolabs/pkgs/commit/ca22d3026c11dbd290329fbe2ce4c49796c96aeb) feat: update libseccomp to 2.6.2
* [`359dfab`](https://github.com/siderolabs/pkgs/commit/359dfab7bbbd699ced5f2483755fb5263fc5b41f) feat: enable MEMORY_FAILURE
* [`8862835`](https://github.com/siderolabs/pkgs/commit/8862835e0607d289a7110b428f3ebae8eba08a87) feat: enable DCB support in the i40e driver
* [`71bc2c8`](https://github.com/siderolabs/pkgs/commit/71bc2c8bd889fd82d4219c6ab99916659a1d83ab) feat: bump dependencies
* [`1b52e75`](https://github.com/siderolabs/pkgs/commit/1b52e7597c15f4e83597c6a2077dc7f5462e0daa) feat: update DRBD to 9.3.5
* [`c5413ba`](https://github.com/siderolabs/pkgs/commit/c5413bad8389cebe13f5530908157ca23cc44e0f) fix: backport virtio UDP tunnel GSO outer protocol validation
* [`68f3256`](https://github.com/siderolabs/pkgs/commit/68f32565a8db022abe791e50f1a64b0ec4086c1f) fix: add azure nvme udev rules
* [`aca5710`](https://github.com/siderolabs/pkgs/commit/aca57105787e480fa257d3be103ccb6b750cfc5b) feat: bump dependencies
* [`12e7ca8`](https://github.com/siderolabs/pkgs/commit/12e7ca8ffbae080d2431962d3702fb49f3c509a8) feat: enable HP WMI sensors hwmon driver on amd64
* [`d94b9da`](https://github.com/siderolabs/pkgs/commit/d94b9da8b5467b9b71c0bbe090804173ee6ed273) feat: update Linux to 7.3.4
* [`17fdd33`](https://github.com/siderolabs/pkgs/commit/17fdd3333e028525c10cbd90197c4958c03936da) feat: enable cost-based cgroup IO controller
* [`711a307`](https://github.com/siderolabs/pkgs/commit/711a307c2e24d205d704693cbd964896bd6282c3) feat: enable NTSYNC module
* [`af6b1f8`](https://github.com/siderolabs/pkgs/commit/af6b1f86ce2f174d6bc40207d57d4f0b5b7273ee) feat: enable AMD Pensando ionic and ionic_rdma
* [`eb9b5dd`](https://github.com/siderolabs/pkgs/commit/eb9b5ddaf49d9786f0e79334bc6bb85ec1c70e7d) feat: enable EFI vars pstore and dynamic netconsole
* [`8359f7f`](https://github.com/siderolabs/pkgs/commit/8359f7f7e6a7bfa71963405b8e99cac35a3ac9c5) feat: bump dependencies
* [`33486c9`](https://github.com/siderolabs/pkgs/commit/33486c9b94bc677f1e13ea1f24a231006895efc4) feat: enable arm64 SMMUv3 SVA for ATS (NVIDIA Grace Hopper)
* [`5c111c8`](https://github.com/siderolabs/pkgs/commit/5c111c8079a8e0114aeecdf61131ce45fd5897b0) fix: enable BROADCOM PHY on amd64
* [`c827b30`](https://github.com/siderolabs/pkgs/commit/c827b30043a504beee23ec951132cceb48622c2e) feat: update dependencies
* [`ff868eb`](https://github.com/siderolabs/pkgs/commit/ff868eb6cc7dd5180ad4c994db2b0d57e2dc89d7) feat: bump remaining dependencies
* [`bfdc8ae`](https://github.com/siderolabs/pkgs/commit/bfdc8ae6c75a57623fd22c66a748e98476bd6e72) feat: update NVIDIA drivers
* [`4451182`](https://github.com/siderolabs/pkgs/commit/4451182794b44a05862a31f8d300b9243ac90ee0) feat: update backportable dependencies
* [`e406ef2`](https://github.com/siderolabs/pkgs/commit/e406ef2a80e82fe75b7c6aace6c8bf3cf569d9d4) feat: enable arm64 ff-a tpm crb support
* [`6e225ae`](https://github.com/siderolabs/pkgs/commit/6e225ae6d52833b6981d396e032d3759ea326df5) feat: enable applesmc on amd64
* [`2c33dc1`](https://github.com/siderolabs/pkgs/commit/2c33dc199ae794acafe493d9634817036526cdad) feat: enable EDAC_10NM kernel option
* [`5a48570`](https://github.com/siderolabs/pkgs/commit/5a48570db39ebf82a762a7e8f265437b3e03185f) feat: enable kTLS device offload (CONFIG_TLS_DEVICE, CONFIG_MLX5_EN_TLS)
* [`b4b1cec`](https://github.com/siderolabs/pkgs/commit/b4b1cecfcf3d27cfd00ecd7b8284469fd8d09d5a) feat: add new flavor of NVIDIA 'new feature' for 615.x
* [`9b40a60`](https://github.com/siderolabs/pkgs/commit/9b40a60e5b7ad6fec3eda0adf6f243f0b41d8730) feat: update Linux to 7.3
* [`641c033`](https://github.com/siderolabs/pkgs/commit/641c033581593597d60351fe497e8d2f08a6ed71) fix: restore ACPI power button
* [`8eab26a`](https://github.com/siderolabs/pkgs/commit/8eab26a6a03e61ceecdd7947b84acd17ad94d254) chore: update DRBD compat
* [`3890840`](https://github.com/siderolabs/pkgs/commit/389084023a15ce0abf09c3314b73dd5945a386b6) feat: update Linux to 6.18.57
* [`465612a`](https://github.com/siderolabs/pkgs/commit/465612a4410cce94a793f19b3c4f4b555d8df977) feat: update to containerd 2.3.7
* [`cbcef4d`](https://github.com/siderolabs/pkgs/commit/cbcef4d69709d5f40ebe68d827ea83d0abe93634) feat: update Linux to 6.18.56
* [`7bb6d79`](https://github.com/siderolabs/pkgs/commit/7bb6d79be1c6c2478fc18a92e84f7dd1af948ed2) feat: bump deps
* [`305b1b6`](https://github.com/siderolabs/pkgs/commit/305b1b6422ceb1d4e753302f7a7b6fc0afcc5e5e) feat: bump deps
* [`2a7769e`](https://github.com/siderolabs/pkgs/commit/2a7769ed74b945f6b019514692101bd521b551db) feat: enable bhyve guest support on amd64
* [`ce4bafb`](https://github.com/siderolabs/pkgs/commit/ce4bafbaa8752613a0a2f2107bfc4150d77e3641) feat: enable CONFIG_DRM_ACCEL_AMDXDNA on amd64
* [`8f7ce6c`](https://github.com/siderolabs/pkgs/commit/8f7ce6c9e4be02161ae3287695f6a6a1b09cf692) feat: enable CONFIG_MOTORCOMM_PHY on arm64
* [`fa71c34`](https://github.com/siderolabs/pkgs/commit/fa71c34e441d4b7426658c70b0073fdb917404ca) feat: enable pNFS block and SCSI layouts in nfsd
* [`f6b8411`](https://github.com/siderolabs/pkgs/commit/f6b8411d0c6fd17c273bbf46a42e18a12587e0e0) feat: add hailort v5 package
* [`64af669`](https://github.com/siderolabs/pkgs/commit/64af6690ae487a9d8b8e0344035ccf09c00e3fca) feat: enable Qualcomm Cloud AI 100 (QAIC) driver
* [`518972a`](https://github.com/siderolabs/pkgs/commit/518972a578a09b2bee7a6ba45546f844747bcb57) fix: add a patch to fix booting on Apple hardware
* [`2b782b6`](https://github.com/siderolabs/pkgs/commit/2b782b61997c1dfc4aa12c02cabc18b7d6bea2e6) feat: update Linux to 6.18.54, runc to 1.5.2
* [`4871c10`](https://github.com/siderolabs/pkgs/commit/4871c10ff33a9ad588efb2401187fb3429e08475) feat: enable CONFIG_CRYPTO_ECC, CONFIG_CRYPTO_ECDH on arm64 to match amd64
* [`b4cb94c`](https://github.com/siderolabs/pkgs/commit/b4cb94c75af8e3255eb9e14fd157a77e8f85dd97) feat: enable CONFIG_BLK_WBT
* [`6868054`](https://github.com/siderolabs/pkgs/commit/686805431e59ac4853c51c05d766c81f74e2c451) feat: update containerd to 2.3.6
* [`55806c6`](https://github.com/siderolabs/pkgs/commit/55806c609ddd629616d8e84a35106628e1bf2ec8) feat: update systemd to v262
* [`a2b57ee`](https://github.com/siderolabs/pkgs/commit/a2b57eea7abc028701e39a5a5960e75d61d9416e) fix: add missing sboms for swtpm
* [`12b29b3`](https://github.com/siderolabs/pkgs/commit/12b29b3a1b09c185c8c09651caca89026b3ab57c) feat: update Linux to 6.18.53
* [`6868000`](https://github.com/siderolabs/pkgs/commit/686800055f2ef93adf254abb7ae339f5cb33627f) feat: bump dependencies
* [`bed8e18`](https://github.com/siderolabs/pkgs/commit/bed8e185ade6f90e911b02f515a0ed4106c69c24) feat: add swtpm
* [`777c95f`](https://github.com/siderolabs/pkgs/commit/777c95fb11e6c2a32927b152c80a4723a7394a70) feat: enable CONFIG_MACSEC in the kernel
* [`99ec357`](https://github.com/siderolabs/pkgs/commit/99ec35767254e1785b730f923166b2a61f242ba7) feat: update DRBD & Linux firmware
* [`a51429b`](https://github.com/siderolabs/pkgs/commit/a51429b07a01e3494df91a1bbf2048e52ab839ec) feat(kernel): enable CONFIG_NO_HZ_FULL
* [`b39d2c3`](https://github.com/siderolabs/pkgs/commit/b39d2c385802da6f4001520fb3107b52c7f152f9) feat: update Linux to 6.18.52
* [`69ed550`](https://github.com/siderolabs/pkgs/commit/69ed550370d9ab9935fdef4fba5f90705aa97922) feat: update Linux to 6.18.51
* [`f380535`](https://github.com/siderolabs/pkgs/commit/f3805354497f17d96a774e5b5622b1fbdbf45ae1) chore: rekres
* [`05913b5`](https://github.com/siderolabs/pkgs/commit/05913b5a67e09da6713fec4310488602b7214d02) chore: updates 2026-09-10
* [`1a28bfb`](https://github.com/siderolabs/pkgs/commit/1a28bfb9dfa24b0b1cf69020f62781cc23153529) chore: update tools, toolchain, rustc
* [`e7b09e2`](https://github.com/siderolabs/pkgs/commit/e7b09e28164e85ab448e47e073864ee6fef09975) feat: enable earth-pt3 dvb driver
* [`5096469`](https://github.com/siderolabs/pkgs/commit/5096469b3d563ff043d23146bcc5d2252e31323c) feat: update libpathrs to 0.2.6
* [`43e533c`](https://github.com/siderolabs/pkgs/commit/43e533c8387a9b2751b0036bf19351291556306e) feat: update Linux to 6.18.50
* [`977b61f`](https://github.com/siderolabs/pkgs/commit/977b61fb151992e74cbd89a4dcd921f91dc30ac8) feat: update containerd to 2.3.5
* [`43e6298`](https://github.com/siderolabs/pkgs/commit/43e6298f76423318f9d8aa4469ed171271dd24a4) fix: add a kernel patch for EFI SecureBoot integrity lockdown
* [`a8b682b`](https://github.com/siderolabs/pkgs/commit/a8b682b77160d065c4662dd9f06f31c38a298ac6) feat: add kernel modules to enable Intel HD audio
* [`ff111ff`](https://github.com/siderolabs/pkgs/commit/ff111ff2db66442544a8dc97871f6eba44f1481e) feat: enable Apple Silicon platform drivers
* [`e68eeb5`](https://github.com/siderolabs/pkgs/commit/e68eeb5a2c78f4dedad087e33a87a272f060d8ef) feat: enable VIRTIO_INPUT as built-in for amd64/arm64
* [`381fc2d`](https://github.com/siderolabs/pkgs/commit/381fc2d45303a4909f65196c9875063e8010a009) feat: bump kernel to 6.18.49
* [`5394321`](https://github.com/siderolabs/pkgs/commit/539432102f629aaaac3467052d88c1c8c092e2bd) feat: enable CONFIG_USB_LAN78XX and CONFIG_MICROCHIP_PHY on amd64
* [`4b9bf36`](https://github.com/siderolabs/pkgs/commit/4b9bf36f402384842238f2f191451ba90e7bc3ef) fix: preserve symlinks for libudev
* [`50bf09f`](https://github.com/siderolabs/pkgs/commit/50bf09fe4bc7cbc7e09d015d891506a6f30032d5) fix: update OpenSSL to 3.6.4
* [`f2b7acf`](https://github.com/siderolabs/pkgs/commit/f2b7acf132341319c8e0f309487f5b714857c968) feat: update kernel to 6.18.48
* [`73327ff`](https://github.com/siderolabs/pkgs/commit/73327ff97cac2cf3d544cbc3d8f417ee46e694f9) feat: bump kernel to 6.18.47
* [`b6b2843`](https://github.com/siderolabs/pkgs/commit/b6b284315268fa0bd4d5d9067ebaf35c3488fcd5) feat: enable CONFIG_XFRM_INTERFACE in the kernel
* [`696fa3c`](https://github.com/siderolabs/pkgs/commit/696fa3c27c4d2928d3cbf9fcaf89d3b7db1de47b) feat: expose more software as pkgs
* [`aa069d3`](https://github.com/siderolabs/pkgs/commit/aa069d3df40ad2150e7db3ba7b677441b33f8ac6) chore: update OpenZFS to 2.4.4
* [`c1837b6`](https://github.com/siderolabs/pkgs/commit/c1837b630397e1b331876e99f9dbe7ab1c8ce52e) feat: bump kernel to 6.18.46
* [`28f5f23`](https://github.com/siderolabs/pkgs/commit/28f5f23ccf05ac8633e9f85146e47f27bbbae99f) feat: enable SPD5118 sensor driver
* [`bc45b69`](https://github.com/siderolabs/pkgs/commit/bc45b690bd6008343a99df03c516e22f73e30fce) feat: backport aes256k support (Ceph)
* [`b914c26`](https://github.com/siderolabs/pkgs/commit/b914c261a6141b40d6fc93514c458985467b1585) feat: update Go to 1.26.7
* [`caac515`](https://github.com/siderolabs/pkgs/commit/caac51549df4350dda473edd848166b2ce1b8a39) feat: update Linux to 6.18.45
* [`ada230a`](https://github.com/siderolabs/pkgs/commit/ada230ad41a2c869c558f2a0b4241e4f4c4c1a2a) feat: enable IPSec offload and dma-buf heaps
* [`33d14e0`](https://github.com/siderolabs/pkgs/commit/33d14e0e8432917a3404ab7ac2b8339dbdff8818) feat(kernel): enable CONFIG_MLX5_VFIO_PCI
* [`107b628`](https://github.com/siderolabs/pkgs/commit/107b62874966d6acab1a0509c89f68e6015552af) feat: kernel: enable MPTCP, sched_ext
* [`c9173bb`](https://github.com/siderolabs/pkgs/commit/c9173bb3fa60ae23ad8f2c6e8cee0499a8c45077) feat: move IPVS into modules
* [`d418aa7`](https://github.com/siderolabs/pkgs/commit/d418aa74ca7237ea573f4580f469d9ece839c7fb) feat: update containerd to 2.3.4
* [`c4a6a61`](https://github.com/siderolabs/pkgs/commit/c4a6a61a1a6ea195e67fe9e5d4cb6984c90b50b0) feat: update Go to 1.26.6
</p>
</details>

### Changes from siderolabs/tools
<details><summary>26 commits</summary>
<p>

* [`f1bb749`](https://github.com/siderolabs/tools/commit/f1bb7498d0c6443c5537eaf2e2db3ecfced14328) feat: update Go to 1.27.5
* [`6f52176`](https://github.com/siderolabs/tools/commit/6f52176b3912a46056c2547ee853d741a1057754) feat: bump dependencies
* [`2717cc7`](https://github.com/siderolabs/tools/commit/2717cc71c088568de5c79b4de3b10fad33fb02c7) feat: add SBOMs for the remaining tools images
* [`d69eecb`](https://github.com/siderolabs/tools/commit/d69eecb460962a06519446d4e305612f7c6544c6) feat: add SBOMs for cpio, ca-certificates and squashfs-tools
* [`e490133`](https://github.com/siderolabs/tools/commit/e4901331eaa615773e23f5b38e64783190f6a482) feat: bump dependencies
* [`8bb1115`](https://github.com/siderolabs/tools/commit/8bb11156d5d1d7f6bc8a0115804d121977a29555) feat: bump dependencies
* [`ddb73ab`](https://github.com/siderolabs/tools/commit/ddb73ab7551dbf4d54fd7d1889b62e5f1d939ab2) fix: revert flex to 2.6.4
* [`f3fc2ad`](https://github.com/siderolabs/tools/commit/f3fc2ad255123ba43c6318bdb74c8d15e4e0978b) feat: update Go to 1.27.4
* [`960cf75`](https://github.com/siderolabs/tools/commit/960cf75b9925c59c2ccb695c13a1d30a028c7985) feat: update dependencies
* [`54f72f9`](https://github.com/siderolabs/tools/commit/54f72f992fe7dcc1c038c5d6435fba6cfd4768d5) feat: update dependencies
* [`2d70a26`](https://github.com/siderolabs/tools/commit/2d70a26416b84373885c755ce628d62542cb0a5c) feat: update Go to 1.27.3
* [`151acc5`](https://github.com/siderolabs/tools/commit/151acc57e11886110bffcf89cb4e7a6a59da4cf5) feat: update dependencies
* [`e952d34`](https://github.com/siderolabs/tools/commit/e952d347780c0b72ccc1191f3804be11e4ccd8cf) feat: update llvm to 23.1.3
* [`32e115c`](https://github.com/siderolabs/tools/commit/32e115c36cbc94cc7cfb0299497bbb4bd6b1b1e4) fix: restore llvm 22 for rust compatibility
* [`47166ad`](https://github.com/siderolabs/tools/commit/47166adc2b76ff4ead4843fbe0ad5b42e54ec520) feat: bump deps
* [`d40b203`](https://github.com/siderolabs/tools/commit/d40b203821b63da62f9b04aab6c116b500bc0327) feat: update tools components
* [`19bb4b7`](https://github.com/siderolabs/tools/commit/19bb4b7facf4cb83f7f0c979422ae4642bc1a4c9) chore: downgrade llvm to major 22
* [`b28aa66`](https://github.com/siderolabs/tools/commit/b28aa66476f19f3449a9651edfdca6900a325537) chore: bump util-linux 2.42.3
* [`1023701`](https://github.com/siderolabs/tools/commit/1023701f7b0a51dbb67d03fb204313151c095ba9) chore: update dependencies 2026-09-08
* [`c3165c7`](https://github.com/siderolabs/tools/commit/c3165c77d1f7cecce410d49aad533b9e2af546fe) chore: update toolchain image
* [`09ccc74`](https://github.com/siderolabs/tools/commit/09ccc74617a534838109bc64bb663f7c7c40fcd2) feat: bump go to 1.26.8
* [`35fab51`](https://github.com/siderolabs/tools/commit/35fab513ae40e9532a9db17bdaace50d4578a470) fix: update OpenSSL to 3.6.4
* [`e033f2a`](https://github.com/siderolabs/tools/commit/e033f2af700a81a4199188cefced8b43e94487ff) feat: move more packages into separate images
* [`d102f15`](https://github.com/siderolabs/tools/commit/d102f15b6ce95fb526a964a3eb8908bc235d1989) feat: update Go to 1.26.7
* [`fd531a3`](https://github.com/siderolabs/tools/commit/fd531a36b8f9668316e1dd1f7938ef26e36df77e) feat: update Go to 1.26.6
* [`5eabe31`](https://github.com/siderolabs/tools/commit/5eabe31f240b3f80df0956f53651df706e0dbf4e) chore: rekres 2026-08-12
</p>
</details>

### Dependency Changes

* **github.com/siderolabs/pkgs**   v1.14.0-15-g2f03590 -> v1.15.0
* **github.com/siderolabs/tools**  v1.14.0-5-g87316ca -> v1.15.0

Previous release can be found at [v1.14.0](https://github.com/siderolabs/extensions/releases/tag/v1.14.0)

## [Talos System Extensions 1.15.0-beta.1](https://github.com/siderolabs/extensions/releases/tag/v1.15.0-beta.1) (2026-11-26)

Welcome to the v1.15.0-beta.1 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://docs.siderolabs.com/talos/v1.14/build-and-extend-talos/custom-images-and-development/system-extensions) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### NVIDIA LTS Branch

NVIDIA LTS was updated to 620.x, which removes nonfree build of the NVIDIA drivers.
Image Factory on upgrade from previous versions of Talos will replace the nonfree-LTS extension with open-source-LTS extension, which is the only supported variant of the LTS branch.
Starting with driver 620, NVIDIA Fabric Manager has a standalone version (2.0.x), so `nvidia-fabricmanager-lts` now bundles
Fabric Manager 2.0.0.rel106 together with the `libnvidia-fmdrv` library from the 620.70.06 driver, as described in the
[Fabric Manager User Guide](https://docs.nvidia.com/datacenter/tesla/fabric-manager-user-guide/index.html).


### NVIDIA New Feature Branch

New `nvidia-open-gpu-kernel-modules-new-feature`, `nvidia-container-toolkit-new-feature` and `nvidia-fabricmanager-new-feature`
extensions track the NVIDIA "new feature" driver branch (615.x), in addition to the existing `lts` and `production` variants.
Only the open-source kernel modules are provided for this branch, as NVIDIA does not ship a proprietary build of 615.x.


### Component Updates

ceph: 21.3.0
cloud-provider-aws: v1.37.5
cloudflared: 2026.11.1
crun: 1.31
ctr: 2.3.7
drbd: 9.3.5
fuse: 3.18.3
glib: 2.90.0
gvisor: 20261116.1
hailort v5: 5.5.0
harbor-credential-provider: 0.2.0
hyperv-guest-agent: 7.3
Intel u-code: 20261110
kata-containers: 4.4.0
libvirt: 12.9.0
libxml2: 2.15.4
Linux firmware: 20261124
metal-agent: 0.1.7
nebula: 1.12.0
netbird: 0.83.2
newt: 1.20.1
NVIDIA gdrdrv: 2.7
NVIDIA LTS: 620.70.10
NVIDIA Production: 595.112.13
NVIDIA New Feature: 615.71.10
Open-iSCSI: 2.1.13
px-fuse: d87193e0eeaff563426c79de5dabdedfcbc98633
qemu: 11.1.3
qemu-guest-agent: 11.1.3
spin: 0.27.2
stargz-snapshotter: 0.19.1
tailscale: 1.104.7
tenstorrent: 2.12.0
youki: 0.8.0
xdma-driver: a918c51


### Contributors

* Andrey Smirnov
* Noel Georgi
* Maja Bojarska
* Mateusz Urbanek
* Justin Garrison
* Angelos Petheriotis
* Dennis Docter
* Dmitrii Sharshakov
* Mateusz Urbanek
* Max Makarov
* Utku Ozdemir
* saguila
* Calin Stefan
* Christian A. Jacobsen
* Christoph Engelbert (noctarius)
* Etienne Perot
* Evan Champion
* Fred Heinecke
* GitBluub
* Jake Watson
* Jarrad S
* Jiri Tyr
* Joakim Nohlgård
* Johan Thomsen
* Licia Seiker
* Matthew Kelch
* Maxime Louet
* Neil Levien
* Pranav Patil
* Prasanth Baskar
* Rokoucha
* Ruk Doe
* Ryuki Maruyama
* Sacha Weatherstone
* Scott Vandiver
* Simon Ostendorf
* Steffen Windoffer
* Steve Wills
* Steven Kreitzer
* Tom Plant
* domitoridesu
* nahsi
* usman.malik_ext
* zavermax

### Changes
<details><summary>88 commits</summary>
<p>

* [`c9b99b92`](https://github.com/siderolabs/extensions/commit/c9b99b920e43afa67814afae2e02e045df5de881) feat: update Linux firmware 20261124
* [`3bee0aed`](https://github.com/siderolabs/extensions/commit/3bee0aede3a170c890a78375660c9ae554a2b6c2) feat: update pkgs and tools
* [`53d36380`](https://github.com/siderolabs/extensions/commit/53d363801e3724cb22da0aeb0407a33a62561839) feat: update dependencies
* [`5151cf34`](https://github.com/siderolabs/extensions/commit/5151cf34df83128ce1618cb13b0f91c75b8f49e3) feat: uodate DRBD to 9.3.5
* [`b224ff45`](https://github.com/siderolabs/extensions/commit/b224ff4509761edcb726b1aa787376e919b24409) fix(ci): grype scan and reproducibility targets
* [`bd31d87c`](https://github.com/siderolabs/extensions/commit/bd31d87cb9a50d3f7b33ea42395c500cef336034) feat: update Intel u-code to 20261110
* [`29618ada`](https://github.com/siderolabs/extensions/commit/29618ada740b9c39b180817e064325a11eeafb3b) feat: sync with latest pkgs
* [`f52218c0`](https://github.com/siderolabs/extensions/commit/f52218c0f7482d0b5bcf26b031270b683a63c753) fix: nvidia fabric manager build with Go 1.27.4
* [`3ebc2b47`](https://github.com/siderolabs/extensions/commit/3ebc2b47dc729d809e1d8939f7e07a475f431dfb) fix: build of soci-snapshotter with Go 1.26.11
* [`52d96faa`](https://github.com/siderolabs/extensions/commit/52d96faaeea091f655cb8ae0ab3c1038578ae153) feat: update Go to 1.27.4
* [`b24d69ee`](https://github.com/siderolabs/extensions/commit/b24d69ee70361e081990672bf10aa4691e500058) fix(gvisor): install the official release binaries
* [`8db133ae`](https://github.com/siderolabs/extensions/commit/8db133ae509f67480f6973f302eab062b8a3b3d6) release(v1.15.0-beta.0): prepare release
* [`70bdada8`](https://github.com/siderolabs/extensions/commit/70bdada873ce16a6591d02c37cefa30643384b7d) chore: sync pkgs & tools
* [`d1acc64e`](https://github.com/siderolabs/extensions/commit/d1acc64eebe20b3caa6704872af9e7fa17d10221) feat: update tools/pkgs
* [`d66154d8`](https://github.com/siderolabs/extensions/commit/d66154d882d8e683151cd126b89e42beda785711) fix: add one more sidecar to gvisor build
* [`e5a1af71`](https://github.com/siderolabs/extensions/commit/e5a1af7154daf85207878b0b2ebe24c235b70e85) fix: install amd-npu firmware under the names the driver requests
* [`224af5b7`](https://github.com/siderolabs/extensions/commit/224af5b7d88a37b26979388e6795cb1bde68babd) feat: update virtualization components
* [`4910f07b`](https://github.com/siderolabs/extensions/commit/4910f07bf82fff52e0a95126b6e0f1e187c44e99) feat: update backportable dependencies
* [`af5a9f72`](https://github.com/siderolabs/extensions/commit/af5a9f7230b012934c02a16849694ef73047aa38) feat: add ACR credential provider
* [`ae2e4ed5`](https://github.com/siderolabs/extensions/commit/ae2e4ed566b99bc59ab0f74a8c1c753675e5e3b6) feat: add kubelet-credential-provider-vault extension
* [`0ebe9e31`](https://github.com/siderolabs/extensions/commit/0ebe9e3191a60697dc3071068972b2859972ff24) feat: add amd-npu extension
* [`8f31f100`](https://github.com/siderolabs/extensions/commit/8f31f100b24c652c693ef85f72790f5100e820a7) feat(nfs-server): honor non-port daemon configuration
* [`7ab5c88f`](https://github.com/siderolabs/extensions/commit/7ab5c88fa0b318bb284f27f30a24767908a0f78e) fix(nfs-server): wait for declared export backing mounts
* [`305535ad`](https://github.com/siderolabs/extensions/commit/305535ad647d18ab19dae037f9e32377bf08b269) feat: add dvb-usb-dvbsky extension for DVBSky USB DVB devices
* [`863e9079`](https://github.com/siderolabs/extensions/commit/863e90798a881eda4425827bad3d4ddea90e76e9) feat: update backportable dependencies
* [`2c96f83d`](https://github.com/siderolabs/extensions/commit/2c96f83d634710ea1c6a0c19137708c535a2c426) feat: update libvirt to 12.8.0
* [`6cc55966`](https://github.com/siderolabs/extensions/commit/6cc5596605851748cae34dcf1d232c43fdb7afbb) feat: catch up with pkgs/tools updates
* [`578c50a1`](https://github.com/siderolabs/extensions/commit/578c50a1a90d14f149e6aa663746aee6760184d4) feat: update NVIDIA drivers
* [`8f2dc1bb`](https://github.com/siderolabs/extensions/commit/8f2dc1bb42190f36abee9ededdfc0a6fd5d8051a) feat: update Linux firmware to 20261019
* [`6efe6205`](https://github.com/siderolabs/extensions/commit/6efe62057e8ec45953805983ff317340eb89d400) fix(stargz-snapshotter): add correct config, paths and mounts for estargz
* [`e455ac03`](https://github.com/siderolabs/extensions/commit/e455ac03c2c6d8f0cb161eda4559f751273916d8) release(v1.15.0-alpha.2): prepare release
* [`6b216763`](https://github.com/siderolabs/extensions/commit/6b2167636f28e03bec012b05e511133374a44eef) chore: sync pkgs
* [`523354d9`](https://github.com/siderolabs/extensions/commit/523354d9b4912adef2c288e02f4dc945e4b4ef9a) fix: harden kata-containers allowed pod annotations
* [`9baa6fa0`](https://github.com/siderolabs/extensions/commit/9baa6fa09e9ea31caddfe524f38c5e5fdecf29fe) feat: update kata containers to 4.3.1
* [`a4198e25`](https://github.com/siderolabs/extensions/commit/a4198e2560a8e8f5e12673908b64c6c4a52e8ae6) fix: generate kata-containers config from the upstream one
* [`1c8a4086`](https://github.com/siderolabs/extensions/commit/1c8a408648be949ec207ceffe90cb894bf23770b) feat: adapt to the kTLS changes
* [`9f2aa1d4`](https://github.com/siderolabs/extensions/commit/9f2aa1d47747b86b9c2697eb0308932c57b33513) feat: add new extensions for NVIDIA 'new feature' branch
* [`80d66960`](https://github.com/siderolabs/extensions/commit/80d66960d6d22e8dd3e8d3707a91eae60739109b) feat: update to Linux 7.3
* [`6e96d793`](https://github.com/siderolabs/extensions/commit/6e96d79367783e1c93f4aa5ed5bc7641a9a6604f) fix(multipathd): move statedir path from /etc to /var/lib
* [`776e232e`](https://github.com/siderolabs/extensions/commit/776e232ebe821f961ead4ccd4ec9aa315fdaa6f2) fix(soci-snapshotter): remove hardcoded debug log level
* [`9a265f4e`](https://github.com/siderolabs/extensions/commit/9a265f4e76f5d909cbcb0e79d26baeb40c65143f) chore: update pixman mirror
* [`3bb9a06e`](https://github.com/siderolabs/extensions/commit/3bb9a06e5078665c91e9854fceb14e494ade5dcd) fix: skip transient domains during shutdown
* [`502ca481`](https://github.com/siderolabs/extensions/commit/502ca481e91385baee4a7573c946c1717846ab47) fix: build glibc libgcc for fabric manager
* [`b0c76552`](https://github.com/siderolabs/extensions/commit/b0c76552144c8407543efe881a4e62772f36691d) fix: dereference hailo firmware symlinks
* [`02310d43`](https://github.com/siderolabs/extensions/commit/02310d439997c85f50e7a02d200bc357e9c59d8c) fix(gvisor): ship sidecar binaries in gvisor-bin
* [`2d54d361`](https://github.com/siderolabs/extensions/commit/2d54d3616fef021262b490db547465aee3461d45) chore: use bldr 0.6.5 and shortened tag
* [`5e2b32e0`](https://github.com/siderolabs/extensions/commit/5e2b32e0afceadcf21bd193de752cc84ff74cfe2) release(v1.15.0-alpha.1): prepare release
* [`e93d2424`](https://github.com/siderolabs/extensions/commit/e93d24249f04bcd949d626158e7a203935937c50) fix: replace lsscsi mirror
* [`c62786da`](https://github.com/siderolabs/extensions/commit/c62786da405476dfe11765ede9217891079998bc) feat: bump deps
* [`140de060`](https://github.com/siderolabs/extensions/commit/140de060968b28b17ef118808fb993e7a5332e8d) feat: add hailo v5 system extension
* [`7d75c4be`](https://github.com/siderolabs/extensions/commit/7d75c4be16b3e6455363a2e826a147d0de2c6761) feat: add qaic extension
* [`e17bf6f6`](https://github.com/siderolabs/extensions/commit/e17bf6f6a208888c1f424d02eb3b6ed4471d4a03) fix: switch to correct chrdev lock dir
* [`378217d9`](https://github.com/siderolabs/extensions/commit/378217d9733c05e0b6dce324f71941738dcbdf39) feat: update harbor-credential-provider to v0.2.0
* [`993f14ab`](https://github.com/siderolabs/extensions/commit/993f14ab1a9c3a3fe88c06f28692a226ac58f916) feat: add libnl to libvirt
* [`fdd57579`](https://github.com/siderolabs/extensions/commit/fdd5757940ece58052eadbcfc253bfe8b65ea4f9) fix(libvirtd): allow block device behind emulator TPM state
* [`5f08d0c1`](https://github.com/siderolabs/extensions/commit/5f08d0c19d52d1a705966bf822ffae455574a9d9) chore: bump metal-agent version to v0.1.7
* [`e3b52eb4`](https://github.com/siderolabs/extensions/commit/e3b52eb428fd75e97dab5a505eee492e791d3cbe) feat: add software TPM support to libvirtd
* [`f585712f`](https://github.com/siderolabs/extensions/commit/f585712f408131e66be55dc307880c508cde341d) chore: sync pkgs/tools with the latest
* [`6d4c0349`](https://github.com/siderolabs/extensions/commit/6d4c03499f32364e1814a1e54b736784b2809d5b) feat: update DRBD to 9.3.4 & Linux firmware
* [`1d78a28c`](https://github.com/siderolabs/extensions/commit/1d78a28c322eb4030142990662fc143d195a7cf0) feat(nfsrahead): read config from /etc/nfs.conf
* [`62074ae1`](https://github.com/siderolabs/extensions/commit/62074ae1a111e464df9fb616d4fe31504e4df16d) fix: point to non-existent dbus path for virtstoraged
* [`0a16e7d8`](https://github.com/siderolabs/extensions/commit/0a16e7d8f25b9990d565663c6af1f06df092739a) chore: switch Ceph mirror
* [`e3769b44`](https://github.com/siderolabs/extensions/commit/e3769b44b73be40dc1a40e042f5715b2326343c4) chore: downgrade to go 1.26.8
* [`bfa89ca4`](https://github.com/siderolabs/extensions/commit/bfa89ca41ba1240edc8c6c28722e254b955425f7) chore: bump tools, pkgs, go-tools
* [`083f238c`](https://github.com/siderolabs/extensions/commit/083f238cf28fde8aeb4a2017e7f33d526a31f69a) chore: update go to 1.27.1, direct dep updates
* [`baf12744`](https://github.com/siderolabs/extensions/commit/baf12744408e18749e98d5a1d21444b77c1bbd30) chore: component updates (2026-09-10)
* [`2a2873c1`](https://github.com/siderolabs/extensions/commit/2a2873c10156f62c8e144ea43523127fbc065d8a) feat: add dvb-pt3 extension
* [`acb82c6b`](https://github.com/siderolabs/extensions/commit/acb82c6b89030ff50e60020316955989f9ecfce1) feat: add Intel HD audio system extension
* [`7d8b5c9f`](https://github.com/siderolabs/extensions/commit/7d8b5c9fe72e669592e0a6cfb37d5d3fda00bba0) release(v1.15.0-alpha.0): prepare release
* [`cf7ad2b7`](https://github.com/siderolabs/extensions/commit/cf7ad2b75d812d8ad2ea5b6affb7640eddb2cdc1) fix(nfs-server): harden bind mounts with nodev,noexec,nosuid
* [`1df903bd`](https://github.com/siderolabs/extensions/commit/1df903bda0092bf0f6eee1b82dc22b84373f23ee) docs: multipathd
* [`777096f9`](https://github.com/siderolabs/extensions/commit/777096f9d71ae2fc284af3f522dc27b74d2e5cf5) feat: update to containerd 2.3.5
* [`cc0c57c5`](https://github.com/siderolabs/extensions/commit/cc0c57c56ab6b024cc62f79e9c912d06db2192b7) feat: add NFS server extension
* [`e9498f6a`](https://github.com/siderolabs/extensions/commit/e9498f6ade0b203b0e274512e1eeb6457b81c48c) feat: switch to nri for nvidia
* [`508c918b`](https://github.com/siderolabs/extensions/commit/508c918b131fac713b4bd0ae4ed47047c98441d3) feat: replace wolfi build roots with stagex
* [`d804199f`](https://github.com/siderolabs/extensions/commit/d804199fbf9b1e22bd25ac9a681be611ef77690c) feat: update glibc to 2.44
* [`09b2b40c`](https://github.com/siderolabs/extensions/commit/09b2b40c7ff800d647cc255a9369882a9b59a6a7) fix: avoid virtqemud reconnect deadlock
* [`1097ccd2`](https://github.com/siderolabs/extensions/commit/1097ccd279389f733ae6a91313d3104798097c34) feat: add libvirtd
* [`678bf422`](https://github.com/siderolabs/extensions/commit/678bf4223262a25691f78c1fa3a46085a0c207b3) fix: nvidia vulkan paths
* [`a0f602c5`](https://github.com/siderolabs/extensions/commit/a0f602c58248ca9c108e521dbc847ec9abe4e560) feat: add kata-containers-nvidia-gpu-snp extension
* [`f0d89142`](https://github.com/siderolabs/extensions/commit/f0d891421506d226a335f7d05bf1d3345120a047) fix: wait for multipath configuration
* [`631db053`](https://github.com/siderolabs/extensions/commit/631db053516f27e7df265110af763b4a59c17a40) fix: update multipath-tools to 0.14.3
* [`eac6c72a`](https://github.com/siderolabs/extensions/commit/eac6c72a44f2850e375a041f184eedb6a3cdac4a) fix: update CRI configs for version 4
* [`ba4b2750`](https://github.com/siderolabs/extensions/commit/ba4b2750047bc067aa006ecc163816a1d2c9d700) feat: update OpenZFS to 2.4.4
* [`26822f5c`](https://github.com/siderolabs/extensions/commit/26822f5c95ab96da26eedfeb83c5a035b48670a4) chore: update Go to 1.26.7
* [`853c219b`](https://github.com/siderolabs/extensions/commit/853c219b1e5e5ded915c6237d97d4bc2826af927) fix: drop multipath dependency on cri
* [`85f5bfbf`](https://github.com/siderolabs/extensions/commit/85f5bfbf3c49e7d9504b251f4f9cd4c063b67df8) docs: update broken talos.dev URLs to docs.siderolabs.com
* [`f2c879a7`](https://github.com/siderolabs/extensions/commit/f2c879a7c5ab806063b6a48d347ae0d78df91b28) feat: add cachefilesd extension
</p>
</details>

### Changes since v1.15.0-beta.0
<details><summary>11 commits</summary>
<p>

* [`c9b99b9`](https://github.com/siderolabs/extensions/commit/c9b99b920e43afa67814afae2e02e045df5de881) feat: update Linux firmware 20261124
* [`3bee0ae`](https://github.com/siderolabs/extensions/commit/3bee0aede3a170c890a78375660c9ae554a2b6c2) feat: update pkgs and tools
* [`53d3638`](https://github.com/siderolabs/extensions/commit/53d363801e3724cb22da0aeb0407a33a62561839) feat: update dependencies
* [`5151cf3`](https://github.com/siderolabs/extensions/commit/5151cf34df83128ce1618cb13b0f91c75b8f49e3) feat: uodate DRBD to 9.3.5
* [`b224ff4`](https://github.com/siderolabs/extensions/commit/b224ff4509761edcb726b1aa787376e919b24409) fix(ci): grype scan and reproducibility targets
* [`bd31d87`](https://github.com/siderolabs/extensions/commit/bd31d87cb9a50d3f7b33ea42395c500cef336034) feat: update Intel u-code to 20261110
* [`29618ad`](https://github.com/siderolabs/extensions/commit/29618ada740b9c39b180817e064325a11eeafb3b) feat: sync with latest pkgs
* [`f52218c`](https://github.com/siderolabs/extensions/commit/f52218c0f7482d0b5bcf26b031270b683a63c753) fix: nvidia fabric manager build with Go 1.27.4
* [`3ebc2b4`](https://github.com/siderolabs/extensions/commit/3ebc2b47dc729d809e1d8939f7e07a475f431dfb) fix: build of soci-snapshotter with Go 1.26.11
* [`52d96fa`](https://github.com/siderolabs/extensions/commit/52d96faaeea091f655cb8ae0ab3c1038578ae153) feat: update Go to 1.27.4
* [`b24d69e`](https://github.com/siderolabs/extensions/commit/b24d69ee70361e081990672bf10aa4691e500058) fix(gvisor): install the official release binaries
</p>
</details>

### Changes from siderolabs/pkgs
<details><summary>91 commits</summary>
<p>

* [`888015c`](https://github.com/siderolabs/pkgs/commit/888015c380cf61ae8eefcfa4a86009920dba59f0) feat: update gdrcopy 2.7
* [`6544d75`](https://github.com/siderolabs/pkgs/commit/6544d756ef1b9e84ac37a5c84d55f93ef15431cc) feat: update dependencies
* [`7d55c70`](https://github.com/siderolabs/pkgs/commit/7d55c709688479e015ac3fd4f1caa873e8c0fa35) feat: update Linux firmware to 20261124
* [`9e21a45`](https://github.com/siderolabs/pkgs/commit/9e21a45ad85e8685f8fffafe28f7d4af51ec8c26) fix: update iPXE to fix TLS 1.3 handshake
* [`479951b`](https://github.com/siderolabs/pkgs/commit/479951b9679b7fbce91fae445f7cb2b7e9018ed9) feat: update Linux to 7.3.6
* [`ca22d30`](https://github.com/siderolabs/pkgs/commit/ca22d3026c11dbd290329fbe2ce4c49796c96aeb) feat: update libseccomp to 2.6.2
* [`359dfab`](https://github.com/siderolabs/pkgs/commit/359dfab7bbbd699ced5f2483755fb5263fc5b41f) feat: enable MEMORY_FAILURE
* [`8862835`](https://github.com/siderolabs/pkgs/commit/8862835e0607d289a7110b428f3ebae8eba08a87) feat: enable DCB support in the i40e driver
* [`71bc2c8`](https://github.com/siderolabs/pkgs/commit/71bc2c8bd889fd82d4219c6ab99916659a1d83ab) feat: bump dependencies
* [`1b52e75`](https://github.com/siderolabs/pkgs/commit/1b52e7597c15f4e83597c6a2077dc7f5462e0daa) feat: update DRBD to 9.3.5
* [`c5413ba`](https://github.com/siderolabs/pkgs/commit/c5413bad8389cebe13f5530908157ca23cc44e0f) fix: backport virtio UDP tunnel GSO outer protocol validation
* [`68f3256`](https://github.com/siderolabs/pkgs/commit/68f32565a8db022abe791e50f1a64b0ec4086c1f) fix: add azure nvme udev rules
* [`aca5710`](https://github.com/siderolabs/pkgs/commit/aca57105787e480fa257d3be103ccb6b750cfc5b) feat: bump dependencies
* [`12e7ca8`](https://github.com/siderolabs/pkgs/commit/12e7ca8ffbae080d2431962d3702fb49f3c509a8) feat: enable HP WMI sensors hwmon driver on amd64
* [`d94b9da`](https://github.com/siderolabs/pkgs/commit/d94b9da8b5467b9b71c0bbe090804173ee6ed273) feat: update Linux to 7.3.4
* [`17fdd33`](https://github.com/siderolabs/pkgs/commit/17fdd3333e028525c10cbd90197c4958c03936da) feat: enable cost-based cgroup IO controller
* [`711a307`](https://github.com/siderolabs/pkgs/commit/711a307c2e24d205d704693cbd964896bd6282c3) feat: enable NTSYNC module
* [`af6b1f8`](https://github.com/siderolabs/pkgs/commit/af6b1f86ce2f174d6bc40207d57d4f0b5b7273ee) feat: enable AMD Pensando ionic and ionic_rdma
* [`eb9b5dd`](https://github.com/siderolabs/pkgs/commit/eb9b5ddaf49d9786f0e79334bc6bb85ec1c70e7d) feat: enable EFI vars pstore and dynamic netconsole
* [`8359f7f`](https://github.com/siderolabs/pkgs/commit/8359f7f7e6a7bfa71963405b8e99cac35a3ac9c5) feat: bump dependencies
* [`33486c9`](https://github.com/siderolabs/pkgs/commit/33486c9b94bc677f1e13ea1f24a231006895efc4) feat: enable arm64 SMMUv3 SVA for ATS (NVIDIA Grace Hopper)
* [`5c111c8`](https://github.com/siderolabs/pkgs/commit/5c111c8079a8e0114aeecdf61131ce45fd5897b0) fix: enable BROADCOM PHY on amd64
* [`c827b30`](https://github.com/siderolabs/pkgs/commit/c827b30043a504beee23ec951132cceb48622c2e) feat: update dependencies
* [`ff868eb`](https://github.com/siderolabs/pkgs/commit/ff868eb6cc7dd5180ad4c994db2b0d57e2dc89d7) feat: bump remaining dependencies
* [`bfdc8ae`](https://github.com/siderolabs/pkgs/commit/bfdc8ae6c75a57623fd22c66a748e98476bd6e72) feat: update NVIDIA drivers
* [`4451182`](https://github.com/siderolabs/pkgs/commit/4451182794b44a05862a31f8d300b9243ac90ee0) feat: update backportable dependencies
* [`e406ef2`](https://github.com/siderolabs/pkgs/commit/e406ef2a80e82fe75b7c6aace6c8bf3cf569d9d4) feat: enable arm64 ff-a tpm crb support
* [`6e225ae`](https://github.com/siderolabs/pkgs/commit/6e225ae6d52833b6981d396e032d3759ea326df5) feat: enable applesmc on amd64
* [`2c33dc1`](https://github.com/siderolabs/pkgs/commit/2c33dc199ae794acafe493d9634817036526cdad) feat: enable EDAC_10NM kernel option
* [`5a48570`](https://github.com/siderolabs/pkgs/commit/5a48570db39ebf82a762a7e8f265437b3e03185f) feat: enable kTLS device offload (CONFIG_TLS_DEVICE, CONFIG_MLX5_EN_TLS)
* [`b4b1cec`](https://github.com/siderolabs/pkgs/commit/b4b1cecfcf3d27cfd00ecd7b8284469fd8d09d5a) feat: add new flavor of NVIDIA 'new feature' for 615.x
* [`9b40a60`](https://github.com/siderolabs/pkgs/commit/9b40a60e5b7ad6fec3eda0adf6f243f0b41d8730) feat: update Linux to 7.3
* [`641c033`](https://github.com/siderolabs/pkgs/commit/641c033581593597d60351fe497e8d2f08a6ed71) fix: restore ACPI power button
* [`8eab26a`](https://github.com/siderolabs/pkgs/commit/8eab26a6a03e61ceecdd7947b84acd17ad94d254) chore: update DRBD compat
* [`3890840`](https://github.com/siderolabs/pkgs/commit/389084023a15ce0abf09c3314b73dd5945a386b6) feat: update Linux to 6.18.57
* [`465612a`](https://github.com/siderolabs/pkgs/commit/465612a4410cce94a793f19b3c4f4b555d8df977) feat: update to containerd 2.3.7
* [`cbcef4d`](https://github.com/siderolabs/pkgs/commit/cbcef4d69709d5f40ebe68d827ea83d0abe93634) feat: update Linux to 6.18.56
* [`7bb6d79`](https://github.com/siderolabs/pkgs/commit/7bb6d79be1c6c2478fc18a92e84f7dd1af948ed2) feat: bump deps
* [`305b1b6`](https://github.com/siderolabs/pkgs/commit/305b1b6422ceb1d4e753302f7a7b6fc0afcc5e5e) feat: bump deps
* [`2a7769e`](https://github.com/siderolabs/pkgs/commit/2a7769ed74b945f6b019514692101bd521b551db) feat: enable bhyve guest support on amd64
* [`ce4bafb`](https://github.com/siderolabs/pkgs/commit/ce4bafbaa8752613a0a2f2107bfc4150d77e3641) feat: enable CONFIG_DRM_ACCEL_AMDXDNA on amd64
* [`8f7ce6c`](https://github.com/siderolabs/pkgs/commit/8f7ce6c9e4be02161ae3287695f6a6a1b09cf692) feat: enable CONFIG_MOTORCOMM_PHY on arm64
* [`fa71c34`](https://github.com/siderolabs/pkgs/commit/fa71c34e441d4b7426658c70b0073fdb917404ca) feat: enable pNFS block and SCSI layouts in nfsd
* [`f6b8411`](https://github.com/siderolabs/pkgs/commit/f6b8411d0c6fd17c273bbf46a42e18a12587e0e0) feat: add hailort v5 package
* [`64af669`](https://github.com/siderolabs/pkgs/commit/64af6690ae487a9d8b8e0344035ccf09c00e3fca) feat: enable Qualcomm Cloud AI 100 (QAIC) driver
* [`518972a`](https://github.com/siderolabs/pkgs/commit/518972a578a09b2bee7a6ba45546f844747bcb57) fix: add a patch to fix booting on Apple hardware
* [`2b782b6`](https://github.com/siderolabs/pkgs/commit/2b782b61997c1dfc4aa12c02cabc18b7d6bea2e6) feat: update Linux to 6.18.54, runc to 1.5.2
* [`4871c10`](https://github.com/siderolabs/pkgs/commit/4871c10ff33a9ad588efb2401187fb3429e08475) feat: enable CONFIG_CRYPTO_ECC, CONFIG_CRYPTO_ECDH on arm64 to match amd64
* [`b4cb94c`](https://github.com/siderolabs/pkgs/commit/b4cb94c75af8e3255eb9e14fd157a77e8f85dd97) feat: enable CONFIG_BLK_WBT
* [`6868054`](https://github.com/siderolabs/pkgs/commit/686805431e59ac4853c51c05d766c81f74e2c451) feat: update containerd to 2.3.6
* [`55806c6`](https://github.com/siderolabs/pkgs/commit/55806c609ddd629616d8e84a35106628e1bf2ec8) feat: update systemd to v262
* [`a2b57ee`](https://github.com/siderolabs/pkgs/commit/a2b57eea7abc028701e39a5a5960e75d61d9416e) fix: add missing sboms for swtpm
* [`12b29b3`](https://github.com/siderolabs/pkgs/commit/12b29b3a1b09c185c8c09651caca89026b3ab57c) feat: update Linux to 6.18.53
* [`6868000`](https://github.com/siderolabs/pkgs/commit/686800055f2ef93adf254abb7ae339f5cb33627f) feat: bump dependencies
* [`bed8e18`](https://github.com/siderolabs/pkgs/commit/bed8e185ade6f90e911b02f515a0ed4106c69c24) feat: add swtpm
* [`777c95f`](https://github.com/siderolabs/pkgs/commit/777c95fb11e6c2a32927b152c80a4723a7394a70) feat: enable CONFIG_MACSEC in the kernel
* [`99ec357`](https://github.com/siderolabs/pkgs/commit/99ec35767254e1785b730f923166b2a61f242ba7) feat: update DRBD & Linux firmware
* [`a51429b`](https://github.com/siderolabs/pkgs/commit/a51429b07a01e3494df91a1bbf2048e52ab839ec) feat(kernel): enable CONFIG_NO_HZ_FULL
* [`b39d2c3`](https://github.com/siderolabs/pkgs/commit/b39d2c385802da6f4001520fb3107b52c7f152f9) feat: update Linux to 6.18.52
* [`69ed550`](https://github.com/siderolabs/pkgs/commit/69ed550370d9ab9935fdef4fba5f90705aa97922) feat: update Linux to 6.18.51
* [`f380535`](https://github.com/siderolabs/pkgs/commit/f3805354497f17d96a774e5b5622b1fbdbf45ae1) chore: rekres
* [`05913b5`](https://github.com/siderolabs/pkgs/commit/05913b5a67e09da6713fec4310488602b7214d02) chore: updates 2026-09-10
* [`1a28bfb`](https://github.com/siderolabs/pkgs/commit/1a28bfb9dfa24b0b1cf69020f62781cc23153529) chore: update tools, toolchain, rustc
* [`e7b09e2`](https://github.com/siderolabs/pkgs/commit/e7b09e28164e85ab448e47e073864ee6fef09975) feat: enable earth-pt3 dvb driver
* [`5096469`](https://github.com/siderolabs/pkgs/commit/5096469b3d563ff043d23146bcc5d2252e31323c) feat: update libpathrs to 0.2.6
* [`43e533c`](https://github.com/siderolabs/pkgs/commit/43e533c8387a9b2751b0036bf19351291556306e) feat: update Linux to 6.18.50
* [`977b61f`](https://github.com/siderolabs/pkgs/commit/977b61fb151992e74cbd89a4dcd921f91dc30ac8) feat: update containerd to 2.3.5
* [`43e6298`](https://github.com/siderolabs/pkgs/commit/43e6298f76423318f9d8aa4469ed171271dd24a4) fix: add a kernel patch for EFI SecureBoot integrity lockdown
* [`a8b682b`](https://github.com/siderolabs/pkgs/commit/a8b682b77160d065c4662dd9f06f31c38a298ac6) feat: add kernel modules to enable Intel HD audio
* [`ff111ff`](https://github.com/siderolabs/pkgs/commit/ff111ff2db66442544a8dc97871f6eba44f1481e) feat: enable Apple Silicon platform drivers
* [`e68eeb5`](https://github.com/siderolabs/pkgs/commit/e68eeb5a2c78f4dedad087e33a87a272f060d8ef) feat: enable VIRTIO_INPUT as built-in for amd64/arm64
* [`381fc2d`](https://github.com/siderolabs/pkgs/commit/381fc2d45303a4909f65196c9875063e8010a009) feat: bump kernel to 6.18.49
* [`5394321`](https://github.com/siderolabs/pkgs/commit/539432102f629aaaac3467052d88c1c8c092e2bd) feat: enable CONFIG_USB_LAN78XX and CONFIG_MICROCHIP_PHY on amd64
* [`4b9bf36`](https://github.com/siderolabs/pkgs/commit/4b9bf36f402384842238f2f191451ba90e7bc3ef) fix: preserve symlinks for libudev
* [`50bf09f`](https://github.com/siderolabs/pkgs/commit/50bf09fe4bc7cbc7e09d015d891506a6f30032d5) fix: update OpenSSL to 3.6.4
* [`f2b7acf`](https://github.com/siderolabs/pkgs/commit/f2b7acf132341319c8e0f309487f5b714857c968) feat: update kernel to 6.18.48
* [`73327ff`](https://github.com/siderolabs/pkgs/commit/73327ff97cac2cf3d544cbc3d8f417ee46e694f9) feat: bump kernel to 6.18.47
* [`b6b2843`](https://github.com/siderolabs/pkgs/commit/b6b284315268fa0bd4d5d9067ebaf35c3488fcd5) feat: enable CONFIG_XFRM_INTERFACE in the kernel
* [`696fa3c`](https://github.com/siderolabs/pkgs/commit/696fa3c27c4d2928d3cbf9fcaf89d3b7db1de47b) feat: expose more software as pkgs
* [`aa069d3`](https://github.com/siderolabs/pkgs/commit/aa069d3df40ad2150e7db3ba7b677441b33f8ac6) chore: update OpenZFS to 2.4.4
* [`c1837b6`](https://github.com/siderolabs/pkgs/commit/c1837b630397e1b331876e99f9dbe7ab1c8ce52e) feat: bump kernel to 6.18.46
* [`28f5f23`](https://github.com/siderolabs/pkgs/commit/28f5f23ccf05ac8633e9f85146e47f27bbbae99f) feat: enable SPD5118 sensor driver
* [`bc45b69`](https://github.com/siderolabs/pkgs/commit/bc45b690bd6008343a99df03c516e22f73e30fce) feat: backport aes256k support (Ceph)
* [`b914c26`](https://github.com/siderolabs/pkgs/commit/b914c261a6141b40d6fc93514c458985467b1585) feat: update Go to 1.26.7
* [`caac515`](https://github.com/siderolabs/pkgs/commit/caac51549df4350dda473edd848166b2ce1b8a39) feat: update Linux to 6.18.45
* [`ada230a`](https://github.com/siderolabs/pkgs/commit/ada230ad41a2c869c558f2a0b4241e4f4c4c1a2a) feat: enable IPSec offload and dma-buf heaps
* [`33d14e0`](https://github.com/siderolabs/pkgs/commit/33d14e0e8432917a3404ab7ac2b8339dbdff8818) feat(kernel): enable CONFIG_MLX5_VFIO_PCI
* [`107b628`](https://github.com/siderolabs/pkgs/commit/107b62874966d6acab1a0509c89f68e6015552af) feat: kernel: enable MPTCP, sched_ext
* [`c9173bb`](https://github.com/siderolabs/pkgs/commit/c9173bb3fa60ae23ad8f2c6e8cee0499a8c45077) feat: move IPVS into modules
* [`d418aa7`](https://github.com/siderolabs/pkgs/commit/d418aa74ca7237ea573f4580f469d9ece839c7fb) feat: update containerd to 2.3.4
* [`c4a6a61`](https://github.com/siderolabs/pkgs/commit/c4a6a61a1a6ea195e67fe9e5d4cb6984c90b50b0) feat: update Go to 1.26.6
</p>
</details>

### Changes from siderolabs/tools
<details><summary>21 commits</summary>
<p>

* [`8bb1115`](https://github.com/siderolabs/tools/commit/8bb11156d5d1d7f6bc8a0115804d121977a29555) feat: bump dependencies
* [`ddb73ab`](https://github.com/siderolabs/tools/commit/ddb73ab7551dbf4d54fd7d1889b62e5f1d939ab2) fix: revert flex to 2.6.4
* [`f3fc2ad`](https://github.com/siderolabs/tools/commit/f3fc2ad255123ba43c6318bdb74c8d15e4e0978b) feat: update Go to 1.27.4
* [`960cf75`](https://github.com/siderolabs/tools/commit/960cf75b9925c59c2ccb695c13a1d30a028c7985) feat: update dependencies
* [`54f72f9`](https://github.com/siderolabs/tools/commit/54f72f992fe7dcc1c038c5d6435fba6cfd4768d5) feat: update dependencies
* [`2d70a26`](https://github.com/siderolabs/tools/commit/2d70a26416b84373885c755ce628d62542cb0a5c) feat: update Go to 1.27.3
* [`151acc5`](https://github.com/siderolabs/tools/commit/151acc57e11886110bffcf89cb4e7a6a59da4cf5) feat: update dependencies
* [`e952d34`](https://github.com/siderolabs/tools/commit/e952d347780c0b72ccc1191f3804be11e4ccd8cf) feat: update llvm to 23.1.3
* [`32e115c`](https://github.com/siderolabs/tools/commit/32e115c36cbc94cc7cfb0299497bbb4bd6b1b1e4) fix: restore llvm 22 for rust compatibility
* [`47166ad`](https://github.com/siderolabs/tools/commit/47166adc2b76ff4ead4843fbe0ad5b42e54ec520) feat: bump deps
* [`d40b203`](https://github.com/siderolabs/tools/commit/d40b203821b63da62f9b04aab6c116b500bc0327) feat: update tools components
* [`19bb4b7`](https://github.com/siderolabs/tools/commit/19bb4b7facf4cb83f7f0c979422ae4642bc1a4c9) chore: downgrade llvm to major 22
* [`b28aa66`](https://github.com/siderolabs/tools/commit/b28aa66476f19f3449a9651edfdca6900a325537) chore: bump util-linux 2.42.3
* [`1023701`](https://github.com/siderolabs/tools/commit/1023701f7b0a51dbb67d03fb204313151c095ba9) chore: update dependencies 2026-09-08
* [`c3165c7`](https://github.com/siderolabs/tools/commit/c3165c77d1f7cecce410d49aad533b9e2af546fe) chore: update toolchain image
* [`09ccc74`](https://github.com/siderolabs/tools/commit/09ccc74617a534838109bc64bb663f7c7c40fcd2) feat: bump go to 1.26.8
* [`35fab51`](https://github.com/siderolabs/tools/commit/35fab513ae40e9532a9db17bdaace50d4578a470) fix: update OpenSSL to 3.6.4
* [`e033f2a`](https://github.com/siderolabs/tools/commit/e033f2af700a81a4199188cefced8b43e94487ff) feat: move more packages into separate images
* [`d102f15`](https://github.com/siderolabs/tools/commit/d102f15b6ce95fb526a964a3eb8908bc235d1989) feat: update Go to 1.26.7
* [`fd531a3`](https://github.com/siderolabs/tools/commit/fd531a36b8f9668316e1dd1f7938ef26e36df77e) feat: update Go to 1.26.6
* [`5eabe31`](https://github.com/siderolabs/tools/commit/5eabe31f240b3f80df0956f53651df706e0dbf4e) chore: rekres 2026-08-12
</p>
</details>

### Dependency Changes

* **github.com/siderolabs/pkgs**   v1.14.0-15-g2f03590 -> v1.15.0-alpha.0-90-g888015c
* **github.com/siderolabs/tools**  v1.14.0-5-g87316ca -> v1.15.0-alpha.0-20-g8bb1115

Previous release can be found at [v1.14.0](https://github.com/siderolabs/extensions/releases/tag/v1.14.0)

## [Talos System Extensions 1.15.0-beta.0](https://github.com/siderolabs/extensions/releases/tag/v1.15.0-beta.0) (2026-11-10)

Welcome to the v1.15.0-beta.0 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://docs.siderolabs.com/talos/v1.14/build-and-extend-talos/custom-images-and-development/system-extensions) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### NVIDIA New Feature Branch

New `nvidia-open-gpu-kernel-modules-new-feature`, `nvidia-container-toolkit-new-feature` and `nvidia-fabricmanager-new-feature`
extensions track the NVIDIA "new feature" driver branch (615.x), in addition to the existing `lts` and `production` variants.
Only the open-source kernel modules are provided for this branch, as NVIDIA does not ship a proprietary build of 615.x.


### Component Updates

ceph: 21.3.0
cloud-provider-aws: v1.37.0
cloudflared: 2026.10.7
crun: 1.29.1
ctr: 2.3.7
drbd: 9.3.4
fuse: 3.18.3
glib: 2.90.0
gvisor: 20261026.0
hailort v5: 5.5.0
harbor-credential-provider: 0.2.0
hyperv-guest-agent: 7.3
kata-containers: 4.3.1
libvirt: 12.9.0
libxml2: 2.15.4
Linux firmware: 20261019
metal-agent: 0.1.7
nebula: 1.12.0
netbird: 0.82.0
newt: 1.19.0
NVIDIA LTS: 580.196.07
NVIDIA Production: 595.112.07
NVIDIA New Feature: 615.71.10
Open-iSCSI: 2.1.13
px-fuse: 80a472b147b59614a77cd60f390a9044a7d8d37b
qemu: 11.1.3
qemu-guest-agent: 11.1.3
spin: 0.27.1
stargz-snapshotter: 0.19.1
tailscale: 1.104.5
tenstorrent: 2.12.0
xdma-driver: a918c51


### Contributors

* Andrey Smirnov
* Noel Georgi
* Maja Bojarska
* Mateusz Urbanek
* Justin Garrison
* Angelos Petheriotis
* Dennis Docter
* Dmitrii Sharshakov
* Mateusz Urbanek
* Max Makarov
* saguila
* Calin Stefan
* Christian A. Jacobsen
* Christoph Engelbert (noctarius)
* Evan Champion
* Jake Watson
* Jarrad S
* Jiri Tyr
* Joakim Nohlgård
* Johan Thomsen
* Licia Seiker
* Maxime Louet
* Neil Levien
* Pranav Patil
* Prasanth Baskar
* Rokoucha
* Ruk Doe
* Ryuki Maruyama
* Sacha Weatherstone
* Scott Vandiver
* Simon Ostendorf
* Steffen Windoffer
* Steve Wills
* Steven Kreitzer
* Tom Plant
* Utku Ozdemir
* domitoridesu
* nahsi
* usman.malik_ext
* zavermax

### Changes
<details><summary>76 commits</summary>
<p>

* [`70bdada8`](https://github.com/siderolabs/extensions/commit/70bdada873ce16a6591d02c37cefa30643384b7d) chore: sync pkgs & tools
* [`d1acc64e`](https://github.com/siderolabs/extensions/commit/d1acc64eebe20b3caa6704872af9e7fa17d10221) feat: update tools/pkgs
* [`d66154d8`](https://github.com/siderolabs/extensions/commit/d66154d882d8e683151cd126b89e42beda785711) fix: add one more sidecar to gvisor build
* [`e5a1af71`](https://github.com/siderolabs/extensions/commit/e5a1af7154daf85207878b0b2ebe24c235b70e85) fix: install amd-npu firmware under the names the driver requests
* [`224af5b7`](https://github.com/siderolabs/extensions/commit/224af5b7d88a37b26979388e6795cb1bde68babd) feat: update virtualization components
* [`4910f07b`](https://github.com/siderolabs/extensions/commit/4910f07bf82fff52e0a95126b6e0f1e187c44e99) feat: update backportable dependencies
* [`af5a9f72`](https://github.com/siderolabs/extensions/commit/af5a9f7230b012934c02a16849694ef73047aa38) feat: add ACR credential provider
* [`ae2e4ed5`](https://github.com/siderolabs/extensions/commit/ae2e4ed566b99bc59ab0f74a8c1c753675e5e3b6) feat: add kubelet-credential-provider-vault extension
* [`0ebe9e31`](https://github.com/siderolabs/extensions/commit/0ebe9e3191a60697dc3071068972b2859972ff24) feat: add amd-npu extension
* [`8f31f100`](https://github.com/siderolabs/extensions/commit/8f31f100b24c652c693ef85f72790f5100e820a7) feat(nfs-server): honor non-port daemon configuration
* [`7ab5c88f`](https://github.com/siderolabs/extensions/commit/7ab5c88fa0b318bb284f27f30a24767908a0f78e) fix(nfs-server): wait for declared export backing mounts
* [`305535ad`](https://github.com/siderolabs/extensions/commit/305535ad647d18ab19dae037f9e32377bf08b269) feat: add dvb-usb-dvbsky extension for DVBSky USB DVB devices
* [`863e9079`](https://github.com/siderolabs/extensions/commit/863e90798a881eda4425827bad3d4ddea90e76e9) feat: update backportable dependencies
* [`2c96f83d`](https://github.com/siderolabs/extensions/commit/2c96f83d634710ea1c6a0c19137708c535a2c426) feat: update libvirt to 12.8.0
* [`6cc55966`](https://github.com/siderolabs/extensions/commit/6cc5596605851748cae34dcf1d232c43fdb7afbb) feat: catch up with pkgs/tools updates
* [`578c50a1`](https://github.com/siderolabs/extensions/commit/578c50a1a90d14f149e6aa663746aee6760184d4) feat: update NVIDIA drivers
* [`8f2dc1bb`](https://github.com/siderolabs/extensions/commit/8f2dc1bb42190f36abee9ededdfc0a6fd5d8051a) feat: update Linux firmware to 20261019
* [`6efe6205`](https://github.com/siderolabs/extensions/commit/6efe62057e8ec45953805983ff317340eb89d400) fix(stargz-snapshotter): add correct config, paths and mounts for estargz
* [`e455ac03`](https://github.com/siderolabs/extensions/commit/e455ac03c2c6d8f0cb161eda4559f751273916d8) release(v1.15.0-alpha.2): prepare release
* [`6b216763`](https://github.com/siderolabs/extensions/commit/6b2167636f28e03bec012b05e511133374a44eef) chore: sync pkgs
* [`523354d9`](https://github.com/siderolabs/extensions/commit/523354d9b4912adef2c288e02f4dc945e4b4ef9a) fix: harden kata-containers allowed pod annotations
* [`9baa6fa0`](https://github.com/siderolabs/extensions/commit/9baa6fa09e9ea31caddfe524f38c5e5fdecf29fe) feat: update kata containers to 4.3.1
* [`a4198e25`](https://github.com/siderolabs/extensions/commit/a4198e2560a8e8f5e12673908b64c6c4a52e8ae6) fix: generate kata-containers config from the upstream one
* [`1c8a4086`](https://github.com/siderolabs/extensions/commit/1c8a408648be949ec207ceffe90cb894bf23770b) feat: adapt to the kTLS changes
* [`9f2aa1d4`](https://github.com/siderolabs/extensions/commit/9f2aa1d47747b86b9c2697eb0308932c57b33513) feat: add new extensions for NVIDIA 'new feature' branch
* [`80d66960`](https://github.com/siderolabs/extensions/commit/80d66960d6d22e8dd3e8d3707a91eae60739109b) feat: update to Linux 7.3
* [`6e96d793`](https://github.com/siderolabs/extensions/commit/6e96d79367783e1c93f4aa5ed5bc7641a9a6604f) fix(multipathd): move statedir path from /etc to /var/lib
* [`776e232e`](https://github.com/siderolabs/extensions/commit/776e232ebe821f961ead4ccd4ec9aa315fdaa6f2) fix(soci-snapshotter): remove hardcoded debug log level
* [`9a265f4e`](https://github.com/siderolabs/extensions/commit/9a265f4e76f5d909cbcb0e79d26baeb40c65143f) chore: update pixman mirror
* [`3bb9a06e`](https://github.com/siderolabs/extensions/commit/3bb9a06e5078665c91e9854fceb14e494ade5dcd) fix: skip transient domains during shutdown
* [`502ca481`](https://github.com/siderolabs/extensions/commit/502ca481e91385baee4a7573c946c1717846ab47) fix: build glibc libgcc for fabric manager
* [`b0c76552`](https://github.com/siderolabs/extensions/commit/b0c76552144c8407543efe881a4e62772f36691d) fix: dereference hailo firmware symlinks
* [`02310d43`](https://github.com/siderolabs/extensions/commit/02310d439997c85f50e7a02d200bc357e9c59d8c) fix(gvisor): ship sidecar binaries in gvisor-bin
* [`2d54d361`](https://github.com/siderolabs/extensions/commit/2d54d3616fef021262b490db547465aee3461d45) chore: use bldr 0.6.5 and shortened tag
* [`5e2b32e0`](https://github.com/siderolabs/extensions/commit/5e2b32e0afceadcf21bd193de752cc84ff74cfe2) release(v1.15.0-alpha.1): prepare release
* [`e93d2424`](https://github.com/siderolabs/extensions/commit/e93d24249f04bcd949d626158e7a203935937c50) fix: replace lsscsi mirror
* [`c62786da`](https://github.com/siderolabs/extensions/commit/c62786da405476dfe11765ede9217891079998bc) feat: bump deps
* [`140de060`](https://github.com/siderolabs/extensions/commit/140de060968b28b17ef118808fb993e7a5332e8d) feat: add hailo v5 system extension
* [`7d75c4be`](https://github.com/siderolabs/extensions/commit/7d75c4be16b3e6455363a2e826a147d0de2c6761) feat: add qaic extension
* [`e17bf6f6`](https://github.com/siderolabs/extensions/commit/e17bf6f6a208888c1f424d02eb3b6ed4471d4a03) fix: switch to correct chrdev lock dir
* [`378217d9`](https://github.com/siderolabs/extensions/commit/378217d9733c05e0b6dce324f71941738dcbdf39) feat: update harbor-credential-provider to v0.2.0
* [`993f14ab`](https://github.com/siderolabs/extensions/commit/993f14ab1a9c3a3fe88c06f28692a226ac58f916) feat: add libnl to libvirt
* [`fdd57579`](https://github.com/siderolabs/extensions/commit/fdd5757940ece58052eadbcfc253bfe8b65ea4f9) fix(libvirtd): allow block device behind emulator TPM state
* [`5f08d0c1`](https://github.com/siderolabs/extensions/commit/5f08d0c19d52d1a705966bf822ffae455574a9d9) chore: bump metal-agent version to v0.1.7
* [`e3b52eb4`](https://github.com/siderolabs/extensions/commit/e3b52eb428fd75e97dab5a505eee492e791d3cbe) feat: add software TPM support to libvirtd
* [`f585712f`](https://github.com/siderolabs/extensions/commit/f585712f408131e66be55dc307880c508cde341d) chore: sync pkgs/tools with the latest
* [`6d4c0349`](https://github.com/siderolabs/extensions/commit/6d4c03499f32364e1814a1e54b736784b2809d5b) feat: update DRBD to 9.3.4 & Linux firmware
* [`1d78a28c`](https://github.com/siderolabs/extensions/commit/1d78a28c322eb4030142990662fc143d195a7cf0) feat(nfsrahead): read config from /etc/nfs.conf
* [`62074ae1`](https://github.com/siderolabs/extensions/commit/62074ae1a111e464df9fb616d4fe31504e4df16d) fix: point to non-existent dbus path for virtstoraged
* [`0a16e7d8`](https://github.com/siderolabs/extensions/commit/0a16e7d8f25b9990d565663c6af1f06df092739a) chore: switch Ceph mirror
* [`e3769b44`](https://github.com/siderolabs/extensions/commit/e3769b44b73be40dc1a40e042f5715b2326343c4) chore: downgrade to go 1.26.8
* [`bfa89ca4`](https://github.com/siderolabs/extensions/commit/bfa89ca41ba1240edc8c6c28722e254b955425f7) chore: bump tools, pkgs, go-tools
* [`083f238c`](https://github.com/siderolabs/extensions/commit/083f238cf28fde8aeb4a2017e7f33d526a31f69a) chore: update go to 1.27.1, direct dep updates
* [`baf12744`](https://github.com/siderolabs/extensions/commit/baf12744408e18749e98d5a1d21444b77c1bbd30) chore: component updates (2026-09-10)
* [`2a2873c1`](https://github.com/siderolabs/extensions/commit/2a2873c10156f62c8e144ea43523127fbc065d8a) feat: add dvb-pt3 extension
* [`acb82c6b`](https://github.com/siderolabs/extensions/commit/acb82c6b89030ff50e60020316955989f9ecfce1) feat: add Intel HD audio system extension
* [`7d8b5c9f`](https://github.com/siderolabs/extensions/commit/7d8b5c9fe72e669592e0a6cfb37d5d3fda00bba0) release(v1.15.0-alpha.0): prepare release
* [`cf7ad2b7`](https://github.com/siderolabs/extensions/commit/cf7ad2b75d812d8ad2ea5b6affb7640eddb2cdc1) fix(nfs-server): harden bind mounts with nodev,noexec,nosuid
* [`1df903bd`](https://github.com/siderolabs/extensions/commit/1df903bda0092bf0f6eee1b82dc22b84373f23ee) docs: multipathd
* [`777096f9`](https://github.com/siderolabs/extensions/commit/777096f9d71ae2fc284af3f522dc27b74d2e5cf5) feat: update to containerd 2.3.5
* [`cc0c57c5`](https://github.com/siderolabs/extensions/commit/cc0c57c56ab6b024cc62f79e9c912d06db2192b7) feat: add NFS server extension
* [`e9498f6a`](https://github.com/siderolabs/extensions/commit/e9498f6ade0b203b0e274512e1eeb6457b81c48c) feat: switch to nri for nvidia
* [`508c918b`](https://github.com/siderolabs/extensions/commit/508c918b131fac713b4bd0ae4ed47047c98441d3) feat: replace wolfi build roots with stagex
* [`d804199f`](https://github.com/siderolabs/extensions/commit/d804199fbf9b1e22bd25ac9a681be611ef77690c) feat: update glibc to 2.44
* [`09b2b40c`](https://github.com/siderolabs/extensions/commit/09b2b40c7ff800d647cc255a9369882a9b59a6a7) fix: avoid virtqemud reconnect deadlock
* [`1097ccd2`](https://github.com/siderolabs/extensions/commit/1097ccd279389f733ae6a91313d3104798097c34) feat: add libvirtd
* [`678bf422`](https://github.com/siderolabs/extensions/commit/678bf4223262a25691f78c1fa3a46085a0c207b3) fix: nvidia vulkan paths
* [`a0f602c5`](https://github.com/siderolabs/extensions/commit/a0f602c58248ca9c108e521dbc847ec9abe4e560) feat: add kata-containers-nvidia-gpu-snp extension
* [`f0d89142`](https://github.com/siderolabs/extensions/commit/f0d891421506d226a335f7d05bf1d3345120a047) fix: wait for multipath configuration
* [`631db053`](https://github.com/siderolabs/extensions/commit/631db053516f27e7df265110af763b4a59c17a40) fix: update multipath-tools to 0.14.3
* [`eac6c72a`](https://github.com/siderolabs/extensions/commit/eac6c72a44f2850e375a041f184eedb6a3cdac4a) fix: update CRI configs for version 4
* [`ba4b2750`](https://github.com/siderolabs/extensions/commit/ba4b2750047bc067aa006ecc163816a1d2c9d700) feat: update OpenZFS to 2.4.4
* [`26822f5c`](https://github.com/siderolabs/extensions/commit/26822f5c95ab96da26eedfeb83c5a035b48670a4) chore: update Go to 1.26.7
* [`853c219b`](https://github.com/siderolabs/extensions/commit/853c219b1e5e5ded915c6237d97d4bc2826af927) fix: drop multipath dependency on cri
* [`85f5bfbf`](https://github.com/siderolabs/extensions/commit/85f5bfbf3c49e7d9504b251f4f9cd4c063b67df8) docs: update broken talos.dev URLs to docs.siderolabs.com
* [`f2c879a7`](https://github.com/siderolabs/extensions/commit/f2c879a7c5ab806063b6a48d347ae0d78df91b28) feat: add cachefilesd extension
</p>
</details>

### Changes since v1.15.0-alpha.2
<details><summary>18 commits</summary>
<p>

* [`70bdada8`](https://github.com/siderolabs/extensions/commit/70bdada873ce16a6591d02c37cefa30643384b7d) chore: sync pkgs & tools
* [`d1acc64e`](https://github.com/siderolabs/extensions/commit/d1acc64eebe20b3caa6704872af9e7fa17d10221) feat: update tools/pkgs
* [`d66154d8`](https://github.com/siderolabs/extensions/commit/d66154d882d8e683151cd126b89e42beda785711) fix: add one more sidecar to gvisor build
* [`e5a1af71`](https://github.com/siderolabs/extensions/commit/e5a1af7154daf85207878b0b2ebe24c235b70e85) fix: install amd-npu firmware under the names the driver requests
* [`224af5b7`](https://github.com/siderolabs/extensions/commit/224af5b7d88a37b26979388e6795cb1bde68babd) feat: update virtualization components
* [`4910f07b`](https://github.com/siderolabs/extensions/commit/4910f07bf82fff52e0a95126b6e0f1e187c44e99) feat: update backportable dependencies
* [`af5a9f72`](https://github.com/siderolabs/extensions/commit/af5a9f7230b012934c02a16849694ef73047aa38) feat: add ACR credential provider
* [`ae2e4ed5`](https://github.com/siderolabs/extensions/commit/ae2e4ed566b99bc59ab0f74a8c1c753675e5e3b6) feat: add kubelet-credential-provider-vault extension
* [`0ebe9e31`](https://github.com/siderolabs/extensions/commit/0ebe9e3191a60697dc3071068972b2859972ff24) feat: add amd-npu extension
* [`8f31f100`](https://github.com/siderolabs/extensions/commit/8f31f100b24c652c693ef85f72790f5100e820a7) feat(nfs-server): honor non-port daemon configuration
* [`7ab5c88f`](https://github.com/siderolabs/extensions/commit/7ab5c88fa0b318bb284f27f30a24767908a0f78e) fix(nfs-server): wait for declared export backing mounts
* [`305535ad`](https://github.com/siderolabs/extensions/commit/305535ad647d18ab19dae037f9e32377bf08b269) feat: add dvb-usb-dvbsky extension for DVBSky USB DVB devices
* [`863e9079`](https://github.com/siderolabs/extensions/commit/863e90798a881eda4425827bad3d4ddea90e76e9) feat: update backportable dependencies
* [`2c96f83d`](https://github.com/siderolabs/extensions/commit/2c96f83d634710ea1c6a0c19137708c535a2c426) feat: update libvirt to 12.8.0
* [`6cc55966`](https://github.com/siderolabs/extensions/commit/6cc5596605851748cae34dcf1d232c43fdb7afbb) feat: catch up with pkgs/tools updates
* [`578c50a1`](https://github.com/siderolabs/extensions/commit/578c50a1a90d14f149e6aa663746aee6760184d4) feat: update NVIDIA drivers
* [`8f2dc1bb`](https://github.com/siderolabs/extensions/commit/8f2dc1bb42190f36abee9ededdfc0a6fd5d8051a) feat: update Linux firmware to 20261019
* [`6efe6205`](https://github.com/siderolabs/extensions/commit/6efe62057e8ec45953805983ff317340eb89d400) fix(stargz-snapshotter): add correct config, paths and mounts for estargz
</p>
</details>

### Changes from siderolabs/pkgs
<details><summary>76 commits</summary>
<p>

* [`17fdd33`](https://github.com/siderolabs/pkgs/commit/17fdd3333e028525c10cbd90197c4958c03936da) feat: enable cost-based cgroup IO controller
* [`711a307`](https://github.com/siderolabs/pkgs/commit/711a307c2e24d205d704693cbd964896bd6282c3) feat: enable NTSYNC module
* [`af6b1f8`](https://github.com/siderolabs/pkgs/commit/af6b1f86ce2f174d6bc40207d57d4f0b5b7273ee) feat: enable AMD Pensando ionic and ionic_rdma
* [`eb9b5dd`](https://github.com/siderolabs/pkgs/commit/eb9b5ddaf49d9786f0e79334bc6bb85ec1c70e7d) feat: enable EFI vars pstore and dynamic netconsole
* [`8359f7f`](https://github.com/siderolabs/pkgs/commit/8359f7f7e6a7bfa71963405b8e99cac35a3ac9c5) feat: bump dependencies
* [`33486c9`](https://github.com/siderolabs/pkgs/commit/33486c9b94bc677f1e13ea1f24a231006895efc4) feat: enable arm64 SMMUv3 SVA for ATS (NVIDIA Grace Hopper)
* [`5c111c8`](https://github.com/siderolabs/pkgs/commit/5c111c8079a8e0114aeecdf61131ce45fd5897b0) fix: enable BROADCOM PHY on amd64
* [`c827b30`](https://github.com/siderolabs/pkgs/commit/c827b30043a504beee23ec951132cceb48622c2e) feat: update dependencies
* [`ff868eb`](https://github.com/siderolabs/pkgs/commit/ff868eb6cc7dd5180ad4c994db2b0d57e2dc89d7) feat: bump remaining dependencies
* [`bfdc8ae`](https://github.com/siderolabs/pkgs/commit/bfdc8ae6c75a57623fd22c66a748e98476bd6e72) feat: update NVIDIA drivers
* [`4451182`](https://github.com/siderolabs/pkgs/commit/4451182794b44a05862a31f8d300b9243ac90ee0) feat: update backportable dependencies
* [`e406ef2`](https://github.com/siderolabs/pkgs/commit/e406ef2a80e82fe75b7c6aace6c8bf3cf569d9d4) feat: enable arm64 ff-a tpm crb support
* [`6e225ae`](https://github.com/siderolabs/pkgs/commit/6e225ae6d52833b6981d396e032d3759ea326df5) feat: enable applesmc on amd64
* [`2c33dc1`](https://github.com/siderolabs/pkgs/commit/2c33dc199ae794acafe493d9634817036526cdad) feat: enable EDAC_10NM kernel option
* [`5a48570`](https://github.com/siderolabs/pkgs/commit/5a48570db39ebf82a762a7e8f265437b3e03185f) feat: enable kTLS device offload (CONFIG_TLS_DEVICE, CONFIG_MLX5_EN_TLS)
* [`b4b1cec`](https://github.com/siderolabs/pkgs/commit/b4b1cecfcf3d27cfd00ecd7b8284469fd8d09d5a) feat: add new flavor of NVIDIA 'new feature' for 615.x
* [`9b40a60`](https://github.com/siderolabs/pkgs/commit/9b40a60e5b7ad6fec3eda0adf6f243f0b41d8730) feat: update Linux to 7.3
* [`641c033`](https://github.com/siderolabs/pkgs/commit/641c033581593597d60351fe497e8d2f08a6ed71) fix: restore ACPI power button
* [`8eab26a`](https://github.com/siderolabs/pkgs/commit/8eab26a6a03e61ceecdd7947b84acd17ad94d254) chore: update DRBD compat
* [`3890840`](https://github.com/siderolabs/pkgs/commit/389084023a15ce0abf09c3314b73dd5945a386b6) feat: update Linux to 6.18.57
* [`465612a`](https://github.com/siderolabs/pkgs/commit/465612a4410cce94a793f19b3c4f4b555d8df977) feat: update to containerd 2.3.7
* [`cbcef4d`](https://github.com/siderolabs/pkgs/commit/cbcef4d69709d5f40ebe68d827ea83d0abe93634) feat: update Linux to 6.18.56
* [`7bb6d79`](https://github.com/siderolabs/pkgs/commit/7bb6d79be1c6c2478fc18a92e84f7dd1af948ed2) feat: bump deps
* [`305b1b6`](https://github.com/siderolabs/pkgs/commit/305b1b6422ceb1d4e753302f7a7b6fc0afcc5e5e) feat: bump deps
* [`2a7769e`](https://github.com/siderolabs/pkgs/commit/2a7769ed74b945f6b019514692101bd521b551db) feat: enable bhyve guest support on amd64
* [`ce4bafb`](https://github.com/siderolabs/pkgs/commit/ce4bafbaa8752613a0a2f2107bfc4150d77e3641) feat: enable CONFIG_DRM_ACCEL_AMDXDNA on amd64
* [`8f7ce6c`](https://github.com/siderolabs/pkgs/commit/8f7ce6c9e4be02161ae3287695f6a6a1b09cf692) feat: enable CONFIG_MOTORCOMM_PHY on arm64
* [`fa71c34`](https://github.com/siderolabs/pkgs/commit/fa71c34e441d4b7426658c70b0073fdb917404ca) feat: enable pNFS block and SCSI layouts in nfsd
* [`f6b8411`](https://github.com/siderolabs/pkgs/commit/f6b8411d0c6fd17c273bbf46a42e18a12587e0e0) feat: add hailort v5 package
* [`64af669`](https://github.com/siderolabs/pkgs/commit/64af6690ae487a9d8b8e0344035ccf09c00e3fca) feat: enable Qualcomm Cloud AI 100 (QAIC) driver
* [`518972a`](https://github.com/siderolabs/pkgs/commit/518972a578a09b2bee7a6ba45546f844747bcb57) fix: add a patch to fix booting on Apple hardware
* [`2b782b6`](https://github.com/siderolabs/pkgs/commit/2b782b61997c1dfc4aa12c02cabc18b7d6bea2e6) feat: update Linux to 6.18.54, runc to 1.5.2
* [`4871c10`](https://github.com/siderolabs/pkgs/commit/4871c10ff33a9ad588efb2401187fb3429e08475) feat: enable CONFIG_CRYPTO_ECC, CONFIG_CRYPTO_ECDH on arm64 to match amd64
* [`b4cb94c`](https://github.com/siderolabs/pkgs/commit/b4cb94c75af8e3255eb9e14fd157a77e8f85dd97) feat: enable CONFIG_BLK_WBT
* [`6868054`](https://github.com/siderolabs/pkgs/commit/686805431e59ac4853c51c05d766c81f74e2c451) feat: update containerd to 2.3.6
* [`55806c6`](https://github.com/siderolabs/pkgs/commit/55806c609ddd629616d8e84a35106628e1bf2ec8) feat: update systemd to v262
* [`a2b57ee`](https://github.com/siderolabs/pkgs/commit/a2b57eea7abc028701e39a5a5960e75d61d9416e) fix: add missing sboms for swtpm
* [`12b29b3`](https://github.com/siderolabs/pkgs/commit/12b29b3a1b09c185c8c09651caca89026b3ab57c) feat: update Linux to 6.18.53
* [`6868000`](https://github.com/siderolabs/pkgs/commit/686800055f2ef93adf254abb7ae339f5cb33627f) feat: bump dependencies
* [`bed8e18`](https://github.com/siderolabs/pkgs/commit/bed8e185ade6f90e911b02f515a0ed4106c69c24) feat: add swtpm
* [`777c95f`](https://github.com/siderolabs/pkgs/commit/777c95fb11e6c2a32927b152c80a4723a7394a70) feat: enable CONFIG_MACSEC in the kernel
* [`99ec357`](https://github.com/siderolabs/pkgs/commit/99ec35767254e1785b730f923166b2a61f242ba7) feat: update DRBD & Linux firmware
* [`a51429b`](https://github.com/siderolabs/pkgs/commit/a51429b07a01e3494df91a1bbf2048e52ab839ec) feat(kernel): enable CONFIG_NO_HZ_FULL
* [`b39d2c3`](https://github.com/siderolabs/pkgs/commit/b39d2c385802da6f4001520fb3107b52c7f152f9) feat: update Linux to 6.18.52
* [`69ed550`](https://github.com/siderolabs/pkgs/commit/69ed550370d9ab9935fdef4fba5f90705aa97922) feat: update Linux to 6.18.51
* [`f380535`](https://github.com/siderolabs/pkgs/commit/f3805354497f17d96a774e5b5622b1fbdbf45ae1) chore: rekres
* [`05913b5`](https://github.com/siderolabs/pkgs/commit/05913b5a67e09da6713fec4310488602b7214d02) chore: updates 2026-09-10
* [`1a28bfb`](https://github.com/siderolabs/pkgs/commit/1a28bfb9dfa24b0b1cf69020f62781cc23153529) chore: update tools, toolchain, rustc
* [`e7b09e2`](https://github.com/siderolabs/pkgs/commit/e7b09e28164e85ab448e47e073864ee6fef09975) feat: enable earth-pt3 dvb driver
* [`5096469`](https://github.com/siderolabs/pkgs/commit/5096469b3d563ff043d23146bcc5d2252e31323c) feat: update libpathrs to 0.2.6
* [`43e533c`](https://github.com/siderolabs/pkgs/commit/43e533c8387a9b2751b0036bf19351291556306e) feat: update Linux to 6.18.50
* [`977b61f`](https://github.com/siderolabs/pkgs/commit/977b61fb151992e74cbd89a4dcd921f91dc30ac8) feat: update containerd to 2.3.5
* [`43e6298`](https://github.com/siderolabs/pkgs/commit/43e6298f76423318f9d8aa4469ed171271dd24a4) fix: add a kernel patch for EFI SecureBoot integrity lockdown
* [`a8b682b`](https://github.com/siderolabs/pkgs/commit/a8b682b77160d065c4662dd9f06f31c38a298ac6) feat: add kernel modules to enable Intel HD audio
* [`ff111ff`](https://github.com/siderolabs/pkgs/commit/ff111ff2db66442544a8dc97871f6eba44f1481e) feat: enable Apple Silicon platform drivers
* [`e68eeb5`](https://github.com/siderolabs/pkgs/commit/e68eeb5a2c78f4dedad087e33a87a272f060d8ef) feat: enable VIRTIO_INPUT as built-in for amd64/arm64
* [`381fc2d`](https://github.com/siderolabs/pkgs/commit/381fc2d45303a4909f65196c9875063e8010a009) feat: bump kernel to 6.18.49
* [`5394321`](https://github.com/siderolabs/pkgs/commit/539432102f629aaaac3467052d88c1c8c092e2bd) feat: enable CONFIG_USB_LAN78XX and CONFIG_MICROCHIP_PHY on amd64
* [`4b9bf36`](https://github.com/siderolabs/pkgs/commit/4b9bf36f402384842238f2f191451ba90e7bc3ef) fix: preserve symlinks for libudev
* [`50bf09f`](https://github.com/siderolabs/pkgs/commit/50bf09fe4bc7cbc7e09d015d891506a6f30032d5) fix: update OpenSSL to 3.6.4
* [`f2b7acf`](https://github.com/siderolabs/pkgs/commit/f2b7acf132341319c8e0f309487f5b714857c968) feat: update kernel to 6.18.48
* [`73327ff`](https://github.com/siderolabs/pkgs/commit/73327ff97cac2cf3d544cbc3d8f417ee46e694f9) feat: bump kernel to 6.18.47
* [`b6b2843`](https://github.com/siderolabs/pkgs/commit/b6b284315268fa0bd4d5d9067ebaf35c3488fcd5) feat: enable CONFIG_XFRM_INTERFACE in the kernel
* [`696fa3c`](https://github.com/siderolabs/pkgs/commit/696fa3c27c4d2928d3cbf9fcaf89d3b7db1de47b) feat: expose more software as pkgs
* [`aa069d3`](https://github.com/siderolabs/pkgs/commit/aa069d3df40ad2150e7db3ba7b677441b33f8ac6) chore: update OpenZFS to 2.4.4
* [`c1837b6`](https://github.com/siderolabs/pkgs/commit/c1837b630397e1b331876e99f9dbe7ab1c8ce52e) feat: bump kernel to 6.18.46
* [`28f5f23`](https://github.com/siderolabs/pkgs/commit/28f5f23ccf05ac8633e9f85146e47f27bbbae99f) feat: enable SPD5118 sensor driver
* [`bc45b69`](https://github.com/siderolabs/pkgs/commit/bc45b690bd6008343a99df03c516e22f73e30fce) feat: backport aes256k support (Ceph)
* [`b914c26`](https://github.com/siderolabs/pkgs/commit/b914c261a6141b40d6fc93514c458985467b1585) feat: update Go to 1.26.7
* [`caac515`](https://github.com/siderolabs/pkgs/commit/caac51549df4350dda473edd848166b2ce1b8a39) feat: update Linux to 6.18.45
* [`ada230a`](https://github.com/siderolabs/pkgs/commit/ada230ad41a2c869c558f2a0b4241e4f4c4c1a2a) feat: enable IPSec offload and dma-buf heaps
* [`33d14e0`](https://github.com/siderolabs/pkgs/commit/33d14e0e8432917a3404ab7ac2b8339dbdff8818) feat(kernel): enable CONFIG_MLX5_VFIO_PCI
* [`107b628`](https://github.com/siderolabs/pkgs/commit/107b62874966d6acab1a0509c89f68e6015552af) feat: kernel: enable MPTCP, sched_ext
* [`c9173bb`](https://github.com/siderolabs/pkgs/commit/c9173bb3fa60ae23ad8f2c6e8cee0499a8c45077) feat: move IPVS into modules
* [`d418aa7`](https://github.com/siderolabs/pkgs/commit/d418aa74ca7237ea573f4580f469d9ece839c7fb) feat: update containerd to 2.3.4
* [`c4a6a61`](https://github.com/siderolabs/pkgs/commit/c4a6a61a1a6ea195e67fe9e5d4cb6984c90b50b0) feat: update Go to 1.26.6
</p>
</details>

### Changes from siderolabs/tools
<details><summary>18 commits</summary>
<p>

* [`960cf75`](https://github.com/siderolabs/tools/commit/960cf75b9925c59c2ccb695c13a1d30a028c7985) feat: update dependencies
* [`54f72f9`](https://github.com/siderolabs/tools/commit/54f72f992fe7dcc1c038c5d6435fba6cfd4768d5) feat: update dependencies
* [`2d70a26`](https://github.com/siderolabs/tools/commit/2d70a26416b84373885c755ce628d62542cb0a5c) feat: update Go to 1.27.3
* [`151acc5`](https://github.com/siderolabs/tools/commit/151acc57e11886110bffcf89cb4e7a6a59da4cf5) feat: update dependencies
* [`e952d34`](https://github.com/siderolabs/tools/commit/e952d347780c0b72ccc1191f3804be11e4ccd8cf) feat: update llvm to 23.1.3
* [`32e115c`](https://github.com/siderolabs/tools/commit/32e115c36cbc94cc7cfb0299497bbb4bd6b1b1e4) fix: restore llvm 22 for rust compatibility
* [`47166ad`](https://github.com/siderolabs/tools/commit/47166adc2b76ff4ead4843fbe0ad5b42e54ec520) feat: bump deps
* [`d40b203`](https://github.com/siderolabs/tools/commit/d40b203821b63da62f9b04aab6c116b500bc0327) feat: update tools components
* [`19bb4b7`](https://github.com/siderolabs/tools/commit/19bb4b7facf4cb83f7f0c979422ae4642bc1a4c9) chore: downgrade llvm to major 22
* [`b28aa66`](https://github.com/siderolabs/tools/commit/b28aa66476f19f3449a9651edfdca6900a325537) chore: bump util-linux 2.42.3
* [`1023701`](https://github.com/siderolabs/tools/commit/1023701f7b0a51dbb67d03fb204313151c095ba9) chore: update dependencies 2026-09-08
* [`c3165c7`](https://github.com/siderolabs/tools/commit/c3165c77d1f7cecce410d49aad533b9e2af546fe) chore: update toolchain image
* [`09ccc74`](https://github.com/siderolabs/tools/commit/09ccc74617a534838109bc64bb663f7c7c40fcd2) feat: bump go to 1.26.8
* [`35fab51`](https://github.com/siderolabs/tools/commit/35fab513ae40e9532a9db17bdaace50d4578a470) fix: update OpenSSL to 3.6.4
* [`e033f2a`](https://github.com/siderolabs/tools/commit/e033f2af700a81a4199188cefced8b43e94487ff) feat: move more packages into separate images
* [`d102f15`](https://github.com/siderolabs/tools/commit/d102f15b6ce95fb526a964a3eb8908bc235d1989) feat: update Go to 1.26.7
* [`fd531a3`](https://github.com/siderolabs/tools/commit/fd531a36b8f9668316e1dd1f7938ef26e36df77e) feat: update Go to 1.26.6
* [`5eabe31`](https://github.com/siderolabs/tools/commit/5eabe31f240b3f80df0956f53651df706e0dbf4e) chore: rekres 2026-08-12
</p>
</details>

### Dependency Changes

* **github.com/siderolabs/pkgs**   v1.14.0-15-g2f03590 -> v1.15.0-alpha.0-75-g17fdd33
* **github.com/siderolabs/tools**  v1.14.0-5-g87316ca -> v1.15.0-alpha.0-17-g960cf75

Previous release can be found at [v1.14.0](https://github.com/siderolabs/extensions/releases/tag/v1.14.0)

## [Talos System Extensions 1.15.0-alpha.2](https://github.com/siderolabs/extensions/releases/tag/v1.15.0-alpha.2) (2026-10-27)

Welcome to the v1.15.0-alpha.2 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://docs.siderolabs.com/talos/v1.14/build-and-extend-talos/custom-images-and-development/system-extensions) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### NVIDIA New Feature Branch

New `nvidia-open-gpu-kernel-modules-new-feature`, `nvidia-container-toolkit-new-feature` and `nvidia-fabricmanager-new-feature`
extensions track the NVIDIA "new feature" driver branch (615.x), in addition to the existing `lts` and `production` variants.
Only the open-source kernel modules are provided for this branch, as NVIDIA does not ship a proprietary build of 615.x.


### Component Updates

ceph: 21.3.0
cloud-provider-aws: v1.37.0
cloudflared: 2026.8.3
crun: 1.29.1
ctr: 2.3.7
drbd: 9.3.4
fuse: 3.18.3
glib: 2.90.0
gvisor: 20260831.0
harbor-credential-provider: 0.2.0
hyperv-guest-agent: 6.18.50
kata-containers: 4.3.1
libvirt: 12.7.0
libxml2: 2.15.4
Linux firmware: 20260916
metal-agent: 0.1.7
nebula: 1.11.1
netbird: 0.78.1
newt: 1.16.0
NVIDIA New Feature: 615.71.10
Open-iSCSI: 2.1.13
qemu-guest-agent: 11.1.1
tailscale: 1.102.3


### Contributors

* Andrey Smirnov
* Noel Georgi
* Maja Bojarska
* Mateusz Urbanek
* Justin Garrison
* Angelos Petheriotis
* Dennis Docter
* Dmitrii Sharshakov
* Max Makarov
* Calin Stefan
* Christian A. Jacobsen
* Christoph Engelbert (noctarius)
* Evan Champion
* Jarrad S
* Joakim Nohlgård
* Johan Thomsen
* Licia Seiker
* Maxime Louet
* Neil Levien
* Pranav Patil
* Prasanth Baskar
* Ruk Doe
* Ryuki Maruyama
* Sacha Weatherstone
* Steffen Windoffer
* Steve Wills
* Steven Kreitzer
* Tom Plant
* Utku Ozdemir
* saguila
* usman.malik_ext
* zavermax

### Changes
<details><summary>57 commits</summary>
<p>

* [`6b21676`](https://github.com/siderolabs/extensions/commit/6b2167636f28e03bec012b05e511133374a44eef) chore: sync pkgs
* [`523354d`](https://github.com/siderolabs/extensions/commit/523354d9b4912adef2c288e02f4dc945e4b4ef9a) fix: harden kata-containers allowed pod annotations
* [`9baa6fa`](https://github.com/siderolabs/extensions/commit/9baa6fa09e9ea31caddfe524f38c5e5fdecf29fe) feat: update kata containers to 4.3.1
* [`a4198e2`](https://github.com/siderolabs/extensions/commit/a4198e2560a8e8f5e12673908b64c6c4a52e8ae6) fix: generate kata-containers config from the upstream one
* [`1c8a408`](https://github.com/siderolabs/extensions/commit/1c8a408648be949ec207ceffe90cb894bf23770b) feat: adapt to the kTLS changes
* [`9f2aa1d`](https://github.com/siderolabs/extensions/commit/9f2aa1d47747b86b9c2697eb0308932c57b33513) feat: add new extensions for NVIDIA 'new feature' branch
* [`80d6696`](https://github.com/siderolabs/extensions/commit/80d66960d6d22e8dd3e8d3707a91eae60739109b) feat: update to Linux 7.3
* [`6e96d79`](https://github.com/siderolabs/extensions/commit/6e96d79367783e1c93f4aa5ed5bc7641a9a6604f) fix(multipathd): move statedir path from /etc to /var/lib
* [`776e232`](https://github.com/siderolabs/extensions/commit/776e232ebe821f961ead4ccd4ec9aa315fdaa6f2) fix(soci-snapshotter): remove hardcoded debug log level
* [`9a265f4`](https://github.com/siderolabs/extensions/commit/9a265f4e76f5d909cbcb0e79d26baeb40c65143f) chore: update pixman mirror
* [`3bb9a06`](https://github.com/siderolabs/extensions/commit/3bb9a06e5078665c91e9854fceb14e494ade5dcd) fix: skip transient domains during shutdown
* [`502ca48`](https://github.com/siderolabs/extensions/commit/502ca481e91385baee4a7573c946c1717846ab47) fix: build glibc libgcc for fabric manager
* [`b0c7655`](https://github.com/siderolabs/extensions/commit/b0c76552144c8407543efe881a4e62772f36691d) fix: dereference hailo firmware symlinks
* [`02310d4`](https://github.com/siderolabs/extensions/commit/02310d439997c85f50e7a02d200bc357e9c59d8c) fix(gvisor): ship sidecar binaries in gvisor-bin
* [`2d54d36`](https://github.com/siderolabs/extensions/commit/2d54d3616fef021262b490db547465aee3461d45) chore: use bldr 0.6.5 and shortened tag
* [`5e2b32e`](https://github.com/siderolabs/extensions/commit/5e2b32e0afceadcf21bd193de752cc84ff74cfe2) release(v1.15.0-alpha.1): prepare release
* [`e93d242`](https://github.com/siderolabs/extensions/commit/e93d24249f04bcd949d626158e7a203935937c50) fix: replace lsscsi mirror
* [`c62786d`](https://github.com/siderolabs/extensions/commit/c62786da405476dfe11765ede9217891079998bc) feat: bump deps
* [`140de06`](https://github.com/siderolabs/extensions/commit/140de060968b28b17ef118808fb993e7a5332e8d) feat: add hailo v5 system extension
* [`7d75c4b`](https://github.com/siderolabs/extensions/commit/7d75c4be16b3e6455363a2e826a147d0de2c6761) feat: add qaic extension
* [`e17bf6f`](https://github.com/siderolabs/extensions/commit/e17bf6f6a208888c1f424d02eb3b6ed4471d4a03) fix: switch to correct chrdev lock dir
* [`378217d`](https://github.com/siderolabs/extensions/commit/378217d9733c05e0b6dce324f71941738dcbdf39) feat: update harbor-credential-provider to v0.2.0
* [`993f14a`](https://github.com/siderolabs/extensions/commit/993f14ab1a9c3a3fe88c06f28692a226ac58f916) feat: add libnl to libvirt
* [`fdd5757`](https://github.com/siderolabs/extensions/commit/fdd5757940ece58052eadbcfc253bfe8b65ea4f9) fix(libvirtd): allow block device behind emulator TPM state
* [`5f08d0c`](https://github.com/siderolabs/extensions/commit/5f08d0c19d52d1a705966bf822ffae455574a9d9) chore: bump metal-agent version to v0.1.7
* [`e3b52eb`](https://github.com/siderolabs/extensions/commit/e3b52eb428fd75e97dab5a505eee492e791d3cbe) feat: add software TPM support to libvirtd
* [`f585712`](https://github.com/siderolabs/extensions/commit/f585712f408131e66be55dc307880c508cde341d) chore: sync pkgs/tools with the latest
* [`6d4c034`](https://github.com/siderolabs/extensions/commit/6d4c03499f32364e1814a1e54b736784b2809d5b) feat: update DRBD to 9.3.4 & Linux firmware
* [`1d78a28`](https://github.com/siderolabs/extensions/commit/1d78a28c322eb4030142990662fc143d195a7cf0) feat(nfsrahead): read config from /etc/nfs.conf
* [`62074ae`](https://github.com/siderolabs/extensions/commit/62074ae1a111e464df9fb616d4fe31504e4df16d) fix: point to non-existent dbus path for virtstoraged
* [`0a16e7d`](https://github.com/siderolabs/extensions/commit/0a16e7d8f25b9990d565663c6af1f06df092739a) chore: switch Ceph mirror
* [`e3769b4`](https://github.com/siderolabs/extensions/commit/e3769b44b73be40dc1a40e042f5715b2326343c4) chore: downgrade to go 1.26.8
* [`bfa89ca`](https://github.com/siderolabs/extensions/commit/bfa89ca41ba1240edc8c6c28722e254b955425f7) chore: bump tools, pkgs, go-tools
* [`083f238`](https://github.com/siderolabs/extensions/commit/083f238cf28fde8aeb4a2017e7f33d526a31f69a) chore: update go to 1.27.1, direct dep updates
* [`baf1274`](https://github.com/siderolabs/extensions/commit/baf12744408e18749e98d5a1d21444b77c1bbd30) chore: component updates (2026-09-10)
* [`2a2873c`](https://github.com/siderolabs/extensions/commit/2a2873c10156f62c8e144ea43523127fbc065d8a) feat: add dvb-pt3 extension
* [`acb82c6`](https://github.com/siderolabs/extensions/commit/acb82c6b89030ff50e60020316955989f9ecfce1) feat: add Intel HD audio system extension
* [`7d8b5c9`](https://github.com/siderolabs/extensions/commit/7d8b5c9fe72e669592e0a6cfb37d5d3fda00bba0) release(v1.15.0-alpha.0): prepare release
* [`cf7ad2b`](https://github.com/siderolabs/extensions/commit/cf7ad2b75d812d8ad2ea5b6affb7640eddb2cdc1) fix(nfs-server): harden bind mounts with nodev,noexec,nosuid
* [`1df903b`](https://github.com/siderolabs/extensions/commit/1df903bda0092bf0f6eee1b82dc22b84373f23ee) docs: multipathd
* [`777096f`](https://github.com/siderolabs/extensions/commit/777096f9d71ae2fc284af3f522dc27b74d2e5cf5) feat: update to containerd 2.3.5
* [`cc0c57c`](https://github.com/siderolabs/extensions/commit/cc0c57c56ab6b024cc62f79e9c912d06db2192b7) feat: add NFS server extension
* [`e9498f6`](https://github.com/siderolabs/extensions/commit/e9498f6ade0b203b0e274512e1eeb6457b81c48c) feat: switch to nri for nvidia
* [`508c918`](https://github.com/siderolabs/extensions/commit/508c918b131fac713b4bd0ae4ed47047c98441d3) feat: replace wolfi build roots with stagex
* [`d804199`](https://github.com/siderolabs/extensions/commit/d804199fbf9b1e22bd25ac9a681be611ef77690c) feat: update glibc to 2.44
* [`09b2b40`](https://github.com/siderolabs/extensions/commit/09b2b40c7ff800d647cc255a9369882a9b59a6a7) fix: avoid virtqemud reconnect deadlock
* [`1097ccd`](https://github.com/siderolabs/extensions/commit/1097ccd279389f733ae6a91313d3104798097c34) feat: add libvirtd
* [`678bf42`](https://github.com/siderolabs/extensions/commit/678bf4223262a25691f78c1fa3a46085a0c207b3) fix: nvidia vulkan paths
* [`a0f602c`](https://github.com/siderolabs/extensions/commit/a0f602c58248ca9c108e521dbc847ec9abe4e560) feat: add kata-containers-nvidia-gpu-snp extension
* [`f0d8914`](https://github.com/siderolabs/extensions/commit/f0d891421506d226a335f7d05bf1d3345120a047) fix: wait for multipath configuration
* [`631db05`](https://github.com/siderolabs/extensions/commit/631db053516f27e7df265110af763b4a59c17a40) fix: update multipath-tools to 0.14.3
* [`eac6c72`](https://github.com/siderolabs/extensions/commit/eac6c72a44f2850e375a041f184eedb6a3cdac4a) fix: update CRI configs for version 4
* [`ba4b275`](https://github.com/siderolabs/extensions/commit/ba4b2750047bc067aa006ecc163816a1d2c9d700) feat: update OpenZFS to 2.4.4
* [`26822f5`](https://github.com/siderolabs/extensions/commit/26822f5c95ab96da26eedfeb83c5a035b48670a4) chore: update Go to 1.26.7
* [`853c219`](https://github.com/siderolabs/extensions/commit/853c219b1e5e5ded915c6237d97d4bc2826af927) fix: drop multipath dependency on cri
* [`85f5bfb`](https://github.com/siderolabs/extensions/commit/85f5bfbf3c49e7d9504b251f4f9cd4c063b67df8) docs: update broken talos.dev URLs to docs.siderolabs.com
* [`f2c879a`](https://github.com/siderolabs/extensions/commit/f2c879a7c5ab806063b6a48d347ae0d78df91b28) feat: add cachefilesd extension
</p>
</details>

### Changes since v1.15.0-alpha.1
<details><summary>15 commits</summary>
<p>

* [`6b21676`](https://github.com/siderolabs/extensions/commit/6b2167636f28e03bec012b05e511133374a44eef) chore: sync pkgs
* [`523354d`](https://github.com/siderolabs/extensions/commit/523354d9b4912adef2c288e02f4dc945e4b4ef9a) fix: harden kata-containers allowed pod annotations
* [`9baa6fa`](https://github.com/siderolabs/extensions/commit/9baa6fa09e9ea31caddfe524f38c5e5fdecf29fe) feat: update kata containers to 4.3.1
* [`a4198e2`](https://github.com/siderolabs/extensions/commit/a4198e2560a8e8f5e12673908b64c6c4a52e8ae6) fix: generate kata-containers config from the upstream one
* [`1c8a408`](https://github.com/siderolabs/extensions/commit/1c8a408648be949ec207ceffe90cb894bf23770b) feat: adapt to the kTLS changes
* [`9f2aa1d`](https://github.com/siderolabs/extensions/commit/9f2aa1d47747b86b9c2697eb0308932c57b33513) feat: add new extensions for NVIDIA 'new feature' branch
* [`80d6696`](https://github.com/siderolabs/extensions/commit/80d66960d6d22e8dd3e8d3707a91eae60739109b) feat: update to Linux 7.3
* [`6e96d79`](https://github.com/siderolabs/extensions/commit/6e96d79367783e1c93f4aa5ed5bc7641a9a6604f) fix(multipathd): move statedir path from /etc to /var/lib
* [`776e232`](https://github.com/siderolabs/extensions/commit/776e232ebe821f961ead4ccd4ec9aa315fdaa6f2) fix(soci-snapshotter): remove hardcoded debug log level
* [`9a265f4`](https://github.com/siderolabs/extensions/commit/9a265f4e76f5d909cbcb0e79d26baeb40c65143f) chore: update pixman mirror
* [`3bb9a06`](https://github.com/siderolabs/extensions/commit/3bb9a06e5078665c91e9854fceb14e494ade5dcd) fix: skip transient domains during shutdown
* [`502ca48`](https://github.com/siderolabs/extensions/commit/502ca481e91385baee4a7573c946c1717846ab47) fix: build glibc libgcc for fabric manager
* [`b0c7655`](https://github.com/siderolabs/extensions/commit/b0c76552144c8407543efe881a4e62772f36691d) fix: dereference hailo firmware symlinks
* [`02310d4`](https://github.com/siderolabs/extensions/commit/02310d439997c85f50e7a02d200bc357e9c59d8c) fix(gvisor): ship sidecar binaries in gvisor-bin
* [`2d54d36`](https://github.com/siderolabs/extensions/commit/2d54d3616fef021262b490db547465aee3461d45) chore: use bldr 0.6.5 and shortened tag
</p>
</details>

### Changes from siderolabs/pkgs
<details><summary>64 commits</summary>
<p>

* [`6e225ae`](https://github.com/siderolabs/pkgs/commit/6e225ae6d52833b6981d396e032d3759ea326df5) feat: enable applesmc on amd64
* [`2c33dc1`](https://github.com/siderolabs/pkgs/commit/2c33dc199ae794acafe493d9634817036526cdad) feat: enable EDAC_10NM kernel option
* [`5a48570`](https://github.com/siderolabs/pkgs/commit/5a48570db39ebf82a762a7e8f265437b3e03185f) feat: enable kTLS device offload (CONFIG_TLS_DEVICE, CONFIG_MLX5_EN_TLS)
* [`b4b1cec`](https://github.com/siderolabs/pkgs/commit/b4b1cecfcf3d27cfd00ecd7b8284469fd8d09d5a) feat: add new flavor of NVIDIA 'new feature' for 615.x
* [`9b40a60`](https://github.com/siderolabs/pkgs/commit/9b40a60e5b7ad6fec3eda0adf6f243f0b41d8730) feat: update Linux to 7.3
* [`641c033`](https://github.com/siderolabs/pkgs/commit/641c033581593597d60351fe497e8d2f08a6ed71) fix: restore ACPI power button
* [`8eab26a`](https://github.com/siderolabs/pkgs/commit/8eab26a6a03e61ceecdd7947b84acd17ad94d254) chore: update DRBD compat
* [`3890840`](https://github.com/siderolabs/pkgs/commit/389084023a15ce0abf09c3314b73dd5945a386b6) feat: update Linux to 6.18.57
* [`465612a`](https://github.com/siderolabs/pkgs/commit/465612a4410cce94a793f19b3c4f4b555d8df977) feat: update to containerd 2.3.7
* [`cbcef4d`](https://github.com/siderolabs/pkgs/commit/cbcef4d69709d5f40ebe68d827ea83d0abe93634) feat: update Linux to 6.18.56
* [`7bb6d79`](https://github.com/siderolabs/pkgs/commit/7bb6d79be1c6c2478fc18a92e84f7dd1af948ed2) feat: bump deps
* [`305b1b6`](https://github.com/siderolabs/pkgs/commit/305b1b6422ceb1d4e753302f7a7b6fc0afcc5e5e) feat: bump deps
* [`2a7769e`](https://github.com/siderolabs/pkgs/commit/2a7769ed74b945f6b019514692101bd521b551db) feat: enable bhyve guest support on amd64
* [`ce4bafb`](https://github.com/siderolabs/pkgs/commit/ce4bafbaa8752613a0a2f2107bfc4150d77e3641) feat: enable CONFIG_DRM_ACCEL_AMDXDNA on amd64
* [`8f7ce6c`](https://github.com/siderolabs/pkgs/commit/8f7ce6c9e4be02161ae3287695f6a6a1b09cf692) feat: enable CONFIG_MOTORCOMM_PHY on arm64
* [`fa71c34`](https://github.com/siderolabs/pkgs/commit/fa71c34e441d4b7426658c70b0073fdb917404ca) feat: enable pNFS block and SCSI layouts in nfsd
* [`f6b8411`](https://github.com/siderolabs/pkgs/commit/f6b8411d0c6fd17c273bbf46a42e18a12587e0e0) feat: add hailort v5 package
* [`64af669`](https://github.com/siderolabs/pkgs/commit/64af6690ae487a9d8b8e0344035ccf09c00e3fca) feat: enable Qualcomm Cloud AI 100 (QAIC) driver
* [`518972a`](https://github.com/siderolabs/pkgs/commit/518972a578a09b2bee7a6ba45546f844747bcb57) fix: add a patch to fix booting on Apple hardware
* [`2b782b6`](https://github.com/siderolabs/pkgs/commit/2b782b61997c1dfc4aa12c02cabc18b7d6bea2e6) feat: update Linux to 6.18.54, runc to 1.5.2
* [`4871c10`](https://github.com/siderolabs/pkgs/commit/4871c10ff33a9ad588efb2401187fb3429e08475) feat: enable CONFIG_CRYPTO_ECC, CONFIG_CRYPTO_ECDH on arm64 to match amd64
* [`b4cb94c`](https://github.com/siderolabs/pkgs/commit/b4cb94c75af8e3255eb9e14fd157a77e8f85dd97) feat: enable CONFIG_BLK_WBT
* [`6868054`](https://github.com/siderolabs/pkgs/commit/686805431e59ac4853c51c05d766c81f74e2c451) feat: update containerd to 2.3.6
* [`55806c6`](https://github.com/siderolabs/pkgs/commit/55806c609ddd629616d8e84a35106628e1bf2ec8) feat: update systemd to v262
* [`a2b57ee`](https://github.com/siderolabs/pkgs/commit/a2b57eea7abc028701e39a5a5960e75d61d9416e) fix: add missing sboms for swtpm
* [`12b29b3`](https://github.com/siderolabs/pkgs/commit/12b29b3a1b09c185c8c09651caca89026b3ab57c) feat: update Linux to 6.18.53
* [`6868000`](https://github.com/siderolabs/pkgs/commit/686800055f2ef93adf254abb7ae339f5cb33627f) feat: bump dependencies
* [`bed8e18`](https://github.com/siderolabs/pkgs/commit/bed8e185ade6f90e911b02f515a0ed4106c69c24) feat: add swtpm
* [`777c95f`](https://github.com/siderolabs/pkgs/commit/777c95fb11e6c2a32927b152c80a4723a7394a70) feat: enable CONFIG_MACSEC in the kernel
* [`99ec357`](https://github.com/siderolabs/pkgs/commit/99ec35767254e1785b730f923166b2a61f242ba7) feat: update DRBD & Linux firmware
* [`a51429b`](https://github.com/siderolabs/pkgs/commit/a51429b07a01e3494df91a1bbf2048e52ab839ec) feat(kernel): enable CONFIG_NO_HZ_FULL
* [`b39d2c3`](https://github.com/siderolabs/pkgs/commit/b39d2c385802da6f4001520fb3107b52c7f152f9) feat: update Linux to 6.18.52
* [`69ed550`](https://github.com/siderolabs/pkgs/commit/69ed550370d9ab9935fdef4fba5f90705aa97922) feat: update Linux to 6.18.51
* [`f380535`](https://github.com/siderolabs/pkgs/commit/f3805354497f17d96a774e5b5622b1fbdbf45ae1) chore: rekres
* [`05913b5`](https://github.com/siderolabs/pkgs/commit/05913b5a67e09da6713fec4310488602b7214d02) chore: updates 2026-09-10
* [`1a28bfb`](https://github.com/siderolabs/pkgs/commit/1a28bfb9dfa24b0b1cf69020f62781cc23153529) chore: update tools, toolchain, rustc
* [`e7b09e2`](https://github.com/siderolabs/pkgs/commit/e7b09e28164e85ab448e47e073864ee6fef09975) feat: enable earth-pt3 dvb driver
* [`5096469`](https://github.com/siderolabs/pkgs/commit/5096469b3d563ff043d23146bcc5d2252e31323c) feat: update libpathrs to 0.2.6
* [`43e533c`](https://github.com/siderolabs/pkgs/commit/43e533c8387a9b2751b0036bf19351291556306e) feat: update Linux to 6.18.50
* [`977b61f`](https://github.com/siderolabs/pkgs/commit/977b61fb151992e74cbd89a4dcd921f91dc30ac8) feat: update containerd to 2.3.5
* [`43e6298`](https://github.com/siderolabs/pkgs/commit/43e6298f76423318f9d8aa4469ed171271dd24a4) fix: add a kernel patch for EFI SecureBoot integrity lockdown
* [`a8b682b`](https://github.com/siderolabs/pkgs/commit/a8b682b77160d065c4662dd9f06f31c38a298ac6) feat: add kernel modules to enable Intel HD audio
* [`ff111ff`](https://github.com/siderolabs/pkgs/commit/ff111ff2db66442544a8dc97871f6eba44f1481e) feat: enable Apple Silicon platform drivers
* [`e68eeb5`](https://github.com/siderolabs/pkgs/commit/e68eeb5a2c78f4dedad087e33a87a272f060d8ef) feat: enable VIRTIO_INPUT as built-in for amd64/arm64
* [`381fc2d`](https://github.com/siderolabs/pkgs/commit/381fc2d45303a4909f65196c9875063e8010a009) feat: bump kernel to 6.18.49
* [`5394321`](https://github.com/siderolabs/pkgs/commit/539432102f629aaaac3467052d88c1c8c092e2bd) feat: enable CONFIG_USB_LAN78XX and CONFIG_MICROCHIP_PHY on amd64
* [`4b9bf36`](https://github.com/siderolabs/pkgs/commit/4b9bf36f402384842238f2f191451ba90e7bc3ef) fix: preserve symlinks for libudev
* [`50bf09f`](https://github.com/siderolabs/pkgs/commit/50bf09fe4bc7cbc7e09d015d891506a6f30032d5) fix: update OpenSSL to 3.6.4
* [`f2b7acf`](https://github.com/siderolabs/pkgs/commit/f2b7acf132341319c8e0f309487f5b714857c968) feat: update kernel to 6.18.48
* [`73327ff`](https://github.com/siderolabs/pkgs/commit/73327ff97cac2cf3d544cbc3d8f417ee46e694f9) feat: bump kernel to 6.18.47
* [`b6b2843`](https://github.com/siderolabs/pkgs/commit/b6b284315268fa0bd4d5d9067ebaf35c3488fcd5) feat: enable CONFIG_XFRM_INTERFACE in the kernel
* [`696fa3c`](https://github.com/siderolabs/pkgs/commit/696fa3c27c4d2928d3cbf9fcaf89d3b7db1de47b) feat: expose more software as pkgs
* [`aa069d3`](https://github.com/siderolabs/pkgs/commit/aa069d3df40ad2150e7db3ba7b677441b33f8ac6) chore: update OpenZFS to 2.4.4
* [`c1837b6`](https://github.com/siderolabs/pkgs/commit/c1837b630397e1b331876e99f9dbe7ab1c8ce52e) feat: bump kernel to 6.18.46
* [`28f5f23`](https://github.com/siderolabs/pkgs/commit/28f5f23ccf05ac8633e9f85146e47f27bbbae99f) feat: enable SPD5118 sensor driver
* [`bc45b69`](https://github.com/siderolabs/pkgs/commit/bc45b690bd6008343a99df03c516e22f73e30fce) feat: backport aes256k support (Ceph)
* [`b914c26`](https://github.com/siderolabs/pkgs/commit/b914c261a6141b40d6fc93514c458985467b1585) feat: update Go to 1.26.7
* [`caac515`](https://github.com/siderolabs/pkgs/commit/caac51549df4350dda473edd848166b2ce1b8a39) feat: update Linux to 6.18.45
* [`ada230a`](https://github.com/siderolabs/pkgs/commit/ada230ad41a2c869c558f2a0b4241e4f4c4c1a2a) feat: enable IPSec offload and dma-buf heaps
* [`33d14e0`](https://github.com/siderolabs/pkgs/commit/33d14e0e8432917a3404ab7ac2b8339dbdff8818) feat(kernel): enable CONFIG_MLX5_VFIO_PCI
* [`107b628`](https://github.com/siderolabs/pkgs/commit/107b62874966d6acab1a0509c89f68e6015552af) feat: kernel: enable MPTCP, sched_ext
* [`c9173bb`](https://github.com/siderolabs/pkgs/commit/c9173bb3fa60ae23ad8f2c6e8cee0499a8c45077) feat: move IPVS into modules
* [`d418aa7`](https://github.com/siderolabs/pkgs/commit/d418aa74ca7237ea573f4580f469d9ece839c7fb) feat: update containerd to 2.3.4
* [`c4a6a61`](https://github.com/siderolabs/pkgs/commit/c4a6a61a1a6ea195e67fe9e5d4cb6984c90b50b0) feat: update Go to 1.26.6
</p>
</details>

### Changes from siderolabs/tools
<details><summary>16 commits</summary>
<p>

* [`2d70a26`](https://github.com/siderolabs/tools/commit/2d70a26416b84373885c755ce628d62542cb0a5c) feat: update Go to 1.27.3
* [`151acc5`](https://github.com/siderolabs/tools/commit/151acc57e11886110bffcf89cb4e7a6a59da4cf5) feat: update dependencies
* [`e952d34`](https://github.com/siderolabs/tools/commit/e952d347780c0b72ccc1191f3804be11e4ccd8cf) feat: update llvm to 23.1.3
* [`32e115c`](https://github.com/siderolabs/tools/commit/32e115c36cbc94cc7cfb0299497bbb4bd6b1b1e4) fix: restore llvm 22 for rust compatibility
* [`47166ad`](https://github.com/siderolabs/tools/commit/47166adc2b76ff4ead4843fbe0ad5b42e54ec520) feat: bump deps
* [`d40b203`](https://github.com/siderolabs/tools/commit/d40b203821b63da62f9b04aab6c116b500bc0327) feat: update tools components
* [`19bb4b7`](https://github.com/siderolabs/tools/commit/19bb4b7facf4cb83f7f0c979422ae4642bc1a4c9) chore: downgrade llvm to major 22
* [`b28aa66`](https://github.com/siderolabs/tools/commit/b28aa66476f19f3449a9651edfdca6900a325537) chore: bump util-linux 2.42.3
* [`1023701`](https://github.com/siderolabs/tools/commit/1023701f7b0a51dbb67d03fb204313151c095ba9) chore: update dependencies 2026-09-08
* [`c3165c7`](https://github.com/siderolabs/tools/commit/c3165c77d1f7cecce410d49aad533b9e2af546fe) chore: update toolchain image
* [`09ccc74`](https://github.com/siderolabs/tools/commit/09ccc74617a534838109bc64bb663f7c7c40fcd2) feat: bump go to 1.26.8
* [`35fab51`](https://github.com/siderolabs/tools/commit/35fab513ae40e9532a9db17bdaace50d4578a470) fix: update OpenSSL to 3.6.4
* [`e033f2a`](https://github.com/siderolabs/tools/commit/e033f2af700a81a4199188cefced8b43e94487ff) feat: move more packages into separate images
* [`d102f15`](https://github.com/siderolabs/tools/commit/d102f15b6ce95fb526a964a3eb8908bc235d1989) feat: update Go to 1.26.7
* [`fd531a3`](https://github.com/siderolabs/tools/commit/fd531a36b8f9668316e1dd1f7938ef26e36df77e) feat: update Go to 1.26.6
* [`5eabe31`](https://github.com/siderolabs/tools/commit/5eabe31f240b3f80df0956f53651df706e0dbf4e) chore: rekres 2026-08-12
</p>
</details>

### Dependency Changes

* **github.com/siderolabs/pkgs**   v1.14.0-15-g2f03590 -> v1.15.0-alpha.0-63-g6e225ae
* **github.com/siderolabs/tools**  v1.14.0-5-g87316ca -> v1.15.0-alpha.0-15-g2d70a26

Previous release can be found at [v1.14.0](https://github.com/siderolabs/extensions/releases/tag/v1.14.0)

## [Talos System Extensions 1.15.0-alpha.1](https://github.com/siderolabs/extensions/releases/tag/v1.15.0-alpha.1) (2026-10-13)

Welcome to the v1.15.0-alpha.1 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://docs.siderolabs.com/talos/v1.14/build-and-extend-talos/custom-images-and-development/system-extensions) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

ceph: 21.3.0
cloud-provider-aws: v1.37.0
cloudflared: 2026.8.3
crun: 1.29.1
ctr: 2.3.5
drbd: 9.3.4
fuse: 3.18.3
glib: 2.90.0
gvisor: 20260831.0
harbor-credential-provider: 0.2.0
hyperv-guest-agent: 6.18.50
kata-containers: 4.1.0
libvirt: 12.7.0
libxml2: 2.15.4
Linux firmware: 20260916
metal-agent: 0.1.7
nebula: 1.11.1
netbird: 0.78.1
newt: 1.16.0
Open-iSCSI: 2.1.13
qemu-guest-agent: 11.1.1
tailscale: 1.102.3


### Contributors

* Andrey Smirnov
* Noel Georgi
* Maja Bojarska
* Mateusz Urbanek
* Angelos Petheriotis
* Dennis Docter
* Dmitrii Sharshakov
* Justin Garrison
* Max Makarov
* Calin Stefan
* Christian A. Jacobsen
* Christoph Engelbert (noctarius)
* Evan Champion
* Jarrad S
* Joakim Nohlgård
* Licia Seiker
* Neil Levien
* Pranav Patil
* Prasanth Baskar
* Ruk Doe
* Ryuki Maruyama
* Sacha Weatherstone
* Steve Wills
* Steven Kreitzer
* Tom Plant
* Utku Ozdemir
* saguila
* usman.malik_ext

### Changes
<details><summary>41 commits</summary>
<p>

* [`e93d242`](https://github.com/siderolabs/extensions/commit/e93d24249f04bcd949d626158e7a203935937c50) fix: replace lsscsi mirror
* [`c62786d`](https://github.com/siderolabs/extensions/commit/c62786da405476dfe11765ede9217891079998bc) feat: bump deps
* [`140de06`](https://github.com/siderolabs/extensions/commit/140de060968b28b17ef118808fb993e7a5332e8d) feat: add hailo v5 system extension
* [`7d75c4b`](https://github.com/siderolabs/extensions/commit/7d75c4be16b3e6455363a2e826a147d0de2c6761) feat: add qaic extension
* [`e17bf6f`](https://github.com/siderolabs/extensions/commit/e17bf6f6a208888c1f424d02eb3b6ed4471d4a03) fix: switch to correct chrdev lock dir
* [`378217d`](https://github.com/siderolabs/extensions/commit/378217d9733c05e0b6dce324f71941738dcbdf39) feat: update harbor-credential-provider to v0.2.0
* [`993f14a`](https://github.com/siderolabs/extensions/commit/993f14ab1a9c3a3fe88c06f28692a226ac58f916) feat: add libnl to libvirt
* [`fdd5757`](https://github.com/siderolabs/extensions/commit/fdd5757940ece58052eadbcfc253bfe8b65ea4f9) fix(libvirtd): allow block device behind emulator TPM state
* [`5f08d0c`](https://github.com/siderolabs/extensions/commit/5f08d0c19d52d1a705966bf822ffae455574a9d9) chore: bump metal-agent version to v0.1.7
* [`e3b52eb`](https://github.com/siderolabs/extensions/commit/e3b52eb428fd75e97dab5a505eee492e791d3cbe) feat: add software TPM support to libvirtd
* [`f585712`](https://github.com/siderolabs/extensions/commit/f585712f408131e66be55dc307880c508cde341d) chore: sync pkgs/tools with the latest
* [`6d4c034`](https://github.com/siderolabs/extensions/commit/6d4c03499f32364e1814a1e54b736784b2809d5b) feat: update DRBD to 9.3.4 & Linux firmware
* [`1d78a28`](https://github.com/siderolabs/extensions/commit/1d78a28c322eb4030142990662fc143d195a7cf0) feat(nfsrahead): read config from /etc/nfs.conf
* [`62074ae`](https://github.com/siderolabs/extensions/commit/62074ae1a111e464df9fb616d4fe31504e4df16d) fix: point to non-existent dbus path for virtstoraged
* [`0a16e7d`](https://github.com/siderolabs/extensions/commit/0a16e7d8f25b9990d565663c6af1f06df092739a) chore: switch Ceph mirror
* [`e3769b4`](https://github.com/siderolabs/extensions/commit/e3769b44b73be40dc1a40e042f5715b2326343c4) chore: downgrade to go 1.26.8
* [`bfa89ca`](https://github.com/siderolabs/extensions/commit/bfa89ca41ba1240edc8c6c28722e254b955425f7) chore: bump tools, pkgs, go-tools
* [`083f238`](https://github.com/siderolabs/extensions/commit/083f238cf28fde8aeb4a2017e7f33d526a31f69a) chore: update go to 1.27.1, direct dep updates
* [`baf1274`](https://github.com/siderolabs/extensions/commit/baf12744408e18749e98d5a1d21444b77c1bbd30) chore: component updates (2026-09-10)
* [`2a2873c`](https://github.com/siderolabs/extensions/commit/2a2873c10156f62c8e144ea43523127fbc065d8a) feat: add dvb-pt3 extension
* [`acb82c6`](https://github.com/siderolabs/extensions/commit/acb82c6b89030ff50e60020316955989f9ecfce1) feat: add Intel HD audio system extension
* [`7d8b5c9`](https://github.com/siderolabs/extensions/commit/7d8b5c9fe72e669592e0a6cfb37d5d3fda00bba0) release(v1.15.0-alpha.0): prepare release
* [`cf7ad2b`](https://github.com/siderolabs/extensions/commit/cf7ad2b75d812d8ad2ea5b6affb7640eddb2cdc1) fix(nfs-server): harden bind mounts with nodev,noexec,nosuid
* [`1df903b`](https://github.com/siderolabs/extensions/commit/1df903bda0092bf0f6eee1b82dc22b84373f23ee) docs: multipathd
* [`777096f`](https://github.com/siderolabs/extensions/commit/777096f9d71ae2fc284af3f522dc27b74d2e5cf5) feat: update to containerd 2.3.5
* [`cc0c57c`](https://github.com/siderolabs/extensions/commit/cc0c57c56ab6b024cc62f79e9c912d06db2192b7) feat: add NFS server extension
* [`e9498f6`](https://github.com/siderolabs/extensions/commit/e9498f6ade0b203b0e274512e1eeb6457b81c48c) feat: switch to nri for nvidia
* [`508c918`](https://github.com/siderolabs/extensions/commit/508c918b131fac713b4bd0ae4ed47047c98441d3) feat: replace wolfi build roots with stagex
* [`d804199`](https://github.com/siderolabs/extensions/commit/d804199fbf9b1e22bd25ac9a681be611ef77690c) feat: update glibc to 2.44
* [`09b2b40`](https://github.com/siderolabs/extensions/commit/09b2b40c7ff800d647cc255a9369882a9b59a6a7) fix: avoid virtqemud reconnect deadlock
* [`1097ccd`](https://github.com/siderolabs/extensions/commit/1097ccd279389f733ae6a91313d3104798097c34) feat: add libvirtd
* [`678bf42`](https://github.com/siderolabs/extensions/commit/678bf4223262a25691f78c1fa3a46085a0c207b3) fix: nvidia vulkan paths
* [`a0f602c`](https://github.com/siderolabs/extensions/commit/a0f602c58248ca9c108e521dbc847ec9abe4e560) feat: add kata-containers-nvidia-gpu-snp extension
* [`f0d8914`](https://github.com/siderolabs/extensions/commit/f0d891421506d226a335f7d05bf1d3345120a047) fix: wait for multipath configuration
* [`631db05`](https://github.com/siderolabs/extensions/commit/631db053516f27e7df265110af763b4a59c17a40) fix: update multipath-tools to 0.14.3
* [`eac6c72`](https://github.com/siderolabs/extensions/commit/eac6c72a44f2850e375a041f184eedb6a3cdac4a) fix: update CRI configs for version 4
* [`ba4b275`](https://github.com/siderolabs/extensions/commit/ba4b2750047bc067aa006ecc163816a1d2c9d700) feat: update OpenZFS to 2.4.4
* [`26822f5`](https://github.com/siderolabs/extensions/commit/26822f5c95ab96da26eedfeb83c5a035b48670a4) chore: update Go to 1.26.7
* [`853c219`](https://github.com/siderolabs/extensions/commit/853c219b1e5e5ded915c6237d97d4bc2826af927) fix: drop multipath dependency on cri
* [`85f5bfb`](https://github.com/siderolabs/extensions/commit/85f5bfbf3c49e7d9504b251f4f9cd4c063b67df8) docs: update broken talos.dev URLs to docs.siderolabs.com
* [`f2c879a`](https://github.com/siderolabs/extensions/commit/f2c879a7c5ab806063b6a48d347ae0d78df91b28) feat: add cachefilesd extension
</p>
</details>

### Changes since v1.15.0-alpha.0
<details><summary>21 commits</summary>
<p>

* [`e93d242`](https://github.com/siderolabs/extensions/commit/e93d24249f04bcd949d626158e7a203935937c50) fix: replace lsscsi mirror
* [`c62786d`](https://github.com/siderolabs/extensions/commit/c62786da405476dfe11765ede9217891079998bc) feat: bump deps
* [`140de06`](https://github.com/siderolabs/extensions/commit/140de060968b28b17ef118808fb993e7a5332e8d) feat: add hailo v5 system extension
* [`7d75c4b`](https://github.com/siderolabs/extensions/commit/7d75c4be16b3e6455363a2e826a147d0de2c6761) feat: add qaic extension
* [`e17bf6f`](https://github.com/siderolabs/extensions/commit/e17bf6f6a208888c1f424d02eb3b6ed4471d4a03) fix: switch to correct chrdev lock dir
* [`378217d`](https://github.com/siderolabs/extensions/commit/378217d9733c05e0b6dce324f71941738dcbdf39) feat: update harbor-credential-provider to v0.2.0
* [`993f14a`](https://github.com/siderolabs/extensions/commit/993f14ab1a9c3a3fe88c06f28692a226ac58f916) feat: add libnl to libvirt
* [`fdd5757`](https://github.com/siderolabs/extensions/commit/fdd5757940ece58052eadbcfc253bfe8b65ea4f9) fix(libvirtd): allow block device behind emulator TPM state
* [`5f08d0c`](https://github.com/siderolabs/extensions/commit/5f08d0c19d52d1a705966bf822ffae455574a9d9) chore: bump metal-agent version to v0.1.7
* [`e3b52eb`](https://github.com/siderolabs/extensions/commit/e3b52eb428fd75e97dab5a505eee492e791d3cbe) feat: add software TPM support to libvirtd
* [`f585712`](https://github.com/siderolabs/extensions/commit/f585712f408131e66be55dc307880c508cde341d) chore: sync pkgs/tools with the latest
* [`6d4c034`](https://github.com/siderolabs/extensions/commit/6d4c03499f32364e1814a1e54b736784b2809d5b) feat: update DRBD to 9.3.4 & Linux firmware
* [`1d78a28`](https://github.com/siderolabs/extensions/commit/1d78a28c322eb4030142990662fc143d195a7cf0) feat(nfsrahead): read config from /etc/nfs.conf
* [`62074ae`](https://github.com/siderolabs/extensions/commit/62074ae1a111e464df9fb616d4fe31504e4df16d) fix: point to non-existent dbus path for virtstoraged
* [`0a16e7d`](https://github.com/siderolabs/extensions/commit/0a16e7d8f25b9990d565663c6af1f06df092739a) chore: switch Ceph mirror
* [`e3769b4`](https://github.com/siderolabs/extensions/commit/e3769b44b73be40dc1a40e042f5715b2326343c4) chore: downgrade to go 1.26.8
* [`bfa89ca`](https://github.com/siderolabs/extensions/commit/bfa89ca41ba1240edc8c6c28722e254b955425f7) chore: bump tools, pkgs, go-tools
* [`083f238`](https://github.com/siderolabs/extensions/commit/083f238cf28fde8aeb4a2017e7f33d526a31f69a) chore: update go to 1.27.1, direct dep updates
* [`baf1274`](https://github.com/siderolabs/extensions/commit/baf12744408e18749e98d5a1d21444b77c1bbd30) chore: component updates (2026-09-10)
* [`2a2873c`](https://github.com/siderolabs/extensions/commit/2a2873c10156f62c8e144ea43523127fbc065d8a) feat: add dvb-pt3 extension
* [`acb82c6`](https://github.com/siderolabs/extensions/commit/acb82c6b89030ff50e60020316955989f9ecfce1) feat: add Intel HD audio system extension
</p>
</details>

### Changes from siderolabs/pkgs
<details><summary>53 commits</summary>
<p>

* [`305b1b6`](https://github.com/siderolabs/pkgs/commit/305b1b6422ceb1d4e753302f7a7b6fc0afcc5e5e) feat: bump deps
* [`2a7769e`](https://github.com/siderolabs/pkgs/commit/2a7769ed74b945f6b019514692101bd521b551db) feat: enable bhyve guest support on amd64
* [`ce4bafb`](https://github.com/siderolabs/pkgs/commit/ce4bafbaa8752613a0a2f2107bfc4150d77e3641) feat: enable CONFIG_DRM_ACCEL_AMDXDNA on amd64
* [`8f7ce6c`](https://github.com/siderolabs/pkgs/commit/8f7ce6c9e4be02161ae3287695f6a6a1b09cf692) feat: enable CONFIG_MOTORCOMM_PHY on arm64
* [`fa71c34`](https://github.com/siderolabs/pkgs/commit/fa71c34e441d4b7426658c70b0073fdb917404ca) feat: enable pNFS block and SCSI layouts in nfsd
* [`f6b8411`](https://github.com/siderolabs/pkgs/commit/f6b8411d0c6fd17c273bbf46a42e18a12587e0e0) feat: add hailort v5 package
* [`64af669`](https://github.com/siderolabs/pkgs/commit/64af6690ae487a9d8b8e0344035ccf09c00e3fca) feat: enable Qualcomm Cloud AI 100 (QAIC) driver
* [`518972a`](https://github.com/siderolabs/pkgs/commit/518972a578a09b2bee7a6ba45546f844747bcb57) fix: add a patch to fix booting on Apple hardware
* [`2b782b6`](https://github.com/siderolabs/pkgs/commit/2b782b61997c1dfc4aa12c02cabc18b7d6bea2e6) feat: update Linux to 6.18.54, runc to 1.5.2
* [`4871c10`](https://github.com/siderolabs/pkgs/commit/4871c10ff33a9ad588efb2401187fb3429e08475) feat: enable CONFIG_CRYPTO_ECC, CONFIG_CRYPTO_ECDH on arm64 to match amd64
* [`b4cb94c`](https://github.com/siderolabs/pkgs/commit/b4cb94c75af8e3255eb9e14fd157a77e8f85dd97) feat: enable CONFIG_BLK_WBT
* [`6868054`](https://github.com/siderolabs/pkgs/commit/686805431e59ac4853c51c05d766c81f74e2c451) feat: update containerd to 2.3.6
* [`55806c6`](https://github.com/siderolabs/pkgs/commit/55806c609ddd629616d8e84a35106628e1bf2ec8) feat: update systemd to v262
* [`a2b57ee`](https://github.com/siderolabs/pkgs/commit/a2b57eea7abc028701e39a5a5960e75d61d9416e) fix: add missing sboms for swtpm
* [`12b29b3`](https://github.com/siderolabs/pkgs/commit/12b29b3a1b09c185c8c09651caca89026b3ab57c) feat: update Linux to 6.18.53
* [`6868000`](https://github.com/siderolabs/pkgs/commit/686800055f2ef93adf254abb7ae339f5cb33627f) feat: bump dependencies
* [`bed8e18`](https://github.com/siderolabs/pkgs/commit/bed8e185ade6f90e911b02f515a0ed4106c69c24) feat: add swtpm
* [`777c95f`](https://github.com/siderolabs/pkgs/commit/777c95fb11e6c2a32927b152c80a4723a7394a70) feat: enable CONFIG_MACSEC in the kernel
* [`99ec357`](https://github.com/siderolabs/pkgs/commit/99ec35767254e1785b730f923166b2a61f242ba7) feat: update DRBD & Linux firmware
* [`a51429b`](https://github.com/siderolabs/pkgs/commit/a51429b07a01e3494df91a1bbf2048e52ab839ec) feat(kernel): enable CONFIG_NO_HZ_FULL
* [`b39d2c3`](https://github.com/siderolabs/pkgs/commit/b39d2c385802da6f4001520fb3107b52c7f152f9) feat: update Linux to 6.18.52
* [`69ed550`](https://github.com/siderolabs/pkgs/commit/69ed550370d9ab9935fdef4fba5f90705aa97922) feat: update Linux to 6.18.51
* [`f380535`](https://github.com/siderolabs/pkgs/commit/f3805354497f17d96a774e5b5622b1fbdbf45ae1) chore: rekres
* [`05913b5`](https://github.com/siderolabs/pkgs/commit/05913b5a67e09da6713fec4310488602b7214d02) chore: updates 2026-09-10
* [`1a28bfb`](https://github.com/siderolabs/pkgs/commit/1a28bfb9dfa24b0b1cf69020f62781cc23153529) chore: update tools, toolchain, rustc
* [`e7b09e2`](https://github.com/siderolabs/pkgs/commit/e7b09e28164e85ab448e47e073864ee6fef09975) feat: enable earth-pt3 dvb driver
* [`5096469`](https://github.com/siderolabs/pkgs/commit/5096469b3d563ff043d23146bcc5d2252e31323c) feat: update libpathrs to 0.2.6
* [`43e533c`](https://github.com/siderolabs/pkgs/commit/43e533c8387a9b2751b0036bf19351291556306e) feat: update Linux to 6.18.50
* [`977b61f`](https://github.com/siderolabs/pkgs/commit/977b61fb151992e74cbd89a4dcd921f91dc30ac8) feat: update containerd to 2.3.5
* [`43e6298`](https://github.com/siderolabs/pkgs/commit/43e6298f76423318f9d8aa4469ed171271dd24a4) fix: add a kernel patch for EFI SecureBoot integrity lockdown
* [`a8b682b`](https://github.com/siderolabs/pkgs/commit/a8b682b77160d065c4662dd9f06f31c38a298ac6) feat: add kernel modules to enable Intel HD audio
* [`ff111ff`](https://github.com/siderolabs/pkgs/commit/ff111ff2db66442544a8dc97871f6eba44f1481e) feat: enable Apple Silicon platform drivers
* [`e68eeb5`](https://github.com/siderolabs/pkgs/commit/e68eeb5a2c78f4dedad087e33a87a272f060d8ef) feat: enable VIRTIO_INPUT as built-in for amd64/arm64
* [`381fc2d`](https://github.com/siderolabs/pkgs/commit/381fc2d45303a4909f65196c9875063e8010a009) feat: bump kernel to 6.18.49
* [`5394321`](https://github.com/siderolabs/pkgs/commit/539432102f629aaaac3467052d88c1c8c092e2bd) feat: enable CONFIG_USB_LAN78XX and CONFIG_MICROCHIP_PHY on amd64
* [`4b9bf36`](https://github.com/siderolabs/pkgs/commit/4b9bf36f402384842238f2f191451ba90e7bc3ef) fix: preserve symlinks for libudev
* [`50bf09f`](https://github.com/siderolabs/pkgs/commit/50bf09fe4bc7cbc7e09d015d891506a6f30032d5) fix: update OpenSSL to 3.6.4
* [`f2b7acf`](https://github.com/siderolabs/pkgs/commit/f2b7acf132341319c8e0f309487f5b714857c968) feat: update kernel to 6.18.48
* [`73327ff`](https://github.com/siderolabs/pkgs/commit/73327ff97cac2cf3d544cbc3d8f417ee46e694f9) feat: bump kernel to 6.18.47
* [`b6b2843`](https://github.com/siderolabs/pkgs/commit/b6b284315268fa0bd4d5d9067ebaf35c3488fcd5) feat: enable CONFIG_XFRM_INTERFACE in the kernel
* [`696fa3c`](https://github.com/siderolabs/pkgs/commit/696fa3c27c4d2928d3cbf9fcaf89d3b7db1de47b) feat: expose more software as pkgs
* [`aa069d3`](https://github.com/siderolabs/pkgs/commit/aa069d3df40ad2150e7db3ba7b677441b33f8ac6) chore: update OpenZFS to 2.4.4
* [`c1837b6`](https://github.com/siderolabs/pkgs/commit/c1837b630397e1b331876e99f9dbe7ab1c8ce52e) feat: bump kernel to 6.18.46
* [`28f5f23`](https://github.com/siderolabs/pkgs/commit/28f5f23ccf05ac8633e9f85146e47f27bbbae99f) feat: enable SPD5118 sensor driver
* [`bc45b69`](https://github.com/siderolabs/pkgs/commit/bc45b690bd6008343a99df03c516e22f73e30fce) feat: backport aes256k support (Ceph)
* [`b914c26`](https://github.com/siderolabs/pkgs/commit/b914c261a6141b40d6fc93514c458985467b1585) feat: update Go to 1.26.7
* [`caac515`](https://github.com/siderolabs/pkgs/commit/caac51549df4350dda473edd848166b2ce1b8a39) feat: update Linux to 6.18.45
* [`ada230a`](https://github.com/siderolabs/pkgs/commit/ada230ad41a2c869c558f2a0b4241e4f4c4c1a2a) feat: enable IPSec offload and dma-buf heaps
* [`33d14e0`](https://github.com/siderolabs/pkgs/commit/33d14e0e8432917a3404ab7ac2b8339dbdff8818) feat(kernel): enable CONFIG_MLX5_VFIO_PCI
* [`107b628`](https://github.com/siderolabs/pkgs/commit/107b62874966d6acab1a0509c89f68e6015552af) feat: kernel: enable MPTCP, sched_ext
* [`c9173bb`](https://github.com/siderolabs/pkgs/commit/c9173bb3fa60ae23ad8f2c6e8cee0499a8c45077) feat: move IPVS into modules
* [`d418aa7`](https://github.com/siderolabs/pkgs/commit/d418aa74ca7237ea573f4580f469d9ece839c7fb) feat: update containerd to 2.3.4
* [`c4a6a61`](https://github.com/siderolabs/pkgs/commit/c4a6a61a1a6ea195e67fe9e5d4cb6984c90b50b0) feat: update Go to 1.26.6
</p>
</details>

### Changes from siderolabs/tools
<details><summary>13 commits</summary>
<p>

* [`32e115c`](https://github.com/siderolabs/tools/commit/32e115c36cbc94cc7cfb0299497bbb4bd6b1b1e4) fix: restore llvm 22 for rust compatibility
* [`47166ad`](https://github.com/siderolabs/tools/commit/47166adc2b76ff4ead4843fbe0ad5b42e54ec520) feat: bump deps
* [`d40b203`](https://github.com/siderolabs/tools/commit/d40b203821b63da62f9b04aab6c116b500bc0327) feat: update tools components
* [`19bb4b7`](https://github.com/siderolabs/tools/commit/19bb4b7facf4cb83f7f0c979422ae4642bc1a4c9) chore: downgrade llvm to major 22
* [`b28aa66`](https://github.com/siderolabs/tools/commit/b28aa66476f19f3449a9651edfdca6900a325537) chore: bump util-linux 2.42.3
* [`1023701`](https://github.com/siderolabs/tools/commit/1023701f7b0a51dbb67d03fb204313151c095ba9) chore: update dependencies 2026-09-08
* [`c3165c7`](https://github.com/siderolabs/tools/commit/c3165c77d1f7cecce410d49aad533b9e2af546fe) chore: update toolchain image
* [`09ccc74`](https://github.com/siderolabs/tools/commit/09ccc74617a534838109bc64bb663f7c7c40fcd2) feat: bump go to 1.26.8
* [`35fab51`](https://github.com/siderolabs/tools/commit/35fab513ae40e9532a9db17bdaace50d4578a470) fix: update OpenSSL to 3.6.4
* [`e033f2a`](https://github.com/siderolabs/tools/commit/e033f2af700a81a4199188cefced8b43e94487ff) feat: move more packages into separate images
* [`d102f15`](https://github.com/siderolabs/tools/commit/d102f15b6ce95fb526a964a3eb8908bc235d1989) feat: update Go to 1.26.7
* [`fd531a3`](https://github.com/siderolabs/tools/commit/fd531a36b8f9668316e1dd1f7938ef26e36df77e) feat: update Go to 1.26.6
* [`5eabe31`](https://github.com/siderolabs/tools/commit/5eabe31f240b3f80df0956f53651df706e0dbf4e) chore: rekres 2026-08-12
</p>
</details>

### Dependency Changes

* **github.com/siderolabs/pkgs**   v1.14.0-15-g2f03590 -> v1.15.0-alpha.0-52-g305b1b6
* **github.com/siderolabs/tools**  v1.14.0-5-g87316ca -> v1.15.0-alpha.0-12-g32e115c

Previous release can be found at [v1.14.0](https://github.com/siderolabs/extensions/releases/tag/v1.14.0)

## [Talos System Extensions 1.15.0-alpha.0](https://github.com/siderolabs/extensions/releases/tag/v1.15.0-alpha.0) (2026-09-08)

Welcome to the v1.15.0-alpha.0 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://docs.siderolabs.com/talos/v1.14/build-and-extend-talos/custom-images-and-development/system-extensions) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

ctr: 2.3.5


### Contributors

* Andrey Smirnov
* Noel Georgi
* Mateusz Urbanek
* Dmitrii Sharshakov
* Calin Stefan
* Christian A. Jacobsen
* Dennis Docter
* Evan Champion
* Licia Seiker
* Maja Bojarska
* Max Makarov
* Pranav Patil
* Sacha Weatherstone
* usman.malik_ext

### Changes
<details><summary>19 commits</summary>
<p>

* [`cf7ad2b`](https://github.com/siderolabs/extensions/commit/cf7ad2b75d812d8ad2ea5b6affb7640eddb2cdc1) fix(nfs-server): harden bind mounts with nodev,noexec,nosuid
* [`1df903b`](https://github.com/siderolabs/extensions/commit/1df903bda0092bf0f6eee1b82dc22b84373f23ee) docs: multipathd
* [`777096f`](https://github.com/siderolabs/extensions/commit/777096f9d71ae2fc284af3f522dc27b74d2e5cf5) feat: update to containerd 2.3.5
* [`cc0c57c`](https://github.com/siderolabs/extensions/commit/cc0c57c56ab6b024cc62f79e9c912d06db2192b7) feat: add NFS server extension
* [`e9498f6`](https://github.com/siderolabs/extensions/commit/e9498f6ade0b203b0e274512e1eeb6457b81c48c) feat: switch to nri for nvidia
* [`508c918`](https://github.com/siderolabs/extensions/commit/508c918b131fac713b4bd0ae4ed47047c98441d3) feat: replace wolfi build roots with stagex
* [`d804199`](https://github.com/siderolabs/extensions/commit/d804199fbf9b1e22bd25ac9a681be611ef77690c) feat: update glibc to 2.44
* [`09b2b40`](https://github.com/siderolabs/extensions/commit/09b2b40c7ff800d647cc255a9369882a9b59a6a7) fix: avoid virtqemud reconnect deadlock
* [`1097ccd`](https://github.com/siderolabs/extensions/commit/1097ccd279389f733ae6a91313d3104798097c34) feat: add libvirtd
* [`678bf42`](https://github.com/siderolabs/extensions/commit/678bf4223262a25691f78c1fa3a46085a0c207b3) fix: nvidia vulkan paths
* [`a0f602c`](https://github.com/siderolabs/extensions/commit/a0f602c58248ca9c108e521dbc847ec9abe4e560) feat: add kata-containers-nvidia-gpu-snp extension
* [`f0d8914`](https://github.com/siderolabs/extensions/commit/f0d891421506d226a335f7d05bf1d3345120a047) fix: wait for multipath configuration
* [`631db05`](https://github.com/siderolabs/extensions/commit/631db053516f27e7df265110af763b4a59c17a40) fix: update multipath-tools to 0.14.3
* [`eac6c72`](https://github.com/siderolabs/extensions/commit/eac6c72a44f2850e375a041f184eedb6a3cdac4a) fix: update CRI configs for version 4
* [`ba4b275`](https://github.com/siderolabs/extensions/commit/ba4b2750047bc067aa006ecc163816a1d2c9d700) feat: update OpenZFS to 2.4.4
* [`26822f5`](https://github.com/siderolabs/extensions/commit/26822f5c95ab96da26eedfeb83c5a035b48670a4) chore: update Go to 1.26.7
* [`853c219`](https://github.com/siderolabs/extensions/commit/853c219b1e5e5ded915c6237d97d4bc2826af927) fix: drop multipath dependency on cri
* [`85f5bfb`](https://github.com/siderolabs/extensions/commit/85f5bfbf3c49e7d9504b251f4f9cd4c063b67df8) docs: update broken talos.dev URLs to docs.siderolabs.com
* [`f2c879a`](https://github.com/siderolabs/extensions/commit/f2c879a7c5ab806063b6a48d347ae0d78df91b28) feat: add cachefilesd extension
</p>
</details>

### Changes from siderolabs/pkgs
<details><summary>25 commits</summary>
<p>

* [`977b61f`](https://github.com/siderolabs/pkgs/commit/977b61fb151992e74cbd89a4dcd921f91dc30ac8) feat: update containerd to 2.3.5
* [`43e6298`](https://github.com/siderolabs/pkgs/commit/43e6298f76423318f9d8aa4469ed171271dd24a4) fix: add a kernel patch for EFI SecureBoot integrity lockdown
* [`a8b682b`](https://github.com/siderolabs/pkgs/commit/a8b682b77160d065c4662dd9f06f31c38a298ac6) feat: add kernel modules to enable Intel HD audio
* [`ff111ff`](https://github.com/siderolabs/pkgs/commit/ff111ff2db66442544a8dc97871f6eba44f1481e) feat: enable Apple Silicon platform drivers
* [`e68eeb5`](https://github.com/siderolabs/pkgs/commit/e68eeb5a2c78f4dedad087e33a87a272f060d8ef) feat: enable VIRTIO_INPUT as built-in for amd64/arm64
* [`381fc2d`](https://github.com/siderolabs/pkgs/commit/381fc2d45303a4909f65196c9875063e8010a009) feat: bump kernel to 6.18.49
* [`5394321`](https://github.com/siderolabs/pkgs/commit/539432102f629aaaac3467052d88c1c8c092e2bd) feat: enable CONFIG_USB_LAN78XX and CONFIG_MICROCHIP_PHY on amd64
* [`4b9bf36`](https://github.com/siderolabs/pkgs/commit/4b9bf36f402384842238f2f191451ba90e7bc3ef) fix: preserve symlinks for libudev
* [`50bf09f`](https://github.com/siderolabs/pkgs/commit/50bf09fe4bc7cbc7e09d015d891506a6f30032d5) fix: update OpenSSL to 3.6.4
* [`f2b7acf`](https://github.com/siderolabs/pkgs/commit/f2b7acf132341319c8e0f309487f5b714857c968) feat: update kernel to 6.18.48
* [`73327ff`](https://github.com/siderolabs/pkgs/commit/73327ff97cac2cf3d544cbc3d8f417ee46e694f9) feat: bump kernel to 6.18.47
* [`b6b2843`](https://github.com/siderolabs/pkgs/commit/b6b284315268fa0bd4d5d9067ebaf35c3488fcd5) feat: enable CONFIG_XFRM_INTERFACE in the kernel
* [`696fa3c`](https://github.com/siderolabs/pkgs/commit/696fa3c27c4d2928d3cbf9fcaf89d3b7db1de47b) feat: expose more software as pkgs
* [`aa069d3`](https://github.com/siderolabs/pkgs/commit/aa069d3df40ad2150e7db3ba7b677441b33f8ac6) chore: update OpenZFS to 2.4.4
* [`c1837b6`](https://github.com/siderolabs/pkgs/commit/c1837b630397e1b331876e99f9dbe7ab1c8ce52e) feat: bump kernel to 6.18.46
* [`28f5f23`](https://github.com/siderolabs/pkgs/commit/28f5f23ccf05ac8633e9f85146e47f27bbbae99f) feat: enable SPD5118 sensor driver
* [`bc45b69`](https://github.com/siderolabs/pkgs/commit/bc45b690bd6008343a99df03c516e22f73e30fce) feat: backport aes256k support (Ceph)
* [`b914c26`](https://github.com/siderolabs/pkgs/commit/b914c261a6141b40d6fc93514c458985467b1585) feat: update Go to 1.26.7
* [`caac515`](https://github.com/siderolabs/pkgs/commit/caac51549df4350dda473edd848166b2ce1b8a39) feat: update Linux to 6.18.45
* [`ada230a`](https://github.com/siderolabs/pkgs/commit/ada230ad41a2c869c558f2a0b4241e4f4c4c1a2a) feat: enable IPSec offload and dma-buf heaps
* [`33d14e0`](https://github.com/siderolabs/pkgs/commit/33d14e0e8432917a3404ab7ac2b8339dbdff8818) feat(kernel): enable CONFIG_MLX5_VFIO_PCI
* [`107b628`](https://github.com/siderolabs/pkgs/commit/107b62874966d6acab1a0509c89f68e6015552af) feat: kernel: enable MPTCP, sched_ext
* [`c9173bb`](https://github.com/siderolabs/pkgs/commit/c9173bb3fa60ae23ad8f2c6e8cee0499a8c45077) feat: move IPVS into modules
* [`d418aa7`](https://github.com/siderolabs/pkgs/commit/d418aa74ca7237ea573f4580f469d9ece839c7fb) feat: update containerd to 2.3.4
* [`c4a6a61`](https://github.com/siderolabs/pkgs/commit/c4a6a61a1a6ea195e67fe9e5d4cb6984c90b50b0) feat: update Go to 1.26.6
</p>
</details>

### Changes from siderolabs/tools
<details><summary>6 commits</summary>
<p>

* [`09ccc74`](https://github.com/siderolabs/tools/commit/09ccc74617a534838109bc64bb663f7c7c40fcd2) feat: bump go to 1.26.8
* [`35fab51`](https://github.com/siderolabs/tools/commit/35fab513ae40e9532a9db17bdaace50d4578a470) fix: update OpenSSL to 3.6.4
* [`e033f2a`](https://github.com/siderolabs/tools/commit/e033f2af700a81a4199188cefced8b43e94487ff) feat: move more packages into separate images
* [`d102f15`](https://github.com/siderolabs/tools/commit/d102f15b6ce95fb526a964a3eb8908bc235d1989) feat: update Go to 1.26.7
* [`fd531a3`](https://github.com/siderolabs/tools/commit/fd531a36b8f9668316e1dd1f7938ef26e36df77e) feat: update Go to 1.26.6
* [`5eabe31`](https://github.com/siderolabs/tools/commit/5eabe31f240b3f80df0956f53651df706e0dbf4e) chore: rekres 2026-08-12
</p>
</details>

### Dependency Changes

* **github.com/siderolabs/pkgs**   v1.14.0-15-g2f03590 -> v1.15.0-alpha.0-24-g977b61f
* **github.com/siderolabs/tools**  v1.14.0-5-g87316ca -> v1.15.0-alpha.0-5-g09ccc74

Previous release can be found at [v1.14.0](https://github.com/siderolabs/extensions/releases/tag/v1.14.0)

## [Talos System Extensions 1.14.0-beta.1](https://github.com/siderolabs/extensions/releases/tag/v1.14.0-beta.1) (2026-07-31)

Welcome to the v1.14.0-beta.1 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://docs.siderolabs.com/talos/v1.14/build-and-extend-talos/custom-images-and-development/system-extensions) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Kata Containers

Kata Containers now has support for the `kata-qemu` runtime handler which uses QEMU instead of Cloud Hypervisor for virtualization.

The new extension `kata-container-snp` provides additional support for AMD SEV-SNP confidential VMs.


### Component Updates

ctr: 2.3.3
cloudflared: 2026.7.2
px-fuse: 8b52ef67d261369cbc93f132db299e5dcf64ad7c-VERSION
util-linux: 2.42.2
tenstorrent: 2.10.0
NVIDIA LTS: 580.173.02
NVIDIA Production: 595.71.05
NVIDIA Container Toolkit: 1.19.1
DRBD: 9.3.3
Amazon ENA: 2.17.2
xdma-driver: 8721136
crun: 1.28
gvisor: 20260714.0
kata-containers: 3.32.0
spin: 0.25.1
netbird: 0.74.7
newt: 1.15.0
mdadm: 4.6
qemu-guest-agent: 11.0.2
ZFS: 2.4.3
linux-firmware: 20260622
intel-ucode: 20260512
cloud-provider-aws: v1.36.1
lldpd: 1.0.22
tailscale: 1.98.9
zerotier: 1.16.2
soci-snapshotter: v0.14.1
wasmedge: 0.6.1
hailort: 4.24.0


### Contributors

* Andrey Smirnov
* Noel Georgi
* Maja Bojarska
* Mateusz Urbanek
* Lukasz Raczylo
* Ansgar Dahlen
* Edward Sammut Alessi
* Rokoucha
* imusmanmalik
* Albert
* Bernard Gütermann
* Calin
* Calin Stefan
* Daniil Kivenko
* Dario Emerson
* Devin Buhl
* Galen Abell
* OrbisAI Security
* Ryan VanGundy
* Utku Ozdemir
* Vassil Iordanov
* YANG JOO WOONG
* appkins
* ctr49
* sam

### Changes
<details><summary>71 commits</summary>
<p>

* [`dd4b1ac`](https://github.com/siderolabs/extensions/commit/dd4b1ace0bb53c90a7f38c394510e0d39a73b544) feat: sync pkgs with talos
* [`a0f96c5`](https://github.com/siderolabs/extensions/commit/a0f96c50ff02a44ea19200cc3da678c7bc19aa34) feat: sync pkgs/tools
* [`5db41de`](https://github.com/siderolabs/extensions/commit/5db41def8fc33dac21d95fae27df2d6fbde74224) release(v1.14.0-beta.0): prepare release
* [`62b6bdd`](https://github.com/siderolabs/extensions/commit/62b6bdd081588ec839e1fd3ca96f099713a99ff8) chore: sync pkgs with Talos main
* [`99ddb4f`](https://github.com/siderolabs/extensions/commit/99ddb4f4acfccca89eb92db173959480467672ca) feat: add kata-containers-snp extension
* [`c8d5b9d`](https://github.com/siderolabs/extensions/commit/c8d5b9d2daed126838d07853f599912fed92e098) feat: update backportable dependencies
* [`85e5dca`](https://github.com/siderolabs/extensions/commit/85e5dca2f14639c9ededcdb81ff6a7c5f22297d7) feat(kata-containers): add QEMU hypervisor handler
* [`e6871ac`](https://github.com/siderolabs/extensions/commit/e6871acc23efc690b0d1884153237266d829ab6d) feat: pull in new pkgs/tools
* [`6e17607`](https://github.com/siderolabs/extensions/commit/6e17607de3c9069e90624220103b1b8b6c806aa5) chore: bump metal-agent version to v0.1.6
* [`16f9f3d`](https://github.com/siderolabs/extensions/commit/16f9f3dc82309f6c25ea99d895910d2f479fee26) feat: update dependencies
* [`fd0eddd`](https://github.com/siderolabs/extensions/commit/fd0eddd659d3ea46213c088d040f6e4ef9de4a9f) chore: bump tools, pkgs, and components
* [`1959ffb`](https://github.com/siderolabs/extensions/commit/1959ffbf05deb349517da8b2b88abcd943f952b4) feat: update DRBD to 9.3.3
* [`5817a73`](https://github.com/siderolabs/extensions/commit/5817a7323b301c39993338e1373e06cc47bf5cdc) feat: add hyperv-guest-agent extension
* [`0a3a577`](https://github.com/siderolabs/extensions/commit/0a3a5774bd7e31f3983b9e0703b5a9ce75f609f6) docs: document how to build a single extensions and a catalog (#1127)
* [`f1889ed`](https://github.com/siderolabs/extensions/commit/f1889ed12fcf12e41026c0c71d15e6347698c504) chore: make mdadm package no-op
* [`685e166`](https://github.com/siderolabs/extensions/commit/685e166a3d4ab632d7e48d6276315445a78722f7) feat: update Linux firmware to 20260622
* [`824211c`](https://github.com/siderolabs/extensions/commit/824211c4b7d4c7642042b60a5e6f17499bec9330) feat: update dependencies
* [`ed27dab`](https://github.com/siderolabs/extensions/commit/ed27dabf9ce7b534c367b3c2df131683fe33cc61) feat: sync pkgs and tools
* [`31ac838`](https://github.com/siderolabs/extensions/commit/31ac83869bac358fa2129ac100086fa4e81c09a9) release(v1.14.0-alpha.2): prepare release
* [`9882a33`](https://github.com/siderolabs/extensions/commit/9882a33d2a2f65a64fad42c6cc36295599841fb0) chore: sync pkgs/tools
* [`aea2cef`](https://github.com/siderolabs/extensions/commit/aea2cef59506f9e0415cc9c7ec6022550d00f325) chore: bump containerd to 2.3.2
* [`5bf06ba`](https://github.com/siderolabs/extensions/commit/5bf06ba617777595e1c9721324915188521db7fe) chore: update pkgs (2026-06-18)
* [`f5c6faa`](https://github.com/siderolabs/extensions/commit/f5c6faa11e8f3eece05d7e0e7a550e4f5863f4b9) chore: update zfs and nvidia
* [`9d97e46`](https://github.com/siderolabs/extensions/commit/9d97e46f8dcda5ba1616203ef24fe7e728a4134e) chore: update deps 2026-06-16
* [`1b7063c`](https://github.com/siderolabs/extensions/commit/1b7063cb7c4bef2402fe0f02374b34ab19c2f34c) fix: bound zpool export at shutdown with a configurable timeout
* [`87d1abc`](https://github.com/siderolabs/extensions/commit/87d1abcbeff512d0e9b2e01f6b160bb18d24af57) chore: run rekres and bump deps
* [`55c738c`](https://github.com/siderolabs/extensions/commit/55c738c08706202309b46886a9df9c65a294e1b9) feat: bump dependencies
* [`7266883`](https://github.com/siderolabs/extensions/commit/72668836b9579525770b5a8f808c2beedebfbfd7) feat: update pkgs and tools
* [`599a483`](https://github.com/siderolabs/extensions/commit/599a4831bbd13baa304ec56ea578822ee0d93b11) release(v1.14.0-alpha.1): prepare release
* [`f7d9773`](https://github.com/siderolabs/extensions/commit/f7d9773559035718f3f51d9d6ab6bc7d12f09f52) chore: sync pkgs/tools to match Talos main
* [`8ee3fc5`](https://github.com/siderolabs/extensions/commit/8ee3fc5533a166ce00748051e5c63050266e3d39) feat: add harbor-credential-provider extension
* [`e25da7f`](https://github.com/siderolabs/extensions/commit/e25da7fd6fc7a68fb4fb30355c4c6598278796bb) chore: update tools, pkgs, extensions
* [`0b765a1`](https://github.com/siderolabs/extensions/commit/0b765a11c529cd862db56716a3eb4a23d3e6ac64) fix: drop phonet module
* [`126ef5d`](https://github.com/siderolabs/extensions/commit/126ef5d573310af1cf8819a16cf7fadf1e4e950f) fix: nvme-cli install path
* [`0d2ef77`](https://github.com/siderolabs/extensions/commit/0d2ef77373c9a3cc819377c3fd29d2516210ecbc) docs: add a note on rpcbind listening on all interfaces
* [`e67c9ea`](https://github.com/siderolabs/extensions/commit/e67c9ea79d18a8e79f8d776d32e7bd2c4ec5328c) feat: update ZFS & NVIDIA LTS
* [`1b6d4d3`](https://github.com/siderolabs/extensions/commit/1b6d4d3af90cc0ae757c3e7f8f027ebc51c9f978) feat: update intel ucode to 20260512
* [`e045f20`](https://github.com/siderolabs/extensions/commit/e045f20ef51fcc6f55912564128db40748411eb9) chore: small cleanups
* [`93e1668`](https://github.com/siderolabs/extensions/commit/93e166845928e6b74d47bcc02e558b59de2258f4) fix: add missing ldconfig step fabricmanager production
* [`6bcd249`](https://github.com/siderolabs/extensions/commit/6bcd2497c650b76571a2e6fa8ba2bc6c0b2e8db8) fix: nvidia-fabricmanager missing libz dependency
* [`2d752ea`](https://github.com/siderolabs/extensions/commit/2d752ea37bef986c41bc7fbf9231fb2fc2a325db) feat: update Go to 1.26.3
* [`a2632a3`](https://github.com/siderolabs/extensions/commit/a2632a397d3cee6f279649fff0c3d3299c2cedbc) feat: add btrfsprogs (userspace tools) to btrfs extensions
* [`4cc7808`](https://github.com/siderolabs/extensions/commit/4cc7808caf35a3c591a3fae3ae54b4e0fd5e0d79) feat: bump dependencies
* [`d57047e`](https://github.com/siderolabs/extensions/commit/d57047e698831acdcc66de8f4dd0dd95f6047f89) feat: allow bird to start in maintenance mode
* [`f599887`](https://github.com/siderolabs/extensions/commit/f5998878b9fb39d9f242cb7c1dc19f049e3598fb) feat: sync pkgs/tools
* [`2a533b1`](https://github.com/siderolabs/extensions/commit/2a533b16f4a675a6ff35b2e42f6b62304919153b) feat: update DRBD to 9.3.2
* [`582f9a8`](https://github.com/siderolabs/extensions/commit/582f9a89b94efbc2cccd3e740c1528187bd57d63) feat: update NVIDIA drivers
* [`3698471`](https://github.com/siderolabs/extensions/commit/369847173907c1ed6094b09c111061461dd86137) fix: install iptables correctly into tailscale extension
* [`dade5d9`](https://github.com/siderolabs/extensions/commit/dade5d9a4efdad42a3287954afc0e59755d783b1) feat: promote multitpath-tools to extra, bump version
* [`d64b3c1`](https://github.com/siderolabs/extensions/commit/d64b3c1998cb0bb398a3ecf8f6d96c16efcc539f) release(v1.14.0-alpha.0): prepare release
* [`7aabff3`](https://github.com/siderolabs/extensions/commit/7aabff30a3e15ceb6f440d2868b79ba12e8cd448) chore: update tools and pkgs version
* [`74431c0`](https://github.com/siderolabs/extensions/commit/74431c05c96554e5bef81b5ad2c8603aca320ad7) chore: bump metal-agent to 0.1.5
* [`fe0a99c`](https://github.com/siderolabs/extensions/commit/fe0a99c0042c9b5fcd5dba01aacd05a661fabb04) chore: rekres
* [`2f45d7c`](https://github.com/siderolabs/extensions/commit/2f45d7ccb006554421677d49e07086447a5e354c) docs: fix setup key variable name in README
* [`66f49bb`](https://github.com/siderolabs/extensions/commit/66f49bbb5706b0aa75791b80f1db6c669ecc6f38) chore: sync pkgs & tools
* [`7871fc2`](https://github.com/siderolabs/extensions/commit/7871fc2f462e75ef3b4d0ed743fe012eedb11372) fix: grype scans
* [`07b4337`](https://github.com/siderolabs/extensions/commit/07b43374f68816a3d78c46e4689df8a7d6c79d97) fix: enable for real joydev & uinput extensions
* [`c5ef7eb`](https://github.com/siderolabs/extensions/commit/c5ef7eb00e02973375441fe8709564b10af7e7e2) feat: add uhid and joydev extensions
* [`3670607`](https://github.com/siderolabs/extensions/commit/36706070f7a95e55f3e94a6e909fc393bed35173) feat: update pkgs to pull in Linux firmware 20260410
* [`26dae82`](https://github.com/siderolabs/extensions/commit/26dae82e3846bf6b93fed0ae29ae88f4fdfc0a44) feat(ci): add extensions duplicate finder
* [`a9a1e7d`](https://github.com/siderolabs/extensions/commit/a9a1e7dd9e8c759b365cf8fa0c8bc65be10174f8) chore: update dependencies
* [`f525338`](https://github.com/siderolabs/extensions/commit/f52533829cfb52ec560e957ab5d5e03e25bc1ad1) chore: rekres
* [`fdd0258`](https://github.com/siderolabs/extensions/commit/fdd02585f835159c1266f1b141f67423e3450d2a) feat: nvidia extension rework
* [`5a0db53`](https://github.com/siderolabs/extensions/commit/5a0db5378c1f396448c1e339a8fd19e6c0326a8e) feat: allow more nvidia and nvme files from extensions
* [`77208fd`](https://github.com/siderolabs/extensions/commit/77208fd162d3bd429f0245c9529ce0db4ddee91b) feat: allow glibc ld files in etc
* [`ddd4720`](https://github.com/siderolabs/extensions/commit/ddd47209fb6a55616b7c81df2547c948a5f727f9) feat: reenable netbird
* [`62d2176`](https://github.com/siderolabs/extensions/commit/62d2176758a959c63649612efb896876a623665d) fix: netbird config to a persistent location
* [`5aeaf4e`](https://github.com/siderolabs/extensions/commit/5aeaf4e774be4b35feb8c522bfce01014e503591) fix: export zpools on zfs shutdown
* [`b28a70d`](https://github.com/siderolabs/extensions/commit/b28a70da13f61b8c90be579d359a418d15beb95d) fix: disable NVIDIA GPU check while building the driver
* [`faa5ccd`](https://github.com/siderolabs/extensions/commit/faa5ccd7eba9a203944912f120ee4af07e287f6a) feat: update musl to 1.2.6
* [`a6b6bb9`](https://github.com/siderolabs/extensions/commit/a6b6bb91551623d266877df4dda5600c759e74a7) feat: update NVIDIA production to 595.58.03
</p>
</details>

### Changes since v1.14.0-beta.0
<details><summary>2 commits</summary>
<p>

* [`dd4b1ac`](https://github.com/siderolabs/extensions/commit/dd4b1ace0bb53c90a7f38c394510e0d39a73b544) feat: sync pkgs with talos
* [`a0f96c5`](https://github.com/siderolabs/extensions/commit/a0f96c50ff02a44ea19200cc3da678c7bc19aa34) feat: sync pkgs/tools
</p>
</details>

### Changes from siderolabs/pkgs
<details><summary>119 commits</summary>
<p>

* [`aa8d7d6`](https://github.com/siderolabs/pkgs/commit/aa8d7d671e103a5393654bb1fd0ef4e4b7ca43b7) feat: bump kernel to 6.18.41
* [`b253464`](https://github.com/siderolabs/pkgs/commit/b253464ac13afa3c67221cd3a6b0883f4a59565a) feat: enable PCF8523 RTC support for arm64
* [`0383b09`](https://github.com/siderolabs/pkgs/commit/0383b0949de84379eb525382fa2c647c31065607) feat: bump kernel to 6.18.40
* [`37184f0`](https://github.com/siderolabs/pkgs/commit/37184f0b0af0cee59305a9607594c23c3a6fead1) feat: enable CONFIG_NFT_SOCKET in the kernel
* [`f78e3dc`](https://github.com/siderolabs/pkgs/commit/f78e3dc66a2085187c2b7763443619793ca37083) feat: update cryptsetup to 2.8.7
* [`8c5831c`](https://github.com/siderolabs/pkgs/commit/8c5831c6d375c3d364bc737eba42dccbd6ce6cd2) feat: update dependencies
* [`0de2a61`](https://github.com/siderolabs/pkgs/commit/0de2a615b37de7e9139cbd49c76b4b57c5da8ecc) feat: update Linux to 6.18.39
* [`c652074`](https://github.com/siderolabs/pkgs/commit/c6520749fb13d2afcaaea6e6b4b37eba9bfa97ce) feat: enable UFSHC and some other options
* [`c4b550c`](https://github.com/siderolabs/pkgs/commit/c4b550c6e33e814874d13903af9b89675ced9ed8) feat: bump dependencies
* [`de07964`](https://github.com/siderolabs/pkgs/commit/de0796462af2effbbf63281a029af216a4bb199d) feat: enable CONFIG_IOMMUFD and CONFIG_VFIO_DEVICE_CDEV
* [`6a9c40c`](https://github.com/siderolabs/pkgs/commit/6a9c40c85c264e0a9394793544ed5af182cddab7) chore: bump tools 2026-07-14
* [`61e3ed9`](https://github.com/siderolabs/pkgs/commit/61e3ed9875a921b4bd073f00fd016329d182b459) chore: bump bldr to v0.6.1
* [`981029e`](https://github.com/siderolabs/pkgs/commit/981029e1c6310e13a886c5094571e2ea3bcfc1cc) chore: bump nvidia to 580.167.08
* [`ff9a355`](https://github.com/siderolabs/pkgs/commit/ff9a3553c755e9d6ce07b60b750f5e425acc99ff) chore: bump deps (minor)
* [`0b2474e`](https://github.com/siderolabs/pkgs/commit/0b2474e2d9a90d0091d733a884c8ca51353dba6b) chore: bump deps (patch)
* [`94a16ef`](https://github.com/siderolabs/pkgs/commit/94a16efc7a04c291ca79e9a01c04d032d5f622ac) chore: bump toolchain
* [`6dcf355`](https://github.com/siderolabs/pkgs/commit/6dcf35514d92d09747007d9038799ae94a50a4bf) feat: enable devmapper plugin in containerd build
* [`03534a5`](https://github.com/siderolabs/pkgs/commit/03534a5182c898bc14b7ff08ff884ef55db3e246) fix: enable CONFIG_IFB as a module
* [`a264237`](https://github.com/siderolabs/pkgs/commit/a2642379f444fa37f50fd125f0c9771a2d2915fb) feat: update DRBD to 9.3.3
* [`3f09c0c`](https://github.com/siderolabs/pkgs/commit/3f09c0c8d9d5522d0f78a86df98971ae7913afea) chore: update toolchain and tools
* [`6c08c46`](https://github.com/siderolabs/pkgs/commit/6c08c469d7124a49160de1a19ca48afa03ed76ff) feat: bump kernel to 6.18.38
* [`7c4fe92`](https://github.com/siderolabs/pkgs/commit/7c4fe92d0d4ae575031cb5757cc89b8b101ba0b3) feat: build runs with libpathrs (only amd64)
* [`8922b6d`](https://github.com/siderolabs/pkgs/commit/8922b6d46e84025c4d3e93bb5e568632b9682d7d) fix: correct finalize destination path
* [`ae0d701`](https://github.com/siderolabs/pkgs/commit/ae0d701b5389244e7230ebc982d777418da643ad) fix: use non-conflicting name for mdadm
* [`5186a65`](https://github.com/siderolabs/pkgs/commit/5186a654815e10f9ebb57dc29305e094fb4b1d8b) feat: add mdadm package for software RAID
* [`e09f9fb`](https://github.com/siderolabs/pkgs/commit/e09f9fb84419401f98550feba0477334cfa6df0a) feat: bump kernel 6.18.37
* [`8d23631`](https://github.com/siderolabs/pkgs/commit/8d23631f1ad2ee444363f8f4f17d4b5691d81dd8) feat: update Linux firmware to 20260622
* [`0343557`](https://github.com/siderolabs/pkgs/commit/03435572bf736a184f32fcdc12aa405b44ba34c1) feat: update runc to 1.5.0
* [`55d3676`](https://github.com/siderolabs/pkgs/commit/55d3676937edd05bc4a470cc83f61dd59db6978c) feat: bump dependencies
* [`ea48e8b`](https://github.com/siderolabs/pkgs/commit/ea48e8b66153a7909eef240bec10949783b6ac87) fix: patch Linux kernel for tunnel metadata buffer overflow
* [`ff80d88`](https://github.com/siderolabs/pkgs/commit/ff80d88660cde1e201ca9bd039e058bbf87f9a4f) feat: add support for AMD XGBE driver
* [`9f8ab22`](https://github.com/siderolabs/pkgs/commit/9f8ab22a224f16d30adba8a0b4c980866866abd0) feat: enable NF_TABLES_ARP option
* [`bedfbeb`](https://github.com/siderolabs/pkgs/commit/bedfbeb545665f6fe8678aa0729dae49f9c1815e) feat: update Linux to 6.18.36
* [`a9f2bb3`](https://github.com/siderolabs/pkgs/commit/a9f2bb37ad8c8958276e3da8bffa366001042227) chore: bump containerd to 2.3.2
* [`73e76f8`](https://github.com/siderolabs/pkgs/commit/73e76f8ec71d93a963d80710706b2138de2c6d74) chore: upgrade runc to 1.5.0-rc.3
* [`28db1ca`](https://github.com/siderolabs/pkgs/commit/28db1ca7b99651482597c0a69445be47f61bca38) chore: update nvidia driver lts to 580.167.08
* [`5df1a44`](https://github.com/siderolabs/pkgs/commit/5df1a442eb041df2ae4e484798d5c28e518f8b36) chore: update zfs to 2.4.3
* [`cd77c4f`](https://github.com/siderolabs/pkgs/commit/cd77c4f0dfd611a67afd2656fde11c5bf197a004) chore: update dependencies 2026-06-16
* [`0f27ecc`](https://github.com/siderolabs/pkgs/commit/0f27ecc3f22c2c526037be262a2678a539e29708) feat: bump runc
* [`d213ff5`](https://github.com/siderolabs/pkgs/commit/d213ff5e7d88436fd4082fb4defdf4c17c23a8ac) feat: bump OpenSSL to 3.6.3
* [`cb713ae`](https://github.com/siderolabs/pkgs/commit/cb713ae48611f7c8ae31a08232cda482f2d6bfc1) feat: bump kernel to 6.18.35
* [`09cb04e`](https://github.com/siderolabs/pkgs/commit/09cb04e048191a92de49261be6291595eda0ffda) fix: avoid page_table_check BUG on time namespace VVAR page
* [`bfb88f6`](https://github.com/siderolabs/pkgs/commit/bfb88f6eac299390bee7a112f01803b1d27fe7e5) feat: add nvidia-fs kernel module
* [`f2850d1`](https://github.com/siderolabs/pkgs/commit/f2850d169be4a440103ac30a8cd82be6ee05110b) feat: enable USB hiddev for apcupsd support
* [`55aa64f`](https://github.com/siderolabs/pkgs/commit/55aa64fa75a804ece0d356d913382b03e198af5e) feat: bump go to 1.26.4
* [`f27dbe1`](https://github.com/siderolabs/pkgs/commit/f27dbe1f053adf9eb1def340fe5fd801f514daa9) feat: bump kernel to 6.18.34
* [`aa9fe00`](https://github.com/siderolabs/pkgs/commit/aa9fe0089646c4917c5968e7b99d2609fd7e7fc3) feat: add DVB USB Modules
* [`0870a4b`](https://github.com/siderolabs/pkgs/commit/0870a4b6b1d9a01bbdf8ed4586465d1caf013a20) feat: bump dependencies
* [`f9134e5`](https://github.com/siderolabs/pkgs/commit/f9134e53a1cb2eb9555753e7206c7cb80178dd7c) fix: enable CONFIG_BCM2712_MIP as built-in in arm64 kernel config
* [`285c6ae`](https://github.com/siderolabs/pkgs/commit/285c6ae7cca6a6f2f3d44f0c7362f0991b4ba9b5) fix: set usermode static helper to machine
* [`bd2a754`](https://github.com/siderolabs/pkgs/commit/bd2a754171fff6eac35fa9de1bf02eb1df16fac1) feat: pre-generate drbd patches using spatch out of tree
* [`898844e`](https://github.com/siderolabs/pkgs/commit/898844e7da04836dfeda8cc7ca7335bef3ca415a) feat: update Linux to 6.18.33
* [`a8dfbf7`](https://github.com/siderolabs/pkgs/commit/a8dfbf7c0e8c490a4c0cd461ebf251af6654fdd0) fix: disable kernel modprobe path
* [`c542950`](https://github.com/siderolabs/pkgs/commit/c542950c046bfd7d90a34c708a00d955db8c2c9a) fix: pull in tools with zstd sbom
* [`c0ec8f3`](https://github.com/siderolabs/pkgs/commit/c0ec8f389155de453b92a6184bea2dccc831573a) feat: enable PPP and INFINIBAND_BNXT_RE
* [`c62c4e1`](https://github.com/siderolabs/pkgs/commit/c62c4e1fb164b02ad941721c6dd50c9706e1156e) feat: update containerd to 2.3.1
* [`270f9f8`](https://github.com/siderolabs/pkgs/commit/270f9f821d1f7d18b4cc229f4c8e0e7f759bd96b) chore: update deps
* [`4f7feb4`](https://github.com/siderolabs/pkgs/commit/4f7feb4103eab8ab0d6eeb04e34a9dc3cf07067c) feat: enable more options for CRI-U checkpoint/restore
* [`87994f7`](https://github.com/siderolabs/pkgs/commit/87994f7fce1012efe898688d7dcc9a80c3637b1b) feat: move autoloadable stuff as modules
* [`80c27f3`](https://github.com/siderolabs/pkgs/commit/80c27f3295b832e44f897681a0eb0218adfe88cb) fix: drop legacy network protocols
* [`fbb7360`](https://github.com/siderolabs/pkgs/commit/fbb73601696a73ed0de65ef95a1c182f65d7afc9) feat: drop legacy iptables/ebtables support
* [`eac5f86`](https://github.com/siderolabs/pkgs/commit/eac5f865f69f8fbedbf5ade03adb17d2c4200c89) feat: bump kernel 6.18.32
* [`d616f6c`](https://github.com/siderolabs/pkgs/commit/d616f6cc9260e3b167e98c66e13f7f39f2fb64c8) feat: update Linux to 6.18.31
* [`02bcfce`](https://github.com/siderolabs/pkgs/commit/02bcfced0848d0d4c066aed993171f40415e1d72) fix: macb silent TX stall on BCM2712/RP1 (v2 patches from netdev)
* [`12ca698`](https://github.com/siderolabs/pkgs/commit/12ca69857d8a71788708753a8da26e8e2ab11983) feat: update ZFS & NVIDIA LTS
* [`9fff943`](https://github.com/siderolabs/pkgs/commit/9fff9435215dc6eb6b96fea566b3aea7f9bda2a7) feat: update Linux to 6.18.30
* [`c5a1685`](https://github.com/siderolabs/pkgs/commit/c5a168538eac21a4b4cfab4cd2c08eb8fdcd05af) feat: move HWMON as modules
* [`b2a45fb`](https://github.com/siderolabs/pkgs/commit/b2a45fb2569aa7cf4b48700d8edf14a4a0728612) feat: move CONFIG_INTEL_IOATDMA as a module
* [`ea8d35f`](https://github.com/siderolabs/pkgs/commit/ea8d35f8a099027960a91dba1a0bbb90415575b9) feat: move ACPI device drivers as modules
* [`501ba58`](https://github.com/siderolabs/pkgs/commit/501ba580184ae4581503628a591e4fc6181e9dd0) feat: move HID quirks as modules
* [`b35312c`](https://github.com/siderolabs/pkgs/commit/b35312c50f460b06d5eaab6c80d2af8fa469de9e) feat: move PS/2 mouse drivers as modules
* [`3a5d9d7`](https://github.com/siderolabs/pkgs/commit/3a5d9d79db30c7659e90b1a35616ec677b766e65) feat: move IPMI driver to be a module
* [`792a69a`](https://github.com/siderolabs/pkgs/commit/792a69a0fbc3f86ea64340eb511e139e2db793a0) feat: disable AGP drivers
* [`99990b4`](https://github.com/siderolabs/pkgs/commit/99990b4b572dcdde7aac145f7a761dce04829eae) feat: move Hyper-V drivers as modules
* [`fb697d6`](https://github.com/siderolabs/pkgs/commit/fb697d66ae2cf7d7c4be8b2d85c3ef5fa90267e4) feat: move Xen frontend drivers as modules
* [`1df1713`](https://github.com/siderolabs/pkgs/commit/1df171313352ca866e8a8c43ee19974897c46630) feat: move ATA / MMC controllers as modules
* [`f7f9341`](https://github.com/siderolabs/pkgs/commit/f7f93412d618d0790e23d58b7ba2d9fd982f320b) feat: move USB class drivers as modules
* [`ba873e9`](https://github.com/siderolabs/pkgs/commit/ba873e9c4716d4e55199f5903b02bf407fdb52aa) feat: move USB host controllers as modules
* [`8f25baa`](https://github.com/siderolabs/pkgs/commit/8f25baadeed5447c2246f4cd1253f39837903c79) feat: move virtio bus stuff as modules
* [`d0c5480`](https://github.com/siderolabs/pkgs/commit/d0c548047d258834d43c64159edb3d079cbefea4) feat: bump kernel to 6.18.29
* [`dfb09f0`](https://github.com/siderolabs/pkgs/commit/dfb09f02d0b87fb2361331733380e64653396e24) feat: bump kernel 6.18.28
* [`c97bc24`](https://github.com/siderolabs/pkgs/commit/c97bc24ea16ab8a66b9ea0478a41b1e421cadfd1) feat: update Go to 1.26.3
* [`dfe8926`](https://github.com/siderolabs/pkgs/commit/dfe8926a029f6360b27afbd0bb0367358b847210) feat: add btrfsprogs
* [`06ff9dc`](https://github.com/siderolabs/pkgs/commit/06ff9dcde8e75e7ccbc7f4b705d4ec220fed0e2d) feat: update Linux to 6.18.27
* [`2265fc9`](https://github.com/siderolabs/pkgs/commit/2265fc968f5dcf30fabe7270930f8b6dece744e3) feat(kernel): backport two PCI bridge realloc fixes from v6.19
* [`5a21d99`](https://github.com/siderolabs/pkgs/commit/5a21d99a6d47a27f3b0a250a76a830e929a608de) feat: bump dependencies
* [`cb3f406`](https://github.com/siderolabs/pkgs/commit/cb3f4069708650a9e4add8f5203d29fbb30c7ca7) feat: update containerd to 2.3.0
* [`e192574`](https://github.com/siderolabs/pkgs/commit/e192574207d1093e9a43a723309b30d028c31b8c) feat: update Linux to 6.18.26
* [`e5e6cb8`](https://github.com/siderolabs/pkgs/commit/e5e6cb816acb97ddca2b1f0ed64897eac0a3eb07) feat: update DRBD to 9.3.2
* [`77538b1`](https://github.com/siderolabs/pkgs/commit/77538b1543a3c2c6ffadd587c47930b96c3b8517) feat: update NVIDIA drivers
* [`adeaafc`](https://github.com/siderolabs/pkgs/commit/adeaafc45f6a87259b51d452a44d279a1d48b0da) feat: preserve System.map on kernel builds
* [`c77f985`](https://github.com/siderolabs/pkgs/commit/c77f9851d2c9e4ac90639d392eeaf27d8319fb0b) fix: disable legacy framebuffer drivers
* [`8f3ef77`](https://github.com/siderolabs/pkgs/commit/8f3ef7751868f62e153f5a679702b3f2c4634c30) fix: enable safesetid LSM
* [`f82d3af`](https://github.com/siderolabs/pkgs/commit/f82d3afec43ef086b1b06b163b94d119e88fc3a3) fix: disable CONFIG_DEVPORT
* [`b189a96`](https://github.com/siderolabs/pkgs/commit/b189a96319de60a6d3cd2261ee7d7c3dad6f3657) fix: disable crypto user API
* [`9a718f6`](https://github.com/siderolabs/pkgs/commit/9a718f6a64aaeb260a9e5182c93817676beff270) docs: list net macb silent TX stall fixes in kernel/build/patches/README.md
* [`ca3599f`](https://github.com/siderolabs/pkgs/commit/ca3599f4b801dfe0218ae0486bbcc0e26761b103) fix: macb silent TX stall on BCM2712/RP1 (RFC patches from netdev)
* [`6a53a93`](https://github.com/siderolabs/pkgs/commit/6a53a933d1b9bf3c3e3d9fae8d7bc3e9021d418e) feat: bump kernel to 6.18.25
* [`f567bce`](https://github.com/siderolabs/pkgs/commit/f567bced2b6b5517cf70a5e925995e2dcdcd8444) feat: disable more stuff in Kconfig
* [`ffd9790`](https://github.com/siderolabs/pkgs/commit/ffd97909dd732c3ba8520ea4354ab2ecf07e8ba9) feat: bump kernel to 6.18.24
* [`b7c709a`](https://github.com/siderolabs/pkgs/commit/b7c709add255e09b3b1101abad06b4f3b17952cd) feat: bump deps
* [`e5e5b3c`](https://github.com/siderolabs/pkgs/commit/e5e5b3c0e65911069be6a62326fea677baac7245) feat: update Linux to 6.18.23
* [`1a4cd20`](https://github.com/siderolabs/pkgs/commit/1a4cd203fddcb04610bcf933c1f9058d94744863) fix: renovate config
* [`d0ed6ed`](https://github.com/siderolabs/pkgs/commit/d0ed6ed134c4aca27b4c8ef9dfc87476905487d4) feat: update dependencies
* [`6ea49c7`](https://github.com/siderolabs/pkgs/commit/6ea49c7264baf6948e8b793f0b8c1306f71efe5a) fix: support disabling module signature verification
* [`6520ec4`](https://github.com/siderolabs/pkgs/commit/6520ec481c215cbfcd44996e07cdb87057f12c71) feat: update containerd to 2.2.3
* [`37ce992`](https://github.com/siderolabs/pkgs/commit/37ce992e6a7d576fce9432fcf30fb7a656056d89) feat: enable CONFIG_UHID and CONFIG_INPUT_JOYDEV as modules
* [`cddd934`](https://github.com/siderolabs/pkgs/commit/cddd934ff6704bce64fe5861518d40801d6574f4) feat: update backportable dependencies
* [`32e4077`](https://github.com/siderolabs/pkgs/commit/32e4077a095576ac5b0f32fb08fd7601ccf4f30f) feat: update OpenSSL
* [`2d241e7`](https://github.com/siderolabs/pkgs/commit/2d241e7ec587a16fcf16aac8ad2ed47dfa38253b) feat: update Go to 1.26.2 and small deps updates
* [`7f540ce`](https://github.com/siderolabs/pkgs/commit/7f540ce7f367484cd44eb1d5ce25b59cf1cd1dce) feat: disable dynamic SCS
* [`3bef043`](https://github.com/siderolabs/pkgs/commit/3bef04361931a686d163a0c3cc76165f1059b838) feat: update runc to 1.4.2
* [`c6e6f10`](https://github.com/siderolabs/pkgs/commit/c6e6f1004e9f2947e0aea42a0baee197e745576f) feat: update Linux to 6.18.21
* [`a9e8afa`](https://github.com/siderolabs/pkgs/commit/a9e8afa610b325c5cbc6470bc62be92849dc5b88) fix: libarchive install prefix
* [`e4d0113`](https://github.com/siderolabs/pkgs/commit/e4d0113483e8c1920efc74037a10a82757493560) feat: update for musl 1.2.6
* [`9142603`](https://github.com/siderolabs/pkgs/commit/9142603113d8668de274b2cb207c69ae0a630e1c) feat: update NVIDIA production to 595.58.03
* [`22fa669`](https://github.com/siderolabs/pkgs/commit/22fa66967bf36b727a004495f0457049313be1f5) feat: update Linux to 6.18.19
* [`03680ae`](https://github.com/siderolabs/pkgs/commit/03680ae6e2e00501115415733a09891a5fd2fc35) feat: update containerd patch verifier role
* [`bdc239e`](https://github.com/siderolabs/pkgs/commit/bdc239e6a293bad5ba274874ceaf5f3d98a62284) feat: enable CHECKPOINT_RESTORE option
</p>
</details>

### Changes from siderolabs/tools
<details><summary>27 commits</summary>
<p>

* [`08071b1`](https://github.com/siderolabs/tools/commit/08071b1368ea5b1033212fe65b220ad4233d95d4) feat: update dependencies
* [`2723c06`](https://github.com/siderolabs/tools/commit/2723c06a8d0d4cb671eb1c6de64e4ae35231f865) chore: bump pkgfile bldr to v0.6.1
* [`d333b32`](https://github.com/siderolabs/tools/commit/d333b325104d5daf6f4f3665d95fb85b32048d63) chore: bump toolchain to latest
* [`c7494c6`](https://github.com/siderolabs/tools/commit/c7494c66a5f608ba79d836dd552404786c352af7) chore: deps 2026-07-13 (major bumps only)
* [`57a0183`](https://github.com/siderolabs/tools/commit/57a01830e10d93abde3bf230bdd78fb7fbc9e88c) chore: deps 2026-07-13 (minor bumps only)
* [`21db13e`](https://github.com/siderolabs/tools/commit/21db13ecfcf165c82f33bd2ac9aaf0018155010d) chore: deps 2026-07-13 (patch only)
* [`7079a8a`](https://github.com/siderolabs/tools/commit/7079a8a03e59765c8414367826d0ffc47838f340) chore: bump toolchain
* [`5326524`](https://github.com/siderolabs/tools/commit/5326524e363691bf6145d66ddb4cb0ce9462a715) feat: build LLVM as cross-compiling
* [`878f1db`](https://github.com/siderolabs/tools/commit/878f1db715a91322d0b199a539ab183d11e8d0cc) feat: bump dependencies
* [`0f1c859`](https://github.com/siderolabs/tools/commit/0f1c859d7e22e8534ad5de6c6ea99ffbb77a1400) chore: make rekres
* [`5c0c9be`](https://github.com/siderolabs/tools/commit/5c0c9be532cadebc2a94346f1c1a1437c3637be3) chore: update dependencies 2026-06-16
* [`b88d99c`](https://github.com/siderolabs/tools/commit/b88d99c4d556f8b715502bdac873e627a863e9ec) feat: bump OpenSSL to 3.6.3
* [`42c59b9`](https://github.com/siderolabs/tools/commit/42c59b990ed6e95fa3dda7347b7fa5684c37fbb3) feat: bump toolchain to bring in Go 1.26.4
* [`206a4c0`](https://github.com/siderolabs/tools/commit/206a4c0ea091efa8939247069cfeee712da7c077) feat: update dependencies, rework LLVM build
* [`f9f37df`](https://github.com/siderolabs/tools/commit/f9f37df3c44979542901d88690ce93108ef6a037) fix: add proper name for zlib-ng sbom
* [`aa45c41`](https://github.com/siderolabs/tools/commit/aa45c41b733c450b21d7503a978c8b8044ebc2fa) fix: add SBOM for zstd library
* [`808f34f`](https://github.com/siderolabs/tools/commit/808f34f620e698863c509595a60ecf192310bfb1) feat: update Go to 1.26.3
* [`5dfe83d`](https://github.com/siderolabs/tools/commit/5dfe83d244c4c4a6cc104b4f45cd4f76ae2873d8) feat: drop fakeroot and policycoreutils
* [`618fd20`](https://github.com/siderolabs/tools/commit/618fd2061fe885a54014cbe1222cbd3c95471807) feat: add Python wheel package
* [`df3c1b7`](https://github.com/siderolabs/tools/commit/df3c1b7bde417e33e67f4fb43494ff1ecd0b3399) feat: bump dependencies
* [`44ad18c`](https://github.com/siderolabs/tools/commit/44ad18c5a553eb2f728f369a8c56e3c257730da2) feat: bump deps
* [`f3d0dd9`](https://github.com/siderolabs/tools/commit/f3d0dd9ca5c9006ca14890af1ab8a58248ae28d8) fix: renovate configs
* [`4ac4449`](https://github.com/siderolabs/tools/commit/4ac444995923055b5c410dc957579f4b0b308394) feat: update dependencies
* [`027744f`](https://github.com/siderolabs/tools/commit/027744f476f38f0fda9b1fd0ae7fb3aed0ab4ad1) feat: bump OpenSSL to 3.6.2
* [`7067f1f`](https://github.com/siderolabs/tools/commit/7067f1f966cff98c83cf2a4ecfaf06021397d954) feat: update util-linux to 2.41.4
* [`6cb3e56`](https://github.com/siderolabs/tools/commit/6cb3e561ff60abc78cefd570189651c8afdc7121) feat: update Go to 1.26.2
* [`9186c5f`](https://github.com/siderolabs/tools/commit/9186c5ffff2bffa4b92d7377d254faedceba6036) feat: update musl to 1.2.6
</p>
</details>

### Dependency Changes

* **github.com/siderolabs/pkgs**   v1.13.0 -> v1.14.0-alpha.0-117-gaa8d7d6
* **github.com/siderolabs/tools**  v1.13.0 -> v1.14.0-alpha.0-26-g08071b1

Previous release can be found at [v1.13.0](https://github.com/siderolabs/extensions/releases/tag/v1.13.0)

## [Talos System Extensions 1.14.0-beta.0](https://github.com/siderolabs/extensions/releases/tag/v1.14.0-beta.0) (2026-07-23)

Welcome to the v1.14.0-beta.0 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://docs.siderolabs.com/talos/v1.14/build-and-extend-talos/custom-images-and-development/system-extensions) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Kata Containers

Kata Containers now has support for the `kata-qemu` runtime handler which uses QEMU instead of Cloud Hypervisor for virtualization.

The new extension `kata-container-snp` provides additional support for AMD SEV-SNP confidential VMs.


### Component Updates

ctr: 2.3.3
cloudflared: 2026.7.2
px-fuse: 8b52ef67d261369cbc93f132db299e5dcf64ad7c-VERSION
util-linux: 2.42.2
tenstorrent: 2.10.0
NVIDIA LTS: 580.173.02
NVIDIA Production: 595.71.05
NVIDIA Container Toolkit: 1.19.1
DRBD: 9.3.3
Amazon ENA: 2.17.0
xdma-driver: 8721136
crun: 1.28
gvisor: 20260714.0
kata-containers: 3.32.0
spin: 0.25.1
netbird: 0.74.7
newt: 1.15.0
mdadm: 4.6
qemu-guest-agent: 11.0.2
ZFS: 2.4.3
linux-firmware: 20260622
intel-ucode: 20260512
cloud-provider-aws: v1.36.1
lldpd: 1.0.22
tailscale: 1.98.9
zerotier: 1.16.2
soci-snapshotter: v0.14.1
wasmedge: 0.6.1


### Contributors

* Andrey Smirnov
* Noel Georgi
* Maja Bojarska
* Mateusz Urbanek
* Lukasz Raczylo
* Ansgar Dahlen
* Edward Sammut Alessi
* Rokoucha
* Albert
* Bernard Gütermann
* Calin
* Calin Stefan
* Daniil Kivenko
* Dario Emerson
* Devin Buhl
* Galen Abell
* OrbisAI Security
* Ryan VanGundy
* Utku Ozdemir
* Vassil Iordanov
* YANG JOO WOONG
* appkins
* imusmanmalik
* sam

### Changes
<details><summary>68 commits</summary>
<p>

* [`62b6bdd`](https://github.com/siderolabs/extensions/commit/62b6bdd081588ec839e1fd3ca96f099713a99ff8) chore: sync pkgs with Talos main
* [`99ddb4f`](https://github.com/siderolabs/extensions/commit/99ddb4f4acfccca89eb92db173959480467672ca) feat: add kata-containers-snp extension
* [`c8d5b9d`](https://github.com/siderolabs/extensions/commit/c8d5b9d2daed126838d07853f599912fed92e098) feat: update backportable dependencies
* [`85e5dca`](https://github.com/siderolabs/extensions/commit/85e5dca2f14639c9ededcdb81ff6a7c5f22297d7) feat(kata-containers): add QEMU hypervisor handler
* [`e6871ac`](https://github.com/siderolabs/extensions/commit/e6871acc23efc690b0d1884153237266d829ab6d) feat: pull in new pkgs/tools
* [`6e17607`](https://github.com/siderolabs/extensions/commit/6e17607de3c9069e90624220103b1b8b6c806aa5) chore: bump metal-agent version to v0.1.6
* [`16f9f3d`](https://github.com/siderolabs/extensions/commit/16f9f3dc82309f6c25ea99d895910d2f479fee26) feat: update dependencies
* [`fd0eddd`](https://github.com/siderolabs/extensions/commit/fd0eddd659d3ea46213c088d040f6e4ef9de4a9f) chore: bump tools, pkgs, and components
* [`1959ffb`](https://github.com/siderolabs/extensions/commit/1959ffbf05deb349517da8b2b88abcd943f952b4) feat: update DRBD to 9.3.3
* [`5817a73`](https://github.com/siderolabs/extensions/commit/5817a7323b301c39993338e1373e06cc47bf5cdc) feat: add hyperv-guest-agent extension
* [`0a3a577`](https://github.com/siderolabs/extensions/commit/0a3a5774bd7e31f3983b9e0703b5a9ce75f609f6) docs: document how to build a single extensions and a catalog (#1127)
* [`f1889ed`](https://github.com/siderolabs/extensions/commit/f1889ed12fcf12e41026c0c71d15e6347698c504) chore: make mdadm package no-op
* [`685e166`](https://github.com/siderolabs/extensions/commit/685e166a3d4ab632d7e48d6276315445a78722f7) feat: update Linux firmware to 20260622
* [`824211c`](https://github.com/siderolabs/extensions/commit/824211c4b7d4c7642042b60a5e6f17499bec9330) feat: update dependencies
* [`ed27dab`](https://github.com/siderolabs/extensions/commit/ed27dabf9ce7b534c367b3c2df131683fe33cc61) feat: sync pkgs and tools
* [`31ac838`](https://github.com/siderolabs/extensions/commit/31ac83869bac358fa2129ac100086fa4e81c09a9) release(v1.14.0-alpha.2): prepare release
* [`9882a33`](https://github.com/siderolabs/extensions/commit/9882a33d2a2f65a64fad42c6cc36295599841fb0) chore: sync pkgs/tools
* [`aea2cef`](https://github.com/siderolabs/extensions/commit/aea2cef59506f9e0415cc9c7ec6022550d00f325) chore: bump containerd to 2.3.2
* [`5bf06ba`](https://github.com/siderolabs/extensions/commit/5bf06ba617777595e1c9721324915188521db7fe) chore: update pkgs (2026-06-18)
* [`f5c6faa`](https://github.com/siderolabs/extensions/commit/f5c6faa11e8f3eece05d7e0e7a550e4f5863f4b9) chore: update zfs and nvidia
* [`9d97e46`](https://github.com/siderolabs/extensions/commit/9d97e46f8dcda5ba1616203ef24fe7e728a4134e) chore: update deps 2026-06-16
* [`1b7063c`](https://github.com/siderolabs/extensions/commit/1b7063cb7c4bef2402fe0f02374b34ab19c2f34c) fix: bound zpool export at shutdown with a configurable timeout
* [`87d1abc`](https://github.com/siderolabs/extensions/commit/87d1abcbeff512d0e9b2e01f6b160bb18d24af57) chore: run rekres and bump deps
* [`55c738c`](https://github.com/siderolabs/extensions/commit/55c738c08706202309b46886a9df9c65a294e1b9) feat: bump dependencies
* [`7266883`](https://github.com/siderolabs/extensions/commit/72668836b9579525770b5a8f808c2beedebfbfd7) feat: update pkgs and tools
* [`599a483`](https://github.com/siderolabs/extensions/commit/599a4831bbd13baa304ec56ea578822ee0d93b11) release(v1.14.0-alpha.1): prepare release
* [`f7d9773`](https://github.com/siderolabs/extensions/commit/f7d9773559035718f3f51d9d6ab6bc7d12f09f52) chore: sync pkgs/tools to match Talos main
* [`8ee3fc5`](https://github.com/siderolabs/extensions/commit/8ee3fc5533a166ce00748051e5c63050266e3d39) feat: add harbor-credential-provider extension
* [`e25da7f`](https://github.com/siderolabs/extensions/commit/e25da7fd6fc7a68fb4fb30355c4c6598278796bb) chore: update tools, pkgs, extensions
* [`0b765a1`](https://github.com/siderolabs/extensions/commit/0b765a11c529cd862db56716a3eb4a23d3e6ac64) fix: drop phonet module
* [`126ef5d`](https://github.com/siderolabs/extensions/commit/126ef5d573310af1cf8819a16cf7fadf1e4e950f) fix: nvme-cli install path
* [`0d2ef77`](https://github.com/siderolabs/extensions/commit/0d2ef77373c9a3cc819377c3fd29d2516210ecbc) docs: add a note on rpcbind listening on all interfaces
* [`e67c9ea`](https://github.com/siderolabs/extensions/commit/e67c9ea79d18a8e79f8d776d32e7bd2c4ec5328c) feat: update ZFS & NVIDIA LTS
* [`1b6d4d3`](https://github.com/siderolabs/extensions/commit/1b6d4d3af90cc0ae757c3e7f8f027ebc51c9f978) feat: update intel ucode to 20260512
* [`e045f20`](https://github.com/siderolabs/extensions/commit/e045f20ef51fcc6f55912564128db40748411eb9) chore: small cleanups
* [`93e1668`](https://github.com/siderolabs/extensions/commit/93e166845928e6b74d47bcc02e558b59de2258f4) fix: add missing ldconfig step fabricmanager production
* [`6bcd249`](https://github.com/siderolabs/extensions/commit/6bcd2497c650b76571a2e6fa8ba2bc6c0b2e8db8) fix: nvidia-fabricmanager missing libz dependency
* [`2d752ea`](https://github.com/siderolabs/extensions/commit/2d752ea37bef986c41bc7fbf9231fb2fc2a325db) feat: update Go to 1.26.3
* [`a2632a3`](https://github.com/siderolabs/extensions/commit/a2632a397d3cee6f279649fff0c3d3299c2cedbc) feat: add btrfsprogs (userspace tools) to btrfs extensions
* [`4cc7808`](https://github.com/siderolabs/extensions/commit/4cc7808caf35a3c591a3fae3ae54b4e0fd5e0d79) feat: bump dependencies
* [`d57047e`](https://github.com/siderolabs/extensions/commit/d57047e698831acdcc66de8f4dd0dd95f6047f89) feat: allow bird to start in maintenance mode
* [`f599887`](https://github.com/siderolabs/extensions/commit/f5998878b9fb39d9f242cb7c1dc19f049e3598fb) feat: sync pkgs/tools
* [`2a533b1`](https://github.com/siderolabs/extensions/commit/2a533b16f4a675a6ff35b2e42f6b62304919153b) feat: update DRBD to 9.3.2
* [`582f9a8`](https://github.com/siderolabs/extensions/commit/582f9a89b94efbc2cccd3e740c1528187bd57d63) feat: update NVIDIA drivers
* [`3698471`](https://github.com/siderolabs/extensions/commit/369847173907c1ed6094b09c111061461dd86137) fix: install iptables correctly into tailscale extension
* [`dade5d9`](https://github.com/siderolabs/extensions/commit/dade5d9a4efdad42a3287954afc0e59755d783b1) feat: promote multitpath-tools to extra, bump version
* [`d64b3c1`](https://github.com/siderolabs/extensions/commit/d64b3c1998cb0bb398a3ecf8f6d96c16efcc539f) release(v1.14.0-alpha.0): prepare release
* [`7aabff3`](https://github.com/siderolabs/extensions/commit/7aabff30a3e15ceb6f440d2868b79ba12e8cd448) chore: update tools and pkgs version
* [`74431c0`](https://github.com/siderolabs/extensions/commit/74431c05c96554e5bef81b5ad2c8603aca320ad7) chore: bump metal-agent to 0.1.5
* [`fe0a99c`](https://github.com/siderolabs/extensions/commit/fe0a99c0042c9b5fcd5dba01aacd05a661fabb04) chore: rekres
* [`2f45d7c`](https://github.com/siderolabs/extensions/commit/2f45d7ccb006554421677d49e07086447a5e354c) docs: fix setup key variable name in README
* [`66f49bb`](https://github.com/siderolabs/extensions/commit/66f49bbb5706b0aa75791b80f1db6c669ecc6f38) chore: sync pkgs & tools
* [`7871fc2`](https://github.com/siderolabs/extensions/commit/7871fc2f462e75ef3b4d0ed743fe012eedb11372) fix: grype scans
* [`07b4337`](https://github.com/siderolabs/extensions/commit/07b43374f68816a3d78c46e4689df8a7d6c79d97) fix: enable for real joydev & uinput extensions
* [`c5ef7eb`](https://github.com/siderolabs/extensions/commit/c5ef7eb00e02973375441fe8709564b10af7e7e2) feat: add uhid and joydev extensions
* [`3670607`](https://github.com/siderolabs/extensions/commit/36706070f7a95e55f3e94a6e909fc393bed35173) feat: update pkgs to pull in Linux firmware 20260410
* [`26dae82`](https://github.com/siderolabs/extensions/commit/26dae82e3846bf6b93fed0ae29ae88f4fdfc0a44) feat(ci): add extensions duplicate finder
* [`a9a1e7d`](https://github.com/siderolabs/extensions/commit/a9a1e7dd9e8c759b365cf8fa0c8bc65be10174f8) chore: update dependencies
* [`f525338`](https://github.com/siderolabs/extensions/commit/f52533829cfb52ec560e957ab5d5e03e25bc1ad1) chore: rekres
* [`fdd0258`](https://github.com/siderolabs/extensions/commit/fdd02585f835159c1266f1b141f67423e3450d2a) feat: nvidia extension rework
* [`5a0db53`](https://github.com/siderolabs/extensions/commit/5a0db5378c1f396448c1e339a8fd19e6c0326a8e) feat: allow more nvidia and nvme files from extensions
* [`77208fd`](https://github.com/siderolabs/extensions/commit/77208fd162d3bd429f0245c9529ce0db4ddee91b) feat: allow glibc ld files in etc
* [`ddd4720`](https://github.com/siderolabs/extensions/commit/ddd47209fb6a55616b7c81df2547c948a5f727f9) feat: reenable netbird
* [`62d2176`](https://github.com/siderolabs/extensions/commit/62d2176758a959c63649612efb896876a623665d) fix: netbird config to a persistent location
* [`5aeaf4e`](https://github.com/siderolabs/extensions/commit/5aeaf4e774be4b35feb8c522bfce01014e503591) fix: export zpools on zfs shutdown
* [`b28a70d`](https://github.com/siderolabs/extensions/commit/b28a70da13f61b8c90be579d359a418d15beb95d) fix: disable NVIDIA GPU check while building the driver
* [`faa5ccd`](https://github.com/siderolabs/extensions/commit/faa5ccd7eba9a203944912f120ee4af07e287f6a) feat: update musl to 1.2.6
* [`a6b6bb9`](https://github.com/siderolabs/extensions/commit/a6b6bb91551623d266877df4dda5600c759e74a7) feat: update NVIDIA production to 595.58.03
</p>
</details>

### Changes since v1.14.0-alpha.2
<details><summary>15 commits</summary>
<p>

* [`62b6bdd`](https://github.com/siderolabs/extensions/commit/62b6bdd081588ec839e1fd3ca96f099713a99ff8) chore: sync pkgs with Talos main
* [`99ddb4f`](https://github.com/siderolabs/extensions/commit/99ddb4f4acfccca89eb92db173959480467672ca) feat: add kata-containers-snp extension
* [`c8d5b9d`](https://github.com/siderolabs/extensions/commit/c8d5b9d2daed126838d07853f599912fed92e098) feat: update backportable dependencies
* [`85e5dca`](https://github.com/siderolabs/extensions/commit/85e5dca2f14639c9ededcdb81ff6a7c5f22297d7) feat(kata-containers): add QEMU hypervisor handler
* [`e6871ac`](https://github.com/siderolabs/extensions/commit/e6871acc23efc690b0d1884153237266d829ab6d) feat: pull in new pkgs/tools
* [`6e17607`](https://github.com/siderolabs/extensions/commit/6e17607de3c9069e90624220103b1b8b6c806aa5) chore: bump metal-agent version to v0.1.6
* [`16f9f3d`](https://github.com/siderolabs/extensions/commit/16f9f3dc82309f6c25ea99d895910d2f479fee26) feat: update dependencies
* [`fd0eddd`](https://github.com/siderolabs/extensions/commit/fd0eddd659d3ea46213c088d040f6e4ef9de4a9f) chore: bump tools, pkgs, and components
* [`1959ffb`](https://github.com/siderolabs/extensions/commit/1959ffbf05deb349517da8b2b88abcd943f952b4) feat: update DRBD to 9.3.3
* [`5817a73`](https://github.com/siderolabs/extensions/commit/5817a7323b301c39993338e1373e06cc47bf5cdc) feat: add hyperv-guest-agent extension
* [`0a3a577`](https://github.com/siderolabs/extensions/commit/0a3a5774bd7e31f3983b9e0703b5a9ce75f609f6) docs: document how to build a single extensions and a catalog (#1127)
* [`f1889ed`](https://github.com/siderolabs/extensions/commit/f1889ed12fcf12e41026c0c71d15e6347698c504) chore: make mdadm package no-op
* [`685e166`](https://github.com/siderolabs/extensions/commit/685e166a3d4ab632d7e48d6276315445a78722f7) feat: update Linux firmware to 20260622
* [`824211c`](https://github.com/siderolabs/extensions/commit/824211c4b7d4c7642042b60a5e6f17499bec9330) feat: update dependencies
* [`ed27dab`](https://github.com/siderolabs/extensions/commit/ed27dabf9ce7b534c367b3c2df131683fe33cc61) feat: sync pkgs and tools
</p>
</details>

### Changes from siderolabs/pkgs
<details><summary>115 commits</summary>
<p>

* [`f78e3dc`](https://github.com/siderolabs/pkgs/commit/f78e3dc66a2085187c2b7763443619793ca37083) feat: update cryptsetup to 2.8.7
* [`8c5831c`](https://github.com/siderolabs/pkgs/commit/8c5831c6d375c3d364bc737eba42dccbd6ce6cd2) feat: update dependencies
* [`0de2a61`](https://github.com/siderolabs/pkgs/commit/0de2a615b37de7e9139cbd49c76b4b57c5da8ecc) feat: update Linux to 6.18.39
* [`c652074`](https://github.com/siderolabs/pkgs/commit/c6520749fb13d2afcaaea6e6b4b37eba9bfa97ce) feat: enable UFSHC and some other options
* [`c4b550c`](https://github.com/siderolabs/pkgs/commit/c4b550c6e33e814874d13903af9b89675ced9ed8) feat: bump dependencies
* [`de07964`](https://github.com/siderolabs/pkgs/commit/de0796462af2effbbf63281a029af216a4bb199d) feat: enable CONFIG_IOMMUFD and CONFIG_VFIO_DEVICE_CDEV
* [`6a9c40c`](https://github.com/siderolabs/pkgs/commit/6a9c40c85c264e0a9394793544ed5af182cddab7) chore: bump tools 2026-07-14
* [`61e3ed9`](https://github.com/siderolabs/pkgs/commit/61e3ed9875a921b4bd073f00fd016329d182b459) chore: bump bldr to v0.6.1
* [`981029e`](https://github.com/siderolabs/pkgs/commit/981029e1c6310e13a886c5094571e2ea3bcfc1cc) chore: bump nvidia to 580.167.08
* [`ff9a355`](https://github.com/siderolabs/pkgs/commit/ff9a3553c755e9d6ce07b60b750f5e425acc99ff) chore: bump deps (minor)
* [`0b2474e`](https://github.com/siderolabs/pkgs/commit/0b2474e2d9a90d0091d733a884c8ca51353dba6b) chore: bump deps (patch)
* [`94a16ef`](https://github.com/siderolabs/pkgs/commit/94a16efc7a04c291ca79e9a01c04d032d5f622ac) chore: bump toolchain
* [`6dcf355`](https://github.com/siderolabs/pkgs/commit/6dcf35514d92d09747007d9038799ae94a50a4bf) feat: enable devmapper plugin in containerd build
* [`03534a5`](https://github.com/siderolabs/pkgs/commit/03534a5182c898bc14b7ff08ff884ef55db3e246) fix: enable CONFIG_IFB as a module
* [`a264237`](https://github.com/siderolabs/pkgs/commit/a2642379f444fa37f50fd125f0c9771a2d2915fb) feat: update DRBD to 9.3.3
* [`3f09c0c`](https://github.com/siderolabs/pkgs/commit/3f09c0c8d9d5522d0f78a86df98971ae7913afea) chore: update toolchain and tools
* [`6c08c46`](https://github.com/siderolabs/pkgs/commit/6c08c469d7124a49160de1a19ca48afa03ed76ff) feat: bump kernel to 6.18.38
* [`7c4fe92`](https://github.com/siderolabs/pkgs/commit/7c4fe92d0d4ae575031cb5757cc89b8b101ba0b3) feat: build runs with libpathrs (only amd64)
* [`8922b6d`](https://github.com/siderolabs/pkgs/commit/8922b6d46e84025c4d3e93bb5e568632b9682d7d) fix: correct finalize destination path
* [`ae0d701`](https://github.com/siderolabs/pkgs/commit/ae0d701b5389244e7230ebc982d777418da643ad) fix: use non-conflicting name for mdadm
* [`5186a65`](https://github.com/siderolabs/pkgs/commit/5186a654815e10f9ebb57dc29305e094fb4b1d8b) feat: add mdadm package for software RAID
* [`e09f9fb`](https://github.com/siderolabs/pkgs/commit/e09f9fb84419401f98550feba0477334cfa6df0a) feat: bump kernel 6.18.37
* [`8d23631`](https://github.com/siderolabs/pkgs/commit/8d23631f1ad2ee444363f8f4f17d4b5691d81dd8) feat: update Linux firmware to 20260622
* [`0343557`](https://github.com/siderolabs/pkgs/commit/03435572bf736a184f32fcdc12aa405b44ba34c1) feat: update runc to 1.5.0
* [`55d3676`](https://github.com/siderolabs/pkgs/commit/55d3676937edd05bc4a470cc83f61dd59db6978c) feat: bump dependencies
* [`ea48e8b`](https://github.com/siderolabs/pkgs/commit/ea48e8b66153a7909eef240bec10949783b6ac87) fix: patch Linux kernel for tunnel metadata buffer overflow
* [`ff80d88`](https://github.com/siderolabs/pkgs/commit/ff80d88660cde1e201ca9bd039e058bbf87f9a4f) feat: add support for AMD XGBE driver
* [`9f8ab22`](https://github.com/siderolabs/pkgs/commit/9f8ab22a224f16d30adba8a0b4c980866866abd0) feat: enable NF_TABLES_ARP option
* [`bedfbeb`](https://github.com/siderolabs/pkgs/commit/bedfbeb545665f6fe8678aa0729dae49f9c1815e) feat: update Linux to 6.18.36
* [`a9f2bb3`](https://github.com/siderolabs/pkgs/commit/a9f2bb37ad8c8958276e3da8bffa366001042227) chore: bump containerd to 2.3.2
* [`73e76f8`](https://github.com/siderolabs/pkgs/commit/73e76f8ec71d93a963d80710706b2138de2c6d74) chore: upgrade runc to 1.5.0-rc.3
* [`28db1ca`](https://github.com/siderolabs/pkgs/commit/28db1ca7b99651482597c0a69445be47f61bca38) chore: update nvidia driver lts to 580.167.08
* [`5df1a44`](https://github.com/siderolabs/pkgs/commit/5df1a442eb041df2ae4e484798d5c28e518f8b36) chore: update zfs to 2.4.3
* [`cd77c4f`](https://github.com/siderolabs/pkgs/commit/cd77c4f0dfd611a67afd2656fde11c5bf197a004) chore: update dependencies 2026-06-16
* [`0f27ecc`](https://github.com/siderolabs/pkgs/commit/0f27ecc3f22c2c526037be262a2678a539e29708) feat: bump runc
* [`d213ff5`](https://github.com/siderolabs/pkgs/commit/d213ff5e7d88436fd4082fb4defdf4c17c23a8ac) feat: bump OpenSSL to 3.6.3
* [`cb713ae`](https://github.com/siderolabs/pkgs/commit/cb713ae48611f7c8ae31a08232cda482f2d6bfc1) feat: bump kernel to 6.18.35
* [`09cb04e`](https://github.com/siderolabs/pkgs/commit/09cb04e048191a92de49261be6291595eda0ffda) fix: avoid page_table_check BUG on time namespace VVAR page
* [`bfb88f6`](https://github.com/siderolabs/pkgs/commit/bfb88f6eac299390bee7a112f01803b1d27fe7e5) feat: add nvidia-fs kernel module
* [`f2850d1`](https://github.com/siderolabs/pkgs/commit/f2850d169be4a440103ac30a8cd82be6ee05110b) feat: enable USB hiddev for apcupsd support
* [`55aa64f`](https://github.com/siderolabs/pkgs/commit/55aa64fa75a804ece0d356d913382b03e198af5e) feat: bump go to 1.26.4
* [`f27dbe1`](https://github.com/siderolabs/pkgs/commit/f27dbe1f053adf9eb1def340fe5fd801f514daa9) feat: bump kernel to 6.18.34
* [`aa9fe00`](https://github.com/siderolabs/pkgs/commit/aa9fe0089646c4917c5968e7b99d2609fd7e7fc3) feat: add DVB USB Modules
* [`0870a4b`](https://github.com/siderolabs/pkgs/commit/0870a4b6b1d9a01bbdf8ed4586465d1caf013a20) feat: bump dependencies
* [`f9134e5`](https://github.com/siderolabs/pkgs/commit/f9134e53a1cb2eb9555753e7206c7cb80178dd7c) fix: enable CONFIG_BCM2712_MIP as built-in in arm64 kernel config
* [`285c6ae`](https://github.com/siderolabs/pkgs/commit/285c6ae7cca6a6f2f3d44f0c7362f0991b4ba9b5) fix: set usermode static helper to machine
* [`bd2a754`](https://github.com/siderolabs/pkgs/commit/bd2a754171fff6eac35fa9de1bf02eb1df16fac1) feat: pre-generate drbd patches using spatch out of tree
* [`898844e`](https://github.com/siderolabs/pkgs/commit/898844e7da04836dfeda8cc7ca7335bef3ca415a) feat: update Linux to 6.18.33
* [`a8dfbf7`](https://github.com/siderolabs/pkgs/commit/a8dfbf7c0e8c490a4c0cd461ebf251af6654fdd0) fix: disable kernel modprobe path
* [`c542950`](https://github.com/siderolabs/pkgs/commit/c542950c046bfd7d90a34c708a00d955db8c2c9a) fix: pull in tools with zstd sbom
* [`c0ec8f3`](https://github.com/siderolabs/pkgs/commit/c0ec8f389155de453b92a6184bea2dccc831573a) feat: enable PPP and INFINIBAND_BNXT_RE
* [`c62c4e1`](https://github.com/siderolabs/pkgs/commit/c62c4e1fb164b02ad941721c6dd50c9706e1156e) feat: update containerd to 2.3.1
* [`270f9f8`](https://github.com/siderolabs/pkgs/commit/270f9f821d1f7d18b4cc229f4c8e0e7f759bd96b) chore: update deps
* [`4f7feb4`](https://github.com/siderolabs/pkgs/commit/4f7feb4103eab8ab0d6eeb04e34a9dc3cf07067c) feat: enable more options for CRI-U checkpoint/restore
* [`87994f7`](https://github.com/siderolabs/pkgs/commit/87994f7fce1012efe898688d7dcc9a80c3637b1b) feat: move autoloadable stuff as modules
* [`80c27f3`](https://github.com/siderolabs/pkgs/commit/80c27f3295b832e44f897681a0eb0218adfe88cb) fix: drop legacy network protocols
* [`fbb7360`](https://github.com/siderolabs/pkgs/commit/fbb73601696a73ed0de65ef95a1c182f65d7afc9) feat: drop legacy iptables/ebtables support
* [`eac5f86`](https://github.com/siderolabs/pkgs/commit/eac5f865f69f8fbedbf5ade03adb17d2c4200c89) feat: bump kernel 6.18.32
* [`d616f6c`](https://github.com/siderolabs/pkgs/commit/d616f6cc9260e3b167e98c66e13f7f39f2fb64c8) feat: update Linux to 6.18.31
* [`02bcfce`](https://github.com/siderolabs/pkgs/commit/02bcfced0848d0d4c066aed993171f40415e1d72) fix: macb silent TX stall on BCM2712/RP1 (v2 patches from netdev)
* [`12ca698`](https://github.com/siderolabs/pkgs/commit/12ca69857d8a71788708753a8da26e8e2ab11983) feat: update ZFS & NVIDIA LTS
* [`9fff943`](https://github.com/siderolabs/pkgs/commit/9fff9435215dc6eb6b96fea566b3aea7f9bda2a7) feat: update Linux to 6.18.30
* [`c5a1685`](https://github.com/siderolabs/pkgs/commit/c5a168538eac21a4b4cfab4cd2c08eb8fdcd05af) feat: move HWMON as modules
* [`b2a45fb`](https://github.com/siderolabs/pkgs/commit/b2a45fb2569aa7cf4b48700d8edf14a4a0728612) feat: move CONFIG_INTEL_IOATDMA as a module
* [`ea8d35f`](https://github.com/siderolabs/pkgs/commit/ea8d35f8a099027960a91dba1a0bbb90415575b9) feat: move ACPI device drivers as modules
* [`501ba58`](https://github.com/siderolabs/pkgs/commit/501ba580184ae4581503628a591e4fc6181e9dd0) feat: move HID quirks as modules
* [`b35312c`](https://github.com/siderolabs/pkgs/commit/b35312c50f460b06d5eaab6c80d2af8fa469de9e) feat: move PS/2 mouse drivers as modules
* [`3a5d9d7`](https://github.com/siderolabs/pkgs/commit/3a5d9d79db30c7659e90b1a35616ec677b766e65) feat: move IPMI driver to be a module
* [`792a69a`](https://github.com/siderolabs/pkgs/commit/792a69a0fbc3f86ea64340eb511e139e2db793a0) feat: disable AGP drivers
* [`99990b4`](https://github.com/siderolabs/pkgs/commit/99990b4b572dcdde7aac145f7a761dce04829eae) feat: move Hyper-V drivers as modules
* [`fb697d6`](https://github.com/siderolabs/pkgs/commit/fb697d66ae2cf7d7c4be8b2d85c3ef5fa90267e4) feat: move Xen frontend drivers as modules
* [`1df1713`](https://github.com/siderolabs/pkgs/commit/1df171313352ca866e8a8c43ee19974897c46630) feat: move ATA / MMC controllers as modules
* [`f7f9341`](https://github.com/siderolabs/pkgs/commit/f7f93412d618d0790e23d58b7ba2d9fd982f320b) feat: move USB class drivers as modules
* [`ba873e9`](https://github.com/siderolabs/pkgs/commit/ba873e9c4716d4e55199f5903b02bf407fdb52aa) feat: move USB host controllers as modules
* [`8f25baa`](https://github.com/siderolabs/pkgs/commit/8f25baadeed5447c2246f4cd1253f39837903c79) feat: move virtio bus stuff as modules
* [`d0c5480`](https://github.com/siderolabs/pkgs/commit/d0c548047d258834d43c64159edb3d079cbefea4) feat: bump kernel to 6.18.29
* [`dfb09f0`](https://github.com/siderolabs/pkgs/commit/dfb09f02d0b87fb2361331733380e64653396e24) feat: bump kernel 6.18.28
* [`c97bc24`](https://github.com/siderolabs/pkgs/commit/c97bc24ea16ab8a66b9ea0478a41b1e421cadfd1) feat: update Go to 1.26.3
* [`dfe8926`](https://github.com/siderolabs/pkgs/commit/dfe8926a029f6360b27afbd0bb0367358b847210) feat: add btrfsprogs
* [`06ff9dc`](https://github.com/siderolabs/pkgs/commit/06ff9dcde8e75e7ccbc7f4b705d4ec220fed0e2d) feat: update Linux to 6.18.27
* [`2265fc9`](https://github.com/siderolabs/pkgs/commit/2265fc968f5dcf30fabe7270930f8b6dece744e3) feat(kernel): backport two PCI bridge realloc fixes from v6.19
* [`5a21d99`](https://github.com/siderolabs/pkgs/commit/5a21d99a6d47a27f3b0a250a76a830e929a608de) feat: bump dependencies
* [`cb3f406`](https://github.com/siderolabs/pkgs/commit/cb3f4069708650a9e4add8f5203d29fbb30c7ca7) feat: update containerd to 2.3.0
* [`e192574`](https://github.com/siderolabs/pkgs/commit/e192574207d1093e9a43a723309b30d028c31b8c) feat: update Linux to 6.18.26
* [`e5e6cb8`](https://github.com/siderolabs/pkgs/commit/e5e6cb816acb97ddca2b1f0ed64897eac0a3eb07) feat: update DRBD to 9.3.2
* [`77538b1`](https://github.com/siderolabs/pkgs/commit/77538b1543a3c2c6ffadd587c47930b96c3b8517) feat: update NVIDIA drivers
* [`adeaafc`](https://github.com/siderolabs/pkgs/commit/adeaafc45f6a87259b51d452a44d279a1d48b0da) feat: preserve System.map on kernel builds
* [`c77f985`](https://github.com/siderolabs/pkgs/commit/c77f9851d2c9e4ac90639d392eeaf27d8319fb0b) fix: disable legacy framebuffer drivers
* [`8f3ef77`](https://github.com/siderolabs/pkgs/commit/8f3ef7751868f62e153f5a679702b3f2c4634c30) fix: enable safesetid LSM
* [`f82d3af`](https://github.com/siderolabs/pkgs/commit/f82d3afec43ef086b1b06b163b94d119e88fc3a3) fix: disable CONFIG_DEVPORT
* [`b189a96`](https://github.com/siderolabs/pkgs/commit/b189a96319de60a6d3cd2261ee7d7c3dad6f3657) fix: disable crypto user API
* [`9a718f6`](https://github.com/siderolabs/pkgs/commit/9a718f6a64aaeb260a9e5182c93817676beff270) docs: list net macb silent TX stall fixes in kernel/build/patches/README.md
* [`ca3599f`](https://github.com/siderolabs/pkgs/commit/ca3599f4b801dfe0218ae0486bbcc0e26761b103) fix: macb silent TX stall on BCM2712/RP1 (RFC patches from netdev)
* [`6a53a93`](https://github.com/siderolabs/pkgs/commit/6a53a933d1b9bf3c3e3d9fae8d7bc3e9021d418e) feat: bump kernel to 6.18.25
* [`f567bce`](https://github.com/siderolabs/pkgs/commit/f567bced2b6b5517cf70a5e925995e2dcdcd8444) feat: disable more stuff in Kconfig
* [`ffd9790`](https://github.com/siderolabs/pkgs/commit/ffd97909dd732c3ba8520ea4354ab2ecf07e8ba9) feat: bump kernel to 6.18.24
* [`b7c709a`](https://github.com/siderolabs/pkgs/commit/b7c709add255e09b3b1101abad06b4f3b17952cd) feat: bump deps
* [`e5e5b3c`](https://github.com/siderolabs/pkgs/commit/e5e5b3c0e65911069be6a62326fea677baac7245) feat: update Linux to 6.18.23
* [`1a4cd20`](https://github.com/siderolabs/pkgs/commit/1a4cd203fddcb04610bcf933c1f9058d94744863) fix: renovate config
* [`d0ed6ed`](https://github.com/siderolabs/pkgs/commit/d0ed6ed134c4aca27b4c8ef9dfc87476905487d4) feat: update dependencies
* [`6ea49c7`](https://github.com/siderolabs/pkgs/commit/6ea49c7264baf6948e8b793f0b8c1306f71efe5a) fix: support disabling module signature verification
* [`6520ec4`](https://github.com/siderolabs/pkgs/commit/6520ec481c215cbfcd44996e07cdb87057f12c71) feat: update containerd to 2.2.3
* [`37ce992`](https://github.com/siderolabs/pkgs/commit/37ce992e6a7d576fce9432fcf30fb7a656056d89) feat: enable CONFIG_UHID and CONFIG_INPUT_JOYDEV as modules
* [`cddd934`](https://github.com/siderolabs/pkgs/commit/cddd934ff6704bce64fe5861518d40801d6574f4) feat: update backportable dependencies
* [`32e4077`](https://github.com/siderolabs/pkgs/commit/32e4077a095576ac5b0f32fb08fd7601ccf4f30f) feat: update OpenSSL
* [`2d241e7`](https://github.com/siderolabs/pkgs/commit/2d241e7ec587a16fcf16aac8ad2ed47dfa38253b) feat: update Go to 1.26.2 and small deps updates
* [`7f540ce`](https://github.com/siderolabs/pkgs/commit/7f540ce7f367484cd44eb1d5ce25b59cf1cd1dce) feat: disable dynamic SCS
* [`3bef043`](https://github.com/siderolabs/pkgs/commit/3bef04361931a686d163a0c3cc76165f1059b838) feat: update runc to 1.4.2
* [`c6e6f10`](https://github.com/siderolabs/pkgs/commit/c6e6f1004e9f2947e0aea42a0baee197e745576f) feat: update Linux to 6.18.21
* [`a9e8afa`](https://github.com/siderolabs/pkgs/commit/a9e8afa610b325c5cbc6470bc62be92849dc5b88) fix: libarchive install prefix
* [`e4d0113`](https://github.com/siderolabs/pkgs/commit/e4d0113483e8c1920efc74037a10a82757493560) feat: update for musl 1.2.6
* [`9142603`](https://github.com/siderolabs/pkgs/commit/9142603113d8668de274b2cb207c69ae0a630e1c) feat: update NVIDIA production to 595.58.03
* [`22fa669`](https://github.com/siderolabs/pkgs/commit/22fa66967bf36b727a004495f0457049313be1f5) feat: update Linux to 6.18.19
* [`03680ae`](https://github.com/siderolabs/pkgs/commit/03680ae6e2e00501115415733a09891a5fd2fc35) feat: update containerd patch verifier role
* [`bdc239e`](https://github.com/siderolabs/pkgs/commit/bdc239e6a293bad5ba274874ceaf5f3d98a62284) feat: enable CHECKPOINT_RESTORE option
</p>
</details>

### Changes from siderolabs/tools
<details><summary>27 commits</summary>
<p>

* [`08071b1`](https://github.com/siderolabs/tools/commit/08071b1368ea5b1033212fe65b220ad4233d95d4) feat: update dependencies
* [`2723c06`](https://github.com/siderolabs/tools/commit/2723c06a8d0d4cb671eb1c6de64e4ae35231f865) chore: bump pkgfile bldr to v0.6.1
* [`d333b32`](https://github.com/siderolabs/tools/commit/d333b325104d5daf6f4f3665d95fb85b32048d63) chore: bump toolchain to latest
* [`c7494c6`](https://github.com/siderolabs/tools/commit/c7494c66a5f608ba79d836dd552404786c352af7) chore: deps 2026-07-13 (major bumps only)
* [`57a0183`](https://github.com/siderolabs/tools/commit/57a01830e10d93abde3bf230bdd78fb7fbc9e88c) chore: deps 2026-07-13 (minor bumps only)
* [`21db13e`](https://github.com/siderolabs/tools/commit/21db13ecfcf165c82f33bd2ac9aaf0018155010d) chore: deps 2026-07-13 (patch only)
* [`7079a8a`](https://github.com/siderolabs/tools/commit/7079a8a03e59765c8414367826d0ffc47838f340) chore: bump toolchain
* [`5326524`](https://github.com/siderolabs/tools/commit/5326524e363691bf6145d66ddb4cb0ce9462a715) feat: build LLVM as cross-compiling
* [`878f1db`](https://github.com/siderolabs/tools/commit/878f1db715a91322d0b199a539ab183d11e8d0cc) feat: bump dependencies
* [`0f1c859`](https://github.com/siderolabs/tools/commit/0f1c859d7e22e8534ad5de6c6ea99ffbb77a1400) chore: make rekres
* [`5c0c9be`](https://github.com/siderolabs/tools/commit/5c0c9be532cadebc2a94346f1c1a1437c3637be3) chore: update dependencies 2026-06-16
* [`b88d99c`](https://github.com/siderolabs/tools/commit/b88d99c4d556f8b715502bdac873e627a863e9ec) feat: bump OpenSSL to 3.6.3
* [`42c59b9`](https://github.com/siderolabs/tools/commit/42c59b990ed6e95fa3dda7347b7fa5684c37fbb3) feat: bump toolchain to bring in Go 1.26.4
* [`206a4c0`](https://github.com/siderolabs/tools/commit/206a4c0ea091efa8939247069cfeee712da7c077) feat: update dependencies, rework LLVM build
* [`f9f37df`](https://github.com/siderolabs/tools/commit/f9f37df3c44979542901d88690ce93108ef6a037) fix: add proper name for zlib-ng sbom
* [`aa45c41`](https://github.com/siderolabs/tools/commit/aa45c41b733c450b21d7503a978c8b8044ebc2fa) fix: add SBOM for zstd library
* [`808f34f`](https://github.com/siderolabs/tools/commit/808f34f620e698863c509595a60ecf192310bfb1) feat: update Go to 1.26.3
* [`5dfe83d`](https://github.com/siderolabs/tools/commit/5dfe83d244c4c4a6cc104b4f45cd4f76ae2873d8) feat: drop fakeroot and policycoreutils
* [`618fd20`](https://github.com/siderolabs/tools/commit/618fd2061fe885a54014cbe1222cbd3c95471807) feat: add Python wheel package
* [`df3c1b7`](https://github.com/siderolabs/tools/commit/df3c1b7bde417e33e67f4fb43494ff1ecd0b3399) feat: bump dependencies
* [`44ad18c`](https://github.com/siderolabs/tools/commit/44ad18c5a553eb2f728f369a8c56e3c257730da2) feat: bump deps
* [`f3d0dd9`](https://github.com/siderolabs/tools/commit/f3d0dd9ca5c9006ca14890af1ab8a58248ae28d8) fix: renovate configs
* [`4ac4449`](https://github.com/siderolabs/tools/commit/4ac444995923055b5c410dc957579f4b0b308394) feat: update dependencies
* [`027744f`](https://github.com/siderolabs/tools/commit/027744f476f38f0fda9b1fd0ae7fb3aed0ab4ad1) feat: bump OpenSSL to 3.6.2
* [`7067f1f`](https://github.com/siderolabs/tools/commit/7067f1f966cff98c83cf2a4ecfaf06021397d954) feat: update util-linux to 2.41.4
* [`6cb3e56`](https://github.com/siderolabs/tools/commit/6cb3e561ff60abc78cefd570189651c8afdc7121) feat: update Go to 1.26.2
* [`9186c5f`](https://github.com/siderolabs/tools/commit/9186c5ffff2bffa4b92d7377d254faedceba6036) feat: update musl to 1.2.6
</p>
</details>

### Dependency Changes

* **github.com/siderolabs/pkgs**   v1.13.0 -> v1.14.0-alpha.0-113-gf78e3dc
* **github.com/siderolabs/tools**  v1.13.0 -> v1.14.0-alpha.0-26-g08071b1

Previous release can be found at [v1.13.0](https://github.com/siderolabs/extensions/releases/tag/v1.13.0)

## [Talos System Extensions 1.14.0-alpha.2](https://github.com/siderolabs/extensions/releases/tag/v1.14.0-alpha.2) (2026-06-26)

Welcome to the v1.14.0-alpha.2 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://docs.siderolabs.com/talos/v1.14/build-and-extend-talos/custom-images-and-development/system-extensions) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

ctr: 2.3.2
containerd: 2.3.2
cloudflared: 2026.5.2
px-fuse: 6c31bb5022ef0bf4e120ce1a0abc5dd40ce7c74d
util-linux: 2.42.0
tenstorrent: 2.9.0
NVIDIA LTS: 580.167.08
NVIDIA Production: 595.71.05
NVIDIA Container Toolkit: 1.19.1
DRBD: 9.3.2
Amazon ENA: 2.17.0
xdma-driver: f09dce7
crun: 1.28
gvisor: 20260525.0
kata-containers: 3.31.0
spin: 0.24.0
netbird: 0.71.4
newt: 1.13.0
mdadm: 4.6
qemu-guest-agent: 11.0.1
ZFS: 2.4.3
linux-firmware: 20260519
intel-ucode: 20260512
cloud-provider-aws: v1.36.0
lldpd: 1.0.22
tailscale: 1.98.3
zerotier: 1.16.2
soci-snapshotter: v0.14.0
runc: 1.5.0-rc.3


### Contributors

* Andrey Smirnov
* Noel Georgi
* Maja Bojarska
* Mateusz Urbanek
* Lukasz Raczylo
* Ansgar Dahlen
* Edward Sammut Alessi
* Rokoucha
* Bernard Gütermann
* Daniil Kivenko
* Galen Abell
* OrbisAI Security
* Vassil Iordanov
* YANG JOO WOONG
* appkins
* imusmanmalik
* sam

### Changes
<details><summary>52 commits</summary>
<p>

* [`9882a33`](https://github.com/siderolabs/extensions/commit/9882a33d2a2f65a64fad42c6cc36295599841fb0) chore: sync pkgs/tools
* [`aea2cef`](https://github.com/siderolabs/extensions/commit/aea2cef59506f9e0415cc9c7ec6022550d00f325) chore: bump containerd to 2.3.2
* [`5bf06ba`](https://github.com/siderolabs/extensions/commit/5bf06ba617777595e1c9721324915188521db7fe) chore: update pkgs (2026-06-18)
* [`f5c6faa`](https://github.com/siderolabs/extensions/commit/f5c6faa11e8f3eece05d7e0e7a550e4f5863f4b9) chore: update zfs and nvidia
* [`9d97e46`](https://github.com/siderolabs/extensions/commit/9d97e46f8dcda5ba1616203ef24fe7e728a4134e) chore: update deps 2026-06-16
* [`1b7063c`](https://github.com/siderolabs/extensions/commit/1b7063cb7c4bef2402fe0f02374b34ab19c2f34c) fix: bound zpool export at shutdown with a configurable timeout
* [`87d1abc`](https://github.com/siderolabs/extensions/commit/87d1abcbeff512d0e9b2e01f6b160bb18d24af57) chore: run rekres and bump deps
* [`55c738c`](https://github.com/siderolabs/extensions/commit/55c738c08706202309b46886a9df9c65a294e1b9) feat: bump dependencies
* [`7266883`](https://github.com/siderolabs/extensions/commit/72668836b9579525770b5a8f808c2beedebfbfd7) feat: update pkgs and tools
* [`599a483`](https://github.com/siderolabs/extensions/commit/599a4831bbd13baa304ec56ea578822ee0d93b11) release(v1.14.0-alpha.1): prepare release
* [`f7d9773`](https://github.com/siderolabs/extensions/commit/f7d9773559035718f3f51d9d6ab6bc7d12f09f52) chore: sync pkgs/tools to match Talos main
* [`8ee3fc5`](https://github.com/siderolabs/extensions/commit/8ee3fc5533a166ce00748051e5c63050266e3d39) feat: add harbor-credential-provider extension
* [`e25da7f`](https://github.com/siderolabs/extensions/commit/e25da7fd6fc7a68fb4fb30355c4c6598278796bb) chore: update tools, pkgs, extensions
* [`0b765a1`](https://github.com/siderolabs/extensions/commit/0b765a11c529cd862db56716a3eb4a23d3e6ac64) fix: drop phonet module
* [`126ef5d`](https://github.com/siderolabs/extensions/commit/126ef5d573310af1cf8819a16cf7fadf1e4e950f) fix: nvme-cli install path
* [`0d2ef77`](https://github.com/siderolabs/extensions/commit/0d2ef77373c9a3cc819377c3fd29d2516210ecbc) docs: add a note on rpcbind listening on all interfaces
* [`e67c9ea`](https://github.com/siderolabs/extensions/commit/e67c9ea79d18a8e79f8d776d32e7bd2c4ec5328c) feat: update ZFS & NVIDIA LTS
* [`1b6d4d3`](https://github.com/siderolabs/extensions/commit/1b6d4d3af90cc0ae757c3e7f8f027ebc51c9f978) feat: update intel ucode to 20260512
* [`e045f20`](https://github.com/siderolabs/extensions/commit/e045f20ef51fcc6f55912564128db40748411eb9) chore: small cleanups
* [`93e1668`](https://github.com/siderolabs/extensions/commit/93e166845928e6b74d47bcc02e558b59de2258f4) fix: add missing ldconfig step fabricmanager production
* [`6bcd249`](https://github.com/siderolabs/extensions/commit/6bcd2497c650b76571a2e6fa8ba2bc6c0b2e8db8) fix: nvidia-fabricmanager missing libz dependency
* [`2d752ea`](https://github.com/siderolabs/extensions/commit/2d752ea37bef986c41bc7fbf9231fb2fc2a325db) feat: update Go to 1.26.3
* [`a2632a3`](https://github.com/siderolabs/extensions/commit/a2632a397d3cee6f279649fff0c3d3299c2cedbc) feat: add btrfsprogs (userspace tools) to btrfs extensions
* [`4cc7808`](https://github.com/siderolabs/extensions/commit/4cc7808caf35a3c591a3fae3ae54b4e0fd5e0d79) feat: bump dependencies
* [`d57047e`](https://github.com/siderolabs/extensions/commit/d57047e698831acdcc66de8f4dd0dd95f6047f89) feat: allow bird to start in maintenance mode
* [`f599887`](https://github.com/siderolabs/extensions/commit/f5998878b9fb39d9f242cb7c1dc19f049e3598fb) feat: sync pkgs/tools
* [`2a533b1`](https://github.com/siderolabs/extensions/commit/2a533b16f4a675a6ff35b2e42f6b62304919153b) feat: update DRBD to 9.3.2
* [`582f9a8`](https://github.com/siderolabs/extensions/commit/582f9a89b94efbc2cccd3e740c1528187bd57d63) feat: update NVIDIA drivers
* [`3698471`](https://github.com/siderolabs/extensions/commit/369847173907c1ed6094b09c111061461dd86137) fix: install iptables correctly into tailscale extension
* [`dade5d9`](https://github.com/siderolabs/extensions/commit/dade5d9a4efdad42a3287954afc0e59755d783b1) feat: promote multitpath-tools to extra, bump version
* [`d64b3c1`](https://github.com/siderolabs/extensions/commit/d64b3c1998cb0bb398a3ecf8f6d96c16efcc539f) release(v1.14.0-alpha.0): prepare release
* [`7aabff3`](https://github.com/siderolabs/extensions/commit/7aabff30a3e15ceb6f440d2868b79ba12e8cd448) chore: update tools and pkgs version
* [`74431c0`](https://github.com/siderolabs/extensions/commit/74431c05c96554e5bef81b5ad2c8603aca320ad7) chore: bump metal-agent to 0.1.5
* [`fe0a99c`](https://github.com/siderolabs/extensions/commit/fe0a99c0042c9b5fcd5dba01aacd05a661fabb04) chore: rekres
* [`2f45d7c`](https://github.com/siderolabs/extensions/commit/2f45d7ccb006554421677d49e07086447a5e354c) docs: fix setup key variable name in README
* [`66f49bb`](https://github.com/siderolabs/extensions/commit/66f49bbb5706b0aa75791b80f1db6c669ecc6f38) chore: sync pkgs & tools
* [`7871fc2`](https://github.com/siderolabs/extensions/commit/7871fc2f462e75ef3b4d0ed743fe012eedb11372) fix: grype scans
* [`07b4337`](https://github.com/siderolabs/extensions/commit/07b43374f68816a3d78c46e4689df8a7d6c79d97) fix: enable for real joydev & uinput extensions
* [`c5ef7eb`](https://github.com/siderolabs/extensions/commit/c5ef7eb00e02973375441fe8709564b10af7e7e2) feat: add uhid and joydev extensions
* [`3670607`](https://github.com/siderolabs/extensions/commit/36706070f7a95e55f3e94a6e909fc393bed35173) feat: update pkgs to pull in Linux firmware 20260410
* [`26dae82`](https://github.com/siderolabs/extensions/commit/26dae82e3846bf6b93fed0ae29ae88f4fdfc0a44) feat(ci): add extensions duplicate finder
* [`a9a1e7d`](https://github.com/siderolabs/extensions/commit/a9a1e7dd9e8c759b365cf8fa0c8bc65be10174f8) chore: update dependencies
* [`f525338`](https://github.com/siderolabs/extensions/commit/f52533829cfb52ec560e957ab5d5e03e25bc1ad1) chore: rekres
* [`fdd0258`](https://github.com/siderolabs/extensions/commit/fdd02585f835159c1266f1b141f67423e3450d2a) feat: nvidia extension rework
* [`5a0db53`](https://github.com/siderolabs/extensions/commit/5a0db5378c1f396448c1e339a8fd19e6c0326a8e) feat: allow more nvidia and nvme files from extensions
* [`77208fd`](https://github.com/siderolabs/extensions/commit/77208fd162d3bd429f0245c9529ce0db4ddee91b) feat: allow glibc ld files in etc
* [`ddd4720`](https://github.com/siderolabs/extensions/commit/ddd47209fb6a55616b7c81df2547c948a5f727f9) feat: reenable netbird
* [`62d2176`](https://github.com/siderolabs/extensions/commit/62d2176758a959c63649612efb896876a623665d) fix: netbird config to a persistent location
* [`5aeaf4e`](https://github.com/siderolabs/extensions/commit/5aeaf4e774be4b35feb8c522bfce01014e503591) fix: export zpools on zfs shutdown
* [`b28a70d`](https://github.com/siderolabs/extensions/commit/b28a70da13f61b8c90be579d359a418d15beb95d) fix: disable NVIDIA GPU check while building the driver
* [`faa5ccd`](https://github.com/siderolabs/extensions/commit/faa5ccd7eba9a203944912f120ee4af07e287f6a) feat: update musl to 1.2.6
* [`a6b6bb9`](https://github.com/siderolabs/extensions/commit/a6b6bb91551623d266877df4dda5600c759e74a7) feat: update NVIDIA production to 595.58.03
</p>
</details>

### Changes since v1.14.0-alpha.1
<details><summary>9 commits</summary>
<p>

* [`9882a33`](https://github.com/siderolabs/extensions/commit/9882a33d2a2f65a64fad42c6cc36295599841fb0) chore: sync pkgs/tools
* [`aea2cef`](https://github.com/siderolabs/extensions/commit/aea2cef59506f9e0415cc9c7ec6022550d00f325) chore: bump containerd to 2.3.2
* [`5bf06ba`](https://github.com/siderolabs/extensions/commit/5bf06ba617777595e1c9721324915188521db7fe) chore: update pkgs (2026-06-18)
* [`f5c6faa`](https://github.com/siderolabs/extensions/commit/f5c6faa11e8f3eece05d7e0e7a550e4f5863f4b9) chore: update zfs and nvidia
* [`9d97e46`](https://github.com/siderolabs/extensions/commit/9d97e46f8dcda5ba1616203ef24fe7e728a4134e) chore: update deps 2026-06-16
* [`1b7063c`](https://github.com/siderolabs/extensions/commit/1b7063cb7c4bef2402fe0f02374b34ab19c2f34c) fix: bound zpool export at shutdown with a configurable timeout
* [`87d1abc`](https://github.com/siderolabs/extensions/commit/87d1abcbeff512d0e9b2e01f6b160bb18d24af57) chore: run rekres and bump deps
* [`55c738c`](https://github.com/siderolabs/extensions/commit/55c738c08706202309b46886a9df9c65a294e1b9) feat: bump dependencies
* [`7266883`](https://github.com/siderolabs/extensions/commit/72668836b9579525770b5a8f808c2beedebfbfd7) feat: update pkgs and tools
</p>
</details>

### Changes from siderolabs/pkgs
<details><summary>90 commits</summary>
<p>

* [`ea48e8b`](https://github.com/siderolabs/pkgs/commit/ea48e8b66153a7909eef240bec10949783b6ac87) fix: patch Linux kernel for tunnel metadata buffer overflow
* [`ff80d88`](https://github.com/siderolabs/pkgs/commit/ff80d88660cde1e201ca9bd039e058bbf87f9a4f) feat: add support for AMD XGBE driver
* [`9f8ab22`](https://github.com/siderolabs/pkgs/commit/9f8ab22a224f16d30adba8a0b4c980866866abd0) feat: enable NF_TABLES_ARP option
* [`bedfbeb`](https://github.com/siderolabs/pkgs/commit/bedfbeb545665f6fe8678aa0729dae49f9c1815e) feat: update Linux to 6.18.36
* [`a9f2bb3`](https://github.com/siderolabs/pkgs/commit/a9f2bb37ad8c8958276e3da8bffa366001042227) chore: bump containerd to 2.3.2
* [`73e76f8`](https://github.com/siderolabs/pkgs/commit/73e76f8ec71d93a963d80710706b2138de2c6d74) chore: upgrade runc to 1.5.0-rc.3
* [`28db1ca`](https://github.com/siderolabs/pkgs/commit/28db1ca7b99651482597c0a69445be47f61bca38) chore: update nvidia driver lts to 580.167.08
* [`5df1a44`](https://github.com/siderolabs/pkgs/commit/5df1a442eb041df2ae4e484798d5c28e518f8b36) chore: update zfs to 2.4.3
* [`cd77c4f`](https://github.com/siderolabs/pkgs/commit/cd77c4f0dfd611a67afd2656fde11c5bf197a004) chore: update dependencies 2026-06-16
* [`0f27ecc`](https://github.com/siderolabs/pkgs/commit/0f27ecc3f22c2c526037be262a2678a539e29708) feat: bump runc
* [`d213ff5`](https://github.com/siderolabs/pkgs/commit/d213ff5e7d88436fd4082fb4defdf4c17c23a8ac) feat: bump OpenSSL to 3.6.3
* [`cb713ae`](https://github.com/siderolabs/pkgs/commit/cb713ae48611f7c8ae31a08232cda482f2d6bfc1) feat: bump kernel to 6.18.35
* [`09cb04e`](https://github.com/siderolabs/pkgs/commit/09cb04e048191a92de49261be6291595eda0ffda) fix: avoid page_table_check BUG on time namespace VVAR page
* [`bfb88f6`](https://github.com/siderolabs/pkgs/commit/bfb88f6eac299390bee7a112f01803b1d27fe7e5) feat: add nvidia-fs kernel module
* [`f2850d1`](https://github.com/siderolabs/pkgs/commit/f2850d169be4a440103ac30a8cd82be6ee05110b) feat: enable USB hiddev for apcupsd support
* [`55aa64f`](https://github.com/siderolabs/pkgs/commit/55aa64fa75a804ece0d356d913382b03e198af5e) feat: bump go to 1.26.4
* [`f27dbe1`](https://github.com/siderolabs/pkgs/commit/f27dbe1f053adf9eb1def340fe5fd801f514daa9) feat: bump kernel to 6.18.34
* [`aa9fe00`](https://github.com/siderolabs/pkgs/commit/aa9fe0089646c4917c5968e7b99d2609fd7e7fc3) feat: add DVB USB Modules
* [`0870a4b`](https://github.com/siderolabs/pkgs/commit/0870a4b6b1d9a01bbdf8ed4586465d1caf013a20) feat: bump dependencies
* [`f9134e5`](https://github.com/siderolabs/pkgs/commit/f9134e53a1cb2eb9555753e7206c7cb80178dd7c) fix: enable CONFIG_BCM2712_MIP as built-in in arm64 kernel config
* [`285c6ae`](https://github.com/siderolabs/pkgs/commit/285c6ae7cca6a6f2f3d44f0c7362f0991b4ba9b5) fix: set usermode static helper to machine
* [`bd2a754`](https://github.com/siderolabs/pkgs/commit/bd2a754171fff6eac35fa9de1bf02eb1df16fac1) feat: pre-generate drbd patches using spatch out of tree
* [`898844e`](https://github.com/siderolabs/pkgs/commit/898844e7da04836dfeda8cc7ca7335bef3ca415a) feat: update Linux to 6.18.33
* [`a8dfbf7`](https://github.com/siderolabs/pkgs/commit/a8dfbf7c0e8c490a4c0cd461ebf251af6654fdd0) fix: disable kernel modprobe path
* [`c542950`](https://github.com/siderolabs/pkgs/commit/c542950c046bfd7d90a34c708a00d955db8c2c9a) fix: pull in tools with zstd sbom
* [`c0ec8f3`](https://github.com/siderolabs/pkgs/commit/c0ec8f389155de453b92a6184bea2dccc831573a) feat: enable PPP and INFINIBAND_BNXT_RE
* [`c62c4e1`](https://github.com/siderolabs/pkgs/commit/c62c4e1fb164b02ad941721c6dd50c9706e1156e) feat: update containerd to 2.3.1
* [`270f9f8`](https://github.com/siderolabs/pkgs/commit/270f9f821d1f7d18b4cc229f4c8e0e7f759bd96b) chore: update deps
* [`4f7feb4`](https://github.com/siderolabs/pkgs/commit/4f7feb4103eab8ab0d6eeb04e34a9dc3cf07067c) feat: enable more options for CRI-U checkpoint/restore
* [`87994f7`](https://github.com/siderolabs/pkgs/commit/87994f7fce1012efe898688d7dcc9a80c3637b1b) feat: move autoloadable stuff as modules
* [`80c27f3`](https://github.com/siderolabs/pkgs/commit/80c27f3295b832e44f897681a0eb0218adfe88cb) fix: drop legacy network protocols
* [`fbb7360`](https://github.com/siderolabs/pkgs/commit/fbb73601696a73ed0de65ef95a1c182f65d7afc9) feat: drop legacy iptables/ebtables support
* [`eac5f86`](https://github.com/siderolabs/pkgs/commit/eac5f865f69f8fbedbf5ade03adb17d2c4200c89) feat: bump kernel 6.18.32
* [`d616f6c`](https://github.com/siderolabs/pkgs/commit/d616f6cc9260e3b167e98c66e13f7f39f2fb64c8) feat: update Linux to 6.18.31
* [`02bcfce`](https://github.com/siderolabs/pkgs/commit/02bcfced0848d0d4c066aed993171f40415e1d72) fix: macb silent TX stall on BCM2712/RP1 (v2 patches from netdev)
* [`12ca698`](https://github.com/siderolabs/pkgs/commit/12ca69857d8a71788708753a8da26e8e2ab11983) feat: update ZFS & NVIDIA LTS
* [`9fff943`](https://github.com/siderolabs/pkgs/commit/9fff9435215dc6eb6b96fea566b3aea7f9bda2a7) feat: update Linux to 6.18.30
* [`c5a1685`](https://github.com/siderolabs/pkgs/commit/c5a168538eac21a4b4cfab4cd2c08eb8fdcd05af) feat: move HWMON as modules
* [`b2a45fb`](https://github.com/siderolabs/pkgs/commit/b2a45fb2569aa7cf4b48700d8edf14a4a0728612) feat: move CONFIG_INTEL_IOATDMA as a module
* [`ea8d35f`](https://github.com/siderolabs/pkgs/commit/ea8d35f8a099027960a91dba1a0bbb90415575b9) feat: move ACPI device drivers as modules
* [`501ba58`](https://github.com/siderolabs/pkgs/commit/501ba580184ae4581503628a591e4fc6181e9dd0) feat: move HID quirks as modules
* [`b35312c`](https://github.com/siderolabs/pkgs/commit/b35312c50f460b06d5eaab6c80d2af8fa469de9e) feat: move PS/2 mouse drivers as modules
* [`3a5d9d7`](https://github.com/siderolabs/pkgs/commit/3a5d9d79db30c7659e90b1a35616ec677b766e65) feat: move IPMI driver to be a module
* [`792a69a`](https://github.com/siderolabs/pkgs/commit/792a69a0fbc3f86ea64340eb511e139e2db793a0) feat: disable AGP drivers
* [`99990b4`](https://github.com/siderolabs/pkgs/commit/99990b4b572dcdde7aac145f7a761dce04829eae) feat: move Hyper-V drivers as modules
* [`fb697d6`](https://github.com/siderolabs/pkgs/commit/fb697d66ae2cf7d7c4be8b2d85c3ef5fa90267e4) feat: move Xen frontend drivers as modules
* [`1df1713`](https://github.com/siderolabs/pkgs/commit/1df171313352ca866e8a8c43ee19974897c46630) feat: move ATA / MMC controllers as modules
* [`f7f9341`](https://github.com/siderolabs/pkgs/commit/f7f93412d618d0790e23d58b7ba2d9fd982f320b) feat: move USB class drivers as modules
* [`ba873e9`](https://github.com/siderolabs/pkgs/commit/ba873e9c4716d4e55199f5903b02bf407fdb52aa) feat: move USB host controllers as modules
* [`8f25baa`](https://github.com/siderolabs/pkgs/commit/8f25baadeed5447c2246f4cd1253f39837903c79) feat: move virtio bus stuff as modules
* [`d0c5480`](https://github.com/siderolabs/pkgs/commit/d0c548047d258834d43c64159edb3d079cbefea4) feat: bump kernel to 6.18.29
* [`dfb09f0`](https://github.com/siderolabs/pkgs/commit/dfb09f02d0b87fb2361331733380e64653396e24) feat: bump kernel 6.18.28
* [`c97bc24`](https://github.com/siderolabs/pkgs/commit/c97bc24ea16ab8a66b9ea0478a41b1e421cadfd1) feat: update Go to 1.26.3
* [`dfe8926`](https://github.com/siderolabs/pkgs/commit/dfe8926a029f6360b27afbd0bb0367358b847210) feat: add btrfsprogs
* [`06ff9dc`](https://github.com/siderolabs/pkgs/commit/06ff9dcde8e75e7ccbc7f4b705d4ec220fed0e2d) feat: update Linux to 6.18.27
* [`2265fc9`](https://github.com/siderolabs/pkgs/commit/2265fc968f5dcf30fabe7270930f8b6dece744e3) feat(kernel): backport two PCI bridge realloc fixes from v6.19
* [`5a21d99`](https://github.com/siderolabs/pkgs/commit/5a21d99a6d47a27f3b0a250a76a830e929a608de) feat: bump dependencies
* [`cb3f406`](https://github.com/siderolabs/pkgs/commit/cb3f4069708650a9e4add8f5203d29fbb30c7ca7) feat: update containerd to 2.3.0
* [`e192574`](https://github.com/siderolabs/pkgs/commit/e192574207d1093e9a43a723309b30d028c31b8c) feat: update Linux to 6.18.26
* [`e5e6cb8`](https://github.com/siderolabs/pkgs/commit/e5e6cb816acb97ddca2b1f0ed64897eac0a3eb07) feat: update DRBD to 9.3.2
* [`77538b1`](https://github.com/siderolabs/pkgs/commit/77538b1543a3c2c6ffadd587c47930b96c3b8517) feat: update NVIDIA drivers
* [`adeaafc`](https://github.com/siderolabs/pkgs/commit/adeaafc45f6a87259b51d452a44d279a1d48b0da) feat: preserve System.map on kernel builds
* [`c77f985`](https://github.com/siderolabs/pkgs/commit/c77f9851d2c9e4ac90639d392eeaf27d8319fb0b) fix: disable legacy framebuffer drivers
* [`8f3ef77`](https://github.com/siderolabs/pkgs/commit/8f3ef7751868f62e153f5a679702b3f2c4634c30) fix: enable safesetid LSM
* [`f82d3af`](https://github.com/siderolabs/pkgs/commit/f82d3afec43ef086b1b06b163b94d119e88fc3a3) fix: disable CONFIG_DEVPORT
* [`b189a96`](https://github.com/siderolabs/pkgs/commit/b189a96319de60a6d3cd2261ee7d7c3dad6f3657) fix: disable crypto user API
* [`9a718f6`](https://github.com/siderolabs/pkgs/commit/9a718f6a64aaeb260a9e5182c93817676beff270) docs: list net macb silent TX stall fixes in kernel/build/patches/README.md
* [`ca3599f`](https://github.com/siderolabs/pkgs/commit/ca3599f4b801dfe0218ae0486bbcc0e26761b103) fix: macb silent TX stall on BCM2712/RP1 (RFC patches from netdev)
* [`6a53a93`](https://github.com/siderolabs/pkgs/commit/6a53a933d1b9bf3c3e3d9fae8d7bc3e9021d418e) feat: bump kernel to 6.18.25
* [`f567bce`](https://github.com/siderolabs/pkgs/commit/f567bced2b6b5517cf70a5e925995e2dcdcd8444) feat: disable more stuff in Kconfig
* [`ffd9790`](https://github.com/siderolabs/pkgs/commit/ffd97909dd732c3ba8520ea4354ab2ecf07e8ba9) feat: bump kernel to 6.18.24
* [`b7c709a`](https://github.com/siderolabs/pkgs/commit/b7c709add255e09b3b1101abad06b4f3b17952cd) feat: bump deps
* [`e5e5b3c`](https://github.com/siderolabs/pkgs/commit/e5e5b3c0e65911069be6a62326fea677baac7245) feat: update Linux to 6.18.23
* [`1a4cd20`](https://github.com/siderolabs/pkgs/commit/1a4cd203fddcb04610bcf933c1f9058d94744863) fix: renovate config
* [`d0ed6ed`](https://github.com/siderolabs/pkgs/commit/d0ed6ed134c4aca27b4c8ef9dfc87476905487d4) feat: update dependencies
* [`6ea49c7`](https://github.com/siderolabs/pkgs/commit/6ea49c7264baf6948e8b793f0b8c1306f71efe5a) fix: support disabling module signature verification
* [`6520ec4`](https://github.com/siderolabs/pkgs/commit/6520ec481c215cbfcd44996e07cdb87057f12c71) feat: update containerd to 2.2.3
* [`37ce992`](https://github.com/siderolabs/pkgs/commit/37ce992e6a7d576fce9432fcf30fb7a656056d89) feat: enable CONFIG_UHID and CONFIG_INPUT_JOYDEV as modules
* [`cddd934`](https://github.com/siderolabs/pkgs/commit/cddd934ff6704bce64fe5861518d40801d6574f4) feat: update backportable dependencies
* [`32e4077`](https://github.com/siderolabs/pkgs/commit/32e4077a095576ac5b0f32fb08fd7601ccf4f30f) feat: update OpenSSL
* [`2d241e7`](https://github.com/siderolabs/pkgs/commit/2d241e7ec587a16fcf16aac8ad2ed47dfa38253b) feat: update Go to 1.26.2 and small deps updates
* [`7f540ce`](https://github.com/siderolabs/pkgs/commit/7f540ce7f367484cd44eb1d5ce25b59cf1cd1dce) feat: disable dynamic SCS
* [`3bef043`](https://github.com/siderolabs/pkgs/commit/3bef04361931a686d163a0c3cc76165f1059b838) feat: update runc to 1.4.2
* [`c6e6f10`](https://github.com/siderolabs/pkgs/commit/c6e6f1004e9f2947e0aea42a0baee197e745576f) feat: update Linux to 6.18.21
* [`a9e8afa`](https://github.com/siderolabs/pkgs/commit/a9e8afa610b325c5cbc6470bc62be92849dc5b88) fix: libarchive install prefix
* [`e4d0113`](https://github.com/siderolabs/pkgs/commit/e4d0113483e8c1920efc74037a10a82757493560) feat: update for musl 1.2.6
* [`9142603`](https://github.com/siderolabs/pkgs/commit/9142603113d8668de274b2cb207c69ae0a630e1c) feat: update NVIDIA production to 595.58.03
* [`22fa669`](https://github.com/siderolabs/pkgs/commit/22fa66967bf36b727a004495f0457049313be1f5) feat: update Linux to 6.18.19
* [`03680ae`](https://github.com/siderolabs/pkgs/commit/03680ae6e2e00501115415733a09891a5fd2fc35) feat: update containerd patch verifier role
* [`bdc239e`](https://github.com/siderolabs/pkgs/commit/bdc239e6a293bad5ba274874ceaf5f3d98a62284) feat: enable CHECKPOINT_RESTORE option
</p>
</details>

### Changes from siderolabs/tools
<details><summary>18 commits</summary>
<p>

* [`0f1c859`](https://github.com/siderolabs/tools/commit/0f1c859d7e22e8534ad5de6c6ea99ffbb77a1400) chore: make rekres
* [`5c0c9be`](https://github.com/siderolabs/tools/commit/5c0c9be532cadebc2a94346f1c1a1437c3637be3) chore: update dependencies 2026-06-16
* [`b88d99c`](https://github.com/siderolabs/tools/commit/b88d99c4d556f8b715502bdac873e627a863e9ec) feat: bump OpenSSL to 3.6.3
* [`42c59b9`](https://github.com/siderolabs/tools/commit/42c59b990ed6e95fa3dda7347b7fa5684c37fbb3) feat: bump toolchain to bring in Go 1.26.4
* [`206a4c0`](https://github.com/siderolabs/tools/commit/206a4c0ea091efa8939247069cfeee712da7c077) feat: update dependencies, rework LLVM build
* [`f9f37df`](https://github.com/siderolabs/tools/commit/f9f37df3c44979542901d88690ce93108ef6a037) fix: add proper name for zlib-ng sbom
* [`aa45c41`](https://github.com/siderolabs/tools/commit/aa45c41b733c450b21d7503a978c8b8044ebc2fa) fix: add SBOM for zstd library
* [`808f34f`](https://github.com/siderolabs/tools/commit/808f34f620e698863c509595a60ecf192310bfb1) feat: update Go to 1.26.3
* [`5dfe83d`](https://github.com/siderolabs/tools/commit/5dfe83d244c4c4a6cc104b4f45cd4f76ae2873d8) feat: drop fakeroot and policycoreutils
* [`618fd20`](https://github.com/siderolabs/tools/commit/618fd2061fe885a54014cbe1222cbd3c95471807) feat: add Python wheel package
* [`df3c1b7`](https://github.com/siderolabs/tools/commit/df3c1b7bde417e33e67f4fb43494ff1ecd0b3399) feat: bump dependencies
* [`44ad18c`](https://github.com/siderolabs/tools/commit/44ad18c5a553eb2f728f369a8c56e3c257730da2) feat: bump deps
* [`f3d0dd9`](https://github.com/siderolabs/tools/commit/f3d0dd9ca5c9006ca14890af1ab8a58248ae28d8) fix: renovate configs
* [`4ac4449`](https://github.com/siderolabs/tools/commit/4ac444995923055b5c410dc957579f4b0b308394) feat: update dependencies
* [`027744f`](https://github.com/siderolabs/tools/commit/027744f476f38f0fda9b1fd0ae7fb3aed0ab4ad1) feat: bump OpenSSL to 3.6.2
* [`7067f1f`](https://github.com/siderolabs/tools/commit/7067f1f966cff98c83cf2a4ecfaf06021397d954) feat: update util-linux to 2.41.4
* [`6cb3e56`](https://github.com/siderolabs/tools/commit/6cb3e561ff60abc78cefd570189651c8afdc7121) feat: update Go to 1.26.2
* [`9186c5f`](https://github.com/siderolabs/tools/commit/9186c5ffff2bffa4b92d7377d254faedceba6036) feat: update musl to 1.2.6
</p>
</details>

### Dependency Changes

* **github.com/siderolabs/pkgs**   v1.13.0 -> v1.14.0-alpha.0-88-gea48e8b
* **github.com/siderolabs/tools**  v1.13.0 -> v1.14.0-alpha.0-17-g0f1c859

Previous release can be found at [v1.13.0](https://github.com/siderolabs/extensions/releases/tag/v1.13.0)

## [Talos System Extensions 1.14.0-alpha.1](https://github.com/siderolabs/extensions/releases/tag/v1.14.0-alpha.1) (2026-05-28)

Welcome to the v1.14.0-alpha.1 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://docs.siderolabs.com/talos/v1.14/build-and-extend-talos/custom-images-and-development/system-extensions) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

ctr: 2.3.1
cloudflared: 2026.5.0
px-fuse: bcb1f75c4e7aaa382f6fd2ee2de292e3e2d3c738
util-linux: 2.42.0
tenstorrent: 2.8.0
NVIDIA LTS: 580.159.04
NVIDIA Production: 595.71.05
DRBD: 9.3.2
Amazon ENA: 2.17.0
xdma-driver: afea0d5
crun: 1.27.1
gvisor: 20260427.0
kata-containers: 3.31.0
spin: 0.24.0
netbird: 0.71.2
newt: 1.12.5
mdadm: 4.6
qemu-guest-agent: 11.0.0
ZFS: 2.4.2
linux-firmware: 20260519
intel-ucode: 20260512
cloud-provider-aws: v1.36.0
lldpd: 1.0.22
tailscale: 1.98.2


### Contributors

* Andrey Smirnov
* Noel Georgi
* Mateusz Urbanek
* Lukasz Raczylo
* Ansgar Dahlen
* Edward Sammut Alessi
* Daniil Kivenko
* Galen Abell
* OrbisAI Security
* Vassil Iordanov
* YANG JOO WOONG
* appkins
* imusmanmalik
* sam

### Changes
<details><summary>42 commits</summary>
<p>

* [`f7d9773`](https://github.com/siderolabs/extensions/commit/f7d9773559035718f3f51d9d6ab6bc7d12f09f52) chore: sync pkgs/tools to match Talos main
* [`8ee3fc5`](https://github.com/siderolabs/extensions/commit/8ee3fc5533a166ce00748051e5c63050266e3d39) feat: add harbor-credential-provider extension
* [`e25da7f`](https://github.com/siderolabs/extensions/commit/e25da7fd6fc7a68fb4fb30355c4c6598278796bb) chore: update tools, pkgs, extensions
* [`0b765a1`](https://github.com/siderolabs/extensions/commit/0b765a11c529cd862db56716a3eb4a23d3e6ac64) fix: drop phonet module
* [`126ef5d`](https://github.com/siderolabs/extensions/commit/126ef5d573310af1cf8819a16cf7fadf1e4e950f) fix: nvme-cli install path
* [`0d2ef77`](https://github.com/siderolabs/extensions/commit/0d2ef77373c9a3cc819377c3fd29d2516210ecbc) docs: add a note on rpcbind listening on all interfaces
* [`e67c9ea`](https://github.com/siderolabs/extensions/commit/e67c9ea79d18a8e79f8d776d32e7bd2c4ec5328c) feat: update ZFS & NVIDIA LTS
* [`1b6d4d3`](https://github.com/siderolabs/extensions/commit/1b6d4d3af90cc0ae757c3e7f8f027ebc51c9f978) feat: update intel ucode to 20260512
* [`e045f20`](https://github.com/siderolabs/extensions/commit/e045f20ef51fcc6f55912564128db40748411eb9) chore: small cleanups
* [`93e1668`](https://github.com/siderolabs/extensions/commit/93e166845928e6b74d47bcc02e558b59de2258f4) fix: add missing ldconfig step fabricmanager production
* [`6bcd249`](https://github.com/siderolabs/extensions/commit/6bcd2497c650b76571a2e6fa8ba2bc6c0b2e8db8) fix: nvidia-fabricmanager missing libz dependency
* [`2d752ea`](https://github.com/siderolabs/extensions/commit/2d752ea37bef986c41bc7fbf9231fb2fc2a325db) feat: update Go to 1.26.3
* [`a2632a3`](https://github.com/siderolabs/extensions/commit/a2632a397d3cee6f279649fff0c3d3299c2cedbc) feat: add btrfsprogs (userspace tools) to btrfs extensions
* [`4cc7808`](https://github.com/siderolabs/extensions/commit/4cc7808caf35a3c591a3fae3ae54b4e0fd5e0d79) feat: bump dependencies
* [`d57047e`](https://github.com/siderolabs/extensions/commit/d57047e698831acdcc66de8f4dd0dd95f6047f89) feat: allow bird to start in maintenance mode
* [`f599887`](https://github.com/siderolabs/extensions/commit/f5998878b9fb39d9f242cb7c1dc19f049e3598fb) feat: sync pkgs/tools
* [`2a533b1`](https://github.com/siderolabs/extensions/commit/2a533b16f4a675a6ff35b2e42f6b62304919153b) feat: update DRBD to 9.3.2
* [`582f9a8`](https://github.com/siderolabs/extensions/commit/582f9a89b94efbc2cccd3e740c1528187bd57d63) feat: update NVIDIA drivers
* [`3698471`](https://github.com/siderolabs/extensions/commit/369847173907c1ed6094b09c111061461dd86137) fix: install iptables correctly into tailscale extension
* [`dade5d9`](https://github.com/siderolabs/extensions/commit/dade5d9a4efdad42a3287954afc0e59755d783b1) feat: promote multitpath-tools to extra, bump version
* [`d64b3c1`](https://github.com/siderolabs/extensions/commit/d64b3c1998cb0bb398a3ecf8f6d96c16efcc539f) release(v1.14.0-alpha.0): prepare release
* [`7aabff3`](https://github.com/siderolabs/extensions/commit/7aabff30a3e15ceb6f440d2868b79ba12e8cd448) chore: update tools and pkgs version
* [`74431c0`](https://github.com/siderolabs/extensions/commit/74431c05c96554e5bef81b5ad2c8603aca320ad7) chore: bump metal-agent to 0.1.5
* [`fe0a99c`](https://github.com/siderolabs/extensions/commit/fe0a99c0042c9b5fcd5dba01aacd05a661fabb04) chore: rekres
* [`2f45d7c`](https://github.com/siderolabs/extensions/commit/2f45d7ccb006554421677d49e07086447a5e354c) docs: fix setup key variable name in README
* [`66f49bb`](https://github.com/siderolabs/extensions/commit/66f49bbb5706b0aa75791b80f1db6c669ecc6f38) chore: sync pkgs & tools
* [`7871fc2`](https://github.com/siderolabs/extensions/commit/7871fc2f462e75ef3b4d0ed743fe012eedb11372) fix: grype scans
* [`07b4337`](https://github.com/siderolabs/extensions/commit/07b43374f68816a3d78c46e4689df8a7d6c79d97) fix: enable for real joydev & uinput extensions
* [`c5ef7eb`](https://github.com/siderolabs/extensions/commit/c5ef7eb00e02973375441fe8709564b10af7e7e2) feat: add uhid and joydev extensions
* [`3670607`](https://github.com/siderolabs/extensions/commit/36706070f7a95e55f3e94a6e909fc393bed35173) feat: update pkgs to pull in Linux firmware 20260410
* [`26dae82`](https://github.com/siderolabs/extensions/commit/26dae82e3846bf6b93fed0ae29ae88f4fdfc0a44) feat(ci): add extensions duplicate finder
* [`a9a1e7d`](https://github.com/siderolabs/extensions/commit/a9a1e7dd9e8c759b365cf8fa0c8bc65be10174f8) chore: update dependencies
* [`f525338`](https://github.com/siderolabs/extensions/commit/f52533829cfb52ec560e957ab5d5e03e25bc1ad1) chore: rekres
* [`fdd0258`](https://github.com/siderolabs/extensions/commit/fdd02585f835159c1266f1b141f67423e3450d2a) feat: nvidia extension rework
* [`5a0db53`](https://github.com/siderolabs/extensions/commit/5a0db5378c1f396448c1e339a8fd19e6c0326a8e) feat: allow more nvidia and nvme files from extensions
* [`77208fd`](https://github.com/siderolabs/extensions/commit/77208fd162d3bd429f0245c9529ce0db4ddee91b) feat: allow glibc ld files in etc
* [`ddd4720`](https://github.com/siderolabs/extensions/commit/ddd47209fb6a55616b7c81df2547c948a5f727f9) feat: reenable netbird
* [`62d2176`](https://github.com/siderolabs/extensions/commit/62d2176758a959c63649612efb896876a623665d) fix: netbird config to a persistent location
* [`5aeaf4e`](https://github.com/siderolabs/extensions/commit/5aeaf4e774be4b35feb8c522bfce01014e503591) fix: export zpools on zfs shutdown
* [`b28a70d`](https://github.com/siderolabs/extensions/commit/b28a70da13f61b8c90be579d359a418d15beb95d) fix: disable NVIDIA GPU check while building the driver
* [`faa5ccd`](https://github.com/siderolabs/extensions/commit/faa5ccd7eba9a203944912f120ee4af07e287f6a) feat: update musl to 1.2.6
* [`a6b6bb9`](https://github.com/siderolabs/extensions/commit/a6b6bb91551623d266877df4dda5600c759e74a7) feat: update NVIDIA production to 595.58.03
</p>
</details>

### Changes since v1.14.0-alpha.0
<details><summary>20 commits</summary>
<p>

* [`f7d9773`](https://github.com/siderolabs/extensions/commit/f7d9773559035718f3f51d9d6ab6bc7d12f09f52) chore: sync pkgs/tools to match Talos main
* [`8ee3fc5`](https://github.com/siderolabs/extensions/commit/8ee3fc5533a166ce00748051e5c63050266e3d39) feat: add harbor-credential-provider extension
* [`e25da7f`](https://github.com/siderolabs/extensions/commit/e25da7fd6fc7a68fb4fb30355c4c6598278796bb) chore: update tools, pkgs, extensions
* [`0b765a1`](https://github.com/siderolabs/extensions/commit/0b765a11c529cd862db56716a3eb4a23d3e6ac64) fix: drop phonet module
* [`126ef5d`](https://github.com/siderolabs/extensions/commit/126ef5d573310af1cf8819a16cf7fadf1e4e950f) fix: nvme-cli install path
* [`0d2ef77`](https://github.com/siderolabs/extensions/commit/0d2ef77373c9a3cc819377c3fd29d2516210ecbc) docs: add a note on rpcbind listening on all interfaces
* [`e67c9ea`](https://github.com/siderolabs/extensions/commit/e67c9ea79d18a8e79f8d776d32e7bd2c4ec5328c) feat: update ZFS & NVIDIA LTS
* [`1b6d4d3`](https://github.com/siderolabs/extensions/commit/1b6d4d3af90cc0ae757c3e7f8f027ebc51c9f978) feat: update intel ucode to 20260512
* [`e045f20`](https://github.com/siderolabs/extensions/commit/e045f20ef51fcc6f55912564128db40748411eb9) chore: small cleanups
* [`93e1668`](https://github.com/siderolabs/extensions/commit/93e166845928e6b74d47bcc02e558b59de2258f4) fix: add missing ldconfig step fabricmanager production
* [`6bcd249`](https://github.com/siderolabs/extensions/commit/6bcd2497c650b76571a2e6fa8ba2bc6c0b2e8db8) fix: nvidia-fabricmanager missing libz dependency
* [`2d752ea`](https://github.com/siderolabs/extensions/commit/2d752ea37bef986c41bc7fbf9231fb2fc2a325db) feat: update Go to 1.26.3
* [`a2632a3`](https://github.com/siderolabs/extensions/commit/a2632a397d3cee6f279649fff0c3d3299c2cedbc) feat: add btrfsprogs (userspace tools) to btrfs extensions
* [`4cc7808`](https://github.com/siderolabs/extensions/commit/4cc7808caf35a3c591a3fae3ae54b4e0fd5e0d79) feat: bump dependencies
* [`d57047e`](https://github.com/siderolabs/extensions/commit/d57047e698831acdcc66de8f4dd0dd95f6047f89) feat: allow bird to start in maintenance mode
* [`f599887`](https://github.com/siderolabs/extensions/commit/f5998878b9fb39d9f242cb7c1dc19f049e3598fb) feat: sync pkgs/tools
* [`2a533b1`](https://github.com/siderolabs/extensions/commit/2a533b16f4a675a6ff35b2e42f6b62304919153b) feat: update DRBD to 9.3.2
* [`582f9a8`](https://github.com/siderolabs/extensions/commit/582f9a89b94efbc2cccd3e740c1528187bd57d63) feat: update NVIDIA drivers
* [`3698471`](https://github.com/siderolabs/extensions/commit/369847173907c1ed6094b09c111061461dd86137) fix: install iptables correctly into tailscale extension
* [`dade5d9`](https://github.com/siderolabs/extensions/commit/dade5d9a4efdad42a3287954afc0e59755d783b1) feat: promote multitpath-tools to extra, bump version
</p>
</details>

### Changes from siderolabs/pkgs
<details><summary>71 commits</summary>
<p>

* [`f9134e5`](https://github.com/siderolabs/pkgs/commit/f9134e53a1cb2eb9555753e7206c7cb80178dd7c) fix: enable CONFIG_BCM2712_MIP as built-in in arm64 kernel config
* [`285c6ae`](https://github.com/siderolabs/pkgs/commit/285c6ae7cca6a6f2f3d44f0c7362f0991b4ba9b5) fix: set usermode static helper to machine
* [`bd2a754`](https://github.com/siderolabs/pkgs/commit/bd2a754171fff6eac35fa9de1bf02eb1df16fac1) feat: pre-generate drbd patches using spatch out of tree
* [`898844e`](https://github.com/siderolabs/pkgs/commit/898844e7da04836dfeda8cc7ca7335bef3ca415a) feat: update Linux to 6.18.33
* [`a8dfbf7`](https://github.com/siderolabs/pkgs/commit/a8dfbf7c0e8c490a4c0cd461ebf251af6654fdd0) fix: disable kernel modprobe path
* [`c542950`](https://github.com/siderolabs/pkgs/commit/c542950c046bfd7d90a34c708a00d955db8c2c9a) fix: pull in tools with zstd sbom
* [`c0ec8f3`](https://github.com/siderolabs/pkgs/commit/c0ec8f389155de453b92a6184bea2dccc831573a) feat: enable PPP and INFINIBAND_BNXT_RE
* [`c62c4e1`](https://github.com/siderolabs/pkgs/commit/c62c4e1fb164b02ad941721c6dd50c9706e1156e) feat: update containerd to 2.3.1
* [`270f9f8`](https://github.com/siderolabs/pkgs/commit/270f9f821d1f7d18b4cc229f4c8e0e7f759bd96b) chore: update deps
* [`4f7feb4`](https://github.com/siderolabs/pkgs/commit/4f7feb4103eab8ab0d6eeb04e34a9dc3cf07067c) feat: enable more options for CRI-U checkpoint/restore
* [`87994f7`](https://github.com/siderolabs/pkgs/commit/87994f7fce1012efe898688d7dcc9a80c3637b1b) feat: move autoloadable stuff as modules
* [`80c27f3`](https://github.com/siderolabs/pkgs/commit/80c27f3295b832e44f897681a0eb0218adfe88cb) fix: drop legacy network protocols
* [`fbb7360`](https://github.com/siderolabs/pkgs/commit/fbb73601696a73ed0de65ef95a1c182f65d7afc9) feat: drop legacy iptables/ebtables support
* [`eac5f86`](https://github.com/siderolabs/pkgs/commit/eac5f865f69f8fbedbf5ade03adb17d2c4200c89) feat: bump kernel 6.18.32
* [`d616f6c`](https://github.com/siderolabs/pkgs/commit/d616f6cc9260e3b167e98c66e13f7f39f2fb64c8) feat: update Linux to 6.18.31
* [`02bcfce`](https://github.com/siderolabs/pkgs/commit/02bcfced0848d0d4c066aed993171f40415e1d72) fix: macb silent TX stall on BCM2712/RP1 (v2 patches from netdev)
* [`12ca698`](https://github.com/siderolabs/pkgs/commit/12ca69857d8a71788708753a8da26e8e2ab11983) feat: update ZFS & NVIDIA LTS
* [`9fff943`](https://github.com/siderolabs/pkgs/commit/9fff9435215dc6eb6b96fea566b3aea7f9bda2a7) feat: update Linux to 6.18.30
* [`c5a1685`](https://github.com/siderolabs/pkgs/commit/c5a168538eac21a4b4cfab4cd2c08eb8fdcd05af) feat: move HWMON as modules
* [`b2a45fb`](https://github.com/siderolabs/pkgs/commit/b2a45fb2569aa7cf4b48700d8edf14a4a0728612) feat: move CONFIG_INTEL_IOATDMA as a module
* [`ea8d35f`](https://github.com/siderolabs/pkgs/commit/ea8d35f8a099027960a91dba1a0bbb90415575b9) feat: move ACPI device drivers as modules
* [`501ba58`](https://github.com/siderolabs/pkgs/commit/501ba580184ae4581503628a591e4fc6181e9dd0) feat: move HID quirks as modules
* [`b35312c`](https://github.com/siderolabs/pkgs/commit/b35312c50f460b06d5eaab6c80d2af8fa469de9e) feat: move PS/2 mouse drivers as modules
* [`3a5d9d7`](https://github.com/siderolabs/pkgs/commit/3a5d9d79db30c7659e90b1a35616ec677b766e65) feat: move IPMI driver to be a module
* [`792a69a`](https://github.com/siderolabs/pkgs/commit/792a69a0fbc3f86ea64340eb511e139e2db793a0) feat: disable AGP drivers
* [`99990b4`](https://github.com/siderolabs/pkgs/commit/99990b4b572dcdde7aac145f7a761dce04829eae) feat: move Hyper-V drivers as modules
* [`fb697d6`](https://github.com/siderolabs/pkgs/commit/fb697d66ae2cf7d7c4be8b2d85c3ef5fa90267e4) feat: move Xen frontend drivers as modules
* [`1df1713`](https://github.com/siderolabs/pkgs/commit/1df171313352ca866e8a8c43ee19974897c46630) feat: move ATA / MMC controllers as modules
* [`f7f9341`](https://github.com/siderolabs/pkgs/commit/f7f93412d618d0790e23d58b7ba2d9fd982f320b) feat: move USB class drivers as modules
* [`ba873e9`](https://github.com/siderolabs/pkgs/commit/ba873e9c4716d4e55199f5903b02bf407fdb52aa) feat: move USB host controllers as modules
* [`8f25baa`](https://github.com/siderolabs/pkgs/commit/8f25baadeed5447c2246f4cd1253f39837903c79) feat: move virtio bus stuff as modules
* [`d0c5480`](https://github.com/siderolabs/pkgs/commit/d0c548047d258834d43c64159edb3d079cbefea4) feat: bump kernel to 6.18.29
* [`dfb09f0`](https://github.com/siderolabs/pkgs/commit/dfb09f02d0b87fb2361331733380e64653396e24) feat: bump kernel 6.18.28
* [`c97bc24`](https://github.com/siderolabs/pkgs/commit/c97bc24ea16ab8a66b9ea0478a41b1e421cadfd1) feat: update Go to 1.26.3
* [`dfe8926`](https://github.com/siderolabs/pkgs/commit/dfe8926a029f6360b27afbd0bb0367358b847210) feat: add btrfsprogs
* [`06ff9dc`](https://github.com/siderolabs/pkgs/commit/06ff9dcde8e75e7ccbc7f4b705d4ec220fed0e2d) feat: update Linux to 6.18.27
* [`2265fc9`](https://github.com/siderolabs/pkgs/commit/2265fc968f5dcf30fabe7270930f8b6dece744e3) feat(kernel): backport two PCI bridge realloc fixes from v6.19
* [`5a21d99`](https://github.com/siderolabs/pkgs/commit/5a21d99a6d47a27f3b0a250a76a830e929a608de) feat: bump dependencies
* [`cb3f406`](https://github.com/siderolabs/pkgs/commit/cb3f4069708650a9e4add8f5203d29fbb30c7ca7) feat: update containerd to 2.3.0
* [`e192574`](https://github.com/siderolabs/pkgs/commit/e192574207d1093e9a43a723309b30d028c31b8c) feat: update Linux to 6.18.26
* [`e5e6cb8`](https://github.com/siderolabs/pkgs/commit/e5e6cb816acb97ddca2b1f0ed64897eac0a3eb07) feat: update DRBD to 9.3.2
* [`77538b1`](https://github.com/siderolabs/pkgs/commit/77538b1543a3c2c6ffadd587c47930b96c3b8517) feat: update NVIDIA drivers
* [`adeaafc`](https://github.com/siderolabs/pkgs/commit/adeaafc45f6a87259b51d452a44d279a1d48b0da) feat: preserve System.map on kernel builds
* [`c77f985`](https://github.com/siderolabs/pkgs/commit/c77f9851d2c9e4ac90639d392eeaf27d8319fb0b) fix: disable legacy framebuffer drivers
* [`8f3ef77`](https://github.com/siderolabs/pkgs/commit/8f3ef7751868f62e153f5a679702b3f2c4634c30) fix: enable safesetid LSM
* [`f82d3af`](https://github.com/siderolabs/pkgs/commit/f82d3afec43ef086b1b06b163b94d119e88fc3a3) fix: disable CONFIG_DEVPORT
* [`b189a96`](https://github.com/siderolabs/pkgs/commit/b189a96319de60a6d3cd2261ee7d7c3dad6f3657) fix: disable crypto user API
* [`9a718f6`](https://github.com/siderolabs/pkgs/commit/9a718f6a64aaeb260a9e5182c93817676beff270) docs: list net macb silent TX stall fixes in kernel/build/patches/README.md
* [`ca3599f`](https://github.com/siderolabs/pkgs/commit/ca3599f4b801dfe0218ae0486bbcc0e26761b103) fix: macb silent TX stall on BCM2712/RP1 (RFC patches from netdev)
* [`6a53a93`](https://github.com/siderolabs/pkgs/commit/6a53a933d1b9bf3c3e3d9fae8d7bc3e9021d418e) feat: bump kernel to 6.18.25
* [`f567bce`](https://github.com/siderolabs/pkgs/commit/f567bced2b6b5517cf70a5e925995e2dcdcd8444) feat: disable more stuff in Kconfig
* [`ffd9790`](https://github.com/siderolabs/pkgs/commit/ffd97909dd732c3ba8520ea4354ab2ecf07e8ba9) feat: bump kernel to 6.18.24
* [`b7c709a`](https://github.com/siderolabs/pkgs/commit/b7c709add255e09b3b1101abad06b4f3b17952cd) feat: bump deps
* [`e5e5b3c`](https://github.com/siderolabs/pkgs/commit/e5e5b3c0e65911069be6a62326fea677baac7245) feat: update Linux to 6.18.23
* [`1a4cd20`](https://github.com/siderolabs/pkgs/commit/1a4cd203fddcb04610bcf933c1f9058d94744863) fix: renovate config
* [`d0ed6ed`](https://github.com/siderolabs/pkgs/commit/d0ed6ed134c4aca27b4c8ef9dfc87476905487d4) feat: update dependencies
* [`6ea49c7`](https://github.com/siderolabs/pkgs/commit/6ea49c7264baf6948e8b793f0b8c1306f71efe5a) fix: support disabling module signature verification
* [`6520ec4`](https://github.com/siderolabs/pkgs/commit/6520ec481c215cbfcd44996e07cdb87057f12c71) feat: update containerd to 2.2.3
* [`37ce992`](https://github.com/siderolabs/pkgs/commit/37ce992e6a7d576fce9432fcf30fb7a656056d89) feat: enable CONFIG_UHID and CONFIG_INPUT_JOYDEV as modules
* [`cddd934`](https://github.com/siderolabs/pkgs/commit/cddd934ff6704bce64fe5861518d40801d6574f4) feat: update backportable dependencies
* [`32e4077`](https://github.com/siderolabs/pkgs/commit/32e4077a095576ac5b0f32fb08fd7601ccf4f30f) feat: update OpenSSL
* [`2d241e7`](https://github.com/siderolabs/pkgs/commit/2d241e7ec587a16fcf16aac8ad2ed47dfa38253b) feat: update Go to 1.26.2 and small deps updates
* [`7f540ce`](https://github.com/siderolabs/pkgs/commit/7f540ce7f367484cd44eb1d5ce25b59cf1cd1dce) feat: disable dynamic SCS
* [`3bef043`](https://github.com/siderolabs/pkgs/commit/3bef04361931a686d163a0c3cc76165f1059b838) feat: update runc to 1.4.2
* [`c6e6f10`](https://github.com/siderolabs/pkgs/commit/c6e6f1004e9f2947e0aea42a0baee197e745576f) feat: update Linux to 6.18.21
* [`a9e8afa`](https://github.com/siderolabs/pkgs/commit/a9e8afa610b325c5cbc6470bc62be92849dc5b88) fix: libarchive install prefix
* [`e4d0113`](https://github.com/siderolabs/pkgs/commit/e4d0113483e8c1920efc74037a10a82757493560) feat: update for musl 1.2.6
* [`9142603`](https://github.com/siderolabs/pkgs/commit/9142603113d8668de274b2cb207c69ae0a630e1c) feat: update NVIDIA production to 595.58.03
* [`22fa669`](https://github.com/siderolabs/pkgs/commit/22fa66967bf36b727a004495f0457049313be1f5) feat: update Linux to 6.18.19
* [`03680ae`](https://github.com/siderolabs/pkgs/commit/03680ae6e2e00501115415733a09891a5fd2fc35) feat: update containerd patch verifier role
* [`bdc239e`](https://github.com/siderolabs/pkgs/commit/bdc239e6a293bad5ba274874ceaf5f3d98a62284) feat: enable CHECKPOINT_RESTORE option
</p>
</details>

### Changes from siderolabs/tools
<details><summary>13 commits</summary>
<p>

* [`f9f37df`](https://github.com/siderolabs/tools/commit/f9f37df3c44979542901d88690ce93108ef6a037) fix: add proper name for zlib-ng sbom
* [`aa45c41`](https://github.com/siderolabs/tools/commit/aa45c41b733c450b21d7503a978c8b8044ebc2fa) fix: add SBOM for zstd library
* [`808f34f`](https://github.com/siderolabs/tools/commit/808f34f620e698863c509595a60ecf192310bfb1) feat: update Go to 1.26.3
* [`5dfe83d`](https://github.com/siderolabs/tools/commit/5dfe83d244c4c4a6cc104b4f45cd4f76ae2873d8) feat: drop fakeroot and policycoreutils
* [`618fd20`](https://github.com/siderolabs/tools/commit/618fd2061fe885a54014cbe1222cbd3c95471807) feat: add Python wheel package
* [`df3c1b7`](https://github.com/siderolabs/tools/commit/df3c1b7bde417e33e67f4fb43494ff1ecd0b3399) feat: bump dependencies
* [`44ad18c`](https://github.com/siderolabs/tools/commit/44ad18c5a553eb2f728f369a8c56e3c257730da2) feat: bump deps
* [`f3d0dd9`](https://github.com/siderolabs/tools/commit/f3d0dd9ca5c9006ca14890af1ab8a58248ae28d8) fix: renovate configs
* [`4ac4449`](https://github.com/siderolabs/tools/commit/4ac444995923055b5c410dc957579f4b0b308394) feat: update dependencies
* [`027744f`](https://github.com/siderolabs/tools/commit/027744f476f38f0fda9b1fd0ae7fb3aed0ab4ad1) feat: bump OpenSSL to 3.6.2
* [`7067f1f`](https://github.com/siderolabs/tools/commit/7067f1f966cff98c83cf2a4ecfaf06021397d954) feat: update util-linux to 2.41.4
* [`6cb3e56`](https://github.com/siderolabs/tools/commit/6cb3e561ff60abc78cefd570189651c8afdc7121) feat: update Go to 1.26.2
* [`9186c5f`](https://github.com/siderolabs/tools/commit/9186c5ffff2bffa4b92d7377d254faedceba6036) feat: update musl to 1.2.6
</p>
</details>

### Dependency Changes

* **github.com/siderolabs/pkgs**   v1.13.0 -> v1.14.0-alpha.0-69-gf9134e5
* **github.com/siderolabs/tools**  v1.13.0 -> v1.14.0-alpha.0-12-gf9f37df

Previous release can be found at [v1.13.0](https://github.com/siderolabs/extensions/releases/tag/v1.13.0)

## [Talos System Extensions 1.14.0-alpha.0](https://github.com/siderolabs/extensions/releases/tag/v1.14.0-alpha.0) (2026-04-29)

Welcome to the v1.14.0-alpha.0 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://docs.siderolabs.com/talos/v1.14/build-and-extend-talos/custom-images-and-development/system-extensions) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

ctr: 2.2.3
px-fuse: bcb1f75c4e7aaa382f6fd2ee2de292e3e2d3c738
util-linux: 2.42.0
tenstorrent: 2.8.0


### Contributors

* Andrey Smirnov
* Noel Georgi
* Ansgar Dahlen
* Edward Sammut Alessi
* Mateusz Urbanek
* Galen Abell
* Vassil Iordanov
* sam

### Changes
<details><summary>21 commits</summary>
<p>

* [`7aabff3`](https://github.com/siderolabs/extensions/commit/7aabff30a3e15ceb6f440d2868b79ba12e8cd448) chore: update tools and pkgs version
* [`74431c0`](https://github.com/siderolabs/extensions/commit/74431c05c96554e5bef81b5ad2c8603aca320ad7) chore: bump metal-agent to 0.1.5
* [`fe0a99c`](https://github.com/siderolabs/extensions/commit/fe0a99c0042c9b5fcd5dba01aacd05a661fabb04) chore: rekres
* [`2f45d7c`](https://github.com/siderolabs/extensions/commit/2f45d7ccb006554421677d49e07086447a5e354c) docs: fix setup key variable name in README
* [`66f49bb`](https://github.com/siderolabs/extensions/commit/66f49bbb5706b0aa75791b80f1db6c669ecc6f38) chore: sync pkgs & tools
* [`7871fc2`](https://github.com/siderolabs/extensions/commit/7871fc2f462e75ef3b4d0ed743fe012eedb11372) fix: grype scans
* [`07b4337`](https://github.com/siderolabs/extensions/commit/07b43374f68816a3d78c46e4689df8a7d6c79d97) fix: enable for real joydev & uinput extensions
* [`c5ef7eb`](https://github.com/siderolabs/extensions/commit/c5ef7eb00e02973375441fe8709564b10af7e7e2) feat: add uhid and joydev extensions
* [`3670607`](https://github.com/siderolabs/extensions/commit/36706070f7a95e55f3e94a6e909fc393bed35173) feat: update pkgs to pull in Linux firmware 20260410
* [`26dae82`](https://github.com/siderolabs/extensions/commit/26dae82e3846bf6b93fed0ae29ae88f4fdfc0a44) feat(ci): add extensions duplicate finder
* [`a9a1e7d`](https://github.com/siderolabs/extensions/commit/a9a1e7dd9e8c759b365cf8fa0c8bc65be10174f8) chore: update dependencies
* [`f525338`](https://github.com/siderolabs/extensions/commit/f52533829cfb52ec560e957ab5d5e03e25bc1ad1) chore: rekres
* [`fdd0258`](https://github.com/siderolabs/extensions/commit/fdd02585f835159c1266f1b141f67423e3450d2a) feat: nvidia extension rework
* [`5a0db53`](https://github.com/siderolabs/extensions/commit/5a0db5378c1f396448c1e339a8fd19e6c0326a8e) feat: allow more nvidia and nvme files from extensions
* [`77208fd`](https://github.com/siderolabs/extensions/commit/77208fd162d3bd429f0245c9529ce0db4ddee91b) feat: allow glibc ld files in etc
* [`ddd4720`](https://github.com/siderolabs/extensions/commit/ddd47209fb6a55616b7c81df2547c948a5f727f9) feat: reenable netbird
* [`62d2176`](https://github.com/siderolabs/extensions/commit/62d2176758a959c63649612efb896876a623665d) fix: netbird config to a persistent location
* [`5aeaf4e`](https://github.com/siderolabs/extensions/commit/5aeaf4e774be4b35feb8c522bfce01014e503591) fix: export zpools on zfs shutdown
* [`b28a70d`](https://github.com/siderolabs/extensions/commit/b28a70da13f61b8c90be579d359a418d15beb95d) fix: disable NVIDIA GPU check while building the driver
* [`faa5ccd`](https://github.com/siderolabs/extensions/commit/faa5ccd7eba9a203944912f120ee4af07e287f6a) feat: update musl to 1.2.6
* [`a6b6bb9`](https://github.com/siderolabs/extensions/commit/a6b6bb91551623d266877df4dda5600c759e74a7) feat: update NVIDIA production to 595.58.03
</p>
</details>

### Changes from siderolabs/pkgs
<details><summary>22 commits</summary>
<p>

* [`6a53a93`](https://github.com/siderolabs/pkgs/commit/6a53a933d1b9bf3c3e3d9fae8d7bc3e9021d418e) feat: bump kernel to 6.18.25
* [`f567bce`](https://github.com/siderolabs/pkgs/commit/f567bced2b6b5517cf70a5e925995e2dcdcd8444) feat: disable more stuff in Kconfig
* [`ffd9790`](https://github.com/siderolabs/pkgs/commit/ffd97909dd732c3ba8520ea4354ab2ecf07e8ba9) feat: bump kernel to 6.18.24
* [`b7c709a`](https://github.com/siderolabs/pkgs/commit/b7c709add255e09b3b1101abad06b4f3b17952cd) feat: bump deps
* [`e5e5b3c`](https://github.com/siderolabs/pkgs/commit/e5e5b3c0e65911069be6a62326fea677baac7245) feat: update Linux to 6.18.23
* [`1a4cd20`](https://github.com/siderolabs/pkgs/commit/1a4cd203fddcb04610bcf933c1f9058d94744863) fix: renovate config
* [`d0ed6ed`](https://github.com/siderolabs/pkgs/commit/d0ed6ed134c4aca27b4c8ef9dfc87476905487d4) feat: update dependencies
* [`6ea49c7`](https://github.com/siderolabs/pkgs/commit/6ea49c7264baf6948e8b793f0b8c1306f71efe5a) fix: support disabling module signature verification
* [`6520ec4`](https://github.com/siderolabs/pkgs/commit/6520ec481c215cbfcd44996e07cdb87057f12c71) feat: update containerd to 2.2.3
* [`37ce992`](https://github.com/siderolabs/pkgs/commit/37ce992e6a7d576fce9432fcf30fb7a656056d89) feat: enable CONFIG_UHID and CONFIG_INPUT_JOYDEV as modules
* [`cddd934`](https://github.com/siderolabs/pkgs/commit/cddd934ff6704bce64fe5861518d40801d6574f4) feat: update backportable dependencies
* [`32e4077`](https://github.com/siderolabs/pkgs/commit/32e4077a095576ac5b0f32fb08fd7601ccf4f30f) feat: update OpenSSL
* [`2d241e7`](https://github.com/siderolabs/pkgs/commit/2d241e7ec587a16fcf16aac8ad2ed47dfa38253b) feat: update Go to 1.26.2 and small deps updates
* [`7f540ce`](https://github.com/siderolabs/pkgs/commit/7f540ce7f367484cd44eb1d5ce25b59cf1cd1dce) feat: disable dynamic SCS
* [`3bef043`](https://github.com/siderolabs/pkgs/commit/3bef04361931a686d163a0c3cc76165f1059b838) feat: update runc to 1.4.2
* [`c6e6f10`](https://github.com/siderolabs/pkgs/commit/c6e6f1004e9f2947e0aea42a0baee197e745576f) feat: update Linux to 6.18.21
* [`a9e8afa`](https://github.com/siderolabs/pkgs/commit/a9e8afa610b325c5cbc6470bc62be92849dc5b88) fix: libarchive install prefix
* [`e4d0113`](https://github.com/siderolabs/pkgs/commit/e4d0113483e8c1920efc74037a10a82757493560) feat: update for musl 1.2.6
* [`9142603`](https://github.com/siderolabs/pkgs/commit/9142603113d8668de274b2cb207c69ae0a630e1c) feat: update NVIDIA production to 595.58.03
* [`22fa669`](https://github.com/siderolabs/pkgs/commit/22fa66967bf36b727a004495f0457049313be1f5) feat: update Linux to 6.18.19
* [`03680ae`](https://github.com/siderolabs/pkgs/commit/03680ae6e2e00501115415733a09891a5fd2fc35) feat: update containerd patch verifier role
* [`bdc239e`](https://github.com/siderolabs/pkgs/commit/bdc239e6a293bad5ba274874ceaf5f3d98a62284) feat: enable CHECKPOINT_RESTORE option
</p>
</details>

### Changes from siderolabs/tools
<details><summary>7 commits</summary>
<p>

* [`44ad18c`](https://github.com/siderolabs/tools/commit/44ad18c5a553eb2f728f369a8c56e3c257730da2) feat: bump deps
* [`f3d0dd9`](https://github.com/siderolabs/tools/commit/f3d0dd9ca5c9006ca14890af1ab8a58248ae28d8) fix: renovate configs
* [`4ac4449`](https://github.com/siderolabs/tools/commit/4ac444995923055b5c410dc957579f4b0b308394) feat: update dependencies
* [`027744f`](https://github.com/siderolabs/tools/commit/027744f476f38f0fda9b1fd0ae7fb3aed0ab4ad1) feat: bump OpenSSL to 3.6.2
* [`7067f1f`](https://github.com/siderolabs/tools/commit/7067f1f966cff98c83cf2a4ecfaf06021397d954) feat: update util-linux to 2.41.4
* [`6cb3e56`](https://github.com/siderolabs/tools/commit/6cb3e561ff60abc78cefd570189651c8afdc7121) feat: update Go to 1.26.2
* [`9186c5f`](https://github.com/siderolabs/tools/commit/9186c5ffff2bffa4b92d7377d254faedceba6036) feat: update musl to 1.2.6
</p>
</details>

### Dependency Changes

* **github.com/siderolabs/pkgs**   v1.13.0 -> v1.14.0-alpha.0-20-g6a53a93
* **github.com/siderolabs/tools**  v1.13.0 -> v1.14.0-alpha.0-6-g44ad18c

Previous release can be found at [v1.13.0](https://github.com/siderolabs/extensions/releases/tag/v1.13.0)

## [Talos System Extensions 1.13.0-alpha.2](https://github.com/siderolabs/extensions/releases/tag/v1.13.0-alpha.2) (2026-02-24)

Welcome to the v1.13.0-alpha.2 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.12/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

bird2: 2.18
crun: 1.26
ctr: 2.2.1
glibc: 2.43
ecr-credential-provider: 1.35.0
netbird: 0.64.5
newt: 1.9.0
fuse3: 3.18.1
qemu-guest-agent: 10.2.0
Linux Firmware: 20260221
NVIDIA LTS: 580.126.16
NVIDIA Production: 570.211.01
libnvidia-container: v1.18.2
nvidia-container-toolkit: v1.18.2
DRBD: 9.3.0
gvisor: 20260202.0
Kata containers: 3.26.0
stargz-snapshotter: 0.18.2
cloudflared: 2026.2.0
nebula: 1.10.3
tailscale: 1.94.1
vmtoolsd-guest-agent: 1.5.0
metal-agent: 0.1.4
wolfi-base: 1c56f3ceb1c9929611a1cc7ab7a5fde1ec5df87add282029cd1596b8eae5af67


### Contributors

* Andrey Smirnov
* Mateusz Urbanek
* Noel Georgi
* Dmitrii Sharshakov
* Jean-Francois Roy
* Max Makarov
* Michal Baumgartner
* Serge van Ginderachter
* Thibault VINCENT
* lmacka
* Andras BALI
* Andreas Freund
* Birger Johan Nordølum
* Camillo Rossi
* Camillo Rossi
* Fritz Schaal
* Gregor Gruener
* Jaakko Sirén
* Jan Untersander
* Joakim Nohlgård
* Jonathan Senecal
* Jorik Jonker
* Justin Garrison
* Matthias Riegler
* Nico Berlee
* Utku Ozdemir
* arita
* eseiker
* pranav767
* sam

### Changes
<details><summary>55 commits</summary>
<p>

* [`8b3058b`](https://github.com/siderolabs/extensions/commit/8b3058b1f05328e14e5ac4f13f03b3a6ff37b59f) chore: update deps
* [`42cc888`](https://github.com/siderolabs/extensions/commit/42cc8888d0b4d495a476f3832859c893586b492b) feat: update Linux firmware to 20260221
* [`c2bff8e`](https://github.com/siderolabs/extensions/commit/c2bff8e8d7aa5b27616417e20605fe9123d2bb06) fix: iscsi and rpcbind extensions
* [`95fe5cb`](https://github.com/siderolabs/extensions/commit/95fe5cbeb6d08d6fcf4d62575fa1932c7d485b96) fix: iscsi extension
* [`8f958d7`](https://github.com/siderolabs/extensions/commit/8f958d7de526d8800c5a92ece77941c049ff2d01) feat: add intel-npu extension for IVPU module and firmware
* [`b8da034`](https://github.com/siderolabs/extensions/commit/b8da034616ef6316474af7f9df5f76ba7c3c615c) fix: iscsi extension
* [`b626ae0`](https://github.com/siderolabs/extensions/commit/b626ae0064cb4f6d1fe970dd92eed8345a03306f) feat: bring in go1.26
* [`fb4eb04`](https://github.com/siderolabs/extensions/commit/fb4eb042d710ee402ee5e11e36ec5cebb387aa80) feat: consolidate extension services
* [`7ea3858`](https://github.com/siderolabs/extensions/commit/7ea3858784db53bcbf9ef37faeaf42e87e49919a) feat: update extensions versions for pkgs deps
* [`d2960cd`](https://github.com/siderolabs/extensions/commit/d2960cd02dd222af7b5fb18176f07f611d1e5b1c) feat: update Intel ucode to 20260210
* [`4299bc8`](https://github.com/siderolabs/extensions/commit/4299bc8d810852afa89794c66beb7fe2e60f0ef4) feat: update backportable dependencies
* [`49bf5e4`](https://github.com/siderolabs/extensions/commit/49bf5e494f2b97b8a7463c37d9320244f764b01c) feat: update NVIDIA LTS to 580.126.16
* [`bdbd278`](https://github.com/siderolabs/extensions/commit/bdbd278d6173e08c3e562ddbad9676fd22ed4c7b) feat: update bird2 to 2.18
* [`4e7d253`](https://github.com/siderolabs/extensions/commit/4e7d25396e4c6d923a6b9a75992224d2fef85132) feat: update glibc to 2.43
* [`26b0843`](https://github.com/siderolabs/extensions/commit/26b0843338ebf695458b4e89316b5c9f49387fcb) feat: support SOCI snapshotter's lazy loading mode
* [`604909b`](https://github.com/siderolabs/extensions/commit/604909b126af7142ddfc83d7d2a5e49f34c18d52) chore: update deps
* [`8fb14b3`](https://github.com/siderolabs/extensions/commit/8fb14b3fddfb8881519c7c8f2d614e627d49c6b2) release(v1.13.0-alpha.1): prepare release
* [`958d56f`](https://github.com/siderolabs/extensions/commit/958d56f90bbeb50b7f87c6399d44cee9cf095a4f) chore: update image signer
* [`f864275`](https://github.com/siderolabs/extensions/commit/f8642756389925f428502feea3e6467d15ae2c5b) chore: bump metal-agent version to v0.1.4
* [`b0c7205`](https://github.com/siderolabs/extensions/commit/b0c7205d09f90d1e8d34e11db66793d7500a02e5) chore: update backportable dependencies
* [`7150cfe`](https://github.com/siderolabs/extensions/commit/7150cfeee2b4f8febd113b215a8b2c3ddf5c84f6) chore: update deps
* [`efec352`](https://github.com/siderolabs/extensions/commit/efec3529b796e0166c66bd0aa087bc55e6f8e465) feat: update OpenSSL to 3.6.1
* [`4a2d41f`](https://github.com/siderolabs/extensions/commit/4a2d41f53278cf5996ed8e997c5d26c374566581) fix(multipath-tools): add /run/udev mount for device enumeration
* [`6daf50e`](https://github.com/siderolabs/extensions/commit/6daf50e9b06f594535a591bd3d8fe9ca0c63a36a) feat: add px-fuse module
* [`9f47510`](https://github.com/siderolabs/extensions/commit/9f4751070e356c2edc1fdb8c09f3b4eb16664ada) feat: update dependencies
* [`0efc69a`](https://github.com/siderolabs/extensions/commit/0efc69a21f9710792a7da214a504df6b0dbad92a) feat: update pkgs for DRBD 9.3.0
* [`ce115f0`](https://github.com/siderolabs/extensions/commit/ce115f0216da69a6095640b1b719b58c653c7ed6) chore: update Go to 1.12.6
* [`5b356b5`](https://github.com/siderolabs/extensions/commit/5b356b5f189d39f8f7003509c10712237233946a) feat: bump NVIDIA production/LTS drivers
* [`a265b08`](https://github.com/siderolabs/extensions/commit/a265b085be7af0c49bb95d51c8b88976c1b1a555) feat: update Linux firmware to 20260110
* [`9f80dff`](https://github.com/siderolabs/extensions/commit/9f80dff11c2b42d08bd87c357842d325d888e757) feat: add RKNN Extension
* [`46978a1`](https://github.com/siderolabs/extensions/commit/46978a1ef24dfce54589bbe57e899319b53cdbb3) release(v1.13.0-alpha.0): prepare release
* [`578af7d`](https://github.com/siderolabs/extensions/commit/578af7d73206ba59dc6103aa9276f2a289338461) chore: update tools and pkgs
* [`37abf04`](https://github.com/siderolabs/extensions/commit/37abf04ac8462a75816407064375d006f08e7a97) feat: update dependencies
* [`6905e85`](https://github.com/siderolabs/extensions/commit/6905e85e71a88b2d7375dce1d0cb29c87f618384) feat: update ZFS to 2.4.0
* [`daa3308`](https://github.com/siderolabs/extensions/commit/daa3308984a5d42c642e735106245972fba08b90) feat: bump dependencies
* [`b08fffb`](https://github.com/siderolabs/extensions/commit/b08fffb7ec422cbcb9a1c245fa7db4eb1122071e) chore: update pkgs and rekres
* [`0ee08dd`](https://github.com/siderolabs/extensions/commit/0ee08ddaee758f51d73efa7b2ad2b566e6259948) feat: mellanox-msflint extension
* [`9d2dec3`](https://github.com/siderolabs/extensions/commit/9d2dec34e0d2e85503f64a77648b2132aa696d6a) feat: update ZFS to 2.4.0-rc5
* [`491a383`](https://github.com/siderolabs/extensions/commit/491a383fdb8e6f8974ad4d4d4043156507637309) feat: add bird2 system-extension
* [`bb8ee5b`](https://github.com/siderolabs/extensions/commit/bb8ee5bc2977f2276284bed73825eb26b378f4a4) docs: fix environment variable name for netbird
* [`3f532ce`](https://github.com/siderolabs/extensions/commit/3f532ce0679ef397c899e81a6ee93e1bea7d939b) fix: add `mc.ko` to usb-audio-drivers
* [`96c61c3`](https://github.com/siderolabs/extensions/commit/96c61c34234320e189cf37764ee43b6fe9f00419) fix(nvidia-fabricmanager): memory leak in wrapper
* [`162401e`](https://github.com/siderolabs/extensions/commit/162401e613fe01a1d8aaf3d0c09fa2369de0e13d) feat: update for Linux 6.18
* [`1db4912`](https://github.com/siderolabs/extensions/commit/1db49122c5b579fb0bf05c0edeb6625df24e5aab) feat: add gpio-pinctrl extension for Intel Apollo Lake platforms
* [`f86b2e1`](https://github.com/siderolabs/extensions/commit/f86b2e1646d4b508d211609bb5a1a2e6809a2528) feat: update NVIDIA LTS to 580.105.08
* [`138eefb`](https://github.com/siderolabs/extensions/commit/138eefba8f228e170da584c368e0255f088aa0e8) chore: update ctr version to 2.2.0
* [`394768f`](https://github.com/siderolabs/extensions/commit/394768f06a3e17afbbbc4dd3c1ae43fa75516ac3) chore: update to 1.13 tags
* [`6070d96`](https://github.com/siderolabs/extensions/commit/6070d96fdffb040b0b12a3809cdc51ebc9d59aaf) fix: update pkgs version and rekres
* [`b6327c5`](https://github.com/siderolabs/extensions/commit/b6327c55d202ed69ed746798e726c1b0ab2c32dc) fix: remove tar file
* [`7973fa9`](https://github.com/siderolabs/extensions/commit/7973fa9aa0c54562f4ebed4e8b48cd988865eb91) feat: add multipath-tools and trident-iscsi-tools
* [`ac40996`](https://github.com/siderolabs/extensions/commit/ac40996910bd1308c002c4128f7de22e82ad8f3c) chore: update dependencies
* [`6f10745`](https://github.com/siderolabs/extensions/commit/6f10745e5453817dfe5047532cb90eb78fe1bbb6) chore: update backportable dependencies
* [`edbd5ae`](https://github.com/siderolabs/extensions/commit/edbd5ae78cb1ef8ec110f23a73cef08c095ea9c1) fix: nvidia persistenced on arm64
* [`a979d09`](https://github.com/siderolabs/extensions/commit/a979d093836a3c7ebd99c694d2610a26958729b9) fix(nvidia-fabricmanager): ignore interfaces with isSMDisabled flag set
* [`2f503ed`](https://github.com/siderolabs/extensions/commit/2f503edec0bf6459f8ac8dc9d55987be1229f541) fix: soci snapshotter build
</p>
</details>

### Changes since v1.13.0-alpha.1
<details><summary>16 commits</summary>
<p>

* [`8b3058b`](https://github.com/siderolabs/extensions/commit/8b3058b1f05328e14e5ac4f13f03b3a6ff37b59f) chore: update deps
* [`42cc888`](https://github.com/siderolabs/extensions/commit/42cc8888d0b4d495a476f3832859c893586b492b) feat: update Linux firmware to 20260221
* [`c2bff8e`](https://github.com/siderolabs/extensions/commit/c2bff8e8d7aa5b27616417e20605fe9123d2bb06) fix: iscsi and rpcbind extensions
* [`95fe5cb`](https://github.com/siderolabs/extensions/commit/95fe5cbeb6d08d6fcf4d62575fa1932c7d485b96) fix: iscsi extension
* [`8f958d7`](https://github.com/siderolabs/extensions/commit/8f958d7de526d8800c5a92ece77941c049ff2d01) feat: add intel-npu extension for IVPU module and firmware
* [`b8da034`](https://github.com/siderolabs/extensions/commit/b8da034616ef6316474af7f9df5f76ba7c3c615c) fix: iscsi extension
* [`b626ae0`](https://github.com/siderolabs/extensions/commit/b626ae0064cb4f6d1fe970dd92eed8345a03306f) feat: bring in go1.26
* [`fb4eb04`](https://github.com/siderolabs/extensions/commit/fb4eb042d710ee402ee5e11e36ec5cebb387aa80) feat: consolidate extension services
* [`7ea3858`](https://github.com/siderolabs/extensions/commit/7ea3858784db53bcbf9ef37faeaf42e87e49919a) feat: update extensions versions for pkgs deps
* [`d2960cd`](https://github.com/siderolabs/extensions/commit/d2960cd02dd222af7b5fb18176f07f611d1e5b1c) feat: update Intel ucode to 20260210
* [`4299bc8`](https://github.com/siderolabs/extensions/commit/4299bc8d810852afa89794c66beb7fe2e60f0ef4) feat: update backportable dependencies
* [`49bf5e4`](https://github.com/siderolabs/extensions/commit/49bf5e494f2b97b8a7463c37d9320244f764b01c) feat: update NVIDIA LTS to 580.126.16
* [`bdbd278`](https://github.com/siderolabs/extensions/commit/bdbd278d6173e08c3e562ddbad9676fd22ed4c7b) feat: update bird2 to 2.18
* [`4e7d253`](https://github.com/siderolabs/extensions/commit/4e7d25396e4c6d923a6b9a75992224d2fef85132) feat: update glibc to 2.43
* [`26b0843`](https://github.com/siderolabs/extensions/commit/26b0843338ebf695458b4e89316b5c9f49387fcb) feat: support SOCI snapshotter's lazy loading mode
* [`604909b`](https://github.com/siderolabs/extensions/commit/604909b126af7142ddfc83d7d2a5e49f34c18d52) chore: update deps
</p>
</details>

### Changes from siderolabs/pkgs
<details><summary>69 commits</summary>
<p>

* [`d065c59`](https://github.com/siderolabs/pkgs/commit/d065c5993c5994bc855c2894b5d8ab671c98ee28) feat: update Linux firmware to 20260221
* [`773ea3a`](https://github.com/siderolabs/pkgs/commit/773ea3a035cf01d01228cb95993dec17df77dd2c) feat: update Linux to 6.18.13
* [`6ca02b3`](https://github.com/siderolabs/pkgs/commit/6ca02b3129118749b2da47c5cfd6f25c377c0360) fix: make udev rules read only
* [`520141c`](https://github.com/siderolabs/pkgs/commit/520141cd49b156e3db33496f187360acc85c3e1f) feat: enable kernel irq time accounting
* [`8f6df51`](https://github.com/siderolabs/pkgs/commit/8f6df518459513a107786b7020df3d9546d64e27) feat: enable CONFIG_HID_MULTITOUCH
* [`6934b50`](https://github.com/siderolabs/pkgs/commit/6934b5057f6996997420d43fbe620729c8cf22d5) feat: add patch for Cilium BPF verifier rejection by the kernel
* [`5760aa7`](https://github.com/siderolabs/pkgs/commit/5760aa774e043d121921304863d335db7e9e9adf) feat: enable MLX5 Scalable Functions and TC offload in kernel
* [`c0c8bc5`](https://github.com/siderolabs/pkgs/commit/c0c8bc56eb19aa4b4246c1813ab284b329ee9ffe) feat: enable CONFIG_DRM_ACCEL and IVPU on amd64
* [`b9cc39d`](https://github.com/siderolabs/pkgs/commit/b9cc39dcbbfb79141a644e614fb5e62da3fd93aa) feat: build kernel with Clang and ThinLTO, update Go to 1.26
* [`3327386`](https://github.com/siderolabs/pkgs/commit/33273866b175bd09a1d1bbfd47a41798537cb1b0) chore: drop mellanox-ofed
* [`9013985`](https://github.com/siderolabs/pkgs/commit/9013985d859828105d9e3cd60c08e44fc4e11d07) feat: update dependencies
* [`17196f5`](https://github.com/siderolabs/pkgs/commit/17196f595e7347e1f233cf5c9a1f16d90ce4e04d) feat: update NVIDIA LTS to 580.126.16
* [`8f53ad2`](https://github.com/siderolabs/pkgs/commit/8f53ad27bc7f70f4475cf71cabf7f86b1e20d794) feat: update Linux to 6.18.9
* [`eff5ba0`](https://github.com/siderolabs/pkgs/commit/eff5ba0d0e720ca4e1e2ed58c0719490b7f6826b) feat: enable ip6_gre
* [`605ac0d`](https://github.com/siderolabs/pkgs/commit/605ac0d9cbb88be263618a553bbb1be785af2e97) chore: update deps
* [`7670ff4`](https://github.com/siderolabs/pkgs/commit/7670ff45458bd39f5ca6076ba4eb65f0b68cf2e4) feat: enable NFT_BRIDGE config
* [`dc737a6`](https://github.com/siderolabs/pkgs/commit/dc737a68c470c9498ec11bde09196809355d2463) chore: update kernel
* [`9b118b3`](https://github.com/siderolabs/pkgs/commit/9b118b3d0fe7f0df06a069065b86ab307fef3375) chore: update deps
* [`a63c227`](https://github.com/siderolabs/pkgs/commit/a63c2276eea0013463487cebf95ee35a37c5d9f6) feat: update OpenSSL to v3.6.1
* [`da7ab57`](https://github.com/siderolabs/pkgs/commit/da7ab5776bd1a6c551bfc6fe5919114721da0e1f) feat: add px-fuse pkg
* [`553e0fb`](https://github.com/siderolabs/pkgs/commit/553e0fb70f076a8bc53e283253b30ff819e627ff) feat: enable dm-integrity
* [`15a3cdf`](https://github.com/siderolabs/pkgs/commit/15a3cdf54884d5169895a1ff46682373688ac5e2) feat: update Linux to 6.18.6
* [`b518a19`](https://github.com/siderolabs/pkgs/commit/b518a196de93dd33e70faaff2342f67acb7dc49b) feat: update dependencies
* [`1b4fbf5`](https://github.com/siderolabs/pkgs/commit/1b4fbf56b270d5669116fa0d8f91a3b9495e0d97) feat: update GRUB to 2.14
* [`30bc671`](https://github.com/siderolabs/pkgs/commit/30bc671d4be566ebf60b820edd54000616262e79) fix: enable pinctrl for Raspberry Pi 5
* [`375983f`](https://github.com/siderolabs/pkgs/commit/375983f4685484a8be5796f815629a9a0d8bd146) feat: update Go to 1.25.6
* [`d445c80`](https://github.com/siderolabs/pkgs/commit/d445c8076b7dd18b04f48e0a7e5cc2e50b3064d0) feat: update Linux to 6.18.5
* [`6994400`](https://github.com/siderolabs/pkgs/commit/69944002f9ee681220dcb23031c23ee327e6c1f2) feat: update NVIDIA LTS and production driver versions
* [`05c3d85`](https://github.com/siderolabs/pkgs/commit/05c3d856b7de6eb64af718d7266a5adf15e1224b) feat: update Linux firmware to 20260110
* [`c61b466`](https://github.com/siderolabs/pkgs/commit/c61b466e130015b44962e7ef3bc1e9bec935b1df) feat: enable IT87 hwmon module
* [`ae2572e`](https://github.com/siderolabs/pkgs/commit/ae2572e894a3d8d951418d447ec02f6cc65c8e72) feat: enable IPV6_MROUTE
* [`d6b503e`](https://github.com/siderolabs/pkgs/commit/d6b503e0fe75d52f83d656a3460cb3614b352e51) feat: add RK3588 NPU Support
* [`df4b4c8`](https://github.com/siderolabs/pkgs/commit/df4b4c885d4aabf702ce03bcb341f5b5f3641d76) feat: bump deps
* [`a220898`](https://github.com/siderolabs/pkgs/commit/a2208985bd756ef6366497c5f9768e814b3f7583) feat: add libarchive
* [`c2371b5`](https://github.com/siderolabs/pkgs/commit/c2371b5582836e27b3e80c4404c4ff5fbed90291) feat: enable ZRAM support
* [`ab4d169`](https://github.com/siderolabs/pkgs/commit/ab4d169ad93203ba56b0677a10e78eb3e623762e) feat: add a patch to force uid when populating from a directory
* [`972f44d`](https://github.com/siderolabs/pkgs/commit/972f44d5dae53809ef337544c52c835373439d34) feat: update dependencies
* [`f8eb5b0`](https://github.com/siderolabs/pkgs/commit/f8eb5b02aaebaf76c59e71f57f4a689dc727e769) feat: update Linux to 6.18.2
* [`3fb6291`](https://github.com/siderolabs/pkgs/commit/3fb629109a7e5f9650d0e641ff5076a29c319448) feat: update systemd to 259
* [`59241bd`](https://github.com/siderolabs/pkgs/commit/59241bd58eeb07a18af1c9fc8fffff6365ecca0d) fix: add SBOMs for pigz/igzip
* [`9377c78`](https://github.com/siderolabs/pkgs/commit/9377c786d112b4181f1e373f6e513130f11b7801) feat: optimize decompression for containerd
* [`e8e61ce`](https://github.com/siderolabs/pkgs/commit/e8e61cedbbd687ed958db992e05b5d59e4a8ea60) feat: update containerd to 2.2.1
* [`daa74ba`](https://github.com/siderolabs/pkgs/commit/daa74bab83f91bbc4b6c42625d2953299d5fe20a) feat: support xfs filesystem reproducibility
* [`1f66513`](https://github.com/siderolabs/pkgs/commit/1f665130fbda76478c261dd54e3843c15027c9cd) feat: update OpenZFS to 2.4.0
* [`b209af5`](https://github.com/siderolabs/pkgs/commit/b209af5baf1a67472ef431e5a8b7d48022392a1e) chore: rekres with latest changes
* [`2b806b9`](https://github.com/siderolabs/pkgs/commit/2b806b9b2a7e05b97c2a7e8572e3a8edbd3721d3) feat: bump dependencies
* [`65242fd`](https://github.com/siderolabs/pkgs/commit/65242fd0fef5c9c923aacce23d1655bad0d1b3e3) feat: enable CONFIG_MISC_RP1 in ARM64 config
* [`4daecd8`](https://github.com/siderolabs/pkgs/commit/4daecd8e7b8d87110a9e552a60a5394014294e08) feat: update Linux to 6.18.1
* [`9868a66`](https://github.com/siderolabs/pkgs/commit/9868a66e3c000f505c97ff68e61abac9c9e8e4c9) feat: enable Powercap and Intel RAPL
* [`07883ee`](https://github.com/siderolabs/pkgs/commit/07883eee3729d4d3adaaebcd825452934c3baebb) feat: build and package perf binary
* [`47abca0`](https://github.com/siderolabs/pkgs/commit/47abca0852b9555d88eba61661c65a7f93ec3590) fix: add json support to nftables binary
* [`b961ff8`](https://github.com/siderolabs/pkgs/commit/b961ff898fc9eae68d7f3cea2ca22ff4d0b9c99d) feat: patch containerd 2.2.0 with cgroups fix patch
* [`b7dd7f6`](https://github.com/siderolabs/pkgs/commit/b7dd7f6c809f670f058b78fd3b84f4cb977771cb) feat: add mstflint module
* [`ae53351`](https://github.com/siderolabs/pkgs/commit/ae5335198e009da7b06bc0f0d6f42b0947650fc0) feat: update ZFS to 2.4.0-rc5
* [`b8edf01`](https://github.com/siderolabs/pkgs/commit/b8edf0168171ffc5b87fcd962e37d5c2cd25b687) feat: update CNI plugins to v1.9.0
* [`a57c1b0`](https://github.com/siderolabs/pkgs/commit/a57c1b0c9d143559a87b64fe9570eec39c14a771) feat: enable amd sev-snp
* [`68562c1`](https://github.com/siderolabs/pkgs/commit/68562c1b4cdba656287021a1694440b2a7e4d24d) feat: update Linux to 6.18
* [`6f4ff8c`](https://github.com/siderolabs/pkgs/commit/6f4ff8cc9f57452707588c05e5ca4e80c56548d2) feat: enable Amlogic Meson PCIe controller driver
* [`c41127b`](https://github.com/siderolabs/pkgs/commit/c41127b94d22b9a5cb6b93f49b546f2ff477410c) feat: enable Intel GPIO/Pinctrl kernel modules
* [`4a31ff7`](https://github.com/siderolabs/pkgs/commit/4a31ff7dd5c9266b68abded53a7399cb8102f4e3) feat: update NVIDIA LTS to 580.105.08
* [`3e858d3`](https://github.com/siderolabs/pkgs/commit/3e858d3fa5b2719d8d83397fb89c2ffc91f86615) chore: fork pkgs for Talos 1.13
* [`dcc5aa1`](https://github.com/siderolabs/pkgs/commit/dcc5aa1e71d6b2e9374d41029a2e6de22dbc61ce) feat: update runc to 1.3.4
* [`8b6ae5b`](https://github.com/siderolabs/pkgs/commit/8b6ae5b7fc22c3bb2df4bbe31190ff90b0986e6f) fix: regenerate configs
* [`2992598`](https://github.com/siderolabs/pkgs/commit/29925980896df1978a020505b2b061ffdbd240c7) fix: add missing kernel config entries
* [`c8ea18a`](https://github.com/siderolabs/pkgs/commit/c8ea18a0873f5b31c54d567ef97d8d05634eb506) feat: rekres to alow multiple commits
* [`2ddef8b`](https://github.com/siderolabs/pkgs/commit/2ddef8b65755610fc6dbb3f1fb976a6bc572478f) chore: update dependencies
* [`d1f28e0`](https://github.com/siderolabs/pkgs/commit/d1f28e058972174af9ac819783a69f5f6596b37d) chore: update dependencies
* [`ab253f5`](https://github.com/siderolabs/pkgs/commit/ab253f521d95b30710e258ebb54adbb7b8de8970) feat: enable gpio-fan module
* [`0b10666`](https://github.com/siderolabs/pkgs/commit/0b1066635d9dd255bf0ad936e21099fd4bd03f1e) chore: use ubuntu mirrors
</p>
</details>

### Changes from siderolabs/tools
<details><summary>17 commits</summary>
<p>

* [`9de9770`](https://github.com/siderolabs/tools/commit/9de9770aeffac63ebe0cbd9e02ebe8f77b4a9635) feat: update to Go 1.26
* [`bd4ae8f`](https://github.com/siderolabs/tools/commit/bd4ae8f69c218c05e143a1a04c5710505b8559f2) feat: add LLVM+Clang+LLD toolchain
* [`90bd70c`](https://github.com/siderolabs/tools/commit/90bd70c94cf434ff45dcd71d1f3d9435b8243093) feat: update dependencies
* [`decb988`](https://github.com/siderolabs/tools/commit/decb9887929e8d3b3879d56a984244cfe8ae0213) chore: update deps
* [`ca26e1c`](https://github.com/siderolabs/tools/commit/ca26e1c38cd0a76eb981db4dad2e6caccb0bbe4d) chore: update deps
* [`0281af0`](https://github.com/siderolabs/tools/commit/0281af0545e17c409fb32d8db61a7d9b0ad8b1c2) feat: update OpenSSL to 3.6.1
* [`721ad07`](https://github.com/siderolabs/tools/commit/721ad073f18b41407882727a3f0061e594f6c955) feat: update dependencies
* [`2b3f514`](https://github.com/siderolabs/tools/commit/2b3f514d42a343d98c79a487e80bd4f225a41b70) fix: reproducible build for nasm
* [`98c699e`](https://github.com/siderolabs/tools/commit/98c699eb624d0846455f08db77cc14e446cb6db9) feat: update Go to 1.25.6
* [`cd5eb66`](https://github.com/siderolabs/tools/commit/cd5eb66bb0de4fb468a860e176267c3420b4a3a1) chore: run rekres and update dependencies
* [`896f8b9`](https://github.com/siderolabs/tools/commit/896f8b9c1f88cd190d11b8ef3baa2c36e73d6dfe) fix: add sbom for zlib-ng
* [`543a16f`](https://github.com/siderolabs/tools/commit/543a16fedf7170d8b015ea1391817328205e629a) feat: replace zlib -> zlib-ng, add nasm
* [`b67c1a1`](https://github.com/siderolabs/tools/commit/b67c1a168b302539d2082a5513c4a0130c30e4df) chore: rekres with latest changes
* [`5e087cb`](https://github.com/siderolabs/tools/commit/5e087cbcd158db1ce4f447145bd76a24d07159a1) feat: bump dependencies
* [`da96a27`](https://github.com/siderolabs/tools/commit/da96a2771801627b4715f7a13199aa6846f87732) chore: rekres to fix reproducibility
* [`e283ec8`](https://github.com/siderolabs/tools/commit/e283ec8d3831bb19b26938afb10f4955ea563ce2) feat: update Go to 1.25.5
* [`c38ff0c`](https://github.com/siderolabs/tools/commit/c38ff0c03be69e5cc3795d9dc055896604a3041c) chore: update to 1.13.0-alpha.0 toolchain
</p>
</details>

### Dependency Changes

* **github.com/siderolabs/pkgs**   v1.12.0-23-ge0b78b8 -> v1.13.0-alpha.0-60-gd065c59
* **github.com/siderolabs/tools**  v1.12.0-2-g7d57df0 -> v1.13.0-alpha.0-16-g9de9770

Previous release can be found at [v1.12.0](https://github.com/siderolabs/extensions/releases/tag/v1.12.0)

## [Talos System Extensions 1.13.0-alpha.1](https://github.com/siderolabs/extensions/releases/tag/v1.13.0-alpha.1) (2026-02-03)

Welcome to the v1.13.0-alpha.1 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.12/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

crun: 1.26
ctr: 2.2.1
ecr-credential-provider: 1.35.0
netbird: 0.64.0
newt: 1.8.1
fuse3: 3.18.1
qemu-guest-agent: 10.2.0
Linux Firmware: 20260110
NVIDIA LTS: 580.126.09
NVIDIA Production: 570.211.01
DRBD: 9.3.0
gvisor: 202601112.0
Kata containers: 3.25.0
stargz-snapshotter: 0.18.2
cloudflared: 2026.1.1
nebula: 1.10.2
tailscale: 1.92.5
vmtoolsd-guest-agent: 1.5.0
metal-agent: 0.1.4


### Contributors

* Andrey Smirnov
* Mateusz Urbanek
* Noel Georgi
* Dmitrii Sharshakov
* Jean-Francois Roy
* Serge van Ginderachter
* Thibault VINCENT
* Andras BALI
* Birger Johan Nordølum
* Camillo Rossi
* Camillo Rossi
* Gregor Gruener
* Jaakko Sirén
* Jan Untersander
* Joakim Nohlgård
* Jonathan Senecal
* Jorik Jonker
* Matthias Riegler
* Michal Baumgartner
* Utku Ozdemir
* eseiker
* pranav767
* sam

### Changes
<details><summary>38 commits</summary>
<p>

* [`958d56f`](https://github.com/siderolabs/extensions/commit/958d56f90bbeb50b7f87c6399d44cee9cf095a4f) chore: update image signer
* [`f864275`](https://github.com/siderolabs/extensions/commit/f8642756389925f428502feea3e6467d15ae2c5b) chore: bump metal-agent version to v0.1.4
* [`b0c7205`](https://github.com/siderolabs/extensions/commit/b0c7205d09f90d1e8d34e11db66793d7500a02e5) chore: update backportable dependencies
* [`7150cfe`](https://github.com/siderolabs/extensions/commit/7150cfeee2b4f8febd113b215a8b2c3ddf5c84f6) chore: update deps
* [`efec352`](https://github.com/siderolabs/extensions/commit/efec3529b796e0166c66bd0aa087bc55e6f8e465) feat: update OpenSSL to 3.6.1
* [`4a2d41f`](https://github.com/siderolabs/extensions/commit/4a2d41f53278cf5996ed8e997c5d26c374566581) fix(multipath-tools): add /run/udev mount for device enumeration
* [`6daf50e`](https://github.com/siderolabs/extensions/commit/6daf50e9b06f594535a591bd3d8fe9ca0c63a36a) feat: add px-fuse module
* [`9f47510`](https://github.com/siderolabs/extensions/commit/9f4751070e356c2edc1fdb8c09f3b4eb16664ada) feat: update dependencies
* [`0efc69a`](https://github.com/siderolabs/extensions/commit/0efc69a21f9710792a7da214a504df6b0dbad92a) feat: update pkgs for DRBD 9.3.0
* [`ce115f0`](https://github.com/siderolabs/extensions/commit/ce115f0216da69a6095640b1b719b58c653c7ed6) chore: update Go to 1.12.6
* [`5b356b5`](https://github.com/siderolabs/extensions/commit/5b356b5f189d39f8f7003509c10712237233946a) feat: bump NVIDIA production/LTS drivers
* [`a265b08`](https://github.com/siderolabs/extensions/commit/a265b085be7af0c49bb95d51c8b88976c1b1a555) feat: update Linux firmware to 20260110
* [`9f80dff`](https://github.com/siderolabs/extensions/commit/9f80dff11c2b42d08bd87c357842d325d888e757) feat: add RKNN Extension
* [`46978a1`](https://github.com/siderolabs/extensions/commit/46978a1ef24dfce54589bbe57e899319b53cdbb3) release(v1.13.0-alpha.0): prepare release
* [`578af7d`](https://github.com/siderolabs/extensions/commit/578af7d73206ba59dc6103aa9276f2a289338461) chore: update tools and pkgs
* [`37abf04`](https://github.com/siderolabs/extensions/commit/37abf04ac8462a75816407064375d006f08e7a97) feat: update dependencies
* [`6905e85`](https://github.com/siderolabs/extensions/commit/6905e85e71a88b2d7375dce1d0cb29c87f618384) feat: update ZFS to 2.4.0
* [`daa3308`](https://github.com/siderolabs/extensions/commit/daa3308984a5d42c642e735106245972fba08b90) feat: bump dependencies
* [`b08fffb`](https://github.com/siderolabs/extensions/commit/b08fffb7ec422cbcb9a1c245fa7db4eb1122071e) chore: update pkgs and rekres
* [`0ee08dd`](https://github.com/siderolabs/extensions/commit/0ee08ddaee758f51d73efa7b2ad2b566e6259948) feat: mellanox-msflint extension
* [`9d2dec3`](https://github.com/siderolabs/extensions/commit/9d2dec34e0d2e85503f64a77648b2132aa696d6a) feat: update ZFS to 2.4.0-rc5
* [`491a383`](https://github.com/siderolabs/extensions/commit/491a383fdb8e6f8974ad4d4d4043156507637309) feat: add bird2 system-extension
* [`bb8ee5b`](https://github.com/siderolabs/extensions/commit/bb8ee5bc2977f2276284bed73825eb26b378f4a4) docs: fix environment variable name for netbird
* [`3f532ce`](https://github.com/siderolabs/extensions/commit/3f532ce0679ef397c899e81a6ee93e1bea7d939b) fix: add `mc.ko` to usb-audio-drivers
* [`96c61c3`](https://github.com/siderolabs/extensions/commit/96c61c34234320e189cf37764ee43b6fe9f00419) fix(nvidia-fabricmanager): memory leak in wrapper
* [`162401e`](https://github.com/siderolabs/extensions/commit/162401e613fe01a1d8aaf3d0c09fa2369de0e13d) feat: update for Linux 6.18
* [`1db4912`](https://github.com/siderolabs/extensions/commit/1db49122c5b579fb0bf05c0edeb6625df24e5aab) feat: add gpio-pinctrl extension for Intel Apollo Lake platforms
* [`f86b2e1`](https://github.com/siderolabs/extensions/commit/f86b2e1646d4b508d211609bb5a1a2e6809a2528) feat: update NVIDIA LTS to 580.105.08
* [`138eefb`](https://github.com/siderolabs/extensions/commit/138eefba8f228e170da584c368e0255f088aa0e8) chore: update ctr version to 2.2.0
* [`394768f`](https://github.com/siderolabs/extensions/commit/394768f06a3e17afbbbc4dd3c1ae43fa75516ac3) chore: update to 1.13 tags
* [`6070d96`](https://github.com/siderolabs/extensions/commit/6070d96fdffb040b0b12a3809cdc51ebc9d59aaf) fix: update pkgs version and rekres
* [`b6327c5`](https://github.com/siderolabs/extensions/commit/b6327c55d202ed69ed746798e726c1b0ab2c32dc) fix: remove tar file
* [`7973fa9`](https://github.com/siderolabs/extensions/commit/7973fa9aa0c54562f4ebed4e8b48cd988865eb91) feat: add multipath-tools and trident-iscsi-tools
* [`ac40996`](https://github.com/siderolabs/extensions/commit/ac40996910bd1308c002c4128f7de22e82ad8f3c) chore: update dependencies
* [`6f10745`](https://github.com/siderolabs/extensions/commit/6f10745e5453817dfe5047532cb90eb78fe1bbb6) chore: update backportable dependencies
* [`edbd5ae`](https://github.com/siderolabs/extensions/commit/edbd5ae78cb1ef8ec110f23a73cef08c095ea9c1) fix: nvidia persistenced on arm64
* [`a979d09`](https://github.com/siderolabs/extensions/commit/a979d093836a3c7ebd99c694d2610a26958729b9) fix(nvidia-fabricmanager): ignore interfaces with isSMDisabled flag set
* [`2f503ed`](https://github.com/siderolabs/extensions/commit/2f503edec0bf6459f8ac8dc9d55987be1229f541) fix: soci snapshotter build
</p>
</details>

### Changes since v1.13.0-alpha.0
<details><summary>13 commits</summary>
<p>

* [`958d56f`](https://github.com/siderolabs/extensions/commit/958d56f90bbeb50b7f87c6399d44cee9cf095a4f) chore: update image signer
* [`f864275`](https://github.com/siderolabs/extensions/commit/f8642756389925f428502feea3e6467d15ae2c5b) chore: bump metal-agent version to v0.1.4
* [`b0c7205`](https://github.com/siderolabs/extensions/commit/b0c7205d09f90d1e8d34e11db66793d7500a02e5) chore: update backportable dependencies
* [`7150cfe`](https://github.com/siderolabs/extensions/commit/7150cfeee2b4f8febd113b215a8b2c3ddf5c84f6) chore: update deps
* [`efec352`](https://github.com/siderolabs/extensions/commit/efec3529b796e0166c66bd0aa087bc55e6f8e465) feat: update OpenSSL to 3.6.1
* [`4a2d41f`](https://github.com/siderolabs/extensions/commit/4a2d41f53278cf5996ed8e997c5d26c374566581) fix(multipath-tools): add /run/udev mount for device enumeration
* [`6daf50e`](https://github.com/siderolabs/extensions/commit/6daf50e9b06f594535a591bd3d8fe9ca0c63a36a) feat: add px-fuse module
* [`9f47510`](https://github.com/siderolabs/extensions/commit/9f4751070e356c2edc1fdb8c09f3b4eb16664ada) feat: update dependencies
* [`0efc69a`](https://github.com/siderolabs/extensions/commit/0efc69a21f9710792a7da214a504df6b0dbad92a) feat: update pkgs for DRBD 9.3.0
* [`ce115f0`](https://github.com/siderolabs/extensions/commit/ce115f0216da69a6095640b1b719b58c653c7ed6) chore: update Go to 1.12.6
* [`5b356b5`](https://github.com/siderolabs/extensions/commit/5b356b5f189d39f8f7003509c10712237233946a) feat: bump NVIDIA production/LTS drivers
* [`a265b08`](https://github.com/siderolabs/extensions/commit/a265b085be7af0c49bb95d51c8b88976c1b1a555) feat: update Linux firmware to 20260110
* [`9f80dff`](https://github.com/siderolabs/extensions/commit/9f80dff11c2b42d08bd87c357842d325d888e757) feat: add RKNN Extension
</p>
</details>

### Changes from siderolabs/pkgs
<details><summary>53 commits</summary>
<p>

* [`dc737a6`](https://github.com/siderolabs/pkgs/commit/dc737a68c470c9498ec11bde09196809355d2463) chore: update kernel
* [`9b118b3`](https://github.com/siderolabs/pkgs/commit/9b118b3d0fe7f0df06a069065b86ab307fef3375) chore: update deps
* [`a63c227`](https://github.com/siderolabs/pkgs/commit/a63c2276eea0013463487cebf95ee35a37c5d9f6) feat: update OpenSSL to v3.6.1
* [`da7ab57`](https://github.com/siderolabs/pkgs/commit/da7ab5776bd1a6c551bfc6fe5919114721da0e1f) feat: add px-fuse pkg
* [`553e0fb`](https://github.com/siderolabs/pkgs/commit/553e0fb70f076a8bc53e283253b30ff819e627ff) feat: enable dm-integrity
* [`15a3cdf`](https://github.com/siderolabs/pkgs/commit/15a3cdf54884d5169895a1ff46682373688ac5e2) feat: update Linux to 6.18.6
* [`b518a19`](https://github.com/siderolabs/pkgs/commit/b518a196de93dd33e70faaff2342f67acb7dc49b) feat: update dependencies
* [`1b4fbf5`](https://github.com/siderolabs/pkgs/commit/1b4fbf56b270d5669116fa0d8f91a3b9495e0d97) feat: update GRUB to 2.14
* [`30bc671`](https://github.com/siderolabs/pkgs/commit/30bc671d4be566ebf60b820edd54000616262e79) fix: enable pinctrl for Raspberry Pi 5
* [`375983f`](https://github.com/siderolabs/pkgs/commit/375983f4685484a8be5796f815629a9a0d8bd146) feat: update Go to 1.25.6
* [`d445c80`](https://github.com/siderolabs/pkgs/commit/d445c8076b7dd18b04f48e0a7e5cc2e50b3064d0) feat: update Linux to 6.18.5
* [`6994400`](https://github.com/siderolabs/pkgs/commit/69944002f9ee681220dcb23031c23ee327e6c1f2) feat: update NVIDIA LTS and production driver versions
* [`05c3d85`](https://github.com/siderolabs/pkgs/commit/05c3d856b7de6eb64af718d7266a5adf15e1224b) feat: update Linux firmware to 20260110
* [`c61b466`](https://github.com/siderolabs/pkgs/commit/c61b466e130015b44962e7ef3bc1e9bec935b1df) feat: enable IT87 hwmon module
* [`ae2572e`](https://github.com/siderolabs/pkgs/commit/ae2572e894a3d8d951418d447ec02f6cc65c8e72) feat: enable IPV6_MROUTE
* [`d6b503e`](https://github.com/siderolabs/pkgs/commit/d6b503e0fe75d52f83d656a3460cb3614b352e51) feat: add RK3588 NPU Support
* [`df4b4c8`](https://github.com/siderolabs/pkgs/commit/df4b4c885d4aabf702ce03bcb341f5b5f3641d76) feat: bump deps
* [`a220898`](https://github.com/siderolabs/pkgs/commit/a2208985bd756ef6366497c5f9768e814b3f7583) feat: add libarchive
* [`c2371b5`](https://github.com/siderolabs/pkgs/commit/c2371b5582836e27b3e80c4404c4ff5fbed90291) feat: enable ZRAM support
* [`ab4d169`](https://github.com/siderolabs/pkgs/commit/ab4d169ad93203ba56b0677a10e78eb3e623762e) feat: add a patch to force uid when populating from a directory
* [`972f44d`](https://github.com/siderolabs/pkgs/commit/972f44d5dae53809ef337544c52c835373439d34) feat: update dependencies
* [`f8eb5b0`](https://github.com/siderolabs/pkgs/commit/f8eb5b02aaebaf76c59e71f57f4a689dc727e769) feat: update Linux to 6.18.2
* [`3fb6291`](https://github.com/siderolabs/pkgs/commit/3fb629109a7e5f9650d0e641ff5076a29c319448) feat: update systemd to 259
* [`59241bd`](https://github.com/siderolabs/pkgs/commit/59241bd58eeb07a18af1c9fc8fffff6365ecca0d) fix: add SBOMs for pigz/igzip
* [`9377c78`](https://github.com/siderolabs/pkgs/commit/9377c786d112b4181f1e373f6e513130f11b7801) feat: optimize decompression for containerd
* [`e8e61ce`](https://github.com/siderolabs/pkgs/commit/e8e61cedbbd687ed958db992e05b5d59e4a8ea60) feat: update containerd to 2.2.1
* [`daa74ba`](https://github.com/siderolabs/pkgs/commit/daa74bab83f91bbc4b6c42625d2953299d5fe20a) feat: support xfs filesystem reproducibility
* [`1f66513`](https://github.com/siderolabs/pkgs/commit/1f665130fbda76478c261dd54e3843c15027c9cd) feat: update OpenZFS to 2.4.0
* [`b209af5`](https://github.com/siderolabs/pkgs/commit/b209af5baf1a67472ef431e5a8b7d48022392a1e) chore: rekres with latest changes
* [`2b806b9`](https://github.com/siderolabs/pkgs/commit/2b806b9b2a7e05b97c2a7e8572e3a8edbd3721d3) feat: bump dependencies
* [`65242fd`](https://github.com/siderolabs/pkgs/commit/65242fd0fef5c9c923aacce23d1655bad0d1b3e3) feat: enable CONFIG_MISC_RP1 in ARM64 config
* [`4daecd8`](https://github.com/siderolabs/pkgs/commit/4daecd8e7b8d87110a9e552a60a5394014294e08) feat: update Linux to 6.18.1
* [`9868a66`](https://github.com/siderolabs/pkgs/commit/9868a66e3c000f505c97ff68e61abac9c9e8e4c9) feat: enable Powercap and Intel RAPL
* [`07883ee`](https://github.com/siderolabs/pkgs/commit/07883eee3729d4d3adaaebcd825452934c3baebb) feat: build and package perf binary
* [`47abca0`](https://github.com/siderolabs/pkgs/commit/47abca0852b9555d88eba61661c65a7f93ec3590) fix: add json support to nftables binary
* [`b961ff8`](https://github.com/siderolabs/pkgs/commit/b961ff898fc9eae68d7f3cea2ca22ff4d0b9c99d) feat: patch containerd 2.2.0 with cgroups fix patch
* [`b7dd7f6`](https://github.com/siderolabs/pkgs/commit/b7dd7f6c809f670f058b78fd3b84f4cb977771cb) feat: add mstflint module
* [`ae53351`](https://github.com/siderolabs/pkgs/commit/ae5335198e009da7b06bc0f0d6f42b0947650fc0) feat: update ZFS to 2.4.0-rc5
* [`b8edf01`](https://github.com/siderolabs/pkgs/commit/b8edf0168171ffc5b87fcd962e37d5c2cd25b687) feat: update CNI plugins to v1.9.0
* [`a57c1b0`](https://github.com/siderolabs/pkgs/commit/a57c1b0c9d143559a87b64fe9570eec39c14a771) feat: enable amd sev-snp
* [`68562c1`](https://github.com/siderolabs/pkgs/commit/68562c1b4cdba656287021a1694440b2a7e4d24d) feat: update Linux to 6.18
* [`6f4ff8c`](https://github.com/siderolabs/pkgs/commit/6f4ff8cc9f57452707588c05e5ca4e80c56548d2) feat: enable Amlogic Meson PCIe controller driver
* [`c41127b`](https://github.com/siderolabs/pkgs/commit/c41127b94d22b9a5cb6b93f49b546f2ff477410c) feat: enable Intel GPIO/Pinctrl kernel modules
* [`4a31ff7`](https://github.com/siderolabs/pkgs/commit/4a31ff7dd5c9266b68abded53a7399cb8102f4e3) feat: update NVIDIA LTS to 580.105.08
* [`3e858d3`](https://github.com/siderolabs/pkgs/commit/3e858d3fa5b2719d8d83397fb89c2ffc91f86615) chore: fork pkgs for Talos 1.13
* [`dcc5aa1`](https://github.com/siderolabs/pkgs/commit/dcc5aa1e71d6b2e9374d41029a2e6de22dbc61ce) feat: update runc to 1.3.4
* [`8b6ae5b`](https://github.com/siderolabs/pkgs/commit/8b6ae5b7fc22c3bb2df4bbe31190ff90b0986e6f) fix: regenerate configs
* [`2992598`](https://github.com/siderolabs/pkgs/commit/29925980896df1978a020505b2b061ffdbd240c7) fix: add missing kernel config entries
* [`c8ea18a`](https://github.com/siderolabs/pkgs/commit/c8ea18a0873f5b31c54d567ef97d8d05634eb506) feat: rekres to alow multiple commits
* [`2ddef8b`](https://github.com/siderolabs/pkgs/commit/2ddef8b65755610fc6dbb3f1fb976a6bc572478f) chore: update dependencies
* [`d1f28e0`](https://github.com/siderolabs/pkgs/commit/d1f28e058972174af9ac819783a69f5f6596b37d) chore: update dependencies
* [`ab253f5`](https://github.com/siderolabs/pkgs/commit/ab253f521d95b30710e258ebb54adbb7b8de8970) feat: enable gpio-fan module
* [`0b10666`](https://github.com/siderolabs/pkgs/commit/0b1066635d9dd255bf0ad936e21099fd4bd03f1e) chore: use ubuntu mirrors
</p>
</details>

### Changes from siderolabs/tools
<details><summary>13 commits</summary>
<p>

* [`ca26e1c`](https://github.com/siderolabs/tools/commit/ca26e1c38cd0a76eb981db4dad2e6caccb0bbe4d) chore: update deps
* [`0281af0`](https://github.com/siderolabs/tools/commit/0281af0545e17c409fb32d8db61a7d9b0ad8b1c2) feat: update OpenSSL to 3.6.1
* [`721ad07`](https://github.com/siderolabs/tools/commit/721ad073f18b41407882727a3f0061e594f6c955) feat: update dependencies
* [`2b3f514`](https://github.com/siderolabs/tools/commit/2b3f514d42a343d98c79a487e80bd4f225a41b70) fix: reproducible build for nasm
* [`98c699e`](https://github.com/siderolabs/tools/commit/98c699eb624d0846455f08db77cc14e446cb6db9) feat: update Go to 1.25.6
* [`cd5eb66`](https://github.com/siderolabs/tools/commit/cd5eb66bb0de4fb468a860e176267c3420b4a3a1) chore: run rekres and update dependencies
* [`896f8b9`](https://github.com/siderolabs/tools/commit/896f8b9c1f88cd190d11b8ef3baa2c36e73d6dfe) fix: add sbom for zlib-ng
* [`543a16f`](https://github.com/siderolabs/tools/commit/543a16fedf7170d8b015ea1391817328205e629a) feat: replace zlib -> zlib-ng, add nasm
* [`b67c1a1`](https://github.com/siderolabs/tools/commit/b67c1a168b302539d2082a5513c4a0130c30e4df) chore: rekres with latest changes
* [`5e087cb`](https://github.com/siderolabs/tools/commit/5e087cbcd158db1ce4f447145bd76a24d07159a1) feat: bump dependencies
* [`da96a27`](https://github.com/siderolabs/tools/commit/da96a2771801627b4715f7a13199aa6846f87732) chore: rekres to fix reproducibility
* [`e283ec8`](https://github.com/siderolabs/tools/commit/e283ec8d3831bb19b26938afb10f4955ea563ce2) feat: update Go to 1.25.5
* [`c38ff0c`](https://github.com/siderolabs/tools/commit/c38ff0c03be69e5cc3795d9dc055896604a3041c) chore: update to 1.13.0-alpha.0 toolchain
</p>
</details>

### Dependency Changes

* **github.com/siderolabs/pkgs**   v1.12.0-23-ge0b78b8 -> v1.13.0-alpha.0-44-gdc737a6
* **github.com/siderolabs/tools**  v1.12.0-2-g7d57df0 -> v1.13.0-alpha.0-12-gca26e1c

Previous release can be found at [v1.12.0](https://github.com/siderolabs/extensions/releases/tag/v1.12.0)

## [Talos System Extensions 1.13.0-alpha.0](https://github.com/siderolabs/extensions/releases/tag/v1.13.0-alpha.0) (2025-12-25)

Welcome to the v1.13.0-alpha.0 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.12/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

crun: 1.26
ecr-credential-provider: 1.35.0
netbird: 0.60.9
newt: 1.8.0
fuse3: 3.18.1
qemu-guest-agent: 10.2.0


### Contributors

* Andrey Smirnov
* Mateusz Urbanek
* Noel Georgi
* Jean-Francois Roy
* Serge van Ginderachter
* Thibault VINCENT
* Birger Johan Nordølum
* Dmitrii Sharshakov
* Jaakko Sirén
* Jan Untersander
* Joakim Nohlgård
* Jorik Jonker
* Matthias Riegler
* Michal Baumgartner
* eseiker
* pranav767
* sam

### Changes
<details><summary>24 commits</summary>
<p>

* [`578af7d`](https://github.com/siderolabs/extensions/commit/578af7d73206ba59dc6103aa9276f2a289338461) chore: update tools and pkgs
* [`37abf04`](https://github.com/siderolabs/extensions/commit/37abf04ac8462a75816407064375d006f08e7a97) feat: update dependencies
* [`6905e85`](https://github.com/siderolabs/extensions/commit/6905e85e71a88b2d7375dce1d0cb29c87f618384) feat: update ZFS to 2.4.0
* [`daa3308`](https://github.com/siderolabs/extensions/commit/daa3308984a5d42c642e735106245972fba08b90) feat: bump dependencies
* [`b08fffb`](https://github.com/siderolabs/extensions/commit/b08fffb7ec422cbcb9a1c245fa7db4eb1122071e) chore: update pkgs and rekres
* [`0ee08dd`](https://github.com/siderolabs/extensions/commit/0ee08ddaee758f51d73efa7b2ad2b566e6259948) feat: mellanox-msflint extension
* [`9d2dec3`](https://github.com/siderolabs/extensions/commit/9d2dec34e0d2e85503f64a77648b2132aa696d6a) feat: update ZFS to 2.4.0-rc5
* [`491a383`](https://github.com/siderolabs/extensions/commit/491a383fdb8e6f8974ad4d4d4043156507637309) feat: add bird2 system-extension
* [`bb8ee5b`](https://github.com/siderolabs/extensions/commit/bb8ee5bc2977f2276284bed73825eb26b378f4a4) docs: fix environment variable name for netbird
* [`3f532ce`](https://github.com/siderolabs/extensions/commit/3f532ce0679ef397c899e81a6ee93e1bea7d939b) fix: add `mc.ko` to usb-audio-drivers
* [`96c61c3`](https://github.com/siderolabs/extensions/commit/96c61c34234320e189cf37764ee43b6fe9f00419) fix(nvidia-fabricmanager): memory leak in wrapper
* [`162401e`](https://github.com/siderolabs/extensions/commit/162401e613fe01a1d8aaf3d0c09fa2369de0e13d) feat: update for Linux 6.18
* [`1db4912`](https://github.com/siderolabs/extensions/commit/1db49122c5b579fb0bf05c0edeb6625df24e5aab) feat: add gpio-pinctrl extension for Intel Apollo Lake platforms
* [`f86b2e1`](https://github.com/siderolabs/extensions/commit/f86b2e1646d4b508d211609bb5a1a2e6809a2528) feat: update NVIDIA LTS to 580.105.08
* [`138eefb`](https://github.com/siderolabs/extensions/commit/138eefba8f228e170da584c368e0255f088aa0e8) chore: update ctr version to 2.2.0
* [`394768f`](https://github.com/siderolabs/extensions/commit/394768f06a3e17afbbbc4dd3c1ae43fa75516ac3) chore: update to 1.13 tags
* [`6070d96`](https://github.com/siderolabs/extensions/commit/6070d96fdffb040b0b12a3809cdc51ebc9d59aaf) fix: update pkgs version and rekres
* [`b6327c5`](https://github.com/siderolabs/extensions/commit/b6327c55d202ed69ed746798e726c1b0ab2c32dc) fix: remove tar file
* [`7973fa9`](https://github.com/siderolabs/extensions/commit/7973fa9aa0c54562f4ebed4e8b48cd988865eb91) feat: add multipath-tools and trident-iscsi-tools
* [`ac40996`](https://github.com/siderolabs/extensions/commit/ac40996910bd1308c002c4128f7de22e82ad8f3c) chore: update dependencies
* [`6f10745`](https://github.com/siderolabs/extensions/commit/6f10745e5453817dfe5047532cb90eb78fe1bbb6) chore: update backportable dependencies
* [`edbd5ae`](https://github.com/siderolabs/extensions/commit/edbd5ae78cb1ef8ec110f23a73cef08c095ea9c1) fix: nvidia persistenced on arm64
* [`a979d09`](https://github.com/siderolabs/extensions/commit/a979d093836a3c7ebd99c694d2610a26958729b9) fix(nvidia-fabricmanager): ignore interfaces with isSMDisabled flag set
* [`2f503ed`](https://github.com/siderolabs/extensions/commit/2f503edec0bf6459f8ac8dc9d55987be1229f541) fix: soci snapshotter build
</p>
</details>

### Changes from siderolabs/pkgs
<details><summary>33 commits</summary>
<p>

* [`972f44d`](https://github.com/siderolabs/pkgs/commit/972f44d5dae53809ef337544c52c835373439d34) feat: update dependencies
* [`f8eb5b0`](https://github.com/siderolabs/pkgs/commit/f8eb5b02aaebaf76c59e71f57f4a689dc727e769) feat: update Linux to 6.18.2
* [`3fb6291`](https://github.com/siderolabs/pkgs/commit/3fb629109a7e5f9650d0e641ff5076a29c319448) feat: update systemd to 259
* [`59241bd`](https://github.com/siderolabs/pkgs/commit/59241bd58eeb07a18af1c9fc8fffff6365ecca0d) fix: add SBOMs for pigz/igzip
* [`9377c78`](https://github.com/siderolabs/pkgs/commit/9377c786d112b4181f1e373f6e513130f11b7801) feat: optimize decompression for containerd
* [`e8e61ce`](https://github.com/siderolabs/pkgs/commit/e8e61cedbbd687ed958db992e05b5d59e4a8ea60) feat: update containerd to 2.2.1
* [`daa74ba`](https://github.com/siderolabs/pkgs/commit/daa74bab83f91bbc4b6c42625d2953299d5fe20a) feat: support xfs filesystem reproducibility
* [`1f66513`](https://github.com/siderolabs/pkgs/commit/1f665130fbda76478c261dd54e3843c15027c9cd) feat: update OpenZFS to 2.4.0
* [`b209af5`](https://github.com/siderolabs/pkgs/commit/b209af5baf1a67472ef431e5a8b7d48022392a1e) chore: rekres with latest changes
* [`2b806b9`](https://github.com/siderolabs/pkgs/commit/2b806b9b2a7e05b97c2a7e8572e3a8edbd3721d3) feat: bump dependencies
* [`65242fd`](https://github.com/siderolabs/pkgs/commit/65242fd0fef5c9c923aacce23d1655bad0d1b3e3) feat: enable CONFIG_MISC_RP1 in ARM64 config
* [`4daecd8`](https://github.com/siderolabs/pkgs/commit/4daecd8e7b8d87110a9e552a60a5394014294e08) feat: update Linux to 6.18.1
* [`9868a66`](https://github.com/siderolabs/pkgs/commit/9868a66e3c000f505c97ff68e61abac9c9e8e4c9) feat: enable Powercap and Intel RAPL
* [`07883ee`](https://github.com/siderolabs/pkgs/commit/07883eee3729d4d3adaaebcd825452934c3baebb) feat: build and package perf binary
* [`47abca0`](https://github.com/siderolabs/pkgs/commit/47abca0852b9555d88eba61661c65a7f93ec3590) fix: add json support to nftables binary
* [`b961ff8`](https://github.com/siderolabs/pkgs/commit/b961ff898fc9eae68d7f3cea2ca22ff4d0b9c99d) feat: patch containerd 2.2.0 with cgroups fix patch
* [`b7dd7f6`](https://github.com/siderolabs/pkgs/commit/b7dd7f6c809f670f058b78fd3b84f4cb977771cb) feat: add mstflint module
* [`ae53351`](https://github.com/siderolabs/pkgs/commit/ae5335198e009da7b06bc0f0d6f42b0947650fc0) feat: update ZFS to 2.4.0-rc5
* [`b8edf01`](https://github.com/siderolabs/pkgs/commit/b8edf0168171ffc5b87fcd962e37d5c2cd25b687) feat: update CNI plugins to v1.9.0
* [`a57c1b0`](https://github.com/siderolabs/pkgs/commit/a57c1b0c9d143559a87b64fe9570eec39c14a771) feat: enable amd sev-snp
* [`68562c1`](https://github.com/siderolabs/pkgs/commit/68562c1b4cdba656287021a1694440b2a7e4d24d) feat: update Linux to 6.18
* [`6f4ff8c`](https://github.com/siderolabs/pkgs/commit/6f4ff8cc9f57452707588c05e5ca4e80c56548d2) feat: enable Amlogic Meson PCIe controller driver
* [`c41127b`](https://github.com/siderolabs/pkgs/commit/c41127b94d22b9a5cb6b93f49b546f2ff477410c) feat: enable Intel GPIO/Pinctrl kernel modules
* [`4a31ff7`](https://github.com/siderolabs/pkgs/commit/4a31ff7dd5c9266b68abded53a7399cb8102f4e3) feat: update NVIDIA LTS to 580.105.08
* [`3e858d3`](https://github.com/siderolabs/pkgs/commit/3e858d3fa5b2719d8d83397fb89c2ffc91f86615) chore: fork pkgs for Talos 1.13
* [`dcc5aa1`](https://github.com/siderolabs/pkgs/commit/dcc5aa1e71d6b2e9374d41029a2e6de22dbc61ce) feat: update runc to 1.3.4
* [`8b6ae5b`](https://github.com/siderolabs/pkgs/commit/8b6ae5b7fc22c3bb2df4bbe31190ff90b0986e6f) fix: regenerate configs
* [`2992598`](https://github.com/siderolabs/pkgs/commit/29925980896df1978a020505b2b061ffdbd240c7) fix: add missing kernel config entries
* [`c8ea18a`](https://github.com/siderolabs/pkgs/commit/c8ea18a0873f5b31c54d567ef97d8d05634eb506) feat: rekres to alow multiple commits
* [`2ddef8b`](https://github.com/siderolabs/pkgs/commit/2ddef8b65755610fc6dbb3f1fb976a6bc572478f) chore: update dependencies
* [`d1f28e0`](https://github.com/siderolabs/pkgs/commit/d1f28e058972174af9ac819783a69f5f6596b37d) chore: update dependencies
* [`ab253f5`](https://github.com/siderolabs/pkgs/commit/ab253f521d95b30710e258ebb54adbb7b8de8970) feat: enable gpio-fan module
* [`0b10666`](https://github.com/siderolabs/pkgs/commit/0b1066635d9dd255bf0ad936e21099fd4bd03f1e) chore: use ubuntu mirrors
</p>
</details>

### Changes from siderolabs/tools
<details><summary>7 commits</summary>
<p>

* [`896f8b9`](https://github.com/siderolabs/tools/commit/896f8b9c1f88cd190d11b8ef3baa2c36e73d6dfe) fix: add sbom for zlib-ng
* [`543a16f`](https://github.com/siderolabs/tools/commit/543a16fedf7170d8b015ea1391817328205e629a) feat: replace zlib -> zlib-ng, add nasm
* [`b67c1a1`](https://github.com/siderolabs/tools/commit/b67c1a168b302539d2082a5513c4a0130c30e4df) chore: rekres with latest changes
* [`5e087cb`](https://github.com/siderolabs/tools/commit/5e087cbcd158db1ce4f447145bd76a24d07159a1) feat: bump dependencies
* [`da96a27`](https://github.com/siderolabs/tools/commit/da96a2771801627b4715f7a13199aa6846f87732) chore: rekres to fix reproducibility
* [`e283ec8`](https://github.com/siderolabs/tools/commit/e283ec8d3831bb19b26938afb10f4955ea563ce2) feat: update Go to 1.25.5
* [`c38ff0c`](https://github.com/siderolabs/tools/commit/c38ff0c03be69e5cc3795d9dc055896604a3041c) chore: update to 1.13.0-alpha.0 toolchain
</p>
</details>

### Dependency Changes

* **github.com/siderolabs/pkgs**   v1.12.0-23-ge0b78b8 -> v1.13.0-alpha.0-24-g972f44d
* **github.com/siderolabs/tools**  v1.12.0-2-g7d57df0 -> v1.13.0-alpha.0-6-g896f8b9

Previous release can be found at [v1.12.0](https://github.com/siderolabs/extensions/releases/tag/v1.12.0)

## [Talos System Extensions 1.12.0-alpha.2](https://github.com/siderolabs/extensions/releases/tag/v1.12.0-alpha.2) (2025-10-27)

Welcome to the v1.12.0-alpha.2 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.11/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

NVIDIA LTS: 580.95.05
NVIDIA Production: 570.195.03
NVIDIA Container Toolkit: 1.17.9
crun: 1.24
drbd: 9.2.15
ecr-credential-provider: 1.34.1
fuse3: 3.17.4
gvisor: 20251020.0
hailort: 4.23.0
kata-containers: 3.21.0
lldpd: 1.0.20
cloudflared: 2025.10.0
nebula: 1.9.7
netbird: 0.59.8
newt: 1.5.2
nut-client: 2.8.4
qemu: 10.1.2
spin: 0.21.0
stargz-snapshotter: 0.18.0
tailscale: 1.90.2
talos-vmtoolsd: 1.4.0
youki: 0.5.6
zerotier: 1.16.0
zfs: 2.4.0-rc2
linux-firmware: 20251021
tenstorrent: 2.4.1
mdadm: 4.4

wolfi-base: sha256:815b27b8a70713c70404e44a718eddd52ea6f4a2bfad5f56455b52cd2789a9b2


### Contributors

* Andrey Smirnov
* Dmitrii Sharshakov
* Mateusz Urbanek
* Noel Georgi
* Jorik Jonker
* Steven Kreitzer
* Michael Smith
* Breland Miley
* Fred Heinecke
* Guillaume LEGRAIN
* Hugo Meyronneinc
* Max Makarov
* Robin Elfrink
* Sammy ETUR
* Steve Francis
* Thibault VINCENT
* veymax
* Łukasz Szczepański

### Changes
<details><summary>44 commits</summary>
<p>

* [`fc85294`](https://github.com/siderolabs/extensions/commit/fc85294ac92a7fb3ee6cf99b737e739c63696afb) feat: bump deps
* [`ed8c228`](https://github.com/siderolabs/extensions/commit/ed8c228c4fea1b4515dd5d286798cfcfec3bdb47) feat: update cloudflared to 2025.10.0
* [`0beff58`](https://github.com/siderolabs/extensions/commit/0beff582fc439e159a83a11b76ddef74dc344b4a) feat: update dependencies
* [`9d782c5`](https://github.com/siderolabs/extensions/commit/9d782c572a2fcdc086fecd5aded326772ab78b40) feat: fabricmanager support Blackwell baseboards (DGX/HGX B100/B200/B300)
* [`823659b`](https://github.com/siderolabs/extensions/commit/823659bcaea94a55c54a912b84075777070d50f1) feat: use `image-signer`
* [`3f0e872`](https://github.com/siderolabs/extensions/commit/3f0e8727f353b60ffe8ad651a3804c25ad12e23f) feat: add xe extension
* [`e38736c`](https://github.com/siderolabs/extensions/commit/e38736c2ba56efde6d862e39f6b0b786ec5ba5fa) chore: update external version references
* [`38f9757`](https://github.com/siderolabs/extensions/commit/38f975746c903d10df35ce074c8713deb4e77345) chore: update dependencies
* [`83ee3b0`](https://github.com/siderolabs/extensions/commit/83ee3b07c140e8fe2020a293b5cf4e4c297476ce) feat: update tools and pkgs for new Go and NVIDIA LTS
* [`563da22`](https://github.com/siderolabs/extensions/commit/563da22175e2ba46aab11b9ef47318f9c1caa655) feat: update dependencies to match pkgs
* [`5133393`](https://github.com/siderolabs/extensions/commit/5133393ba9a2e210cd8ed920e8b121aa4022763f) fix: try fixing the grype scan
* [`e0946ad`](https://github.com/siderolabs/extensions/commit/e0946ad4b4879e53503636d2cb091a3cfb17139f) release(v1.12.0-alpha.1): prepare release
* [`6962487`](https://github.com/siderolabs/extensions/commit/6962487685afd667999d6bfc175b646ff9366aba) feat: update extensions
* [`f106fb4`](https://github.com/siderolabs/extensions/commit/f106fb4ac3d0d3db8055938a60c71e799b892f84) feat: add usb-audio-drivers
* [`b382dba`](https://github.com/siderolabs/extensions/commit/b382dba8c747124b4b3985ef2f3d279af155c83d) feat: add netbird
* [`17be2f7`](https://github.com/siderolabs/extensions/commit/17be2f7b15e9c17e21f7fa2d77d250dbd2a0e68e) chore: update linux-firmware
* [`12654ec`](https://github.com/siderolabs/extensions/commit/12654ec141789239fd3aed9f09dc427b269206ad) feat: update vmtoolsd to v1.4.0
* [`47051c6`](https://github.com/siderolabs/extensions/commit/47051c6d5da0ab9daad21f158c54bfbea8817347) feat: update NVIDIA LTS to 580.82.07
* [`caa10a4`](https://github.com/siderolabs/extensions/commit/caa10a495fec59f2a726bf8df728ead8ec74e186) docs: update zfs readme for existing pools
* [`b86a64b`](https://github.com/siderolabs/extensions/commit/b86a64b230e2b77d8850dcb2393b5095dc018c01) feat: update dependencies
* [`ea43af9`](https://github.com/siderolabs/extensions/commit/ea43af91e0d9c730742821b8f58ffeebe9b003ef) feat: update Go to 1.25.1
* [`ffcd027`](https://github.com/siderolabs/extensions/commit/ffcd027e34114cb90bedb76eb53d71c6989b3852) chore: redo dependencies as SVG
* [`ef73a85`](https://github.com/siderolabs/extensions/commit/ef73a85d368405763143382c6e66dfe78e7cbf55) feat: update dependencies
* [`2273c9b`](https://github.com/siderolabs/extensions/commit/2273c9be9c4522499a476d46e3ab239991cb766e) release(v1.12.0-alpha.0): prepare release
* [`8976af3`](https://github.com/siderolabs/extensions/commit/8976af37b40f38b2135847fb88047ec44bd19203) fix: nvidia-container-toolkit: use SHA512 from a variable for tirpc
* [`5de79a6`](https://github.com/siderolabs/extensions/commit/5de79a6ba36aa306bb6145807169d41b23eb2c8b) feat: update to Linux 6.16 and GCC 15
* [`d6bc2ce`](https://github.com/siderolabs/extensions/commit/d6bc2ce44b67a6545e235ab733d20346f11fdc71) docs: fix catalog for qemu-guest-agent
* [`5ccda4b`](https://github.com/siderolabs/extensions/commit/5ccda4bdeb79fb916b52122dcc16df6444984735) feat: zerotier - add possible custom planet file
* [`df7a67d`](https://github.com/siderolabs/extensions/commit/df7a67dc8d985f2b104caf524efc530ea0bc5634) chore: refactor manifest for talos-vmtoolsd
* [`d7a938f`](https://github.com/siderolabs/extensions/commit/d7a938fe06b34247061a4fdec9a422d36e0e60a7) docs: update README.md
* [`263f699`](https://github.com/siderolabs/extensions/commit/263f699ea46177f18fd9c9510effad4e663dcb37) chore: annotate extensions with tiers
* [`59496eb`](https://github.com/siderolabs/extensions/commit/59496eb8761a360ca27ea3664277a0b2138a8601) feat: update to Go 1.25 and Linux 6.15
* [`40c7a03`](https://github.com/siderolabs/extensions/commit/40c7a03f1e488f4ebd96b61dac52719f3c1c02eb) feat: update NVIDIA LTS to series 580
* [`ea0d1a3`](https://github.com/siderolabs/extensions/commit/ea0d1a32a4bc947be119891e7cc97c7953ada3e4) feat: update Linux firmware and Intel u-code
* [`1b1d883`](https://github.com/siderolabs/extensions/commit/1b1d883e37eb999e4ed149e9e0252b6dafe1a80c) chore: update nfsrahead defaults
* [`ba3c2ac`](https://github.com/siderolabs/extensions/commit/ba3c2ac3521f3aa9ad667d390021194e7031042a) feat: update Go to 1.24.6
* [`7ef078a`](https://github.com/siderolabs/extensions/commit/7ef078a6324dd2cd9fd1cc319e8cfee84ebf7859) fix: remove sbom of kernel modules
* [`efcb066`](https://github.com/siderolabs/extensions/commit/efcb066a6634dd0bfaa0c45b99eaedc38e1b2d14) docs: add SBOM for more extensions
* [`b42fa41`](https://github.com/siderolabs/extensions/commit/b42fa4142f13a9a06de1b94d238fb295916ff13d) feat: update pkgs for containerd 2.1.4
* [`7f8a3a1`](https://github.com/siderolabs/extensions/commit/7f8a3a18cbaa3f052f816f5d98eb081af92c44a0) feat(ci): add grype scan
* [`35b176d`](https://github.com/siderolabs/extensions/commit/35b176d6e3468718a908b75c64542ca6db0a76b4) fix: nfsrahead udev rule
* [`b4c2a62`](https://github.com/siderolabs/extensions/commit/b4c2a62dc9f5d06b491f39ec9cb6f54202838ebe) docs: add SBOM for more extensions
* [`bbea573`](https://github.com/siderolabs/extensions/commit/bbea57328cfabaa3013ba4deb9f8a5b4634a21b2) feat: add thunderbolt udev rule
* [`c66e678`](https://github.com/siderolabs/extensions/commit/c66e678b2b0868350b53d910cd0d9a9a3458b42c) docs: add SBOM for container-runtimes
</p>
</details>

### Changes since v1.12.0-alpha.1
<details><summary>11 commits</summary>
<p>

* [`fc85294`](https://github.com/siderolabs/extensions/commit/fc85294ac92a7fb3ee6cf99b737e739c63696afb) feat: bump deps
* [`ed8c228`](https://github.com/siderolabs/extensions/commit/ed8c228c4fea1b4515dd5d286798cfcfec3bdb47) feat: update cloudflared to 2025.10.0
* [`0beff58`](https://github.com/siderolabs/extensions/commit/0beff582fc439e159a83a11b76ddef74dc344b4a) feat: update dependencies
* [`9d782c5`](https://github.com/siderolabs/extensions/commit/9d782c572a2fcdc086fecd5aded326772ab78b40) feat: fabricmanager support Blackwell baseboards (DGX/HGX B100/B200/B300)
* [`823659b`](https://github.com/siderolabs/extensions/commit/823659bcaea94a55c54a912b84075777070d50f1) feat: use `image-signer`
* [`3f0e872`](https://github.com/siderolabs/extensions/commit/3f0e8727f353b60ffe8ad651a3804c25ad12e23f) feat: add xe extension
* [`e38736c`](https://github.com/siderolabs/extensions/commit/e38736c2ba56efde6d862e39f6b0b786ec5ba5fa) chore: update external version references
* [`38f9757`](https://github.com/siderolabs/extensions/commit/38f975746c903d10df35ce074c8713deb4e77345) chore: update dependencies
* [`83ee3b0`](https://github.com/siderolabs/extensions/commit/83ee3b07c140e8fe2020a293b5cf4e4c297476ce) feat: update tools and pkgs for new Go and NVIDIA LTS
* [`563da22`](https://github.com/siderolabs/extensions/commit/563da22175e2ba46aab11b9ef47318f9c1caa655) feat: update dependencies to match pkgs
* [`5133393`](https://github.com/siderolabs/extensions/commit/5133393ba9a2e210cd8ed920e8b121aa4022763f) fix: try fixing the grype scan
</p>
</details>

### Changes from siderolabs/pkgs
<details><summary>47 commits</summary>
<p>

* [`da97c36`](https://github.com/siderolabs/pkgs/commit/da97c368be82a0d8effd8eae257a87e5f2e29079) feat: update linux-firmware
* [`6d58d7f`](https://github.com/siderolabs/pkgs/commit/6d58d7f86e6499ac5c229d93e0c370ea6370c5e6) feat: bump deps
* [`b535af8`](https://github.com/siderolabs/pkgs/commit/b535af8b28844dfb88904db531cffc5ec86aa490) feat: update dependencies
* [`a098092`](https://github.com/siderolabs/pkgs/commit/a0980927d55c05aaab3bf3d8439d29304ad88972) feat: update Linux to 6.17.3, tt-kmd to 2.4.1
* [`661e578`](https://github.com/siderolabs/pkgs/commit/661e5788713e20df7be51ae90f76f94e45039bf8) feat: add xe extension
* [`8ddac2d`](https://github.com/siderolabs/pkgs/commit/8ddac2da15d625144cfee4613f04bcdec2224297) feat: bump go
* [`332303e`](https://github.com/siderolabs/pkgs/commit/332303ee2228694fe12979aa3fe03748d4eb4bd0) fix: rollback libseccomp version
* [`f62ebca`](https://github.com/siderolabs/pkgs/commit/f62ebca758af069f23c46817e248aaf1674f39be) chore: update dependencies
* [`56f8ae3`](https://github.com/siderolabs/pkgs/commit/56f8ae370d784ef61420bdd053eceefeaa12e194) feat: update Linux to 6.17.1, NVIDIA LTS to 580.95.05
* [`20b1849`](https://github.com/siderolabs/pkgs/commit/20b1849146c50bce39582455717776d330973579) fix: revert "feat" support adding extra trusted certificates in the kernel"
* [`1e3d375`](https://github.com/siderolabs/pkgs/commit/1e3d37514394b4ed9c7b86b1a55b7ff633252142) feat: bump go
* [`ddfd7af`](https://github.com/siderolabs/pkgs/commit/ddfd7afebe9a73c1abe291c03ec3b2e0cb41c0c5) feat: bump dependencies
* [`4dc7709`](https://github.com/siderolabs/pkgs/commit/4dc770905a581c471c7b6eb0eca85177f5cbdd24) feat: update runc to 1.3.2
* [`61d8b44`](https://github.com/siderolabs/pkgs/commit/61d8b44a153211521c1787ebd2478d05232d9a97) chore: fix renovate config for urcu & hailort
* [`5bda512`](https://github.com/siderolabs/pkgs/commit/5bda51205cee2090e83c33697812d2b80a3c6b67) feat: upgrade Linux to 6.17
* [`202a8e6`](https://github.com/siderolabs/pkgs/commit/202a8e663efaf24b662f349c82c5b6addeb6b3a2) feat: update Linux to 6.16.9
* [`3a0900f`](https://github.com/siderolabs/pkgs/commit/3a0900f8b464f22773a153c65d85c6dd075cadba) feat: enable SRv6 LWTUNNEL and BPF support
* [`628efc8`](https://github.com/siderolabs/pkgs/commit/628efc86c2020464c4ee58f419b8b17c8f87aa45) chore: update linuxfirmware and rekres
* [`9d1fb02`](https://github.com/siderolabs/pkgs/commit/9d1fb029db9837af5529f7de371cc9bc709e8cbe) feat: support adding extra trusted certificates in the kernel
* [`7fe686d`](https://github.com/siderolabs/pkgs/commit/7fe686dec6959a32a6a6d6610cedd18d963412ad) fix: build nftables with embedded gmp
* [`fede0a7`](https://github.com/siderolabs/pkgs/commit/fede0a7ec672e835372b8915896fd0e775da0297) feat: add nft binary
* [`0dae01a`](https://github.com/siderolabs/pkgs/commit/0dae01a735bae635ab987febac42c382d851d7d0) feat: update NVIDIA to 580.82.07
* [`9ac2392`](https://github.com/siderolabs/pkgs/commit/9ac23925cf350075a4931a54176fdd3d9b9b7cb7) feat: enable Kernel config options for IPVS Maglev hashing scheduler support
* [`3c5315c`](https://github.com/siderolabs/pkgs/commit/3c5315cd2ae931eb76233d26283f861ace932b1d) feat: update dependencies
* [`122fa66`](https://github.com/siderolabs/pkgs/commit/122fa6626ff8c300623caa625bdc6bc72e866494) feat: update Linux to 6.16.6
* [`ab1e866`](https://github.com/siderolabs/pkgs/commit/ab1e86612ac903b811ecd3b76d55e85951190565) feat: update Go to 1.25.1
* [`7d6ef1b`](https://github.com/siderolabs/pkgs/commit/7d6ef1b187956a8cb2c837f339169b6cb7eb9c12) feat: update runc to 1.3.1
* [`e067c20`](https://github.com/siderolabs/pkgs/commit/e067c2015302c5069676727f047b6aef9ce0dc0c) feat: enable USB audio support
* [`c4faa38`](https://github.com/siderolabs/pkgs/commit/c4faa389341f6be5dad5fdd575acf61e9eb170f8) feat: bump dependencies
* [`453cdfc`](https://github.com/siderolabs/pkgs/commit/453cdfc2fdea9945c8e3531ef190971211eaaf13) feat: enable ublk support
* [`9824684`](https://github.com/siderolabs/pkgs/commit/982468471d8118ac4653b704512e5f847a148dd7) fix: enable memcg v1
* [`2447e11`](https://github.com/siderolabs/pkgs/commit/2447e11dcbcb5dc10703515e2185f753b04e20e0) feat: update Linux to 6.16, GCC to 15
* [`2cfb920`](https://github.com/siderolabs/pkgs/commit/2cfb920acd88d63c3d3ced3a5760549aa180208c) feat: update Linux to 6.15.11, update tools, rekres
* [`ab4e975`](https://github.com/siderolabs/pkgs/commit/ab4e9755b0e2dbf38c75db5d2ff7720f511fd50c) feat: update Linux to 6.12.43
* [`cd67e36`](https://github.com/siderolabs/pkgs/commit/cd67e3660fa0a2ad25ca4b8dcd3c1ce9b96b0b72) chore: update kernel config to support max SMP CPUs
* [`e3b2094`](https://github.com/siderolabs/pkgs/commit/e3b209474060f5a67e36c9239a3a066ee8ace2fe) fix: fix build for new NVIDIA drivers
* [`fd5fdfd`](https://github.com/siderolabs/pkgs/commit/fd5fdfde0bdc4dfc1e9990300df46b9af23c0dfd) feat: update Nvidia LTS to 580.65.06 and production to 570.172.08
* [`0edf426`](https://github.com/siderolabs/pkgs/commit/0edf426d758d67f7baaaa42facdc658396f02f9f) fix: backport CVE kernel patches to 6.12
* [`26d8fef`](https://github.com/siderolabs/pkgs/commit/26d8fefe10329e8d1c285014af0bffe1b9a65431) feat: enable Infiniband IRDMA support
* [`16b5fac`](https://github.com/siderolabs/pkgs/commit/16b5facdbb37f2ad0329bf131ded62cc9b1239a9) fix: re-enable CPUSETS_V1 cgroups controller
* [`fd53886`](https://github.com/siderolabs/pkgs/commit/fd53886f4f36e73181b7b1a0718801bf8e2aadb9) feat: update backportable dependencies
* [`d5f7467`](https://github.com/siderolabs/pkgs/commit/d5f746715727ec34fca7a87ab9f1fac2051f0f75) feat: update Go to 1.24.6
* [`0bd019f`](https://github.com/siderolabs/pkgs/commit/0bd019f29031b7461fbe49552b88d0e26861f955) feat: update containerd to 2.1.4
* [`0ba8b5b`](https://github.com/siderolabs/pkgs/commit/0ba8b5b49f3dedcc49f4040a6f5c57329f5c5605) feat: enable F71808E watchdog driver
* [`895a86b`](https://github.com/siderolabs/pkgs/commit/895a86bcdfedfd9ca1a698d8f8aa71e3600a22c2) fix: enable ISCSI IBFT
* [`a76a67c`](https://github.com/siderolabs/pkgs/commit/a76a67c860a5100f41223fea936712760b33a4cd) feat: update Linux to 6.12.40
* [`8b0a561`](https://github.com/siderolabs/pkgs/commit/8b0a56180198d360ea71b2c62669545b867f9a67) feat: enable bootloader control on amd64
</p>
</details>

### Changes from siderolabs/tools
<details><summary>17 commits</summary>
<p>

* [`a08cc1f`](https://github.com/siderolabs/tools/commit/a08cc1ff80c045b3683ae06d27d2ea2abcabfad2) feat: update git to 2.51.1
* [`e62d613`](https://github.com/siderolabs/tools/commit/e62d613d3113857052acd0eda598805ab73e3dcd) feat: bump go
* [`916b464`](https://github.com/siderolabs/tools/commit/916b4646151ec97a26ef3d1701d084820c41479c) fix: add pkgconf for ncurses, fix Renovate configs, bump deps
* [`11f0337`](https://github.com/siderolabs/tools/commit/11f0337f796f3e39b60ae2ade4babdf5fb67534f) feat: update Go
* [`2c56d7a`](https://github.com/siderolabs/tools/commit/2c56d7ae2e68295ce4820b19e9dc96d108b76632) feat: update OpenSSL to 3.5.4
* [`8f27cfa`](https://github.com/siderolabs/tools/commit/8f27cfab6454aea38a70a9500bf8859f4d04cc21) feat: update dependencies
* [`1c1420e`](https://github.com/siderolabs/tools/commit/1c1420e33eea2ae3c6b0d054474d9bfe1b34c88f) feat: add tinfo to ncurses
* [`7c7328b`](https://github.com/siderolabs/tools/commit/7c7328b599b4cbac35ed7140798dd61c372e628a) fix: set regex in renovate config directly
* [`3ab353b`](https://github.com/siderolabs/tools/commit/3ab353bc82f0d0c76d5bcc4022c851ae5e802d77) fix: modify renovate regex on ca_certificates
* [`4f90801`](https://github.com/siderolabs/tools/commit/4f908016475257651dc41a4250c2c843b5373d08) chore: update openssl, curl, libexpat and rekres
* [`c37ac80`](https://github.com/siderolabs/tools/commit/c37ac805a17daa8c0dc26da18b768864b821920b) feat: update Go to 1.25.1
* [`7c659e9`](https://github.com/siderolabs/tools/commit/7c659e92db3884737abda95e643995107aa14010) feat: update to GCC 15
* [`83fd7b7`](https://github.com/siderolabs/tools/commit/83fd7b7be62f2f59abeb24c971699895759ebb88) feat: migrate from pkg-config to pkgconf
* [`edafd5f`](https://github.com/siderolabs/tools/commit/edafd5f395b1fd31650270332a871c830a5fd781) feat: update toolchain for new Go and Linux headers
* [`65789c7`](https://github.com/siderolabs/tools/commit/65789c75ebd4020a444789cfd74d35fefc2497c2) chore: drop unused vars from Pkgfile
* [`52db66e`](https://github.com/siderolabs/tools/commit/52db66e8d9e1d83e4872a504d45fdabed31504f7) chore: drop protobuf-related stuff from tools
* [`e3c3ef2`](https://github.com/siderolabs/tools/commit/e3c3ef2b604fb80143a17879eeec9f30ca7b07dd) feat: update Go to 1.24.6
</p>
</details>

### Dependency Changes

* **github.com/siderolabs/pkgs**   v1.11.0-15-g2ac857a -> v1.12.0-alpha.0-45-gda97c36
* **github.com/siderolabs/tools**  v1.11.0-2-g8556c73 -> v1.12.0-alpha.0-16-ga08cc1f

Previous release can be found at [v1.11.0](https://github.com/siderolabs/extensions/releases/tag/v1.11.0)

## [Talos System Extensions 1.12.0-alpha.1](https://github.com/siderolabs/extensions/releases/tag/v1.12.0-alpha.1) (2025-10-01)

Welcome to the v1.12.0-alpha.1 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.11/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

NVIDIA LTS: 580.82.07
NVIDIA Production: 570.172.08
crun: 1.24
gvisor: 20250820.0
ecr-credential-provider: 1.34.0
kata-containers: 3.21.0
spin: 0.21.0
stargz-snapshotter: 0.17.0
youki: 0.5.5
lldpd: 1.0.20
nebula: 1.9.6
netbird: 0.58.2
newt: 1.5.0
tailscale: 1.88.3
zerotier: 1.16.0
drbd: 9.2.15
fuse3: 3.17.4
nut-client: 2.8.4
talos-vmtoolsd: 1.4.0


### Contributors

* Andrey Smirnov
* Dmitrii Sharshakov
* Mateusz Urbanek
* Noel Georgi
* Steven Kreitzer
* Jorik Jonker
* Breland Miley
* Fred Heinecke
* Guillaume LEGRAIN
* Hugo Meyronneinc
* Max Makarov
* Robin Elfrink
* Sammy ETUR
* Steve Francis
* veymax
* Łukasz Szczepański

### Changes
<details><summary>32 commits</summary>
<p>

* [`6962487`](https://github.com/siderolabs/extensions/commit/6962487685afd667999d6bfc175b646ff9366aba) feat: update extensions
* [`f106fb4`](https://github.com/siderolabs/extensions/commit/f106fb4ac3d0d3db8055938a60c71e799b892f84) feat: add usb-audio-drivers
* [`b382dba`](https://github.com/siderolabs/extensions/commit/b382dba8c747124b4b3985ef2f3d279af155c83d) feat: add netbird
* [`17be2f7`](https://github.com/siderolabs/extensions/commit/17be2f7b15e9c17e21f7fa2d77d250dbd2a0e68e) chore: update linux-firmware
* [`12654ec`](https://github.com/siderolabs/extensions/commit/12654ec141789239fd3aed9f09dc427b269206ad) feat: update vmtoolsd to v1.4.0
* [`47051c6`](https://github.com/siderolabs/extensions/commit/47051c6d5da0ab9daad21f158c54bfbea8817347) feat: update NVIDIA LTS to 580.82.07
* [`caa10a4`](https://github.com/siderolabs/extensions/commit/caa10a495fec59f2a726bf8df728ead8ec74e186) docs: update zfs readme for existing pools
* [`b86a64b`](https://github.com/siderolabs/extensions/commit/b86a64b230e2b77d8850dcb2393b5095dc018c01) feat: update dependencies
* [`ea43af9`](https://github.com/siderolabs/extensions/commit/ea43af91e0d9c730742821b8f58ffeebe9b003ef) feat: update Go to 1.25.1
* [`ffcd027`](https://github.com/siderolabs/extensions/commit/ffcd027e34114cb90bedb76eb53d71c6989b3852) chore: redo dependencies as SVG
* [`ef73a85`](https://github.com/siderolabs/extensions/commit/ef73a85d368405763143382c6e66dfe78e7cbf55) feat: update dependencies
* [`2273c9b`](https://github.com/siderolabs/extensions/commit/2273c9be9c4522499a476d46e3ab239991cb766e) release(v1.12.0-alpha.0): prepare release
* [`8976af3`](https://github.com/siderolabs/extensions/commit/8976af37b40f38b2135847fb88047ec44bd19203) fix: nvidia-container-toolkit: use SHA512 from a variable for tirpc
* [`5de79a6`](https://github.com/siderolabs/extensions/commit/5de79a6ba36aa306bb6145807169d41b23eb2c8b) feat: update to Linux 6.16 and GCC 15
* [`d6bc2ce`](https://github.com/siderolabs/extensions/commit/d6bc2ce44b67a6545e235ab733d20346f11fdc71) docs: fix catalog for qemu-guest-agent
* [`5ccda4b`](https://github.com/siderolabs/extensions/commit/5ccda4bdeb79fb916b52122dcc16df6444984735) feat: zerotier - add possible custom planet file
* [`df7a67d`](https://github.com/siderolabs/extensions/commit/df7a67dc8d985f2b104caf524efc530ea0bc5634) chore: refactor manifest for talos-vmtoolsd
* [`d7a938f`](https://github.com/siderolabs/extensions/commit/d7a938fe06b34247061a4fdec9a422d36e0e60a7) docs: update README.md
* [`263f699`](https://github.com/siderolabs/extensions/commit/263f699ea46177f18fd9c9510effad4e663dcb37) chore: annotate extensions with tiers
* [`59496eb`](https://github.com/siderolabs/extensions/commit/59496eb8761a360ca27ea3664277a0b2138a8601) feat: update to Go 1.25 and Linux 6.15
* [`40c7a03`](https://github.com/siderolabs/extensions/commit/40c7a03f1e488f4ebd96b61dac52719f3c1c02eb) feat: update NVIDIA LTS to series 580
* [`ea0d1a3`](https://github.com/siderolabs/extensions/commit/ea0d1a32a4bc947be119891e7cc97c7953ada3e4) feat: update Linux firmware and Intel u-code
* [`1b1d883`](https://github.com/siderolabs/extensions/commit/1b1d883e37eb999e4ed149e9e0252b6dafe1a80c) chore: update nfsrahead defaults
* [`ba3c2ac`](https://github.com/siderolabs/extensions/commit/ba3c2ac3521f3aa9ad667d390021194e7031042a) feat: update Go to 1.24.6
* [`7ef078a`](https://github.com/siderolabs/extensions/commit/7ef078a6324dd2cd9fd1cc319e8cfee84ebf7859) fix: remove sbom of kernel modules
* [`efcb066`](https://github.com/siderolabs/extensions/commit/efcb066a6634dd0bfaa0c45b99eaedc38e1b2d14) docs: add SBOM for more extensions
* [`b42fa41`](https://github.com/siderolabs/extensions/commit/b42fa4142f13a9a06de1b94d238fb295916ff13d) feat: update pkgs for containerd 2.1.4
* [`7f8a3a1`](https://github.com/siderolabs/extensions/commit/7f8a3a18cbaa3f052f816f5d98eb081af92c44a0) feat(ci): add grype scan
* [`35b176d`](https://github.com/siderolabs/extensions/commit/35b176d6e3468718a908b75c64542ca6db0a76b4) fix: nfsrahead udev rule
* [`b4c2a62`](https://github.com/siderolabs/extensions/commit/b4c2a62dc9f5d06b491f39ec9cb6f54202838ebe) docs: add SBOM for more extensions
* [`bbea573`](https://github.com/siderolabs/extensions/commit/bbea57328cfabaa3013ba4deb9f8a5b4634a21b2) feat: add thunderbolt udev rule
* [`c66e678`](https://github.com/siderolabs/extensions/commit/c66e678b2b0868350b53d910cd0d9a9a3458b42c) docs: add SBOM for container-runtimes
</p>
</details>

### Changes since v1.12.0-alpha.0
<details><summary>11 commits</summary>
<p>

* [`6962487`](https://github.com/siderolabs/extensions/commit/6962487685afd667999d6bfc175b646ff9366aba) feat: update extensions
* [`f106fb4`](https://github.com/siderolabs/extensions/commit/f106fb4ac3d0d3db8055938a60c71e799b892f84) feat: add usb-audio-drivers
* [`b382dba`](https://github.com/siderolabs/extensions/commit/b382dba8c747124b4b3985ef2f3d279af155c83d) feat: add netbird
* [`17be2f7`](https://github.com/siderolabs/extensions/commit/17be2f7b15e9c17e21f7fa2d77d250dbd2a0e68e) chore: update linux-firmware
* [`12654ec`](https://github.com/siderolabs/extensions/commit/12654ec141789239fd3aed9f09dc427b269206ad) feat: update vmtoolsd to v1.4.0
* [`47051c6`](https://github.com/siderolabs/extensions/commit/47051c6d5da0ab9daad21f158c54bfbea8817347) feat: update NVIDIA LTS to 580.82.07
* [`caa10a4`](https://github.com/siderolabs/extensions/commit/caa10a495fec59f2a726bf8df728ead8ec74e186) docs: update zfs readme for existing pools
* [`b86a64b`](https://github.com/siderolabs/extensions/commit/b86a64b230e2b77d8850dcb2393b5095dc018c01) feat: update dependencies
* [`ea43af9`](https://github.com/siderolabs/extensions/commit/ea43af91e0d9c730742821b8f58ffeebe9b003ef) feat: update Go to 1.25.1
* [`ffcd027`](https://github.com/siderolabs/extensions/commit/ffcd027e34114cb90bedb76eb53d71c6989b3852) chore: redo dependencies as SVG
* [`ef73a85`](https://github.com/siderolabs/extensions/commit/ef73a85d368405763143382c6e66dfe78e7cbf55) feat: update dependencies
</p>
</details>

### Changes from siderolabs/pkgs
<details><summary>32 commits</summary>
<p>

* [`202a8e6`](https://github.com/siderolabs/pkgs/commit/202a8e663efaf24b662f349c82c5b6addeb6b3a2) feat: update Linux to 6.16.9
* [`3a0900f`](https://github.com/siderolabs/pkgs/commit/3a0900f8b464f22773a153c65d85c6dd075cadba) feat: enable SRv6 LWTUNNEL and BPF support
* [`628efc8`](https://github.com/siderolabs/pkgs/commit/628efc86c2020464c4ee58f419b8b17c8f87aa45) chore: update linuxfirmware and rekres
* [`9d1fb02`](https://github.com/siderolabs/pkgs/commit/9d1fb029db9837af5529f7de371cc9bc709e8cbe) feat: support adding extra trusted certificates in the kernel
* [`7fe686d`](https://github.com/siderolabs/pkgs/commit/7fe686dec6959a32a6a6d6610cedd18d963412ad) fix: build nftables with embedded gmp
* [`fede0a7`](https://github.com/siderolabs/pkgs/commit/fede0a7ec672e835372b8915896fd0e775da0297) feat: add nft binary
* [`0dae01a`](https://github.com/siderolabs/pkgs/commit/0dae01a735bae635ab987febac42c382d851d7d0) feat: update NVIDIA to 580.82.07
* [`9ac2392`](https://github.com/siderolabs/pkgs/commit/9ac23925cf350075a4931a54176fdd3d9b9b7cb7) feat: enable Kernel config options for IPVS Maglev hashing scheduler support
* [`3c5315c`](https://github.com/siderolabs/pkgs/commit/3c5315cd2ae931eb76233d26283f861ace932b1d) feat: update dependencies
* [`122fa66`](https://github.com/siderolabs/pkgs/commit/122fa6626ff8c300623caa625bdc6bc72e866494) feat: update Linux to 6.16.6
* [`ab1e866`](https://github.com/siderolabs/pkgs/commit/ab1e86612ac903b811ecd3b76d55e85951190565) feat: update Go to 1.25.1
* [`7d6ef1b`](https://github.com/siderolabs/pkgs/commit/7d6ef1b187956a8cb2c837f339169b6cb7eb9c12) feat: update runc to 1.3.1
* [`e067c20`](https://github.com/siderolabs/pkgs/commit/e067c2015302c5069676727f047b6aef9ce0dc0c) feat: enable USB audio support
* [`c4faa38`](https://github.com/siderolabs/pkgs/commit/c4faa389341f6be5dad5fdd575acf61e9eb170f8) feat: bump dependencies
* [`453cdfc`](https://github.com/siderolabs/pkgs/commit/453cdfc2fdea9945c8e3531ef190971211eaaf13) feat: enable ublk support
* [`9824684`](https://github.com/siderolabs/pkgs/commit/982468471d8118ac4653b704512e5f847a148dd7) fix: enable memcg v1
* [`2447e11`](https://github.com/siderolabs/pkgs/commit/2447e11dcbcb5dc10703515e2185f753b04e20e0) feat: update Linux to 6.16, GCC to 15
* [`2cfb920`](https://github.com/siderolabs/pkgs/commit/2cfb920acd88d63c3d3ced3a5760549aa180208c) feat: update Linux to 6.15.11, update tools, rekres
* [`ab4e975`](https://github.com/siderolabs/pkgs/commit/ab4e9755b0e2dbf38c75db5d2ff7720f511fd50c) feat: update Linux to 6.12.43
* [`cd67e36`](https://github.com/siderolabs/pkgs/commit/cd67e3660fa0a2ad25ca4b8dcd3c1ce9b96b0b72) chore: update kernel config to support max SMP CPUs
* [`e3b2094`](https://github.com/siderolabs/pkgs/commit/e3b209474060f5a67e36c9239a3a066ee8ace2fe) fix: fix build for new NVIDIA drivers
* [`fd5fdfd`](https://github.com/siderolabs/pkgs/commit/fd5fdfde0bdc4dfc1e9990300df46b9af23c0dfd) feat: update Nvidia LTS to 580.65.06 and production to 570.172.08
* [`0edf426`](https://github.com/siderolabs/pkgs/commit/0edf426d758d67f7baaaa42facdc658396f02f9f) fix: backport CVE kernel patches to 6.12
* [`26d8fef`](https://github.com/siderolabs/pkgs/commit/26d8fefe10329e8d1c285014af0bffe1b9a65431) feat: enable Infiniband IRDMA support
* [`16b5fac`](https://github.com/siderolabs/pkgs/commit/16b5facdbb37f2ad0329bf131ded62cc9b1239a9) fix: re-enable CPUSETS_V1 cgroups controller
* [`fd53886`](https://github.com/siderolabs/pkgs/commit/fd53886f4f36e73181b7b1a0718801bf8e2aadb9) feat: update backportable dependencies
* [`d5f7467`](https://github.com/siderolabs/pkgs/commit/d5f746715727ec34fca7a87ab9f1fac2051f0f75) feat: update Go to 1.24.6
* [`0bd019f`](https://github.com/siderolabs/pkgs/commit/0bd019f29031b7461fbe49552b88d0e26861f955) feat: update containerd to 2.1.4
* [`0ba8b5b`](https://github.com/siderolabs/pkgs/commit/0ba8b5b49f3dedcc49f4040a6f5c57329f5c5605) feat: enable F71808E watchdog driver
* [`895a86b`](https://github.com/siderolabs/pkgs/commit/895a86bcdfedfd9ca1a698d8f8aa71e3600a22c2) fix: enable ISCSI IBFT
* [`a76a67c`](https://github.com/siderolabs/pkgs/commit/a76a67c860a5100f41223fea936712760b33a4cd) feat: update Linux to 6.12.40
* [`8b0a561`](https://github.com/siderolabs/pkgs/commit/8b0a56180198d360ea71b2c62669545b867f9a67) feat: enable bootloader control on amd64
</p>
</details>

### Changes from siderolabs/tools
<details><summary>8 commits</summary>
<p>

* [`4f90801`](https://github.com/siderolabs/tools/commit/4f908016475257651dc41a4250c2c843b5373d08) chore: update openssl, curl, libexpat and rekres
* [`c37ac80`](https://github.com/siderolabs/tools/commit/c37ac805a17daa8c0dc26da18b768864b821920b) feat: update Go to 1.25.1
* [`7c659e9`](https://github.com/siderolabs/tools/commit/7c659e92db3884737abda95e643995107aa14010) feat: update to GCC 15
* [`83fd7b7`](https://github.com/siderolabs/tools/commit/83fd7b7be62f2f59abeb24c971699895759ebb88) feat: migrate from pkg-config to pkgconf
* [`edafd5f`](https://github.com/siderolabs/tools/commit/edafd5f395b1fd31650270332a871c830a5fd781) feat: update toolchain for new Go and Linux headers
* [`65789c7`](https://github.com/siderolabs/tools/commit/65789c75ebd4020a444789cfd74d35fefc2497c2) chore: drop unused vars from Pkgfile
* [`52db66e`](https://github.com/siderolabs/tools/commit/52db66e8d9e1d83e4872a504d45fdabed31504f7) chore: drop protobuf-related stuff from tools
* [`e3c3ef2`](https://github.com/siderolabs/tools/commit/e3c3ef2b604fb80143a17879eeec9f30ca7b07dd) feat: update Go to 1.24.6
</p>
</details>

### Dependency Changes

* **github.com/siderolabs/pkgs**   v1.11.0-15-g2ac857a -> v1.12.0-alpha.0-30-g202a8e6
* **github.com/siderolabs/tools**  v1.11.0-2-g8556c73 -> v1.12.0-alpha.0-7-g4f90801

Previous release can be found at [v1.11.0](https://github.com/siderolabs/extensions/releases/tag/v1.11.0)

## [Talos System Extensions 1.12.0-alpha.0](https://github.com/siderolabs/extensions/releases/tag/v1.12.0-alpha.0) (2025-09-02)

Welcome to the v1.12.0-alpha.0 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.11/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

NVIDIA LTS: 580.65.06
NVIDIA Production: 570.172.08


### Contributors

* Andrey Smirnov
* Dmitrii Sharshakov
* Mateusz Urbanek
* Steven Kreitzer
* Noel Georgi
* Guillaume LEGRAIN
* Hugo Meyronneinc
* Jorik Jonker
* Steve Francis

### Changes
<details><summary>20 commits</summary>
<p>

* [`8976af3`](https://github.com/siderolabs/extensions/commit/8976af37b40f38b2135847fb88047ec44bd19203) fix: nvidia-container-toolkit: use SHA512 from a variable for tirpc
* [`5de79a6`](https://github.com/siderolabs/extensions/commit/5de79a6ba36aa306bb6145807169d41b23eb2c8b) feat: update to Linux 6.16 and GCC 15
* [`d6bc2ce`](https://github.com/siderolabs/extensions/commit/d6bc2ce44b67a6545e235ab733d20346f11fdc71) docs: fix catalog for qemu-guest-agent
* [`5ccda4b`](https://github.com/siderolabs/extensions/commit/5ccda4bdeb79fb916b52122dcc16df6444984735) feat: zerotier - add possible custom planet file
* [`df7a67d`](https://github.com/siderolabs/extensions/commit/df7a67dc8d985f2b104caf524efc530ea0bc5634) chore: refactor manifest for talos-vmtoolsd
* [`d7a938f`](https://github.com/siderolabs/extensions/commit/d7a938fe06b34247061a4fdec9a422d36e0e60a7) docs: update README.md
* [`263f699`](https://github.com/siderolabs/extensions/commit/263f699ea46177f18fd9c9510effad4e663dcb37) chore: annotate extensions with tiers
* [`59496eb`](https://github.com/siderolabs/extensions/commit/59496eb8761a360ca27ea3664277a0b2138a8601) feat: update to Go 1.25 and Linux 6.15
* [`40c7a03`](https://github.com/siderolabs/extensions/commit/40c7a03f1e488f4ebd96b61dac52719f3c1c02eb) feat: update NVIDIA LTS to series 580
* [`ea0d1a3`](https://github.com/siderolabs/extensions/commit/ea0d1a32a4bc947be119891e7cc97c7953ada3e4) feat: update Linux firmware and Intel u-code
* [`1b1d883`](https://github.com/siderolabs/extensions/commit/1b1d883e37eb999e4ed149e9e0252b6dafe1a80c) chore: update nfsrahead defaults
* [`ba3c2ac`](https://github.com/siderolabs/extensions/commit/ba3c2ac3521f3aa9ad667d390021194e7031042a) feat: update Go to 1.24.6
* [`7ef078a`](https://github.com/siderolabs/extensions/commit/7ef078a6324dd2cd9fd1cc319e8cfee84ebf7859) fix: remove sbom of kernel modules
* [`efcb066`](https://github.com/siderolabs/extensions/commit/efcb066a6634dd0bfaa0c45b99eaedc38e1b2d14) docs: add SBOM for more extensions
* [`b42fa41`](https://github.com/siderolabs/extensions/commit/b42fa4142f13a9a06de1b94d238fb295916ff13d) feat: update pkgs for containerd 2.1.4
* [`7f8a3a1`](https://github.com/siderolabs/extensions/commit/7f8a3a18cbaa3f052f816f5d98eb081af92c44a0) feat(ci): add grype scan
* [`35b176d`](https://github.com/siderolabs/extensions/commit/35b176d6e3468718a908b75c64542ca6db0a76b4) fix: nfsrahead udev rule
* [`b4c2a62`](https://github.com/siderolabs/extensions/commit/b4c2a62dc9f5d06b491f39ec9cb6f54202838ebe) docs: add SBOM for more extensions
* [`bbea573`](https://github.com/siderolabs/extensions/commit/bbea57328cfabaa3013ba4deb9f8a5b4634a21b2) feat: add thunderbolt udev rule
* [`c66e678`](https://github.com/siderolabs/extensions/commit/c66e678b2b0868350b53d910cd0d9a9a3458b42c) docs: add SBOM for container-runtimes
</p>
</details>

### Changes from siderolabs/pkgs
<details><summary>16 commits</summary>
<p>

* [`2447e11`](https://github.com/siderolabs/pkgs/commit/2447e11dcbcb5dc10703515e2185f753b04e20e0) feat: update Linux to 6.16, GCC to 15
* [`2cfb920`](https://github.com/siderolabs/pkgs/commit/2cfb920acd88d63c3d3ced3a5760549aa180208c) feat: update Linux to 6.15.11, update tools, rekres
* [`ab4e975`](https://github.com/siderolabs/pkgs/commit/ab4e9755b0e2dbf38c75db5d2ff7720f511fd50c) feat: update Linux to 6.12.43
* [`cd67e36`](https://github.com/siderolabs/pkgs/commit/cd67e3660fa0a2ad25ca4b8dcd3c1ce9b96b0b72) chore: update kernel config to support max SMP CPUs
* [`e3b2094`](https://github.com/siderolabs/pkgs/commit/e3b209474060f5a67e36c9239a3a066ee8ace2fe) fix: fix build for new NVIDIA drivers
* [`fd5fdfd`](https://github.com/siderolabs/pkgs/commit/fd5fdfde0bdc4dfc1e9990300df46b9af23c0dfd) feat: update Nvidia LTS to 580.65.06 and production to 570.172.08
* [`0edf426`](https://github.com/siderolabs/pkgs/commit/0edf426d758d67f7baaaa42facdc658396f02f9f) fix: backport CVE kernel patches to 6.12
* [`26d8fef`](https://github.com/siderolabs/pkgs/commit/26d8fefe10329e8d1c285014af0bffe1b9a65431) feat: enable Infiniband IRDMA support
* [`16b5fac`](https://github.com/siderolabs/pkgs/commit/16b5facdbb37f2ad0329bf131ded62cc9b1239a9) fix: re-enable CPUSETS_V1 cgroups controller
* [`fd53886`](https://github.com/siderolabs/pkgs/commit/fd53886f4f36e73181b7b1a0718801bf8e2aadb9) feat: update backportable dependencies
* [`d5f7467`](https://github.com/siderolabs/pkgs/commit/d5f746715727ec34fca7a87ab9f1fac2051f0f75) feat: update Go to 1.24.6
* [`0bd019f`](https://github.com/siderolabs/pkgs/commit/0bd019f29031b7461fbe49552b88d0e26861f955) feat: update containerd to 2.1.4
* [`0ba8b5b`](https://github.com/siderolabs/pkgs/commit/0ba8b5b49f3dedcc49f4040a6f5c57329f5c5605) feat: enable F71808E watchdog driver
* [`895a86b`](https://github.com/siderolabs/pkgs/commit/895a86bcdfedfd9ca1a698d8f8aa71e3600a22c2) fix: enable ISCSI IBFT
* [`a76a67c`](https://github.com/siderolabs/pkgs/commit/a76a67c860a5100f41223fea936712760b33a4cd) feat: update Linux to 6.12.40
* [`8b0a561`](https://github.com/siderolabs/pkgs/commit/8b0a56180198d360ea71b2c62669545b867f9a67) feat: enable bootloader control on amd64
</p>
</details>

### Changes from siderolabs/tools
<details><summary>6 commits</summary>
<p>

* [`7c659e9`](https://github.com/siderolabs/tools/commit/7c659e92db3884737abda95e643995107aa14010) feat: update to GCC 15
* [`83fd7b7`](https://github.com/siderolabs/tools/commit/83fd7b7be62f2f59abeb24c971699895759ebb88) feat: migrate from pkg-config to pkgconf
* [`edafd5f`](https://github.com/siderolabs/tools/commit/edafd5f395b1fd31650270332a871c830a5fd781) feat: update toolchain for new Go and Linux headers
* [`65789c7`](https://github.com/siderolabs/tools/commit/65789c75ebd4020a444789cfd74d35fefc2497c2) chore: drop unused vars from Pkgfile
* [`52db66e`](https://github.com/siderolabs/tools/commit/52db66e8d9e1d83e4872a504d45fdabed31504f7) chore: drop protobuf-related stuff from tools
* [`e3c3ef2`](https://github.com/siderolabs/tools/commit/e3c3ef2b604fb80143a17879eeec9f30ca7b07dd) feat: update Go to 1.24.6
</p>
</details>

### Dependency Changes

* **github.com/siderolabs/pkgs**   v1.11.0-15-g2ac857a -> v1.12.0-alpha.0-14-g2447e11
* **github.com/siderolabs/tools**  v1.11.0-2-g8556c73 -> v1.12.0-alpha.0-5-g7c659e9

Previous release can be found at [v1.11.0](https://github.com/siderolabs/extensions/releases/tag/v1.11.0)

## [Talos System Extensions 1.11.0-alpha.3](https://github.com/siderolabs/extensions/releases/tag/v1.11.0-alpha.3) (2025-07-02)

Welcome to the v1.11.0-alpha.3 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.11/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### HailoRT drivers

[HailoRT](https://github.com/hailo-ai/hailort-drivers) driver is now supported as an extension.


### Newt client

[Newt](https://github.com/fosrl/newt) client is now supported as an extension.


### Tenstorrent drivers

[Tennstorrent](https://github.com/tenstorrent/tt-kmd) driver is now supported as an extension.


### Component Updates

ZFS: 2.3.3
DRBD: 9.2.14
qemu-guest-agent: 10.0.2
fuse: 3.17.2
nut: 2.8.3
Tailscale: 1.84.0
Linux firmware: 20250613
metal-agent: 0.1.3
Intel u-code: 20250512
wasmedge: 0.6.0
Kata containers: 3.17.0
NVIDIA LTS: 535.247.01
NVIDIA Production: 570.140.08
NVIDIA Container Toolkit: 1.17.8
vmtoolsd: 1.1.0
newt: 1.2.1


### Youki Container Runtime

[Youki](https://github.com/youki-dev/youki) is now supported as a container runtime.


### Contributors

* Andrey Smirnov
* Noel Georgi
* Marco Mihai Condrache
* 0xBrandon
* Andrew Rynhard
* Camp
* Jean-Francois Roy
* Jorik Jonker
* Justin Garrison
* Michael Robbins
* Utku Ozdemir
* Yehia Amer

### Changes
<details><summary>35 commits</summary>
<p>

* [`5895d8b`](https://github.com/siderolabs/extensions/commit/5895d8b4b5d8d5756acde7369b4e489c25a58c4b) release(v1.11.0-alpha.2): prepare release
* [`50e4ba4`](https://github.com/siderolabs/extensions/commit/50e4ba4e132136d0ed5842113d096152ded1b9ac) feat: add DVBSky S952 firmware driver extension
* [`bc53fc3`](https://github.com/siderolabs/extensions/commit/bc53fc3b0c652c7b59aa00f4636a4da83ac7a0d4) feat: add Newt extension
* [`a094039`](https://github.com/siderolabs/extensions/commit/a094039c9344759cd6b213f746a2a896663c0372) feat: update dependencies via pkgs
* [`1f02973`](https://github.com/siderolabs/extensions/commit/1f02973917eb6544c9e6f25631898582a93226da) fix: nvme hostnqn lookup path
* [`0835e02`](https://github.com/siderolabs/extensions/commit/0835e025d2de83d6e9bd9f31f54c698e5665f553) feat: add hailort extension
* [`5c5403b`](https://github.com/siderolabs/extensions/commit/5c5403bb417e3690e2bf99c046db27d9b81405a8) feat: update vmtoolsd to v1.1.0
* [`0723b38`](https://github.com/siderolabs/extensions/commit/0723b38c9146a12d94ef54bcc554c41a1b9dee0b) feat: update to Go 1.24.4
* [`d13039b`](https://github.com/siderolabs/extensions/commit/d13039b66df25a2df5baf4791e6406e5087c1b14) release(v1.11.0-alpha.1): prepare release
* [`c26f543`](https://github.com/siderolabs/extensions/commit/c26f543bbd3313c58c14664f3da88eee657fe76e) fix: glib version
* [`29c809b`](https://github.com/siderolabs/extensions/commit/29c809b0a1eef9c8584931176079dbe282e3fb56) feat: udpate NVIDIA extensions
* [`76bba6d`](https://github.com/siderolabs/extensions/commit/76bba6d7c3f2ee00544198fb7b99dd50a20e3253) feat: bump dependencies
* [`f9b5bf6`](https://github.com/siderolabs/extensions/commit/f9b5bf630d74c172b05335de792ac95228c5683c) fix: nvidia builds
* [`5de8e28`](https://github.com/siderolabs/extensions/commit/5de8e28e8029ea2bf961b703289582de59eca0f1) fix: revert "fix(glibc): use lib64 for better compatibility"
* [`f161267`](https://github.com/siderolabs/extensions/commit/f1612673e2c3c3a97b155d39205a4ef95d2a286e) feat: update Intel u-code to 20250512
* [`1efc06b`](https://github.com/siderolabs/extensions/commit/1efc06bf0e22817e336ceb16c5328b204653c357) fix: nebula extension spec
* [`d668b07`](https://github.com/siderolabs/extensions/commit/d668b07d64ffc21268dfc1b98b60985d38e08203) fix(glibc): use lib64 for better compatibility
* [`30eb717`](https://github.com/siderolabs/extensions/commit/30eb717bb6ed4e546a1e794414d8e409778880cf) chore: bump metal-agent version to v0.1.3
* [`21b44b1`](https://github.com/siderolabs/extensions/commit/21b44b1559c008ac297201d5f22225fa45cb4834) fix: tailscale static builds
* [`5f1070a`](https://github.com/siderolabs/extensions/commit/5f1070a846d10145cf308ae576af3713e9fa3242) fix: staticallty link ecr-credential-provider
* [`40a0b65`](https://github.com/siderolabs/extensions/commit/40a0b65c86dc1b993ac7a73a6eaf45d8e7c361d8) feat: add tenstorrent extension
* [`3df6924`](https://github.com/siderolabs/extensions/commit/3df6924544fccac275e08cb75724e4eb0b47fbc4) feat: update Linux firmware to 20250509
* [`ac5ad5d`](https://github.com/siderolabs/extensions/commit/ac5ad5d76e1ac731a191a59a34dcedd6c8297b2b) feat: update pkgs with containerd 2.1.0
* [`29ce902`](https://github.com/siderolabs/extensions/commit/29ce902bdc66a295196b3349dd416d74b3bf588f) chore: update pkgs and zstd module
* [`9b311a0`](https://github.com/siderolabs/extensions/commit/9b311a06373a397153d1904ce7d411f25845c1a6) feat(panfrost): add kernel drivers
* [`f632ef9`](https://github.com/siderolabs/extensions/commit/f632ef9687bf352b1ffb051d4072fdebf20a10ed) feat: bump dependencies
* [`643c853`](https://github.com/siderolabs/extensions/commit/643c853bbfac1b735d8861eb00d5550a75514a07) fix(panfrost): add mali firmware
* [`e908223`](https://github.com/siderolabs/extensions/commit/e90822373e0a4a1e854f328352e0919c92798501) feat: update for new pkgs, ZFS 2.3.2
* [`bcc1d6e`](https://github.com/siderolabs/extensions/commit/bcc1d6e0cbfcc9045d525db4917c10041ad122b9) fix: lldpd build
* [`573ed8c`](https://github.com/siderolabs/extensions/commit/573ed8c3812ff648906194b6d4f5f7cb48b90c8b) release(v1.11.0-alpha.0): prepare release
* [`0fa2a42`](https://github.com/siderolabs/extensions/commit/0fa2a428f05907ad285bf6f0ac934216e7a3bf87) chore: prepare for 1.11.0-alpha.0 release
* [`08108ca`](https://github.com/siderolabs/extensions/commit/08108cabd4a7fb8947fba460009de6bdf9ee44e3) feat: add youki container runtime extension
* [`e45c086`](https://github.com/siderolabs/extensions/commit/e45c086757e6c9b39fccc6024ee48783956f0285) fix: build of tirpc
* [`6c7422b`](https://github.com/siderolabs/extensions/commit/6c7422b87573bc3919a75bc4dafe71d6bdf06a62) feat: update pkgs
* [`5bf5413`](https://github.com/siderolabs/extensions/commit/5bf5413437d0d3df0dc368b39a9292793f37d698) fix: add SSL mount to Tailscale
</p>
</details>

### Changes since v1.11.0-alpha.2
<details><summary>0 commit</summary>
<p>

</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.10.0](https://github.com/siderolabs/extensions/releases/tag/v1.10.0)

## [Talos System Extensions 1.11.0-alpha.2](https://github.com/siderolabs/extensions/releases/tag/v1.11.0-alpha.2) (2025-07-01)

Welcome to the v1.11.0-alpha.2 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.11/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### HailoRT drivers

[HailoRT](https://github.com/hailo-ai/hailort-drivers) driver is now supported as an extension.


### Newt client

[Newt](https://github.com/fosrl/newt) client is now supported as an extension.


### Tenstorrent drivers

[Tennstorrent](https://github.com/tenstorrent/tt-kmd) driver is now supported as an extension.


### Component Updates

ZFS: 2.3.3
DRBD: 9.2.14
qemu-guest-agent: 10.0.2
fuse: 3.17.2
nut: 2.8.3
Tailscale: 1.84.0
Linux firmware: 20250613
metal-agent: 0.1.3
Intel u-code: 20250512
wasmedge: 0.6.0
Kata containers: 3.17.0
NVIDIA LTS: 535.247.01
NVIDIA Production: 570.140.08
NVIDIA Container Toolkit: 1.17.8
vmtoolsd: 1.1.0
newt: 1.2.1


### Youki Container Runtime

[Youki](https://github.com/youki-dev/youki) is now supported as a container runtime.


### Contributors

* Andrey Smirnov
* Noel Georgi
* Marco Mihai Condrache
* 0xBrandon
* Andrew Rynhard
* Camp
* Jean-Francois Roy
* Jorik Jonker
* Justin Garrison
* Michael Robbins
* Utku Ozdemir
* Yehia Amer

### Changes
<details><summary>34 commits</summary>
<p>

* [`50e4ba4`](https://github.com/siderolabs/extensions/commit/50e4ba4e132136d0ed5842113d096152ded1b9ac) feat: add DVBSky S952 firmware driver extension
* [`bc53fc3`](https://github.com/siderolabs/extensions/commit/bc53fc3b0c652c7b59aa00f4636a4da83ac7a0d4) feat: add Newt extension
* [`a094039`](https://github.com/siderolabs/extensions/commit/a094039c9344759cd6b213f746a2a896663c0372) feat: update dependencies via pkgs
* [`1f02973`](https://github.com/siderolabs/extensions/commit/1f02973917eb6544c9e6f25631898582a93226da) fix: nvme hostnqn lookup path
* [`0835e02`](https://github.com/siderolabs/extensions/commit/0835e025d2de83d6e9bd9f31f54c698e5665f553) feat: add hailort extension
* [`5c5403b`](https://github.com/siderolabs/extensions/commit/5c5403bb417e3690e2bf99c046db27d9b81405a8) feat: update vmtoolsd to v1.1.0
* [`0723b38`](https://github.com/siderolabs/extensions/commit/0723b38c9146a12d94ef54bcc554c41a1b9dee0b) feat: update to Go 1.24.4
* [`d13039b`](https://github.com/siderolabs/extensions/commit/d13039b66df25a2df5baf4791e6406e5087c1b14) release(v1.11.0-alpha.1): prepare release
* [`c26f543`](https://github.com/siderolabs/extensions/commit/c26f543bbd3313c58c14664f3da88eee657fe76e) fix: glib version
* [`29c809b`](https://github.com/siderolabs/extensions/commit/29c809b0a1eef9c8584931176079dbe282e3fb56) feat: udpate NVIDIA extensions
* [`76bba6d`](https://github.com/siderolabs/extensions/commit/76bba6d7c3f2ee00544198fb7b99dd50a20e3253) feat: bump dependencies
* [`f9b5bf6`](https://github.com/siderolabs/extensions/commit/f9b5bf630d74c172b05335de792ac95228c5683c) fix: nvidia builds
* [`5de8e28`](https://github.com/siderolabs/extensions/commit/5de8e28e8029ea2bf961b703289582de59eca0f1) fix: revert "fix(glibc): use lib64 for better compatibility"
* [`f161267`](https://github.com/siderolabs/extensions/commit/f1612673e2c3c3a97b155d39205a4ef95d2a286e) feat: update Intel u-code to 20250512
* [`1efc06b`](https://github.com/siderolabs/extensions/commit/1efc06bf0e22817e336ceb16c5328b204653c357) fix: nebula extension spec
* [`d668b07`](https://github.com/siderolabs/extensions/commit/d668b07d64ffc21268dfc1b98b60985d38e08203) fix(glibc): use lib64 for better compatibility
* [`30eb717`](https://github.com/siderolabs/extensions/commit/30eb717bb6ed4e546a1e794414d8e409778880cf) chore: bump metal-agent version to v0.1.3
* [`21b44b1`](https://github.com/siderolabs/extensions/commit/21b44b1559c008ac297201d5f22225fa45cb4834) fix: tailscale static builds
* [`5f1070a`](https://github.com/siderolabs/extensions/commit/5f1070a846d10145cf308ae576af3713e9fa3242) fix: staticallty link ecr-credential-provider
* [`40a0b65`](https://github.com/siderolabs/extensions/commit/40a0b65c86dc1b993ac7a73a6eaf45d8e7c361d8) feat: add tenstorrent extension
* [`3df6924`](https://github.com/siderolabs/extensions/commit/3df6924544fccac275e08cb75724e4eb0b47fbc4) feat: update Linux firmware to 20250509
* [`ac5ad5d`](https://github.com/siderolabs/extensions/commit/ac5ad5d76e1ac731a191a59a34dcedd6c8297b2b) feat: update pkgs with containerd 2.1.0
* [`29ce902`](https://github.com/siderolabs/extensions/commit/29ce902bdc66a295196b3349dd416d74b3bf588f) chore: update pkgs and zstd module
* [`9b311a0`](https://github.com/siderolabs/extensions/commit/9b311a06373a397153d1904ce7d411f25845c1a6) feat(panfrost): add kernel drivers
* [`f632ef9`](https://github.com/siderolabs/extensions/commit/f632ef9687bf352b1ffb051d4072fdebf20a10ed) feat: bump dependencies
* [`643c853`](https://github.com/siderolabs/extensions/commit/643c853bbfac1b735d8861eb00d5550a75514a07) fix(panfrost): add mali firmware
* [`e908223`](https://github.com/siderolabs/extensions/commit/e90822373e0a4a1e854f328352e0919c92798501) feat: update for new pkgs, ZFS 2.3.2
* [`bcc1d6e`](https://github.com/siderolabs/extensions/commit/bcc1d6e0cbfcc9045d525db4917c10041ad122b9) fix: lldpd build
* [`573ed8c`](https://github.com/siderolabs/extensions/commit/573ed8c3812ff648906194b6d4f5f7cb48b90c8b) release(v1.11.0-alpha.0): prepare release
* [`0fa2a42`](https://github.com/siderolabs/extensions/commit/0fa2a428f05907ad285bf6f0ac934216e7a3bf87) chore: prepare for 1.11.0-alpha.0 release
* [`08108ca`](https://github.com/siderolabs/extensions/commit/08108cabd4a7fb8947fba460009de6bdf9ee44e3) feat: add youki container runtime extension
* [`e45c086`](https://github.com/siderolabs/extensions/commit/e45c086757e6c9b39fccc6024ee48783956f0285) fix: build of tirpc
* [`6c7422b`](https://github.com/siderolabs/extensions/commit/6c7422b87573bc3919a75bc4dafe71d6bdf06a62) feat: update pkgs
* [`5bf5413`](https://github.com/siderolabs/extensions/commit/5bf5413437d0d3df0dc368b39a9292793f37d698) fix: add SSL mount to Tailscale
</p>
</details>

### Changes since v1.11.0-alpha.1
<details><summary>7 commits</summary>
<p>

* [`50e4ba4`](https://github.com/siderolabs/extensions/commit/50e4ba4e132136d0ed5842113d096152ded1b9ac) feat: add DVBSky S952 firmware driver extension
* [`bc53fc3`](https://github.com/siderolabs/extensions/commit/bc53fc3b0c652c7b59aa00f4636a4da83ac7a0d4) feat: add Newt extension
* [`a094039`](https://github.com/siderolabs/extensions/commit/a094039c9344759cd6b213f746a2a896663c0372) feat: update dependencies via pkgs
* [`1f02973`](https://github.com/siderolabs/extensions/commit/1f02973917eb6544c9e6f25631898582a93226da) fix: nvme hostnqn lookup path
* [`0835e02`](https://github.com/siderolabs/extensions/commit/0835e025d2de83d6e9bd9f31f54c698e5665f553) feat: add hailort extension
* [`5c5403b`](https://github.com/siderolabs/extensions/commit/5c5403bb417e3690e2bf99c046db27d9b81405a8) feat: update vmtoolsd to v1.1.0
* [`0723b38`](https://github.com/siderolabs/extensions/commit/0723b38c9146a12d94ef54bcc554c41a1b9dee0b) feat: update to Go 1.24.4
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.10.0](https://github.com/siderolabs/extensions/releases/tag/v1.10.0)

## [Talos System Extensions 1.11.0-alpha.1](https://github.com/siderolabs/extensions/releases/tag/v1.11.0-alpha.1) (2025-06-05)

Welcome to the v1.11.0-alpha.1 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.11/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Tenstorrent drivers

[Tennstorrent](https://github.com/tenstorrent/tt-kmd) driver is now supported as an extension.


### Component Updates

ZFS: 2.3.2
qemu-guest-agent: 10.0.2
fuse: 3.17.2
nut: 2.8.3
Tailscale: 1.84.0
Linux firmware: 20250509
metal-agent: 0.1.3
Intel u-code: 20250512
wasmedge: 0.6.0
Kata containers: 3.17.0
NVIDIA LTS: 535.247.01
NVIDIA Production: 570.140.08
NVIDIA Container Toolkit: 1.17.8


### Youki Container Runtime

[Youki](https://github.com/youki-dev/youki) is now supported as a container runtime.


### Contributors

* Andrey Smirnov
* Noel Georgi
* Marco Mihai Condrache
* 0xBrandon
* Andrew Rynhard
* Jean-Francois Roy
* Justin Garrison
* Utku Ozdemir

### Changes
<details><summary>26 commits</summary>
<p>

* [`c26f543`](https://github.com/siderolabs/extensions/commit/c26f543bbd3313c58c14664f3da88eee657fe76e) fix: glib version
* [`29c809b`](https://github.com/siderolabs/extensions/commit/29c809b0a1eef9c8584931176079dbe282e3fb56) feat: udpate NVIDIA extensions
* [`76bba6d`](https://github.com/siderolabs/extensions/commit/76bba6d7c3f2ee00544198fb7b99dd50a20e3253) feat: bump dependencies
* [`f9b5bf6`](https://github.com/siderolabs/extensions/commit/f9b5bf630d74c172b05335de792ac95228c5683c) fix: nvidia builds
* [`5de8e28`](https://github.com/siderolabs/extensions/commit/5de8e28e8029ea2bf961b703289582de59eca0f1) fix: revert "fix(glibc): use lib64 for better compatibility"
* [`f161267`](https://github.com/siderolabs/extensions/commit/f1612673e2c3c3a97b155d39205a4ef95d2a286e) feat: update Intel u-code to 20250512
* [`1efc06b`](https://github.com/siderolabs/extensions/commit/1efc06bf0e22817e336ceb16c5328b204653c357) fix: nebula extension spec
* [`d668b07`](https://github.com/siderolabs/extensions/commit/d668b07d64ffc21268dfc1b98b60985d38e08203) fix(glibc): use lib64 for better compatibility
* [`30eb717`](https://github.com/siderolabs/extensions/commit/30eb717bb6ed4e546a1e794414d8e409778880cf) chore: bump metal-agent version to v0.1.3
* [`21b44b1`](https://github.com/siderolabs/extensions/commit/21b44b1559c008ac297201d5f22225fa45cb4834) fix: tailscale static builds
* [`5f1070a`](https://github.com/siderolabs/extensions/commit/5f1070a846d10145cf308ae576af3713e9fa3242) fix: staticallty link ecr-credential-provider
* [`40a0b65`](https://github.com/siderolabs/extensions/commit/40a0b65c86dc1b993ac7a73a6eaf45d8e7c361d8) feat: add tenstorrent extension
* [`3df6924`](https://github.com/siderolabs/extensions/commit/3df6924544fccac275e08cb75724e4eb0b47fbc4) feat: update Linux firmware to 20250509
* [`ac5ad5d`](https://github.com/siderolabs/extensions/commit/ac5ad5d76e1ac731a191a59a34dcedd6c8297b2b) feat: update pkgs with containerd 2.1.0
* [`29ce902`](https://github.com/siderolabs/extensions/commit/29ce902bdc66a295196b3349dd416d74b3bf588f) chore: update pkgs and zstd module
* [`9b311a0`](https://github.com/siderolabs/extensions/commit/9b311a06373a397153d1904ce7d411f25845c1a6) feat(panfrost): add kernel drivers
* [`f632ef9`](https://github.com/siderolabs/extensions/commit/f632ef9687bf352b1ffb051d4072fdebf20a10ed) feat: bump dependencies
* [`643c853`](https://github.com/siderolabs/extensions/commit/643c853bbfac1b735d8861eb00d5550a75514a07) fix(panfrost): add mali firmware
* [`e908223`](https://github.com/siderolabs/extensions/commit/e90822373e0a4a1e854f328352e0919c92798501) feat: update for new pkgs, ZFS 2.3.2
* [`bcc1d6e`](https://github.com/siderolabs/extensions/commit/bcc1d6e0cbfcc9045d525db4917c10041ad122b9) fix: lldpd build
* [`573ed8c`](https://github.com/siderolabs/extensions/commit/573ed8c3812ff648906194b6d4f5f7cb48b90c8b) release(v1.11.0-alpha.0): prepare release
* [`0fa2a42`](https://github.com/siderolabs/extensions/commit/0fa2a428f05907ad285bf6f0ac934216e7a3bf87) chore: prepare for 1.11.0-alpha.0 release
* [`08108ca`](https://github.com/siderolabs/extensions/commit/08108cabd4a7fb8947fba460009de6bdf9ee44e3) feat: add youki container runtime extension
* [`e45c086`](https://github.com/siderolabs/extensions/commit/e45c086757e6c9b39fccc6024ee48783956f0285) fix: build of tirpc
* [`6c7422b`](https://github.com/siderolabs/extensions/commit/6c7422b87573bc3919a75bc4dafe71d6bdf06a62) feat: update pkgs
* [`5bf5413`](https://github.com/siderolabs/extensions/commit/5bf5413437d0d3df0dc368b39a9292793f37d698) fix: add SSL mount to Tailscale
</p>
</details>

### Changes since v1.11.0-alpha.0
<details><summary>20 commits</summary>
<p>

* [`c26f543`](https://github.com/siderolabs/extensions/commit/c26f543bbd3313c58c14664f3da88eee657fe76e) fix: glib version
* [`29c809b`](https://github.com/siderolabs/extensions/commit/29c809b0a1eef9c8584931176079dbe282e3fb56) feat: udpate NVIDIA extensions
* [`76bba6d`](https://github.com/siderolabs/extensions/commit/76bba6d7c3f2ee00544198fb7b99dd50a20e3253) feat: bump dependencies
* [`f9b5bf6`](https://github.com/siderolabs/extensions/commit/f9b5bf630d74c172b05335de792ac95228c5683c) fix: nvidia builds
* [`5de8e28`](https://github.com/siderolabs/extensions/commit/5de8e28e8029ea2bf961b703289582de59eca0f1) fix: revert "fix(glibc): use lib64 for better compatibility"
* [`f161267`](https://github.com/siderolabs/extensions/commit/f1612673e2c3c3a97b155d39205a4ef95d2a286e) feat: update Intel u-code to 20250512
* [`1efc06b`](https://github.com/siderolabs/extensions/commit/1efc06bf0e22817e336ceb16c5328b204653c357) fix: nebula extension spec
* [`d668b07`](https://github.com/siderolabs/extensions/commit/d668b07d64ffc21268dfc1b98b60985d38e08203) fix(glibc): use lib64 for better compatibility
* [`30eb717`](https://github.com/siderolabs/extensions/commit/30eb717bb6ed4e546a1e794414d8e409778880cf) chore: bump metal-agent version to v0.1.3
* [`21b44b1`](https://github.com/siderolabs/extensions/commit/21b44b1559c008ac297201d5f22225fa45cb4834) fix: tailscale static builds
* [`5f1070a`](https://github.com/siderolabs/extensions/commit/5f1070a846d10145cf308ae576af3713e9fa3242) fix: staticallty link ecr-credential-provider
* [`40a0b65`](https://github.com/siderolabs/extensions/commit/40a0b65c86dc1b993ac7a73a6eaf45d8e7c361d8) feat: add tenstorrent extension
* [`3df6924`](https://github.com/siderolabs/extensions/commit/3df6924544fccac275e08cb75724e4eb0b47fbc4) feat: update Linux firmware to 20250509
* [`ac5ad5d`](https://github.com/siderolabs/extensions/commit/ac5ad5d76e1ac731a191a59a34dcedd6c8297b2b) feat: update pkgs with containerd 2.1.0
* [`29ce902`](https://github.com/siderolabs/extensions/commit/29ce902bdc66a295196b3349dd416d74b3bf588f) chore: update pkgs and zstd module
* [`9b311a0`](https://github.com/siderolabs/extensions/commit/9b311a06373a397153d1904ce7d411f25845c1a6) feat(panfrost): add kernel drivers
* [`f632ef9`](https://github.com/siderolabs/extensions/commit/f632ef9687bf352b1ffb051d4072fdebf20a10ed) feat: bump dependencies
* [`643c853`](https://github.com/siderolabs/extensions/commit/643c853bbfac1b735d8861eb00d5550a75514a07) fix(panfrost): add mali firmware
* [`e908223`](https://github.com/siderolabs/extensions/commit/e90822373e0a4a1e854f328352e0919c92798501) feat: update for new pkgs, ZFS 2.3.2
* [`bcc1d6e`](https://github.com/siderolabs/extensions/commit/bcc1d6e0cbfcc9045d525db4917c10041ad122b9) fix: lldpd build
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.10.0](https://github.com/siderolabs/extensions/releases/tag/v1.10.0)

## [Talos System Extensions 1.11.0-alpha.0](https://github.com/siderolabs/extensions/releases/tag/v1.11.0-alpha.0) (2025-05-01)

Welcome to the v1.11.0-alpha.0 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.11/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates



### Youki Container Runtime

[Youki](https://github.com/youki-dev/youki) is now supported as a container runtime.


### Contributors

* Andrey Smirnov
* 0xBrandon
* Andrew Rynhard

### Changes
<details><summary>5 commits</summary>
<p>

* [`0fa2a42`](https://github.com/siderolabs/extensions/commit/0fa2a428f05907ad285bf6f0ac934216e7a3bf87) chore: prepare for 1.11.0-alpha.0 release
* [`08108ca`](https://github.com/siderolabs/extensions/commit/08108cabd4a7fb8947fba460009de6bdf9ee44e3) feat: add youki container runtime extension
* [`e45c086`](https://github.com/siderolabs/extensions/commit/e45c086757e6c9b39fccc6024ee48783956f0285) fix: build of tirpc
* [`6c7422b`](https://github.com/siderolabs/extensions/commit/6c7422b87573bc3919a75bc4dafe71d6bdf06a62) feat: update pkgs
* [`5bf5413`](https://github.com/siderolabs/extensions/commit/5bf5413437d0d3df0dc368b39a9292793f37d698) fix: add SSL mount to Tailscale
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.10.0](https://github.com/siderolabs/extensions/releases/tag/v1.10.0)

## [Talos System Extensions 1.10.0-alpha.3](https://github.com/siderolabs/extensions/releases/tag/v1.10.0-alpha.3) (2025-03-24)

Welcome to the v1.10.0-alpha.3 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.10/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Nebula

[Nebula](https://github.com/slackhq/nebula) is now supported as a system extension.


### NFS Server

The NFS server (nfds) as a kernel module is now supported as a system extension.


### Component Updates

Linux Firmware: 20250311
stargz-snapshotter: 0.16.3
ecr-credential-provider: 1.32.1
wasm-edge: 0.5.0
spin: 0.18.0
qemu-guest-agent: 9.2.2
Tailscale: 1.80.3
ZFS: 2.3.1
NVIDIA LTS: 535.230.02
NVIDIA Production: 550.144.03
NVIDIA Container Toolkit: 1.17.4
Intel u-code: 20250211
Gvisor: 20250319.0
Kata Containers: 3.15.0
crun: 1.20
Glibc: 2.41
libseccomp: 2.6.0
Open-iSCSI: 2.1.11


### Contributors

* Andrey Smirnov
* Noel Georgi
* Dmitry Sharshakov
* Utku Ozdemir
* Dmitrii Sharshakov
* Maxime NARBAUD
* Skyler Mäntysaari
* Adam Cirillo
* David Donchez
* Devin Buhl
* Jorik Jonker
* Joseph Glanville
* Lin Yang
* Martin Schuessler
* Rob
* Tom Zaspel
* Will Glynn
* Yevhen Kolomeiko
* iamawacko
* inceabdullah
* mehlc
* 千橘 雫霞

### Changes
<details><summary>53 commits</summary>
<p>

* [`cd1af7f`](https://github.com/siderolabs/extensions/commit/cd1af7f910854bc173ccd91c09a0282a2045eaa0) docs: update README.md
* [`4ef5008`](https://github.com/siderolabs/extensions/commit/4ef5008629335fdcb505ed6166bb52e810214902) feat: update dependencies
* [`aefa9a1`](https://github.com/siderolabs/extensions/commit/aefa9a18dda315157feb1fcc77b6ce9d1c7d6dd8) fix: kata containers build
* [`4bf8841`](https://github.com/siderolabs/extensions/commit/4bf88414a36267c221e1837354d32c98ff9e525e) feat: add helper for supporting the RevolutionPi4
* [`1e2504c`](https://github.com/siderolabs/extensions/commit/1e2504c0935e224b1bb86764e04c1b36b7e73d71) feat: add zerotier extension
* [`69abda0`](https://github.com/siderolabs/extensions/commit/69abda09b5b6f10ca022b266c24deb4f158cb0e6) feat: add extenstion for panfrost module
* [`da519cf`](https://github.com/siderolabs/extensions/commit/da519cf25ad1ef7d882d666ea24ce413293d7f3d) feat: update various extensions
* [`003abea`](https://github.com/siderolabs/extensions/commit/003abea77b99eea5f360c294008e12007bebdeb5) chore: fix Nebula image link in README
* [`d02d972`](https://github.com/siderolabs/extensions/commit/d02d97243155b1cb632580be43d3f7d68fd9864c) chore: unify buildkits
* [`7b3627c`](https://github.com/siderolabs/extensions/commit/7b3627c89b8c93744ca810cde9c5f1381f8584fd) feat: update dependencies
* [`b28f3e1`](https://github.com/siderolabs/extensions/commit/b28f3e1acdc00d751256dc880fb983eb57ee8876) feat: add nfsd extension
* [`edc675e`](https://github.com/siderolabs/extensions/commit/edc675ed726f2feb863645a65134b8c96251d696) release(v1.10.0-alpha.2): prepare release
* [`390ed7f`](https://github.com/siderolabs/extensions/commit/390ed7f8b523613a792367ce9421641a598fcba7) feat: sync kernel version for Talos v1.10.0-alpha.2
* [`e974d6e`](https://github.com/siderolabs/extensions/commit/e974d6e1fcd28b064c37c4c2bec6c3cc8159f6c2) feat: update qlogic firmware for qla2xxx
* [`745e012`](https://github.com/siderolabs/extensions/commit/745e012937fe3e90f8725b9685fb164de3a74969) feat: use tools image from `tools`
* [`8732ec1`](https://github.com/siderolabs/extensions/commit/8732ec1ccfa7631f9500c0b8264ef9648823a776) feat: use reproducibly built Python packages
* [`c6b6c61`](https://github.com/siderolabs/extensions/commit/c6b6c615098ae7252ad2feef1fee67796f9831be) feat: add Nebula extension to Talos
* [`f5c4efa`](https://github.com/siderolabs/extensions/commit/f5c4efaefc3e15dbe7e864e5a1b9bb20dcb25771) docs: correct typo in lldpd extension
* [`bf4027a`](https://github.com/siderolabs/extensions/commit/bf4027a724747f742dd09109fbf33712b9e6557b) chore: remove duplicate commands
* [`c95a427`](https://github.com/siderolabs/extensions/commit/c95a427e54125ec89cc69594dfc93f50a6850fa9) chore: update pkgs
* [`aa141a6`](https://github.com/siderolabs/extensions/commit/aa141a6a7539c99c3f3f3c7116644167033fa1f7) fix: use proper stub for vmtoolsd on arm64
* [`8591d3c`](https://github.com/siderolabs/extensions/commit/8591d3c8ba44435ed81568b92e3ed69717b304bd) fix: update NVIDIA runtime and make its CLI build with current Go
* [`4e31964`](https://github.com/siderolabs/extensions/commit/4e3196407529985a8dd0f956df365181adc416d6) feat: update Intel u-code to 20250211
* [`fd5b270`](https://github.com/siderolabs/extensions/commit/fd5b2700fea4262f98601c9f16d94cac957b50bb) feat: update talos-vmtoolsd to v1.0.0
* [`e12c495`](https://github.com/siderolabs/extensions/commit/e12c4959281b94154c944d42643e6a70d093cc8e) chore: update Linux to 6.12.13
* [`8a17f71`](https://github.com/siderolabs/extensions/commit/8a17f71183c1b6f5347f7fdadfee077209ede48e) feat: bump metal agent to v0.1.2
* [`5cd226e`](https://github.com/siderolabs/extensions/commit/5cd226e3eaef65e9ec8cc902a1ec4f3d4b26f8b1) chore: build with new toolchain
* [`95ddb77`](https://github.com/siderolabs/extensions/commit/95ddb770e659786bf1b6f7ff4c2de233b6ea7f57) feat: mount host ca certs into metal agent
* [`ad72efd`](https://github.com/siderolabs/extensions/commit/ad72efd0cb6845017d018a9242c9ca5056142edf) release(v1.10.0-alpha.1): prepare release
* [`c21e5c4`](https://github.com/siderolabs/extensions/commit/c21e5c4af46bc0dd303e944e207c44dd759773e6) chore: bump pkgs to the latest
* [`70da875`](https://github.com/siderolabs/extensions/commit/70da87510b61ad1a29f22cbdb19dcc30d36e1f91) feat: update dependencies
* [`b1a7dd6`](https://github.com/siderolabs/extensions/commit/b1a7dd670e9b7455b956b98811795c532151e4ec) feat: add nvme cli
* [`4a2e536`](https://github.com/siderolabs/extensions/commit/4a2e5368d4e7db340d2fcb81e0ba38c871489f3a) feat: rework iscsi-tools
* [`ec5e273`](https://github.com/siderolabs/extensions/commit/ec5e273f1aca1dc43ea20c603b82fc904e4bc207) fix: add both Aenix and Enix in MAINTAINERS file
* [`1d51d1d`](https://github.com/siderolabs/extensions/commit/1d51d1d8a4d757d74ed6050d8e323ce251e5dddf) fix: dvb extension as it was missing modules and dep on v4l-uvc-drivers
* [`9c92bda`](https://github.com/siderolabs/extensions/commit/9c92bda95b12c7c00a585778423c8ec8129465c5) fix: unable to override runtime defaults
* [`db466d1`](https://github.com/siderolabs/extensions/commit/db466d1025443ee0b92aa3410b1b20050f64ada9) fix: zfs udev rules installation
* [`e5544b5`](https://github.com/siderolabs/extensions/commit/e5544b5363d5a23c72ecfea2ee3cbff6d7e5dba4) feat: update dependencies
* [`796c40f`](https://github.com/siderolabs/extensions/commit/796c40ff2203cbf1a26b6b12a31c54cf3256dee9) release(v1.10.0-alpha.0): prepare release
* [`1f8bd59`](https://github.com/siderolabs/extensions/commit/1f8bd594049748f125d6d9f8cb52438f58d2eeaf) docs: correct typo
* [`01771bc`](https://github.com/siderolabs/extensions/commit/01771bc305edb2de05c83e80bae1bf5acccd25c6) chore: rekres to simplify `.kres.yaml` defaults
* [`cc467e8`](https://github.com/siderolabs/extensions/commit/cc467e806a5c9eafdf264915eef3eb9bfae2f045) feat: update Linux firmware to 20241210
* [`266346b`](https://github.com/siderolabs/extensions/commit/266346b7142d99670b9f0be2115e462f8490f7cb) chore: rekres for renovate changes
* [`e2b1497`](https://github.com/siderolabs/extensions/commit/e2b149733ebb93023da96551bf286b1e44ac2d0f) fix: nvidia-fabricmanager production
* [`b449434`](https://github.com/siderolabs/extensions/commit/b44943495bc79a1b32a9c232d6c8891a38bab808) fix: add gsc_proxy/mei_gsc_proxy to mei modules
* [`434bd5f`](https://github.com/siderolabs/extensions/commit/434bd5fb78b7bd5b235bd8d3227a5e90bfdbfcd2) fix: use cloudflared release binaries
* [`68c9650`](https://github.com/siderolabs/extensions/commit/68c9650d20da7217986ca91820589236e8c6e64d) chore: bump metal agent version
* [`c7dcaaa`](https://github.com/siderolabs/extensions/commit/c7dcaaa6130a273aac2380a76fee241fb400704c) feat: update ZFS in extensions to 2.2.7
* [`1dd6c36`](https://github.com/siderolabs/extensions/commit/1dd6c364b8aae54a891ef1b371417e4b6b263030) feat: add cloudflared system extension
* [`43efd87`](https://github.com/siderolabs/extensions/commit/43efd87cb106fd9b062ef4ad4f7831eaf7b4fe09) docs: update README.md
* [`ea263ae`](https://github.com/siderolabs/extensions/commit/ea263ae1601e4bf8361119bb68808ed680b2b30d) feat: add dvb-cx23885 extension
* [`4462437`](https://github.com/siderolabs/extensions/commit/44624377575bfecc103dc10a691524a5e2f050d2) docs: replace last command to show the mount
* [`778d80c`](https://github.com/siderolabs/extensions/commit/778d80cd9a9c2be343f5113af722619631334656) feat: set PATH variable in metal-agent
</p>
</details>

### Changes since v1.10.0-alpha.2
<details><summary>11 commits</summary>
<p>

* [`cd1af7f`](https://github.com/siderolabs/extensions/commit/cd1af7f910854bc173ccd91c09a0282a2045eaa0) docs: update README.md
* [`4ef5008`](https://github.com/siderolabs/extensions/commit/4ef5008629335fdcb505ed6166bb52e810214902) feat: update dependencies
* [`aefa9a1`](https://github.com/siderolabs/extensions/commit/aefa9a18dda315157feb1fcc77b6ce9d1c7d6dd8) fix: kata containers build
* [`4bf8841`](https://github.com/siderolabs/extensions/commit/4bf88414a36267c221e1837354d32c98ff9e525e) feat: add helper for supporting the RevolutionPi4
* [`1e2504c`](https://github.com/siderolabs/extensions/commit/1e2504c0935e224b1bb86764e04c1b36b7e73d71) feat: add zerotier extension
* [`69abda0`](https://github.com/siderolabs/extensions/commit/69abda09b5b6f10ca022b266c24deb4f158cb0e6) feat: add extenstion for panfrost module
* [`da519cf`](https://github.com/siderolabs/extensions/commit/da519cf25ad1ef7d882d666ea24ce413293d7f3d) feat: update various extensions
* [`003abea`](https://github.com/siderolabs/extensions/commit/003abea77b99eea5f360c294008e12007bebdeb5) chore: fix Nebula image link in README
* [`d02d972`](https://github.com/siderolabs/extensions/commit/d02d97243155b1cb632580be43d3f7d68fd9864c) chore: unify buildkits
* [`7b3627c`](https://github.com/siderolabs/extensions/commit/7b3627c89b8c93744ca810cde9c5f1381f8584fd) feat: update dependencies
* [`b28f3e1`](https://github.com/siderolabs/extensions/commit/b28f3e1acdc00d751256dc880fb983eb57ee8876) feat: add nfsd extension
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.9.0](https://github.com/siderolabs/extensions/releases/tag/v1.9.0)

## [Talos System Extensions 1.10.0-alpha.2](https://github.com/siderolabs/extensions/releases/tag/v1.10.0-alpha.2) (2025-03-05)

Welcome to the v1.10.0-alpha.2 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.10/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Nebula

[Nebula](https://github.com/slackhq/nebula) is now supported as a system extension.


### Component Updates

Linux Firmware: 20250211
stargz-snapshotter: 0.16.3
ecr-credential-provider: 1.32.0
wasm-edge: 0.5.0
crun: 1.19.1
spin: 0.18.0
qemu-guest-agent: 9.2.0
Tailscale: 1.78.1
ZFS: 2.3.0
NVIDIA LTS: 535.230.02
NVIDIA Production: 550.144.03
NVIDIA Container Toolkit: 1.17.4
Intel u-code: 20250211


### Contributors

* Andrey Smirnov
* Noel Georgi
* Dmitry Sharshakov
* Utku Ozdemir
* Maxime NARBAUD
* Skyler Mäntysaari
* David Donchez
* Devin Buhl
* Dmitrii Sharshakov
* Jorik Jonker
* Tom Zaspel
* Will Glynn
* Yevhen Kolomeiko
* iamawacko
* inceabdullah
* 千橘 雫霞

### Changes
<details><summary>41 commits</summary>
<p>

* [`390ed7f`](https://github.com/siderolabs/extensions/commit/390ed7f8b523613a792367ce9421641a598fcba7) feat: sync kernel version for Talos v1.10.0-alpha.2
* [`e974d6e`](https://github.com/siderolabs/extensions/commit/e974d6e1fcd28b064c37c4c2bec6c3cc8159f6c2) feat: update qlogic firmware for qla2xxx
* [`745e012`](https://github.com/siderolabs/extensions/commit/745e012937fe3e90f8725b9685fb164de3a74969) feat: use tools image from `tools`
* [`8732ec1`](https://github.com/siderolabs/extensions/commit/8732ec1ccfa7631f9500c0b8264ef9648823a776) feat: use reproducibly built Python packages
* [`c6b6c61`](https://github.com/siderolabs/extensions/commit/c6b6c615098ae7252ad2feef1fee67796f9831be) feat: add Nebula extension to Talos
* [`f5c4efa`](https://github.com/siderolabs/extensions/commit/f5c4efaefc3e15dbe7e864e5a1b9bb20dcb25771) docs: correct typo in lldpd extension
* [`bf4027a`](https://github.com/siderolabs/extensions/commit/bf4027a724747f742dd09109fbf33712b9e6557b) chore: remove duplicate commands
* [`c95a427`](https://github.com/siderolabs/extensions/commit/c95a427e54125ec89cc69594dfc93f50a6850fa9) chore: update pkgs
* [`aa141a6`](https://github.com/siderolabs/extensions/commit/aa141a6a7539c99c3f3f3c7116644167033fa1f7) fix: use proper stub for vmtoolsd on arm64
* [`8591d3c`](https://github.com/siderolabs/extensions/commit/8591d3c8ba44435ed81568b92e3ed69717b304bd) fix: update NVIDIA runtime and make its CLI build with current Go
* [`4e31964`](https://github.com/siderolabs/extensions/commit/4e3196407529985a8dd0f956df365181adc416d6) feat: update Intel u-code to 20250211
* [`fd5b270`](https://github.com/siderolabs/extensions/commit/fd5b2700fea4262f98601c9f16d94cac957b50bb) feat: update talos-vmtoolsd to v1.0.0
* [`e12c495`](https://github.com/siderolabs/extensions/commit/e12c4959281b94154c944d42643e6a70d093cc8e) chore: update Linux to 6.12.13
* [`8a17f71`](https://github.com/siderolabs/extensions/commit/8a17f71183c1b6f5347f7fdadfee077209ede48e) feat: bump metal agent to v0.1.2
* [`5cd226e`](https://github.com/siderolabs/extensions/commit/5cd226e3eaef65e9ec8cc902a1ec4f3d4b26f8b1) chore: build with new toolchain
* [`95ddb77`](https://github.com/siderolabs/extensions/commit/95ddb770e659786bf1b6f7ff4c2de233b6ea7f57) feat: mount host ca certs into metal agent
* [`ad72efd`](https://github.com/siderolabs/extensions/commit/ad72efd0cb6845017d018a9242c9ca5056142edf) release(v1.10.0-alpha.1): prepare release
* [`c21e5c4`](https://github.com/siderolabs/extensions/commit/c21e5c4af46bc0dd303e944e207c44dd759773e6) chore: bump pkgs to the latest
* [`70da875`](https://github.com/siderolabs/extensions/commit/70da87510b61ad1a29f22cbdb19dcc30d36e1f91) feat: update dependencies
* [`b1a7dd6`](https://github.com/siderolabs/extensions/commit/b1a7dd670e9b7455b956b98811795c532151e4ec) feat: add nvme cli
* [`4a2e536`](https://github.com/siderolabs/extensions/commit/4a2e5368d4e7db340d2fcb81e0ba38c871489f3a) feat: rework iscsi-tools
* [`ec5e273`](https://github.com/siderolabs/extensions/commit/ec5e273f1aca1dc43ea20c603b82fc904e4bc207) fix: add both Aenix and Enix in MAINTAINERS file
* [`1d51d1d`](https://github.com/siderolabs/extensions/commit/1d51d1d8a4d757d74ed6050d8e323ce251e5dddf) fix: dvb extension as it was missing modules and dep on v4l-uvc-drivers
* [`9c92bda`](https://github.com/siderolabs/extensions/commit/9c92bda95b12c7c00a585778423c8ec8129465c5) fix: unable to override runtime defaults
* [`db466d1`](https://github.com/siderolabs/extensions/commit/db466d1025443ee0b92aa3410b1b20050f64ada9) fix: zfs udev rules installation
* [`e5544b5`](https://github.com/siderolabs/extensions/commit/e5544b5363d5a23c72ecfea2ee3cbff6d7e5dba4) feat: update dependencies
* [`796c40f`](https://github.com/siderolabs/extensions/commit/796c40ff2203cbf1a26b6b12a31c54cf3256dee9) release(v1.10.0-alpha.0): prepare release
* [`1f8bd59`](https://github.com/siderolabs/extensions/commit/1f8bd594049748f125d6d9f8cb52438f58d2eeaf) docs: correct typo
* [`01771bc`](https://github.com/siderolabs/extensions/commit/01771bc305edb2de05c83e80bae1bf5acccd25c6) chore: rekres to simplify `.kres.yaml` defaults
* [`cc467e8`](https://github.com/siderolabs/extensions/commit/cc467e806a5c9eafdf264915eef3eb9bfae2f045) feat: update Linux firmware to 20241210
* [`266346b`](https://github.com/siderolabs/extensions/commit/266346b7142d99670b9f0be2115e462f8490f7cb) chore: rekres for renovate changes
* [`e2b1497`](https://github.com/siderolabs/extensions/commit/e2b149733ebb93023da96551bf286b1e44ac2d0f) fix: nvidia-fabricmanager production
* [`b449434`](https://github.com/siderolabs/extensions/commit/b44943495bc79a1b32a9c232d6c8891a38bab808) fix: add gsc_proxy/mei_gsc_proxy to mei modules
* [`434bd5f`](https://github.com/siderolabs/extensions/commit/434bd5fb78b7bd5b235bd8d3227a5e90bfdbfcd2) fix: use cloudflared release binaries
* [`68c9650`](https://github.com/siderolabs/extensions/commit/68c9650d20da7217986ca91820589236e8c6e64d) chore: bump metal agent version
* [`c7dcaaa`](https://github.com/siderolabs/extensions/commit/c7dcaaa6130a273aac2380a76fee241fb400704c) feat: update ZFS in extensions to 2.2.7
* [`1dd6c36`](https://github.com/siderolabs/extensions/commit/1dd6c364b8aae54a891ef1b371417e4b6b263030) feat: add cloudflared system extension
* [`43efd87`](https://github.com/siderolabs/extensions/commit/43efd87cb106fd9b062ef4ad4f7831eaf7b4fe09) docs: update README.md
* [`ea263ae`](https://github.com/siderolabs/extensions/commit/ea263ae1601e4bf8361119bb68808ed680b2b30d) feat: add dvb-cx23885 extension
* [`4462437`](https://github.com/siderolabs/extensions/commit/44624377575bfecc103dc10a691524a5e2f050d2) docs: replace last command to show the mount
* [`778d80c`](https://github.com/siderolabs/extensions/commit/778d80cd9a9c2be343f5113af722619631334656) feat: set PATH variable in metal-agent
</p>
</details>

### Changes since v1.10.0-alpha.1
<details><summary>16 commits</summary>
<p>

* [`390ed7f`](https://github.com/siderolabs/extensions/commit/390ed7f8b523613a792367ce9421641a598fcba7) feat: sync kernel version for Talos v1.10.0-alpha.2
* [`e974d6e`](https://github.com/siderolabs/extensions/commit/e974d6e1fcd28b064c37c4c2bec6c3cc8159f6c2) feat: update qlogic firmware for qla2xxx
* [`745e012`](https://github.com/siderolabs/extensions/commit/745e012937fe3e90f8725b9685fb164de3a74969) feat: use tools image from `tools`
* [`8732ec1`](https://github.com/siderolabs/extensions/commit/8732ec1ccfa7631f9500c0b8264ef9648823a776) feat: use reproducibly built Python packages
* [`c6b6c61`](https://github.com/siderolabs/extensions/commit/c6b6c615098ae7252ad2feef1fee67796f9831be) feat: add Nebula extension to Talos
* [`f5c4efa`](https://github.com/siderolabs/extensions/commit/f5c4efaefc3e15dbe7e864e5a1b9bb20dcb25771) docs: correct typo in lldpd extension
* [`bf4027a`](https://github.com/siderolabs/extensions/commit/bf4027a724747f742dd09109fbf33712b9e6557b) chore: remove duplicate commands
* [`c95a427`](https://github.com/siderolabs/extensions/commit/c95a427e54125ec89cc69594dfc93f50a6850fa9) chore: update pkgs
* [`aa141a6`](https://github.com/siderolabs/extensions/commit/aa141a6a7539c99c3f3f3c7116644167033fa1f7) fix: use proper stub for vmtoolsd on arm64
* [`8591d3c`](https://github.com/siderolabs/extensions/commit/8591d3c8ba44435ed81568b92e3ed69717b304bd) fix: update NVIDIA runtime and make its CLI build with current Go
* [`4e31964`](https://github.com/siderolabs/extensions/commit/4e3196407529985a8dd0f956df365181adc416d6) feat: update Intel u-code to 20250211
* [`fd5b270`](https://github.com/siderolabs/extensions/commit/fd5b2700fea4262f98601c9f16d94cac957b50bb) feat: update talos-vmtoolsd to v1.0.0
* [`e12c495`](https://github.com/siderolabs/extensions/commit/e12c4959281b94154c944d42643e6a70d093cc8e) chore: update Linux to 6.12.13
* [`8a17f71`](https://github.com/siderolabs/extensions/commit/8a17f71183c1b6f5347f7fdadfee077209ede48e) feat: bump metal agent to v0.1.2
* [`5cd226e`](https://github.com/siderolabs/extensions/commit/5cd226e3eaef65e9ec8cc902a1ec4f3d4b26f8b1) chore: build with new toolchain
* [`95ddb77`](https://github.com/siderolabs/extensions/commit/95ddb770e659786bf1b6f7ff4c2de233b6ea7f57) feat: mount host ca certs into metal agent
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.9.0](https://github.com/siderolabs/extensions/releases/tag/v1.9.0)

## [Talos System Extensions 1.10.0-alpha.1](https://github.com/siderolabs/extensions/releases/tag/v1.10.0-alpha.1) (2025-01-31)

Welcome to the v1.10.0-alpha.1 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.10/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

Linux Firmware: 20250109
stargz-snapshotter: 0.16.3
ecr-credential-provider: 1.32.0
wasm-edge: 0.5.0
crun: 1.19.1
spin: 0.18.0
qemu-guest-agent: 9.2.0
Tailscale: 1.78.1
ZFS: 2.3.0
NVIDIA LTS: 535.230.02
NVIDIA Production: 550.144.03
NVIDIA Container Toolkit: 1.17.3


### Contributors

* Noel Georgi
* Andrey Smirnov
* Maxime NARBAUD
* Skyler Mäntysaari
* Utku Ozdemir
* David Donchez
* Devin Buhl
* Tom Zaspel
* Will Glynn
* Yevhen Kolomeiko

### Changes
<details><summary>24 commits</summary>
<p>

* [`c21e5c4`](https://github.com/siderolabs/extensions/commit/c21e5c4af46bc0dd303e944e207c44dd759773e6) chore: bump pkgs to the latest
* [`70da875`](https://github.com/siderolabs/extensions/commit/70da87510b61ad1a29f22cbdb19dcc30d36e1f91) feat: update dependencies
* [`b1a7dd6`](https://github.com/siderolabs/extensions/commit/b1a7dd670e9b7455b956b98811795c532151e4ec) feat: add nvme cli
* [`4a2e536`](https://github.com/siderolabs/extensions/commit/4a2e5368d4e7db340d2fcb81e0ba38c871489f3a) feat: rework iscsi-tools
* [`ec5e273`](https://github.com/siderolabs/extensions/commit/ec5e273f1aca1dc43ea20c603b82fc904e4bc207) fix: add both Aenix and Enix in MAINTAINERS file
* [`1d51d1d`](https://github.com/siderolabs/extensions/commit/1d51d1d8a4d757d74ed6050d8e323ce251e5dddf) fix: dvb extension as it was missing modules and dep on v4l-uvc-drivers
* [`9c92bda`](https://github.com/siderolabs/extensions/commit/9c92bda95b12c7c00a585778423c8ec8129465c5) fix: unable to override runtime defaults
* [`db466d1`](https://github.com/siderolabs/extensions/commit/db466d1025443ee0b92aa3410b1b20050f64ada9) fix: zfs udev rules installation
* [`e5544b5`](https://github.com/siderolabs/extensions/commit/e5544b5363d5a23c72ecfea2ee3cbff6d7e5dba4) feat: update dependencies
* [`796c40f`](https://github.com/siderolabs/extensions/commit/796c40ff2203cbf1a26b6b12a31c54cf3256dee9) release(v1.10.0-alpha.0): prepare release
* [`1f8bd59`](https://github.com/siderolabs/extensions/commit/1f8bd594049748f125d6d9f8cb52438f58d2eeaf) docs: correct typo
* [`01771bc`](https://github.com/siderolabs/extensions/commit/01771bc305edb2de05c83e80bae1bf5acccd25c6) chore: rekres to simplify `.kres.yaml` defaults
* [`cc467e8`](https://github.com/siderolabs/extensions/commit/cc467e806a5c9eafdf264915eef3eb9bfae2f045) feat: update Linux firmware to 20241210
* [`266346b`](https://github.com/siderolabs/extensions/commit/266346b7142d99670b9f0be2115e462f8490f7cb) chore: rekres for renovate changes
* [`e2b1497`](https://github.com/siderolabs/extensions/commit/e2b149733ebb93023da96551bf286b1e44ac2d0f) fix: nvidia-fabricmanager production
* [`b449434`](https://github.com/siderolabs/extensions/commit/b44943495bc79a1b32a9c232d6c8891a38bab808) fix: add gsc_proxy/mei_gsc_proxy to mei modules
* [`434bd5f`](https://github.com/siderolabs/extensions/commit/434bd5fb78b7bd5b235bd8d3227a5e90bfdbfcd2) fix: use cloudflared release binaries
* [`68c9650`](https://github.com/siderolabs/extensions/commit/68c9650d20da7217986ca91820589236e8c6e64d) chore: bump metal agent version
* [`c7dcaaa`](https://github.com/siderolabs/extensions/commit/c7dcaaa6130a273aac2380a76fee241fb400704c) feat: update ZFS in extensions to 2.2.7
* [`1dd6c36`](https://github.com/siderolabs/extensions/commit/1dd6c364b8aae54a891ef1b371417e4b6b263030) feat: add cloudflared system extension
* [`43efd87`](https://github.com/siderolabs/extensions/commit/43efd87cb106fd9b062ef4ad4f7831eaf7b4fe09) docs: update README.md
* [`ea263ae`](https://github.com/siderolabs/extensions/commit/ea263ae1601e4bf8361119bb68808ed680b2b30d) feat: add dvb-cx23885 extension
* [`4462437`](https://github.com/siderolabs/extensions/commit/44624377575bfecc103dc10a691524a5e2f050d2) docs: replace last command to show the mount
* [`778d80c`](https://github.com/siderolabs/extensions/commit/778d80cd9a9c2be343f5113af722619631334656) feat: set PATH variable in metal-agent
</p>
</details>

### Changes since v1.10.0-alpha.0
<details><summary>9 commits</summary>
<p>

* [`c21e5c4`](https://github.com/siderolabs/extensions/commit/c21e5c4af46bc0dd303e944e207c44dd759773e6) chore: bump pkgs to the latest
* [`70da875`](https://github.com/siderolabs/extensions/commit/70da87510b61ad1a29f22cbdb19dcc30d36e1f91) feat: update dependencies
* [`b1a7dd6`](https://github.com/siderolabs/extensions/commit/b1a7dd670e9b7455b956b98811795c532151e4ec) feat: add nvme cli
* [`4a2e536`](https://github.com/siderolabs/extensions/commit/4a2e5368d4e7db340d2fcb81e0ba38c871489f3a) feat: rework iscsi-tools
* [`ec5e273`](https://github.com/siderolabs/extensions/commit/ec5e273f1aca1dc43ea20c603b82fc904e4bc207) fix: add both Aenix and Enix in MAINTAINERS file
* [`1d51d1d`](https://github.com/siderolabs/extensions/commit/1d51d1d8a4d757d74ed6050d8e323ce251e5dddf) fix: dvb extension as it was missing modules and dep on v4l-uvc-drivers
* [`9c92bda`](https://github.com/siderolabs/extensions/commit/9c92bda95b12c7c00a585778423c8ec8129465c5) fix: unable to override runtime defaults
* [`db466d1`](https://github.com/siderolabs/extensions/commit/db466d1025443ee0b92aa3410b1b20050f64ada9) fix: zfs udev rules installation
* [`e5544b5`](https://github.com/siderolabs/extensions/commit/e5544b5363d5a23c72ecfea2ee3cbff6d7e5dba4) feat: update dependencies
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.9.0](https://github.com/siderolabs/extensions/releases/tag/v1.9.0)

## [Talos System Extensions 1.10.0-alpha.0](https://github.com/siderolabs/extensions/releases/tag/v1.10.0-alpha.0) (2024-12-23)

Welcome to the v1.10.0-alpha.0 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.10/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

Linux Firmware: 20241210


### Contributors

* Noel Georgi
* Andrey Smirnov
* Maxime NARBAUD
* Utku Ozdemir
* Devin Buhl
* Skyler Mäntysaari
* Tom Zaspel
* Will Glynn
* Yevhen Kolomeiko

### Changes
<details><summary>14 commits</summary>
<p>

* [`1f8bd59`](https://github.com/siderolabs/extensions/commit/1f8bd594049748f125d6d9f8cb52438f58d2eeaf) docs: correct typo
* [`01771bc`](https://github.com/siderolabs/extensions/commit/01771bc305edb2de05c83e80bae1bf5acccd25c6) chore: rekres to simplify `.kres.yaml` defaults
* [`cc467e8`](https://github.com/siderolabs/extensions/commit/cc467e806a5c9eafdf264915eef3eb9bfae2f045) feat: update Linux firmware to 20241210
* [`266346b`](https://github.com/siderolabs/extensions/commit/266346b7142d99670b9f0be2115e462f8490f7cb) chore: rekres for renovate changes
* [`e2b1497`](https://github.com/siderolabs/extensions/commit/e2b149733ebb93023da96551bf286b1e44ac2d0f) fix: nvidia-fabricmanager production
* [`b449434`](https://github.com/siderolabs/extensions/commit/b44943495bc79a1b32a9c232d6c8891a38bab808) fix: add gsc_proxy/mei_gsc_proxy to mei modules
* [`434bd5f`](https://github.com/siderolabs/extensions/commit/434bd5fb78b7bd5b235bd8d3227a5e90bfdbfcd2) fix: use cloudflared release binaries
* [`68c9650`](https://github.com/siderolabs/extensions/commit/68c9650d20da7217986ca91820589236e8c6e64d) chore: bump metal agent version
* [`c7dcaaa`](https://github.com/siderolabs/extensions/commit/c7dcaaa6130a273aac2380a76fee241fb400704c) feat: update ZFS in extensions to 2.2.7
* [`1dd6c36`](https://github.com/siderolabs/extensions/commit/1dd6c364b8aae54a891ef1b371417e4b6b263030) feat: add cloudflared system extension
* [`43efd87`](https://github.com/siderolabs/extensions/commit/43efd87cb106fd9b062ef4ad4f7831eaf7b4fe09) docs: update README.md
* [`ea263ae`](https://github.com/siderolabs/extensions/commit/ea263ae1601e4bf8361119bb68808ed680b2b30d) feat: add dvb-cx23885 extension
* [`4462437`](https://github.com/siderolabs/extensions/commit/44624377575bfecc103dc10a691524a5e2f050d2) docs: replace last command to show the mount
* [`778d80c`](https://github.com/siderolabs/extensions/commit/778d80cd9a9c2be343f5113af722619631334656) feat: set PATH variable in metal-agent
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.9.0](https://github.com/siderolabs/extensions/releases/tag/v1.9.0)

## [Talos System Extensions 1.9.0-alpha.3](https://github.com/siderolabs/extensions/releases/tag/v1.9.0-alpha.3) (2024-11-25)

Welcome to the v1.9.0-alpha.3 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.9/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Direct Rendering Manager (DRM)

New `i915` and `amdgpu` extensions are now available.
This combines the previous `i915-ucode` and `amdgpu-firmware` extensions along with the matching kernel modules.
Upgrades via Image Factory will automatically include the new extensions if previously `i915-ucode` or `amdgpu-firmware` were used.


### LLDP

lldpd is now available as a system extension.


### Component Updates

Linux Firmware: 20241110
Tailscale: 1.76.0
crun: 1.17
gvisor: 20241007.0
spin: 0.16.0
ecr-credential-provider: 1.31.1
Intel microcode: 20241112
NVIDIA LTS: 535.216.01
NVIDIA Production: 550.127.05
vmtoolsd-guest-agent: v0.6.1


### Contributors

* Andrey Smirnov
* Noel Georgi
* Jean-Francois Roy
* Tom Zaspel
* Dmitry Sharshakov
* Utku Ozdemir
* Andrei Kvapil
* Mihkel
* Niklas Wik
* Zackeus Bengtsson

### Changes
<details><summary>30 commits</summary>
<p>

* [`f925a59`](https://github.com/siderolabs/extensions/commit/f925a59982c04be9a28a4d0c5ab03502d88bfb8b) chore: combine i915/amdgpu firmware+drivers
* [`9753dd5`](https://github.com/siderolabs/extensions/commit/9753dd59f664947d5994a16c3ce15056cfb028c7) chore: bump extensions validator
* [`8b68b70`](https://github.com/siderolabs/extensions/commit/8b68b704c3396abb9797e90975a964d781904f95) feat: update Intel u-code to 20241112
* [`5f506b6`](https://github.com/siderolabs/extensions/commit/5f506b6ebf9272c3960ff65dd409907ccff12858) feat: update extensions for Linux firmware 20241110
* [`cce8fc6`](https://github.com/siderolabs/extensions/commit/cce8fc6690a6eaa972342de03eed362ce16a897f) chore: bump vmtoolsd version to v0.6.1
* [`3be4b54`](https://github.com/siderolabs/extensions/commit/3be4b54c31608e7339027cf90c828d1638594dd2) release(v1.9.0-alpha.2): prepare release
* [`a32e15d`](https://github.com/siderolabs/extensions/commit/a32e15d80c96646d0ba38fec552f0020f087a76f) release(v1.9.0-alpha.1): prepare release
* [`61c0dc4`](https://github.com/siderolabs/extensions/commit/61c0dc4e5140b8c12a7ec12e8952d27e01404249) feat: add zfs-service to zfs extension (unmount, encryption)
* [`c08262d`](https://github.com/siderolabs/extensions/commit/c08262d8b2b005c3a4174522a956a3a36e3dcadf) feat: update gcc to 14.2, bump NVIDIA driver versions
* [`e3012b8`](https://github.com/siderolabs/extensions/commit/e3012b8e6ca4b49351c5385d74e8e8119f7532fb) chore: add `metal-agent` into readme and reproducibility, rekres
* [`e2a26c0`](https://github.com/siderolabs/extensions/commit/e2a26c0b1cd8b0801be95e810d2fb89eaa0b6777) feat: add extension `metal-agent`
* [`966aaed`](https://github.com/siderolabs/extensions/commit/966aaed644ff7c4837e6c627b437d43ab78c3cc9) feat(fabricmanager): add all topology files
* [`21c0137`](https://github.com/siderolabs/extensions/commit/21c01378aaebbd5c8b599f86007375be6886d4ec) chore: update wolfi-base
* [`7dab4c8`](https://github.com/siderolabs/extensions/commit/7dab4c8751b6bb7289d312b657516c5e873789fb) feat: update Intel u-code to 20241029
* [`6d5f49b`](https://github.com/siderolabs/extensions/commit/6d5f49b92c1a2aed4700ec21e57b2092c6904236) chore: move udev rules
* [`b4311ac`](https://github.com/siderolabs/extensions/commit/b4311accd8750de1d84d380977816d34a23858a1) docs: zfs raid docs
* [`76543d1`](https://github.com/siderolabs/extensions/commit/76543d1cb2813e6d7c64a6012fcc50bd2caab92c) docs: replace nsenter with chroot in README.md
* [`f071725`](https://github.com/siderolabs/extensions/commit/f0717255a9f0c55eff1e214d8b370d99cf8103c0) docs: add steps to create mdadm software raid
* [`544ebcf`](https://github.com/siderolabs/extensions/commit/544ebcfef798f97708cb09d33f6afe2dd8986171) fix: iscsi-tools extension
* [`8e296ab`](https://github.com/siderolabs/extensions/commit/8e296ab29000e6550e7c516cd98c07e6e7f3750e) docs: fix Aenix company name
* [`c7eb377`](https://github.com/siderolabs/extensions/commit/c7eb3771943eba55ec5fe61f7a31e6fce61d73d5) feat: glibc extension
* [`4a66da5`](https://github.com/siderolabs/extensions/commit/4a66da5aa2f28bd71784e5312a6fbc91be4f09d7) release(v1.9.0-alpha.0): prepare release
* [`862d0ac`](https://github.com/siderolabs/extensions/commit/862d0ac63d3a491c87283c9a7423f4d516e42b6f) feat: update dependencies
* [`8a7635b`](https://github.com/siderolabs/extensions/commit/8a7635b2c9ce2cb02fd389192da3d1392ca37674) feat: introduce LLDPD extension service
* [`6a184b8`](https://github.com/siderolabs/extensions/commit/6a184b8acc85237fa0e929277ad028ff576fe4b5) chore: update packages, prepare for v1.9
* [`d474848`](https://github.com/siderolabs/extensions/commit/d4748485fd6d5e44650259fa42bb228fc5cfef12) fix: zfs extensions service yaml to proper path
* [`bfaee18`](https://github.com/siderolabs/extensions/commit/bfaee18773163c35d8a8c91232fb22eaa0732619) feat: update pkgs/Linux firmware
* [`11f48c5`](https://github.com/siderolabs/extensions/commit/11f48c567ff2d491f8dd27897befcdaf87d7c989) fix: image reproducibility with finalize
* [`39d2f20`](https://github.com/siderolabs/extensions/commit/39d2f209d142bf88745aadae74df0830cd865ea4) feat: update Intel u-code to 20240910
* [`8a80e47`](https://github.com/siderolabs/extensions/commit/8a80e47219eb20c4cff2a71995984bdd7fed59fc) fix: reproducibility tests
</p>
</details>

### Changes since v1.9.0-alpha.2
<details><summary>5 commits</summary>
<p>

* [`f925a59`](https://github.com/siderolabs/extensions/commit/f925a59982c04be9a28a4d0c5ab03502d88bfb8b) chore: combine i915/amdgpu firmware+drivers
* [`9753dd5`](https://github.com/siderolabs/extensions/commit/9753dd59f664947d5994a16c3ce15056cfb028c7) chore: bump extensions validator
* [`8b68b70`](https://github.com/siderolabs/extensions/commit/8b68b704c3396abb9797e90975a964d781904f95) feat: update Intel u-code to 20241112
* [`5f506b6`](https://github.com/siderolabs/extensions/commit/5f506b6ebf9272c3960ff65dd409907ccff12858) feat: update extensions for Linux firmware 20241110
* [`cce8fc6`](https://github.com/siderolabs/extensions/commit/cce8fc6690a6eaa972342de03eed362ce16a897f) chore: bump vmtoolsd version to v0.6.1
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.8.0](https://github.com/siderolabs/extensions/releases/tag/v1.8.0)

## [Talos System Extensions 1.9.0-alpha.2](https://github.com/siderolabs/extensions/releases/tag/v1.9.0-alpha.2) (2024-11-08)

Welcome to the v1.9.0-alpha.2 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.9/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### LLDP

lldpd is now available as a system extension.


### Component Updates

Linux Firmware: 20241017
Tailscale: 1.76.0
crun: 1.17
gvisor: 20241007.0
spin: 0.16.0
ecr-credential-provider: 1.31.1
Intel microcode: 20241029
NVIDIA LTS: 535.216.01
NVIDIA Production: 550.127.05


### Contributors

* Andrey Smirnov
* Jean-Francois Roy
* Tom Zaspel
* Dmitry Sharshakov
* Noel Georgi
* Utku Ozdemir
* Andrei Kvapil
* Niklas Wik
* Zackeus Bengtsson

### Changes
<details><summary>24 commits</summary>
<p>

* [`a32e15d`](https://github.com/siderolabs/extensions/commit/a32e15d80c96646d0ba38fec552f0020f087a76f) release(v1.9.0-alpha.1): prepare release
* [`61c0dc4`](https://github.com/siderolabs/extensions/commit/61c0dc4e5140b8c12a7ec12e8952d27e01404249) feat: add zfs-service to zfs extension (unmount, encryption)
* [`c08262d`](https://github.com/siderolabs/extensions/commit/c08262d8b2b005c3a4174522a956a3a36e3dcadf) feat: update gcc to 14.2, bump NVIDIA driver versions
* [`e3012b8`](https://github.com/siderolabs/extensions/commit/e3012b8e6ca4b49351c5385d74e8e8119f7532fb) chore: add `metal-agent` into readme and reproducibility, rekres
* [`e2a26c0`](https://github.com/siderolabs/extensions/commit/e2a26c0b1cd8b0801be95e810d2fb89eaa0b6777) feat: add extension `metal-agent`
* [`966aaed`](https://github.com/siderolabs/extensions/commit/966aaed644ff7c4837e6c627b437d43ab78c3cc9) feat(fabricmanager): add all topology files
* [`21c0137`](https://github.com/siderolabs/extensions/commit/21c01378aaebbd5c8b599f86007375be6886d4ec) chore: update wolfi-base
* [`7dab4c8`](https://github.com/siderolabs/extensions/commit/7dab4c8751b6bb7289d312b657516c5e873789fb) feat: update Intel u-code to 20241029
* [`6d5f49b`](https://github.com/siderolabs/extensions/commit/6d5f49b92c1a2aed4700ec21e57b2092c6904236) chore: move udev rules
* [`b4311ac`](https://github.com/siderolabs/extensions/commit/b4311accd8750de1d84d380977816d34a23858a1) docs: zfs raid docs
* [`76543d1`](https://github.com/siderolabs/extensions/commit/76543d1cb2813e6d7c64a6012fcc50bd2caab92c) docs: replace nsenter with chroot in README.md
* [`f071725`](https://github.com/siderolabs/extensions/commit/f0717255a9f0c55eff1e214d8b370d99cf8103c0) docs: add steps to create mdadm software raid
* [`544ebcf`](https://github.com/siderolabs/extensions/commit/544ebcfef798f97708cb09d33f6afe2dd8986171) fix: iscsi-tools extension
* [`8e296ab`](https://github.com/siderolabs/extensions/commit/8e296ab29000e6550e7c516cd98c07e6e7f3750e) docs: fix Aenix company name
* [`c7eb377`](https://github.com/siderolabs/extensions/commit/c7eb3771943eba55ec5fe61f7a31e6fce61d73d5) feat: glibc extension
* [`4a66da5`](https://github.com/siderolabs/extensions/commit/4a66da5aa2f28bd71784e5312a6fbc91be4f09d7) release(v1.9.0-alpha.0): prepare release
* [`862d0ac`](https://github.com/siderolabs/extensions/commit/862d0ac63d3a491c87283c9a7423f4d516e42b6f) feat: update dependencies
* [`8a7635b`](https://github.com/siderolabs/extensions/commit/8a7635b2c9ce2cb02fd389192da3d1392ca37674) feat: introduce LLDPD extension service
* [`6a184b8`](https://github.com/siderolabs/extensions/commit/6a184b8acc85237fa0e929277ad028ff576fe4b5) chore: update packages, prepare for v1.9
* [`d474848`](https://github.com/siderolabs/extensions/commit/d4748485fd6d5e44650259fa42bb228fc5cfef12) fix: zfs extensions service yaml to proper path
* [`bfaee18`](https://github.com/siderolabs/extensions/commit/bfaee18773163c35d8a8c91232fb22eaa0732619) feat: update pkgs/Linux firmware
* [`11f48c5`](https://github.com/siderolabs/extensions/commit/11f48c567ff2d491f8dd27897befcdaf87d7c989) fix: image reproducibility with finalize
* [`39d2f20`](https://github.com/siderolabs/extensions/commit/39d2f209d142bf88745aadae74df0830cd865ea4) feat: update Intel u-code to 20240910
* [`8a80e47`](https://github.com/siderolabs/extensions/commit/8a80e47219eb20c4cff2a71995984bdd7fed59fc) fix: reproducibility tests
</p>
</details>

### Changes since v1.9.0-alpha.1
<details><summary>0 commit</summary>
<p>

</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.8.0](https://github.com/siderolabs/extensions/releases/tag/v1.8.0)

## [Talos System Extensions 1.9.0-alpha.1](https://github.com/siderolabs/extensions/releases/tag/v1.9.0-alpha.1) (2024-11-08)

Welcome to the v1.9.0-alpha.1 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.9/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### LLDP

lldpd is now available as a system extension.


### Component Updates

Linux Firmware: 20241017
Tailscale: 1.76.0
crun: 1.17
gvisor: 20241007.0
spin: 0.16.0
ecr-credential-provider: 1.31.1
Intel microcode: 20241029
NVIDIA LTS: 535.216.01
NVIDIA Production: 550.127.05


### Contributors

* Andrey Smirnov
* Jean-Francois Roy
* Tom Zaspel
* Dmitry Sharshakov
* Noel Georgi
* Utku Ozdemir
* Andrei Kvapil
* Niklas Wik
* Zackeus Bengtsson

### Changes
<details><summary>23 commits</summary>
<p>

* [`61c0dc4`](https://github.com/siderolabs/extensions/commit/61c0dc4e5140b8c12a7ec12e8952d27e01404249) feat: add zfs-service to zfs extension (unmount, encryption)
* [`c08262d`](https://github.com/siderolabs/extensions/commit/c08262d8b2b005c3a4174522a956a3a36e3dcadf) feat: update gcc to 14.2, bump NVIDIA driver versions
* [`e3012b8`](https://github.com/siderolabs/extensions/commit/e3012b8e6ca4b49351c5385d74e8e8119f7532fb) chore: add `metal-agent` into readme and reproducibility, rekres
* [`e2a26c0`](https://github.com/siderolabs/extensions/commit/e2a26c0b1cd8b0801be95e810d2fb89eaa0b6777) feat: add extension `metal-agent`
* [`966aaed`](https://github.com/siderolabs/extensions/commit/966aaed644ff7c4837e6c627b437d43ab78c3cc9) feat(fabricmanager): add all topology files
* [`21c0137`](https://github.com/siderolabs/extensions/commit/21c01378aaebbd5c8b599f86007375be6886d4ec) chore: update wolfi-base
* [`7dab4c8`](https://github.com/siderolabs/extensions/commit/7dab4c8751b6bb7289d312b657516c5e873789fb) feat: update Intel u-code to 20241029
* [`6d5f49b`](https://github.com/siderolabs/extensions/commit/6d5f49b92c1a2aed4700ec21e57b2092c6904236) chore: move udev rules
* [`b4311ac`](https://github.com/siderolabs/extensions/commit/b4311accd8750de1d84d380977816d34a23858a1) docs: zfs raid docs
* [`76543d1`](https://github.com/siderolabs/extensions/commit/76543d1cb2813e6d7c64a6012fcc50bd2caab92c) docs: replace nsenter with chroot in README.md
* [`f071725`](https://github.com/siderolabs/extensions/commit/f0717255a9f0c55eff1e214d8b370d99cf8103c0) docs: add steps to create mdadm software raid
* [`544ebcf`](https://github.com/siderolabs/extensions/commit/544ebcfef798f97708cb09d33f6afe2dd8986171) fix: iscsi-tools extension
* [`8e296ab`](https://github.com/siderolabs/extensions/commit/8e296ab29000e6550e7c516cd98c07e6e7f3750e) docs: fix Aenix company name
* [`c7eb377`](https://github.com/siderolabs/extensions/commit/c7eb3771943eba55ec5fe61f7a31e6fce61d73d5) feat: glibc extension
* [`4a66da5`](https://github.com/siderolabs/extensions/commit/4a66da5aa2f28bd71784e5312a6fbc91be4f09d7) release(v1.9.0-alpha.0): prepare release
* [`862d0ac`](https://github.com/siderolabs/extensions/commit/862d0ac63d3a491c87283c9a7423f4d516e42b6f) feat: update dependencies
* [`8a7635b`](https://github.com/siderolabs/extensions/commit/8a7635b2c9ce2cb02fd389192da3d1392ca37674) feat: introduce LLDPD extension service
* [`6a184b8`](https://github.com/siderolabs/extensions/commit/6a184b8acc85237fa0e929277ad028ff576fe4b5) chore: update packages, prepare for v1.9
* [`d474848`](https://github.com/siderolabs/extensions/commit/d4748485fd6d5e44650259fa42bb228fc5cfef12) fix: zfs extensions service yaml to proper path
* [`bfaee18`](https://github.com/siderolabs/extensions/commit/bfaee18773163c35d8a8c91232fb22eaa0732619) feat: update pkgs/Linux firmware
* [`11f48c5`](https://github.com/siderolabs/extensions/commit/11f48c567ff2d491f8dd27897befcdaf87d7c989) fix: image reproducibility with finalize
* [`39d2f20`](https://github.com/siderolabs/extensions/commit/39d2f209d142bf88745aadae74df0830cd865ea4) feat: update Intel u-code to 20240910
* [`8a80e47`](https://github.com/siderolabs/extensions/commit/8a80e47219eb20c4cff2a71995984bdd7fed59fc) fix: reproducibility tests
</p>
</details>

### Changes since v1.9.0-alpha.0
<details><summary>14 commits</summary>
<p>

* [`61c0dc4`](https://github.com/siderolabs/extensions/commit/61c0dc4e5140b8c12a7ec12e8952d27e01404249) feat: add zfs-service to zfs extension (unmount, encryption)
* [`c08262d`](https://github.com/siderolabs/extensions/commit/c08262d8b2b005c3a4174522a956a3a36e3dcadf) feat: update gcc to 14.2, bump NVIDIA driver versions
* [`e3012b8`](https://github.com/siderolabs/extensions/commit/e3012b8e6ca4b49351c5385d74e8e8119f7532fb) chore: add `metal-agent` into readme and reproducibility, rekres
* [`e2a26c0`](https://github.com/siderolabs/extensions/commit/e2a26c0b1cd8b0801be95e810d2fb89eaa0b6777) feat: add extension `metal-agent`
* [`966aaed`](https://github.com/siderolabs/extensions/commit/966aaed644ff7c4837e6c627b437d43ab78c3cc9) feat(fabricmanager): add all topology files
* [`21c0137`](https://github.com/siderolabs/extensions/commit/21c01378aaebbd5c8b599f86007375be6886d4ec) chore: update wolfi-base
* [`7dab4c8`](https://github.com/siderolabs/extensions/commit/7dab4c8751b6bb7289d312b657516c5e873789fb) feat: update Intel u-code to 20241029
* [`6d5f49b`](https://github.com/siderolabs/extensions/commit/6d5f49b92c1a2aed4700ec21e57b2092c6904236) chore: move udev rules
* [`b4311ac`](https://github.com/siderolabs/extensions/commit/b4311accd8750de1d84d380977816d34a23858a1) docs: zfs raid docs
* [`76543d1`](https://github.com/siderolabs/extensions/commit/76543d1cb2813e6d7c64a6012fcc50bd2caab92c) docs: replace nsenter with chroot in README.md
* [`f071725`](https://github.com/siderolabs/extensions/commit/f0717255a9f0c55eff1e214d8b370d99cf8103c0) docs: add steps to create mdadm software raid
* [`544ebcf`](https://github.com/siderolabs/extensions/commit/544ebcfef798f97708cb09d33f6afe2dd8986171) fix: iscsi-tools extension
* [`8e296ab`](https://github.com/siderolabs/extensions/commit/8e296ab29000e6550e7c516cd98c07e6e7f3750e) docs: fix Aenix company name
* [`c7eb377`](https://github.com/siderolabs/extensions/commit/c7eb3771943eba55ec5fe61f7a31e6fce61d73d5) feat: glibc extension
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.8.0](https://github.com/siderolabs/extensions/releases/tag/v1.8.0)

## [Talos System Extensions 1.9.0-alpha.0](https://github.com/siderolabs/extensions/releases/tag/v1.9.0-alpha.0) (2024-10-18)

Welcome to the v1.9.0-alpha.0 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.9/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### LLDP

lldpd is now available as a system extension.


### Component Updates

Linux Firmware: 20241017
Tailscale: 1.76.0
crun: 1.17
gvisor: 20241007.0
spin: 0.16.0
ecr-credential-provider: 1.31.1


### Contributors

* Andrey Smirnov
* Dmitry Sharshakov
* Niklas Wik
* Noel Georgi

### Changes
<details><summary>8 commits</summary>
<p>

* [`862d0ac`](https://github.com/siderolabs/extensions/commit/862d0ac63d3a491c87283c9a7423f4d516e42b6f) feat: update dependencies
* [`8a7635b`](https://github.com/siderolabs/extensions/commit/8a7635b2c9ce2cb02fd389192da3d1392ca37674) feat: introduce LLDPD extension service
* [`6a184b8`](https://github.com/siderolabs/extensions/commit/6a184b8acc85237fa0e929277ad028ff576fe4b5) chore: update packages, prepare for v1.9
* [`d474848`](https://github.com/siderolabs/extensions/commit/d4748485fd6d5e44650259fa42bb228fc5cfef12) fix: zfs extensions service yaml to proper path
* [`bfaee18`](https://github.com/siderolabs/extensions/commit/bfaee18773163c35d8a8c91232fb22eaa0732619) feat: update pkgs/Linux firmware
* [`11f48c5`](https://github.com/siderolabs/extensions/commit/11f48c567ff2d491f8dd27897befcdaf87d7c989) fix: image reproducibility with finalize
* [`39d2f20`](https://github.com/siderolabs/extensions/commit/39d2f209d142bf88745aadae74df0830cd865ea4) feat: update Intel u-code to 20240910
* [`8a80e47`](https://github.com/siderolabs/extensions/commit/8a80e47219eb20c4cff2a71995984bdd7fed59fc) fix: reproducibility tests
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.8.0](https://github.com/siderolabs/extensions/releases/tag/v1.8.0)

## [Talos System Extensions 1.8.0-alpha.2](https://github.com/siderolabs/extensions/releases/tag/v1.8.0-alpha.2) (2024-08-30)

Welcome to the v1.8.0-alpha.2 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.8/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### CRUN Container Runtime

CRUN container runtime is now shipped as a Talos System Extension


### Gvisor Container Runtime

Gvisor now ships an additional runtime using `kvm` as the sandboxing mechanism.


### Intel Management Engine

Intel Management Engine (IME) modules is now shipped as a Talos System Extension.


### NVIDIA Driver and Container Toolkit

The NVIDIA drivers and the container toolkits now ships an LTS and Production version as per https://docs.nvidia.com/datacenter/tesla/drivers/index.html#lifecycle.

The new extensions are named below:

* nvidia-container-toolkit-production
* nvidia-container-toolkit-lts
* nvidia-open-gpu-kernel-modules-production
* nvidia-open-gpu-kernel-modules-lts
* nonfree-kmod-nvidia-lts
* nonfree-kmod-nvidia-production

The extensions would ship the latest version of LTS/Production drivers available at the time of Talos release.

Image Factory using an existing schematic id would upgrade the NVIDIA driver and container toolkit to the LTS version.

If production version is required, the schematic id should be updated to the production version.


### Component Updates

ZFS: 2.2.4
DRBD: 9.2.11
gasket: 5815ee3
Tailscale: 1.70.0
ecr-credential-provider: 1.31.0
qemu-guest-agent: 9.0.2
mdadm: 4.3
Intel microcode: 20240813
Linux firmware: 20240811
Spin: 0.15.1
Gvisor: 20240729.0
Wasmedge: v0.4.0
Kata Containers: 3.3.0
NVIDIA container toolkit: v1.16.1
iscsi-tools: v0.1.5
vmtoolsd: v0.6.0
util-linux-tools: 2.40.2


### Contributors

* Noel Georgi
* Andrey Smirnov
* Rui Lopes
* Bernard Gütermann
* David Peralta
* Dmitriy Matrenichev
* Henrik Gerdes
* Judah Rand
* Kingdon Barrett
* Mark S
* Markus Reiter
* Mathieu Dallaire
* Mike Beaumont
* Nick Meyer
* Sheogorath
* Sven Pfennig
* Tobias Bradtke

### Changes
<details><summary>49 commits</summary>
<p>

* [`d33d428`](https://github.com/siderolabs/extensions/commit/d33d428dbf0df0cc6845174c7a607c61556d05ee) feat: add `uinput` driver extension
* [`4563de5`](https://github.com/siderolabs/extensions/commit/4563de58b26e1a9d6990e590e2afaf26602306d2) feat: bump dependencies
* [`e753a74`](https://github.com/siderolabs/extensions/commit/e753a74ee12a1715e9d6da7ef253cb255fe40038) chore: add MAINTAINERS file
* [`bb94c9d`](https://github.com/siderolabs/extensions/commit/bb94c9d65a46caf2f2d03e191dab677d45f976f4) fix(stargz): set default root path
* [`a5a6365`](https://github.com/siderolabs/extensions/commit/a5a636538dfccbef0dfd536511a81cf24a26199a) chore: add missing license
* [`5f4947e`](https://github.com/siderolabs/extensions/commit/5f4947e28adedceb45ee610a456ad8b83cbe3240) docs: fix link to kspp page
* [`03337d7`](https://github.com/siderolabs/extensions/commit/03337d706dd6148bd7e0a0350c43031b78ff58c1) chore: bump deps
* [`cac285c`](https://github.com/siderolabs/extensions/commit/cac285cbd24e086af09df99a0b602538b70afd3a) chore: bump deps
* [`d6c324d`](https://github.com/siderolabs/extensions/commit/d6c324dc1f65cd2f0ffa25f6b7e24991923fc1c2) chore: bump deps
* [`37f2297`](https://github.com/siderolabs/extensions/commit/37f2297e6bdcc8fdc1eb5efcf166dfd4534bf261) feat: support lts and production nvidia modules
* [`6e6f029`](https://github.com/siderolabs/extensions/commit/6e6f0293e138ebc1d3e4a15106614a46d386488c) docs: update README and release notes
* [`26c505d`](https://github.com/siderolabs/extensions/commit/26c505db8cd83dd5aa7534440b7f467a6b4fa58e) feat: add crun container-runtime extension
* [`c002fba`](https://github.com/siderolabs/extensions/commit/c002fbaf4853f433b4b86598311e74e2c87a4974) feat(mei): add extension to provide Intel Management Engine drivers
* [`ab77645`](https://github.com/siderolabs/extensions/commit/ab77645a00cb074e2b52338540bca9a0cca72a6f) fix: update CRI config parts for containerd config v3
* [`c536209`](https://github.com/siderolabs/extensions/commit/c536209ef820ab59b5a653fa451027f82c433352) feat(gvisor): add new runtime class with kvm support
* [`b48d3a6`](https://github.com/siderolabs/extensions/commit/b48d3a65e6e9f57d0a54a58a1edbc8a735d900c8) chore: update extensions validator
* [`807f599`](https://github.com/siderolabs/extensions/commit/807f59946ce986089fb2664eca31639ec6531302) release(v1.8.0-alpha.1): prepare release
* [`d6773dd`](https://github.com/siderolabs/extensions/commit/d6773dd25aba4f101c2f49b251ea0a67ba242869) chore: bump deps
* [`86511df`](https://github.com/siderolabs/extensions/commit/86511dff5bea2964987bd750c31ddba3bf3e214a) chore: update spin extension to v0.15.0
* [`5334e89`](https://github.com/siderolabs/extensions/commit/5334e89374e6fb0766e25b0e702647908f4abfc0) fix: glibc search paths for nvidia
* [`3197e22`](https://github.com/siderolabs/extensions/commit/3197e22a3121f71dde52a78792f67962696496b9) docs: improve `nut-client` docs
* [`f0b6082`](https://github.com/siderolabs/extensions/commit/f0b6082466dc78a309d1e9a7d8525497d714d4d4) chore: bump tailscale to v1.68.1
* [`8e946d6`](https://github.com/siderolabs/extensions/commit/8e946d688f52e689fa447bc0daecf09fe84623b0) fix: tgtd mount propagation
* [`5904e12`](https://github.com/siderolabs/extensions/commit/5904e12cec3312c4808e9c65c94a6c555d17caa3) chore: add cache paths for go builds
* [`b840088`](https://github.com/siderolabs/extensions/commit/b84008881c27a419e8153aa4d8332a5a59717734) chore: drop `/proc` mounts
* [`3526f45`](https://github.com/siderolabs/extensions/commit/3526f4507a568bc2d6101ab1d15c9b29ddea47eb) fix: zfs extensions with nvidia
* [`13f56fc`](https://github.com/siderolabs/extensions/commit/13f56fcac088dc8ba61198e15c633781d2e6ee20) chore: rename talos-vmtoolsd -> vmtoolsd-guest-agent
* [`5e92a6c`](https://github.com/siderolabs/extensions/commit/5e92a6cb93f14fbef5230816b98d45f6366ab020) chore: use fedora mirror for glibc
* [`4ed9ee5`](https://github.com/siderolabs/extensions/commit/4ed9ee584987bf47e20246680081d589b664a413) fix: zfs-tools libtirpc path
* [`cce3b41`](https://github.com/siderolabs/extensions/commit/cce3b415e07a471d53d41b188a7c325ccc6a4d27) fix: gvisor-debug extension
* [`d07caf7`](https://github.com/siderolabs/extensions/commit/d07caf7eed782732f09427f863d23e0dffe9c034) chore: add extensions validator
* [`d1a0ce8`](https://github.com/siderolabs/extensions/commit/d1a0ce88c4e25e63cbe6e9664c621b75dea505bd) feat: include nsenter when building util-linux binaries
* [`8abfa20`](https://github.com/siderolabs/extensions/commit/8abfa2085a1737b32a61ee7c6d20e93de3dd3d94) chore(ci): drop drone
* [`7f39bce`](https://github.com/siderolabs/extensions/commit/7f39bceabb076b9157cb19c335956f51d5ad6849) feat: update Linux firmware to 20240513
* [`44a6ab1`](https://github.com/siderolabs/extensions/commit/44a6ab1ec6fdf97c1902e92c330fc75bb8e52a93) feat: update Intel u-code to 20240514
* [`d6f0b54`](https://github.com/siderolabs/extensions/commit/d6f0b546612bb9a3cf5fc0d1689d59a8308b1259) chore: update spin extension to v0.14.1
* [`01808ff`](https://github.com/siderolabs/extensions/commit/01808ff2feef6d4bd29bfde10dca102219d5b2f7) feat: update mdadm to 4.3
* [`2f97116`](https://github.com/siderolabs/extensions/commit/2f97116a50ee6b8cb6f1dd44f53a3db031a35711) feat: update dependencies
* [`dffe8b9`](https://github.com/siderolabs/extensions/commit/dffe8b9546a4ca20640c3754460b457814db16f2) fix: extension name in manifests
* [`d21bc48`](https://github.com/siderolabs/extensions/commit/d21bc482678c030957cff4ada882afcd372f8ab5) feat: update zfs extension to v2.2.4
* [`80c5113`](https://github.com/siderolabs/extensions/commit/80c5113abfabdd868a069410bcd86cdeec790b48) release(v1.8.0-alpha.0): prepare release
* [`dd85754`](https://github.com/siderolabs/extensions/commit/dd8575455e1aaf2eff31f0217bffc15d9d6450d3) fix: rekres the repo after pkgs bump
* [`d589ad0`](https://github.com/siderolabs/extensions/commit/d589ad0d7955a3437063dcaabc21d9b68816eff1) release(v1.8.0-alpha.0): prepare release
* [`882b4ac`](https://github.com/siderolabs/extensions/commit/882b4ac9f59d0daf4e5bbd5d15ae80861a778de3) fix: version in util-linux manifest
* [`4df073a`](https://github.com/siderolabs/extensions/commit/4df073ab7f5cc5d037a466e048144b57d655e408) chore(ci): only build amd64 for extensions e2e
* [`69fe96c`](https://github.com/siderolabs/extensions/commit/69fe96ccc330ac84bcbc265a4a95bd35cfe0df2a) docs: improve ExtensionServiceConfig docs
* [`8672c3b`](https://github.com/siderolabs/extensions/commit/8672c3baf51f36a9e796b0532db0f1159847cf4d) chore: update pkgs version to the latest
* [`76d3797`](https://github.com/siderolabs/extensions/commit/76d3797fedad56cbe1c0a9ba85328ac9f545ce35) docs: update Spin README.md
* [`213ef32`](https://github.com/siderolabs/extensions/commit/213ef326c12bcf0a97f8fd29caa46ff40c96a310) feat: add spin wasm runtime
</p>
</details>

### Changes since v1.8.0-alpha.1
<details><summary>15 commits</summary>
<p>

* [`d33d428`](https://github.com/siderolabs/extensions/commit/d33d428dbf0df0cc6845174c7a607c61556d05ee) feat: add `uinput` driver extension
* [`4563de5`](https://github.com/siderolabs/extensions/commit/4563de58b26e1a9d6990e590e2afaf26602306d2) feat: bump dependencies
* [`e753a74`](https://github.com/siderolabs/extensions/commit/e753a74ee12a1715e9d6da7ef253cb255fe40038) chore: add MAINTAINERS file
* [`bb94c9d`](https://github.com/siderolabs/extensions/commit/bb94c9d65a46caf2f2d03e191dab677d45f976f4) fix(stargz): set default root path
* [`a5a6365`](https://github.com/siderolabs/extensions/commit/a5a636538dfccbef0dfd536511a81cf24a26199a) chore: add missing license
* [`5f4947e`](https://github.com/siderolabs/extensions/commit/5f4947e28adedceb45ee610a456ad8b83cbe3240) docs: fix link to kspp page
* [`03337d7`](https://github.com/siderolabs/extensions/commit/03337d706dd6148bd7e0a0350c43031b78ff58c1) chore: bump deps
* [`cac285c`](https://github.com/siderolabs/extensions/commit/cac285cbd24e086af09df99a0b602538b70afd3a) chore: bump deps
* [`d6c324d`](https://github.com/siderolabs/extensions/commit/d6c324dc1f65cd2f0ffa25f6b7e24991923fc1c2) chore: bump deps
* [`37f2297`](https://github.com/siderolabs/extensions/commit/37f2297e6bdcc8fdc1eb5efcf166dfd4534bf261) feat: support lts and production nvidia modules
* [`6e6f029`](https://github.com/siderolabs/extensions/commit/6e6f0293e138ebc1d3e4a15106614a46d386488c) docs: update README and release notes
* [`26c505d`](https://github.com/siderolabs/extensions/commit/26c505db8cd83dd5aa7534440b7f467a6b4fa58e) feat: add crun container-runtime extension
* [`c002fba`](https://github.com/siderolabs/extensions/commit/c002fbaf4853f433b4b86598311e74e2c87a4974) feat(mei): add extension to provide Intel Management Engine drivers
* [`ab77645`](https://github.com/siderolabs/extensions/commit/ab77645a00cb074e2b52338540bca9a0cca72a6f) fix: update CRI config parts for containerd config v3
* [`c536209`](https://github.com/siderolabs/extensions/commit/c536209ef820ab59b5a653fa451027f82c433352) feat(gvisor): add new runtime class with kvm support
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.7.0](https://github.com/siderolabs/extensions/releases/tag/v1.7.0)

## [Talos System Extensions 1.8.0-alpha.1](https://github.com/siderolabs/extensions/releases/tag/v1.8.0-alpha.1) (2024-07-08)

Welcome to the v1.8.0-alpha.1 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.8/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

ZFS: 2.2.4
DRBD: 9.2.9
gasket: 5815ee3
Tailscale: 1.64.2
ecr-credential-provider: 1.30.2
qemu-guest-agent: 9.0.1
mdadm: 4.3
Intel microcode: 20240531
Linux firmware: 20240513
Spin: 1.5.0
Gvisor: 20240624.0
Wasmedge: v0.4.0
Kata Containers: 3.6.0
NVIDIA container toolkit: v1.15.0
iscsi-tools: v0.1.5


### Contributors

* Noel Georgi
* Andrey Smirnov
* Rui Lopes
* Bernard Gütermann
* Kingdon Barrett
* Mark S
* Markus Reiter
* Mathieu Dallaire
* Mike Beaumont
* Sven Pfennig

### Changes
<details><summary>32 commits</summary>
<p>

* [`d6773dd`](https://github.com/siderolabs/extensions/commit/d6773dd25aba4f101c2f49b251ea0a67ba242869) chore: bump deps
* [`86511df`](https://github.com/siderolabs/extensions/commit/86511dff5bea2964987bd750c31ddba3bf3e214a) chore: update spin extension to v0.15.0
* [`5334e89`](https://github.com/siderolabs/extensions/commit/5334e89374e6fb0766e25b0e702647908f4abfc0) fix: glibc search paths for nvidia
* [`3197e22`](https://github.com/siderolabs/extensions/commit/3197e22a3121f71dde52a78792f67962696496b9) docs: improve `nut-client` docs
* [`f0b6082`](https://github.com/siderolabs/extensions/commit/f0b6082466dc78a309d1e9a7d8525497d714d4d4) chore: bump tailscale to v1.68.1
* [`8e946d6`](https://github.com/siderolabs/extensions/commit/8e946d688f52e689fa447bc0daecf09fe84623b0) fix: tgtd mount propagation
* [`5904e12`](https://github.com/siderolabs/extensions/commit/5904e12cec3312c4808e9c65c94a6c555d17caa3) chore: add cache paths for go builds
* [`b840088`](https://github.com/siderolabs/extensions/commit/b84008881c27a419e8153aa4d8332a5a59717734) chore: drop `/proc` mounts
* [`3526f45`](https://github.com/siderolabs/extensions/commit/3526f4507a568bc2d6101ab1d15c9b29ddea47eb) fix: zfs extensions with nvidia
* [`13f56fc`](https://github.com/siderolabs/extensions/commit/13f56fcac088dc8ba61198e15c633781d2e6ee20) chore: rename talos-vmtoolsd -> vmtoolsd-guest-agent
* [`5e92a6c`](https://github.com/siderolabs/extensions/commit/5e92a6cb93f14fbef5230816b98d45f6366ab020) chore: use fedora mirror for glibc
* [`4ed9ee5`](https://github.com/siderolabs/extensions/commit/4ed9ee584987bf47e20246680081d589b664a413) fix: zfs-tools libtirpc path
* [`cce3b41`](https://github.com/siderolabs/extensions/commit/cce3b415e07a471d53d41b188a7c325ccc6a4d27) fix: gvisor-debug extension
* [`d07caf7`](https://github.com/siderolabs/extensions/commit/d07caf7eed782732f09427f863d23e0dffe9c034) chore: add extensions validator
* [`d1a0ce8`](https://github.com/siderolabs/extensions/commit/d1a0ce88c4e25e63cbe6e9664c621b75dea505bd) feat: include nsenter when building util-linux binaries
* [`8abfa20`](https://github.com/siderolabs/extensions/commit/8abfa2085a1737b32a61ee7c6d20e93de3dd3d94) chore(ci): drop drone
* [`7f39bce`](https://github.com/siderolabs/extensions/commit/7f39bceabb076b9157cb19c335956f51d5ad6849) feat: update Linux firmware to 20240513
* [`44a6ab1`](https://github.com/siderolabs/extensions/commit/44a6ab1ec6fdf97c1902e92c330fc75bb8e52a93) feat: update Intel u-code to 20240514
* [`d6f0b54`](https://github.com/siderolabs/extensions/commit/d6f0b546612bb9a3cf5fc0d1689d59a8308b1259) chore: update spin extension to v0.14.1
* [`01808ff`](https://github.com/siderolabs/extensions/commit/01808ff2feef6d4bd29bfde10dca102219d5b2f7) feat: update mdadm to 4.3
* [`2f97116`](https://github.com/siderolabs/extensions/commit/2f97116a50ee6b8cb6f1dd44f53a3db031a35711) feat: update dependencies
* [`dffe8b9`](https://github.com/siderolabs/extensions/commit/dffe8b9546a4ca20640c3754460b457814db16f2) fix: extension name in manifests
* [`d21bc48`](https://github.com/siderolabs/extensions/commit/d21bc482678c030957cff4ada882afcd372f8ab5) feat: update zfs extension to v2.2.4
* [`80c5113`](https://github.com/siderolabs/extensions/commit/80c5113abfabdd868a069410bcd86cdeec790b48) release(v1.8.0-alpha.0): prepare release
* [`dd85754`](https://github.com/siderolabs/extensions/commit/dd8575455e1aaf2eff31f0217bffc15d9d6450d3) fix: rekres the repo after pkgs bump
* [`d589ad0`](https://github.com/siderolabs/extensions/commit/d589ad0d7955a3437063dcaabc21d9b68816eff1) release(v1.8.0-alpha.0): prepare release
* [`882b4ac`](https://github.com/siderolabs/extensions/commit/882b4ac9f59d0daf4e5bbd5d15ae80861a778de3) fix: version in util-linux manifest
* [`4df073a`](https://github.com/siderolabs/extensions/commit/4df073ab7f5cc5d037a466e048144b57d655e408) chore(ci): only build amd64 for extensions e2e
* [`69fe96c`](https://github.com/siderolabs/extensions/commit/69fe96ccc330ac84bcbc265a4a95bd35cfe0df2a) docs: improve ExtensionServiceConfig docs
* [`8672c3b`](https://github.com/siderolabs/extensions/commit/8672c3baf51f36a9e796b0532db0f1159847cf4d) chore: update pkgs version to the latest
* [`76d3797`](https://github.com/siderolabs/extensions/commit/76d3797fedad56cbe1c0a9ba85328ac9f545ce35) docs: update Spin README.md
* [`213ef32`](https://github.com/siderolabs/extensions/commit/213ef326c12bcf0a97f8fd29caa46ff40c96a310) feat: add spin wasm runtime
</p>
</details>

### Changes since v1.8.0-alpha.0
<details><summary>23 commits</summary>
<p>

* [`d6773dd`](https://github.com/siderolabs/extensions/commit/d6773dd25aba4f101c2f49b251ea0a67ba242869) chore: bump deps
* [`86511df`](https://github.com/siderolabs/extensions/commit/86511dff5bea2964987bd750c31ddba3bf3e214a) chore: update spin extension to v0.15.0
* [`5334e89`](https://github.com/siderolabs/extensions/commit/5334e89374e6fb0766e25b0e702647908f4abfc0) fix: glibc search paths for nvidia
* [`3197e22`](https://github.com/siderolabs/extensions/commit/3197e22a3121f71dde52a78792f67962696496b9) docs: improve `nut-client` docs
* [`f0b6082`](https://github.com/siderolabs/extensions/commit/f0b6082466dc78a309d1e9a7d8525497d714d4d4) chore: bump tailscale to v1.68.1
* [`8e946d6`](https://github.com/siderolabs/extensions/commit/8e946d688f52e689fa447bc0daecf09fe84623b0) fix: tgtd mount propagation
* [`5904e12`](https://github.com/siderolabs/extensions/commit/5904e12cec3312c4808e9c65c94a6c555d17caa3) chore: add cache paths for go builds
* [`b840088`](https://github.com/siderolabs/extensions/commit/b84008881c27a419e8153aa4d8332a5a59717734) chore: drop `/proc` mounts
* [`3526f45`](https://github.com/siderolabs/extensions/commit/3526f4507a568bc2d6101ab1d15c9b29ddea47eb) fix: zfs extensions with nvidia
* [`13f56fc`](https://github.com/siderolabs/extensions/commit/13f56fcac088dc8ba61198e15c633781d2e6ee20) chore: rename talos-vmtoolsd -> vmtoolsd-guest-agent
* [`5e92a6c`](https://github.com/siderolabs/extensions/commit/5e92a6cb93f14fbef5230816b98d45f6366ab020) chore: use fedora mirror for glibc
* [`4ed9ee5`](https://github.com/siderolabs/extensions/commit/4ed9ee584987bf47e20246680081d589b664a413) fix: zfs-tools libtirpc path
* [`cce3b41`](https://github.com/siderolabs/extensions/commit/cce3b415e07a471d53d41b188a7c325ccc6a4d27) fix: gvisor-debug extension
* [`d07caf7`](https://github.com/siderolabs/extensions/commit/d07caf7eed782732f09427f863d23e0dffe9c034) chore: add extensions validator
* [`d1a0ce8`](https://github.com/siderolabs/extensions/commit/d1a0ce88c4e25e63cbe6e9664c621b75dea505bd) feat: include nsenter when building util-linux binaries
* [`8abfa20`](https://github.com/siderolabs/extensions/commit/8abfa2085a1737b32a61ee7c6d20e93de3dd3d94) chore(ci): drop drone
* [`7f39bce`](https://github.com/siderolabs/extensions/commit/7f39bceabb076b9157cb19c335956f51d5ad6849) feat: update Linux firmware to 20240513
* [`44a6ab1`](https://github.com/siderolabs/extensions/commit/44a6ab1ec6fdf97c1902e92c330fc75bb8e52a93) feat: update Intel u-code to 20240514
* [`d6f0b54`](https://github.com/siderolabs/extensions/commit/d6f0b546612bb9a3cf5fc0d1689d59a8308b1259) chore: update spin extension to v0.14.1
* [`01808ff`](https://github.com/siderolabs/extensions/commit/01808ff2feef6d4bd29bfde10dca102219d5b2f7) feat: update mdadm to 4.3
* [`2f97116`](https://github.com/siderolabs/extensions/commit/2f97116a50ee6b8cb6f1dd44f53a3db031a35711) feat: update dependencies
* [`dffe8b9`](https://github.com/siderolabs/extensions/commit/dffe8b9546a4ca20640c3754460b457814db16f2) fix: extension name in manifests
* [`d21bc48`](https://github.com/siderolabs/extensions/commit/d21bc482678c030957cff4ada882afcd372f8ab5) feat: update zfs extension to v2.2.4
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.7.0](https://github.com/siderolabs/extensions/releases/tag/v1.7.0)

## [Talos System Extensions 1.8.0-alpha.0](https://github.com/siderolabs/extensions/releases/tag/v1.8.0-alpha.0) (2024-05-02)

Welcome to the v1.8.0-alpha.0 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.8/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Contributors

* Andrey Smirnov
* Kingdon Barrett
* Mathieu Dallaire
* Noel Georgi
* Sven Pfennig

### Changes
<details><summary>8 commits</summary>
<p>

* [`dd85754`](https://github.com/siderolabs/extensions/commit/dd8575455e1aaf2eff31f0217bffc15d9d6450d3) fix: rekres the repo after pkgs bump
* [`d589ad0`](https://github.com/siderolabs/extensions/commit/d589ad0d7955a3437063dcaabc21d9b68816eff1) release(v1.8.0-alpha.0): prepare release
* [`882b4ac`](https://github.com/siderolabs/extensions/commit/882b4ac9f59d0daf4e5bbd5d15ae80861a778de3) fix: version in util-linux manifest
* [`4df073a`](https://github.com/siderolabs/extensions/commit/4df073ab7f5cc5d037a466e048144b57d655e408) chore(ci): only build amd64 for extensions e2e
* [`69fe96c`](https://github.com/siderolabs/extensions/commit/69fe96ccc330ac84bcbc265a4a95bd35cfe0df2a) docs: improve ExtensionServiceConfig docs
* [`8672c3b`](https://github.com/siderolabs/extensions/commit/8672c3baf51f36a9e796b0532db0f1159847cf4d) chore: update pkgs version to the latest
* [`76d3797`](https://github.com/siderolabs/extensions/commit/76d3797fedad56cbe1c0a9ba85328ac9f545ce35) docs: update Spin README.md
* [`213ef32`](https://github.com/siderolabs/extensions/commit/213ef326c12bcf0a97f8fd29caa46ff40c96a310) feat: add spin wasm runtime
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.7.0](https://github.com/siderolabs/extensions/releases/tag/v1.7.0)

## [Talos System Extensions 1.8.0-alpha.0](https://github.com/siderolabs/extensions/releases/tag/v1.8.0-alpha.0) (2024-05-01)

Welcome to the v1.8.0-alpha.0 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.8/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Contributors

* Andrey Smirnov
* Kingdon Barrett
* Mathieu Dallaire
* Noel Georgi
* Sven Pfennig

### Changes
<details><summary>6 commits</summary>
<p>

* [`882b4ac`](https://github.com/siderolabs/extensions/commit/882b4ac9f59d0daf4e5bbd5d15ae80861a778de3) fix: version in util-linux manifest
* [`4df073a`](https://github.com/siderolabs/extensions/commit/4df073ab7f5cc5d037a466e048144b57d655e408) chore(ci): only build amd64 for extensions e2e
* [`69fe96c`](https://github.com/siderolabs/extensions/commit/69fe96ccc330ac84bcbc265a4a95bd35cfe0df2a) docs: improve ExtensionServiceConfig docs
* [`8672c3b`](https://github.com/siderolabs/extensions/commit/8672c3baf51f36a9e796b0532db0f1159847cf4d) chore: update pkgs version to the latest
* [`76d3797`](https://github.com/siderolabs/extensions/commit/76d3797fedad56cbe1c0a9ba85328ac9f545ce35) docs: update Spin README.md
* [`213ef32`](https://github.com/siderolabs/extensions/commit/213ef326c12bcf0a97f8fd29caa46ff40c96a310) feat: add spin wasm runtime
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.7.0](https://github.com/siderolabs/extensions/releases/tag/v1.7.0)

## [Talos System Extensions 1.7.0-alpha.1](https://github.com/siderolabs/extensions/releases/tag/v1.7.0-alpha.1) (2024-03-14)

Welcome to the v1.7.0-alpha.1 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.7/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

* ZFS: 2.2.3
* Linux Firmware: 20240312
* DRBD: 9.2.8
* gvisor: 20240305.0
* QEMU: 8.2.2
* Tailscale: 1.60.1
* nvidia-container-runtime: v1.14.5
* libnvidia-container: v1.14.5


### Xen Guest Agent

Xen guest agent extension is now available. This removes the previous `xe-guest-utilities` extension.
See [this](https://github.com/xenserver/xe-guest-utilities/issues/118) for more info.


### Contributors

* Andrey Smirnov
* Noel Georgi
* Artem Chernyshev
* Anthony ARNAUD
* Damir Nugmanov
* Fabiano Fidêncio
* Jacob McSwain
* Miguel Angel Jaimes Linares
* Nathan Lee
* Saiyam Pathak
* Victor Seva
* j3rwin

### Changes
<details><summary>28 commits</summary>
<p>

* [`1560ee6`](https://github.com/siderolabs/extensions/commit/1560ee6f46e88c701db478ba23f718a9c8352bd1) chore: drop Drone requests for resources
* [`1459bc7`](https://github.com/siderolabs/extensions/commit/1459bc77271f5b0cc3cd90ec6c995fd1fd914be8) feat: update dependencies
* [`e5488bd`](https://github.com/siderolabs/extensions/commit/e5488bdcd36068d9a91be060ecdcbb78ca17d5bf) feat: add the new rust-based xen-guest-agent as extension
* [`ee6071c`](https://github.com/siderolabs/extensions/commit/ee6071ca7c8c9f38c3faacd872099d029ff6b87b) fix: glib build
* [`ba40f6e`](https://github.com/siderolabs/extensions/commit/ba40f6e50846def5b0620f562fc48eb111894389) feat: update Go to 1.22.1, update releases
* [`884722f`](https://github.com/siderolabs/extensions/commit/884722fdd2f2169e7ebe0e6bbad2dacb96826946) test: add gvisor-debug extension
* [`0cf50cd`](https://github.com/siderolabs/extensions/commit/0cf50cdf429d4f65c07034c4e355e49076f7eaf0) feat: update gvisor to 20240212.0
* [`5cb79a9`](https://github.com/siderolabs/extensions/commit/5cb79a9c29faa28b46770c692b54c01c78ec247d) feat: update pkgs, re-enable ZFS
* [`ab5f8d9`](https://github.com/siderolabs/extensions/commit/ab5f8d95c770c8dc6fe23af138d1b646ea4745f5) feat: add mdmon to mdadm extension
* [`9cdf805`](https://github.com/siderolabs/extensions/commit/9cdf805a5d3c5c0431a2db6f0515fe9744808232) chore: bump dependencies
* [`ec1cf8c`](https://github.com/siderolabs/extensions/commit/ec1cf8c9579b6a869a6a47e574d985233379f1d5) feat: add kata-containers extension
* [`97e59f8`](https://github.com/siderolabs/extensions/commit/97e59f833b77c0465460d7f5baf87359940cdf79) feat: realtek firmware
* [`c677b87`](https://github.com/siderolabs/extensions/commit/c677b87c58a5768fd3e294b8c4efe9a6f51ee6f3) feat: use `ExtensionServiceConfig` document
* [`fbaefd5`](https://github.com/siderolabs/extensions/commit/fbaefd573c86799d1053bb50bfb8e13a4ea0fb80) feat: add wasm runtime
* [`cde1e75`](https://github.com/siderolabs/extensions/commit/cde1e7529461237eddacd67f5b3c43795dc4cf92) release(v1.7.0-alpha.0): prepare release
* [`799a340`](https://github.com/siderolabs/extensions/commit/799a3403eab2e28baed1e44063c1851d72215eee) fix: set `DATABASE_PATH` for fabricmanager
* [`4a93d56`](https://github.com/siderolabs/extensions/commit/4a93d56ec714b518f871c735763e7b2c5486b04b) chore: adjust extension versions (tags) to drop Talos version
* [`66a1265`](https://github.com/siderolabs/extensions/commit/66a12656b2f08013d243c4e7f002faef341f73aa) feat: update extensions for Linux 6.6.x
* [`0273100`](https://github.com/siderolabs/extensions/commit/0273100f77efb8263cbffa8dfa6491b7edadd7dc) fix: allow to use custom PKGS_PREFIX
* [`805b20f`](https://github.com/siderolabs/extensions/commit/805b20fee819086bc13c409c8ce6d7f8e239eec8) fix: update SHAs for util-linux
* [`056e5a8`](https://github.com/siderolabs/extensions/commit/056e5a831abfa2d14b90255df5b51b9ed40a5d07) chore: bump dependencies
* [`5a97a46`](https://github.com/siderolabs/extensions/commit/5a97a46e24342ac7453c41578904e9c94a594da5) feat: usb video class (webcam) extension
* [`411dbc2`](https://github.com/siderolabs/extensions/commit/411dbc23f4a7251dd8be939396a718399fe83f8f) fix: qemu-guest-agent not starting in maintenance mode
* [`57503cc`](https://github.com/siderolabs/extensions/commit/57503ccd3bbba510401dbde67340b71eee0adfee) feat: generate extensions descriptions file as part of extensions image
* [`3104df1`](https://github.com/siderolabs/extensions/commit/3104df1f68fc5edc88ff30a64e7f9258fae9ef64) feat: generate a single extensions information file for all extensions
* [`32f106f`](https://github.com/siderolabs/extensions/commit/32f106f851278365320012eabacb6d6386833494) fix: zfs extension
* [`7ba3b3a`](https://github.com/siderolabs/extensions/commit/7ba3b3a8b5c755aa3936804dc6d04d5173f5a115) feat: extension providing QLogic firmware
* [`622ec82`](https://github.com/siderolabs/extensions/commit/622ec82db2121ea353d7bd88084e29883d446b52) chore: pull in latest pkgs
</p>
</details>

### Changes since v1.7.0-alpha.0
<details><summary>14 commits</summary>
<p>

* [`1560ee6`](https://github.com/siderolabs/extensions/commit/1560ee6f46e88c701db478ba23f718a9c8352bd1) chore: drop Drone requests for resources
* [`1459bc7`](https://github.com/siderolabs/extensions/commit/1459bc77271f5b0cc3cd90ec6c995fd1fd914be8) feat: update dependencies
* [`e5488bd`](https://github.com/siderolabs/extensions/commit/e5488bdcd36068d9a91be060ecdcbb78ca17d5bf) feat: add the new rust-based xen-guest-agent as extension
* [`ee6071c`](https://github.com/siderolabs/extensions/commit/ee6071ca7c8c9f38c3faacd872099d029ff6b87b) fix: glib build
* [`ba40f6e`](https://github.com/siderolabs/extensions/commit/ba40f6e50846def5b0620f562fc48eb111894389) feat: update Go to 1.22.1, update releases
* [`884722f`](https://github.com/siderolabs/extensions/commit/884722fdd2f2169e7ebe0e6bbad2dacb96826946) test: add gvisor-debug extension
* [`0cf50cd`](https://github.com/siderolabs/extensions/commit/0cf50cdf429d4f65c07034c4e355e49076f7eaf0) feat: update gvisor to 20240212.0
* [`5cb79a9`](https://github.com/siderolabs/extensions/commit/5cb79a9c29faa28b46770c692b54c01c78ec247d) feat: update pkgs, re-enable ZFS
* [`ab5f8d9`](https://github.com/siderolabs/extensions/commit/ab5f8d95c770c8dc6fe23af138d1b646ea4745f5) feat: add mdmon to mdadm extension
* [`9cdf805`](https://github.com/siderolabs/extensions/commit/9cdf805a5d3c5c0431a2db6f0515fe9744808232) chore: bump dependencies
* [`ec1cf8c`](https://github.com/siderolabs/extensions/commit/ec1cf8c9579b6a869a6a47e574d985233379f1d5) feat: add kata-containers extension
* [`97e59f8`](https://github.com/siderolabs/extensions/commit/97e59f833b77c0465460d7f5baf87359940cdf79) feat: realtek firmware
* [`c677b87`](https://github.com/siderolabs/extensions/commit/c677b87c58a5768fd3e294b8c4efe9a6f51ee6f3) feat: use `ExtensionServiceConfig` document
* [`fbaefd5`](https://github.com/siderolabs/extensions/commit/fbaefd573c86799d1053bb50bfb8e13a4ea0fb80) feat: add wasm runtime
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.6.0](https://github.com/siderolabs/extensions/releases/tag/v1.6.0)

## [Talos System Extensions 1.7.0-alpha.0](https://github.com/siderolabs/extensions/releases/tag/v1.7.0-alpha.0) (2024-02-01)

Welcome to the v1.7.0-alpha.0 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.7/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

* ZFS: 2.2.2
* Linux Firmware: 20240115
* DRBD: 9.2.7
* gvisor: 20240109.0
* QEMU: 8.2.0
* Tailscale: 1.56.1


### Contributors

* Andrey Smirnov
* Artem Chernyshev
* Noel Georgi
* Anthony ARNAUD
* Jacob McSwain
* Miguel Angel Jaimes Linares
* Nathan Lee

### Changes
<details><summary>13 commits</summary>
<p>

* [`799a340`](https://github.com/siderolabs/extensions/commit/799a3403eab2e28baed1e44063c1851d72215eee) fix: set `DATABASE_PATH` for fabricmanager
* [`4a93d56`](https://github.com/siderolabs/extensions/commit/4a93d56ec714b518f871c735763e7b2c5486b04b) chore: adjust extension versions (tags) to drop Talos version
* [`66a1265`](https://github.com/siderolabs/extensions/commit/66a12656b2f08013d243c4e7f002faef341f73aa) feat: update extensions for Linux 6.6.x
* [`0273100`](https://github.com/siderolabs/extensions/commit/0273100f77efb8263cbffa8dfa6491b7edadd7dc) fix: allow to use custom PKGS_PREFIX
* [`805b20f`](https://github.com/siderolabs/extensions/commit/805b20fee819086bc13c409c8ce6d7f8e239eec8) fix: update SHAs for util-linux
* [`056e5a8`](https://github.com/siderolabs/extensions/commit/056e5a831abfa2d14b90255df5b51b9ed40a5d07) chore: bump dependencies
* [`5a97a46`](https://github.com/siderolabs/extensions/commit/5a97a46e24342ac7453c41578904e9c94a594da5) feat: usb video class (webcam) extension
* [`411dbc2`](https://github.com/siderolabs/extensions/commit/411dbc23f4a7251dd8be939396a718399fe83f8f) fix: qemu-guest-agent not starting in maintenance mode
* [`57503cc`](https://github.com/siderolabs/extensions/commit/57503ccd3bbba510401dbde67340b71eee0adfee) feat: generate extensions descriptions file as part of extensions image
* [`3104df1`](https://github.com/siderolabs/extensions/commit/3104df1f68fc5edc88ff30a64e7f9258fae9ef64) feat: generate a single extensions information file for all extensions
* [`32f106f`](https://github.com/siderolabs/extensions/commit/32f106f851278365320012eabacb6d6386833494) fix: zfs extension
* [`7ba3b3a`](https://github.com/siderolabs/extensions/commit/7ba3b3a8b5c755aa3936804dc6d04d5173f5a115) feat: extension providing QLogic firmware
* [`622ec82`](https://github.com/siderolabs/extensions/commit/622ec82db2121ea353d7bd88084e29883d446b52) chore: pull in latest pkgs
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.6.0](https://github.com/siderolabs/extensions/releases/tag/v1.6.0)

## [Talos System Extensions 1.6.0-alpha.2](https://github.com/siderolabs/extensions/releases/tag/v1.6.0-alpha.2) (2023-11-21)

Welcome to the v1.6.0-alpha.2 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.6/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### AMD GPU firmware

AMD GPU firmware is now shipped as a system extension.


### binfmt_misc

`binfmt_misc` Linux module extension is now supported as Talos System Extension.


### BTRFS

BTRFS drivers is now supported as Talos System Extension.


### Intel ICE firmware

Intel ice firmware (E810) is now shipped as a system extension.


### stargz-snapshotter

stargz-snapshotter extension is now supported as Talos System Extension.


### Component Updates

* DRBD: 9.2.6
* QEMU agent: v8.1.1
* Tailscale: 1.50.0
* Xen Guest Utilities: 8.3.1
* Linux Firmware: 20231030
* gasket driver: 09385d4
* Intel ucode: 20231114


### Util Linux Tools

Util Linux Tools is now shipped as a system extension. Includes fstrim only.


### ZFS

ZFS extensions now also ship zfs-tools and an extension service that imports all zpools on startup.


### Contributors

* Noel Georgi
* Andrey Smirnov
* Andrew Rynhard
* Spencer Smith
* Cas de Reuver
* David Donchez
* Enno Boland
* Serge Logvinov
* Ströger Florian
* Victor Seva
* Will Glynn
* cDR (Taco)

### Changes
<details><summary>36 commits</summary>
<p>

* [`9a57c65`](https://github.com/siderolabs/extensions/commit/9a57c65d10068b9d28230a34d60b22ecfdbf1664) feat: bump dependencies
* [`af706ee`](https://github.com/siderolabs/extensions/commit/af706eedd4e6b1c38cca86fbcbc7c4b1c397d3a9) chore: bump Intel ucode to 20231114 (CVE-2023-23583)
* [`f990683`](https://github.com/siderolabs/extensions/commit/f990683ef02db00219af69071bd4486b20a8b05d) chore: drop rexec in pid 1 namespace for zpool-import
* [`2859c23`](https://github.com/siderolabs/extensions/commit/2859c2360934e019d9e0e93a0bde98a34780f5b7) fix: iscsi-tools install `prefix`
* [`2f8e401`](https://github.com/siderolabs/extensions/commit/2f8e401d21c4d9b856429653b08da74a5d5d496e) feat: create 'ecr-credential-provider' extension
* [`5914368`](https://github.com/siderolabs/extensions/commit/591436817af26272a7168557f811e39e1bb41f8c) fix: enable rootfs propagation for stargz-snapshotter
* [`8eb47b1`](https://github.com/siderolabs/extensions/commit/8eb47b129ad4fbf1a0bdcd77e1a6c1a1653824fe) chore: update packages
* [`d2aaecf`](https://github.com/siderolabs/extensions/commit/d2aaecfa1b9a4bf7d29dae478056a0f63477f281) feat: update Go to 1.21.4
* [`7c68b1b`](https://github.com/siderolabs/extensions/commit/7c68b1b932c9f9d10afe2e1efc5401ef528fbf81) chore: use kres to manage project
* [`d7fdcc9`](https://github.com/siderolabs/extensions/commit/d7fdcc958456c450c9d4fe53e2d1738b2305c25d) chore: move to gh actions
* [`280ff1f`](https://github.com/siderolabs/extensions/commit/280ff1fae3cab1f8b31caf35e15bc3ff7b1d95fa) release(v1.6.0-alpha.1): prepare release
* [`9b5c56f`](https://github.com/siderolabs/extensions/commit/9b5c56f0957bbee212f29a62fd310f47ec31fba4) chore: update stargz extension
* [`dc619c4`](https://github.com/siderolabs/extensions/commit/dc619c40d0a9d884a8c493237eaf9184a5e40b43) feat: add fuse3 extension
* [`0ba9f81`](https://github.com/siderolabs/extensions/commit/0ba9f8104350fbeb2832ecf796146f1ef242fb4d) docs: update documentation on installing extensions
* [`e812c6f`](https://github.com/siderolabs/extensions/commit/e812c6f7e1b99d67027e91a7d95b2a4637b61619) docs: update README
* [`ad30c33`](https://github.com/siderolabs/extensions/commit/ad30c330cd7885436b53cca86f613a0e0e6bb24d) feat: update releases
* [`ac8ff02`](https://github.com/siderolabs/extensions/commit/ac8ff02bf406380aa609b40760695cbde2ab9d38) chore: update README.md
* [`46a3004`](https://github.com/siderolabs/extensions/commit/46a30042937aa5dd269415dbfb6eaf13d521c242) feat: add binfmt_misc
* [`336397b`](https://github.com/siderolabs/extensions/commit/336397bccc94bd28e2fd7c2b969d36dc68f5023d) feat: add chelsio drivers and firmware
* [`1c94a09`](https://github.com/siderolabs/extensions/commit/1c94a09b1c663c912f3452fcf3c948617a0bb373) feat: add stargz-snapshotter
* [`3765417`](https://github.com/siderolabs/extensions/commit/37654176b0edec665e9c0933545118f3b93d6f59) chore: use kernel image for upstream modules
* [`8fa50a2`](https://github.com/siderolabs/extensions/commit/8fa50a2fa25f34f38f7bf4f393be0c618f5b8bb7) chore: add extensions catalog
* [`66cbf19`](https://github.com/siderolabs/extensions/commit/66cbf19c18f4e201d61dd83b48439d0a76746cfb) chore: update pkgs
* [`dc94329`](https://github.com/siderolabs/extensions/commit/dc94329fd3d235e96c5bb962f53bedea197bead7) feat: add xe-guest-utilities extension
* [`782ccc5`](https://github.com/siderolabs/extensions/commit/782ccc52f5d95acc3b11c3890629f7177bc57bdc) chore: fix renovate config
* [`a5c0b00`](https://github.com/siderolabs/extensions/commit/a5c0b0086be035b0eeb8a4e541cc9a4658dc55e5) chore: revert nvidia bumps from #220
* [`d9145f9`](https://github.com/siderolabs/extensions/commit/d9145f9b6b7816e57ebaa4d351699be273f8ac17) chore: bump deps
* [`0cba1b6`](https://github.com/siderolabs/extensions/commit/0cba1b6c1ca50ce7ab17a286251f3b688c166888) fix: util-linux pkg name
* [`89f857d`](https://github.com/siderolabs/extensions/commit/89f857dd49ce6d35820de9c2a90988981297efc8) feat: add minimal util-linux
* [`0f4a77e`](https://github.com/siderolabs/extensions/commit/0f4a77efed51c166539b9b1e699c5ce28ef8c98f) feat: add intel ice firmware
* [`d56bab2`](https://github.com/siderolabs/extensions/commit/d56bab242144f8e08d200b5788efb09110b51847) release(v1.6.0-alpha.0): prepare release
* [`ce60bd9`](https://github.com/siderolabs/extensions/commit/ce60bd90bfa7dd5a4551f76bed644e251a6b3b94) fix: btrfs extension constraint
* [`31cdc8c`](https://github.com/siderolabs/extensions/commit/31cdc8c50594aa686f95ce453876e780a1207ab2) feat: add amdgpu firmware
* [`d369468`](https://github.com/siderolabs/extensions/commit/d369468456794d84764b79092cd1092c37481e56) feat: zfs user tools and import service
* [`0284425`](https://github.com/siderolabs/extensions/commit/02844256f9b67715dead196be4a2a47f2320befc) chore: minor fixes
* [`1533478`](https://github.com/siderolabs/extensions/commit/1533478f5945b8483121080ec847386ca4488ff5) feat: add btrfs storage extension
</p>
</details>

### Changes since v1.6.0-alpha.1
<details><summary>10 commits</summary>
<p>

* [`9a57c65`](https://github.com/siderolabs/extensions/commit/9a57c65d10068b9d28230a34d60b22ecfdbf1664) feat: bump dependencies
* [`af706ee`](https://github.com/siderolabs/extensions/commit/af706eedd4e6b1c38cca86fbcbc7c4b1c397d3a9) chore: bump Intel ucode to 20231114 (CVE-2023-23583)
* [`f990683`](https://github.com/siderolabs/extensions/commit/f990683ef02db00219af69071bd4486b20a8b05d) chore: drop rexec in pid 1 namespace for zpool-import
* [`2859c23`](https://github.com/siderolabs/extensions/commit/2859c2360934e019d9e0e93a0bde98a34780f5b7) fix: iscsi-tools install `prefix`
* [`2f8e401`](https://github.com/siderolabs/extensions/commit/2f8e401d21c4d9b856429653b08da74a5d5d496e) feat: create 'ecr-credential-provider' extension
* [`5914368`](https://github.com/siderolabs/extensions/commit/591436817af26272a7168557f811e39e1bb41f8c) fix: enable rootfs propagation for stargz-snapshotter
* [`8eb47b1`](https://github.com/siderolabs/extensions/commit/8eb47b129ad4fbf1a0bdcd77e1a6c1a1653824fe) chore: update packages
* [`d2aaecf`](https://github.com/siderolabs/extensions/commit/d2aaecfa1b9a4bf7d29dae478056a0f63477f281) feat: update Go to 1.21.4
* [`7c68b1b`](https://github.com/siderolabs/extensions/commit/7c68b1b932c9f9d10afe2e1efc5401ef528fbf81) chore: use kres to manage project
* [`d7fdcc9`](https://github.com/siderolabs/extensions/commit/d7fdcc958456c450c9d4fe53e2d1738b2305c25d) chore: move to gh actions
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.5.0](https://github.com/siderolabs/extensions/releases/tag/v1.5.0)

## [Talos System Extensions 1.6.0-alpha.1](https://github.com/siderolabs/extensions/releases/tag/v1.6.0-alpha.1) (2023-10-17)

Welcome to the v1.6.0-alpha.1 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.6/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### AMD GPU firmware

AMD GPU firmware is now shipped as a system extension.


### binfmt_misc

`binfmt_misc` Linux module extension is now supported as Talos System Extension.


### BTRFS

BTRFS drivers is now supported as Talos System Extension.


### Intel ICE firmware

Intel ice firmware (E810) is now shipped as a system extension.


### stargz-snapshotter

stargz-snapshotter extension is now supported as Talos System Extension.


### Component Updates

* DRBD: 9.2.5
* QEMU agent: v8.1.1
* Tailscale: 1.50.0
* Xen Guest Utilities: 8.3.1
* Linux Firmware: 20230919
* gasket driver: 09385d4


### Util Linux Tools

Util Linux Tools is now shipped as a system extension. Includes fstrim only.


### ZFS

ZFS extensions now also ship zfs-tools and an extension service that imports all zpools on startup.


### Contributors

* Noel Georgi
* Andrey Smirnov
* Andrew Rynhard
* Spencer Smith
* Cas de Reuver
* David Donchez
* Enno Boland
* Serge Logvinov
* Victor Seva
* cDR (Taco)

### Changes
<details><summary>25 commits</summary>
<p>

* [`9b5c56f`](https://github.com/siderolabs/extensions/commit/9b5c56f0957bbee212f29a62fd310f47ec31fba4) chore: update stargz extension
* [`dc619c4`](https://github.com/siderolabs/extensions/commit/dc619c40d0a9d884a8c493237eaf9184a5e40b43) feat: add fuse3 extension
* [`0ba9f81`](https://github.com/siderolabs/extensions/commit/0ba9f8104350fbeb2832ecf796146f1ef242fb4d) docs: update documentation on installing extensions
* [`e812c6f`](https://github.com/siderolabs/extensions/commit/e812c6f7e1b99d67027e91a7d95b2a4637b61619) docs: update README
* [`ad30c33`](https://github.com/siderolabs/extensions/commit/ad30c330cd7885436b53cca86f613a0e0e6bb24d) feat: update releases
* [`ac8ff02`](https://github.com/siderolabs/extensions/commit/ac8ff02bf406380aa609b40760695cbde2ab9d38) chore: update README.md
* [`46a3004`](https://github.com/siderolabs/extensions/commit/46a30042937aa5dd269415dbfb6eaf13d521c242) feat: add binfmt_misc
* [`336397b`](https://github.com/siderolabs/extensions/commit/336397bccc94bd28e2fd7c2b969d36dc68f5023d) feat: add chelsio drivers and firmware
* [`1c94a09`](https://github.com/siderolabs/extensions/commit/1c94a09b1c663c912f3452fcf3c948617a0bb373) feat: add stargz-snapshotter
* [`3765417`](https://github.com/siderolabs/extensions/commit/37654176b0edec665e9c0933545118f3b93d6f59) chore: use kernel image for upstream modules
* [`8fa50a2`](https://github.com/siderolabs/extensions/commit/8fa50a2fa25f34f38f7bf4f393be0c618f5b8bb7) chore: add extensions catalog
* [`66cbf19`](https://github.com/siderolabs/extensions/commit/66cbf19c18f4e201d61dd83b48439d0a76746cfb) chore: update pkgs
* [`dc94329`](https://github.com/siderolabs/extensions/commit/dc94329fd3d235e96c5bb962f53bedea197bead7) feat: add xe-guest-utilities extension
* [`782ccc5`](https://github.com/siderolabs/extensions/commit/782ccc52f5d95acc3b11c3890629f7177bc57bdc) chore: fix renovate config
* [`a5c0b00`](https://github.com/siderolabs/extensions/commit/a5c0b0086be035b0eeb8a4e541cc9a4658dc55e5) chore: revert nvidia bumps from #220
* [`d9145f9`](https://github.com/siderolabs/extensions/commit/d9145f9b6b7816e57ebaa4d351699be273f8ac17) chore: bump deps
* [`0cba1b6`](https://github.com/siderolabs/extensions/commit/0cba1b6c1ca50ce7ab17a286251f3b688c166888) fix: util-linux pkg name
* [`89f857d`](https://github.com/siderolabs/extensions/commit/89f857dd49ce6d35820de9c2a90988981297efc8) feat: add minimal util-linux
* [`0f4a77e`](https://github.com/siderolabs/extensions/commit/0f4a77efed51c166539b9b1e699c5ce28ef8c98f) feat: add intel ice firmware
* [`d56bab2`](https://github.com/siderolabs/extensions/commit/d56bab242144f8e08d200b5788efb09110b51847) release(v1.6.0-alpha.0): prepare release
* [`ce60bd9`](https://github.com/siderolabs/extensions/commit/ce60bd90bfa7dd5a4551f76bed644e251a6b3b94) fix: btrfs extension constraint
* [`31cdc8c`](https://github.com/siderolabs/extensions/commit/31cdc8c50594aa686f95ce453876e780a1207ab2) feat: add amdgpu firmware
* [`d369468`](https://github.com/siderolabs/extensions/commit/d369468456794d84764b79092cd1092c37481e56) feat: zfs user tools and import service
* [`0284425`](https://github.com/siderolabs/extensions/commit/02844256f9b67715dead196be4a2a47f2320befc) chore: minor fixes
* [`1533478`](https://github.com/siderolabs/extensions/commit/1533478f5945b8483121080ec847386ca4488ff5) feat: add btrfs storage extension
</p>
</details>

### Changes since v1.6.0-alpha.0
<details><summary>19 commits</summary>
<p>

* [`9b5c56f`](https://github.com/siderolabs/extensions/commit/9b5c56f0957bbee212f29a62fd310f47ec31fba4) chore: update stargz extension
* [`dc619c4`](https://github.com/siderolabs/extensions/commit/dc619c40d0a9d884a8c493237eaf9184a5e40b43) feat: add fuse3 extension
* [`0ba9f81`](https://github.com/siderolabs/extensions/commit/0ba9f8104350fbeb2832ecf796146f1ef242fb4d) docs: update documentation on installing extensions
* [`e812c6f`](https://github.com/siderolabs/extensions/commit/e812c6f7e1b99d67027e91a7d95b2a4637b61619) docs: update README
* [`ad30c33`](https://github.com/siderolabs/extensions/commit/ad30c330cd7885436b53cca86f613a0e0e6bb24d) feat: update releases
* [`ac8ff02`](https://github.com/siderolabs/extensions/commit/ac8ff02bf406380aa609b40760695cbde2ab9d38) chore: update README.md
* [`46a3004`](https://github.com/siderolabs/extensions/commit/46a30042937aa5dd269415dbfb6eaf13d521c242) feat: add binfmt_misc
* [`336397b`](https://github.com/siderolabs/extensions/commit/336397bccc94bd28e2fd7c2b969d36dc68f5023d) feat: add chelsio drivers and firmware
* [`1c94a09`](https://github.com/siderolabs/extensions/commit/1c94a09b1c663c912f3452fcf3c948617a0bb373) feat: add stargz-snapshotter
* [`3765417`](https://github.com/siderolabs/extensions/commit/37654176b0edec665e9c0933545118f3b93d6f59) chore: use kernel image for upstream modules
* [`8fa50a2`](https://github.com/siderolabs/extensions/commit/8fa50a2fa25f34f38f7bf4f393be0c618f5b8bb7) chore: add extensions catalog
* [`66cbf19`](https://github.com/siderolabs/extensions/commit/66cbf19c18f4e201d61dd83b48439d0a76746cfb) chore: update pkgs
* [`dc94329`](https://github.com/siderolabs/extensions/commit/dc94329fd3d235e96c5bb962f53bedea197bead7) feat: add xe-guest-utilities extension
* [`782ccc5`](https://github.com/siderolabs/extensions/commit/782ccc52f5d95acc3b11c3890629f7177bc57bdc) chore: fix renovate config
* [`a5c0b00`](https://github.com/siderolabs/extensions/commit/a5c0b0086be035b0eeb8a4e541cc9a4658dc55e5) chore: revert nvidia bumps from #220
* [`d9145f9`](https://github.com/siderolabs/extensions/commit/d9145f9b6b7816e57ebaa4d351699be273f8ac17) chore: bump deps
* [`0cba1b6`](https://github.com/siderolabs/extensions/commit/0cba1b6c1ca50ce7ab17a286251f3b688c166888) fix: util-linux pkg name
* [`89f857d`](https://github.com/siderolabs/extensions/commit/89f857dd49ce6d35820de9c2a90988981297efc8) feat: add minimal util-linux
* [`0f4a77e`](https://github.com/siderolabs/extensions/commit/0f4a77efed51c166539b9b1e699c5ce28ef8c98f) feat: add intel ice firmware
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.5.0](https://github.com/siderolabs/extensions/releases/tag/v1.5.0)

## [Talos System Extensions 1.6.0-alpha.0](https://github.com/siderolabs/extensions/releases/tag/v1.6.0-alpha.0) (2023-08-24)

Welcome to the v1.6.0-alpha.0 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.6/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### AMD GPU firmware

AMD GPU firmware is now shipped as a system extension.


### BTRFS

BTRFS drivers is now supported as Talos System Extension.


### Component Updates

* DRBD: 9.2.5


### ZFS

ZFS extensions now also ship zfs-tools and an extension service that imports all zpools on startup.


### Contributors

* Noel Georgi
* David Donchez
* Enno Boland
* Victor Seva

### Changes
<details><summary>5 commits</summary>
<p>

* [`ce60bd9`](https://github.com/siderolabs/extensions/commit/ce60bd90bfa7dd5a4551f76bed644e251a6b3b94) fix: btrfs extension constraint
* [`31cdc8c`](https://github.com/siderolabs/extensions/commit/31cdc8c50594aa686f95ce453876e780a1207ab2) feat: add amdgpu firmware
* [`d369468`](https://github.com/siderolabs/extensions/commit/d369468456794d84764b79092cd1092c37481e56) feat: zfs user tools and import service
* [`0284425`](https://github.com/siderolabs/extensions/commit/02844256f9b67715dead196be4a2a47f2320befc) chore: minor fixes
* [`1533478`](https://github.com/siderolabs/extensions/commit/1533478f5945b8483121080ec847386ca4488ff5) feat: add btrfs storage extension
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.5.0](https://github.com/siderolabs/extensions/releases/tag/v1.5.0)

## [Talos System Extensions 1.5.0-beta.1](https://github.com/siderolabs/extensions/releases/tag/v1.5.0-beta.1) (2023-08-09)

Welcome to the v1.5.0-beta.1 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.5/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### QEMU Guest Agent

QEMU Guest Agent is now supported as Talos System Extension. Requires Talos v1.5.0 or later.


### Tailscale

Tailscale is now supported as Talos System Extension. Requires Talos v1.5.0 or later.


### Thunderbolt

Thunderbolt drivers is now supported as Talos System Extension. Requires Talos v1.5.0 or later.


### Component Updates

* Linux firmware: 20230804
* DRBD: 9.2.4
* Intel ucode: 20230808
* Open iSCSI: 2.1.9
* NVIDIA drivers: 535.54.03
* nvidia-container-toolkit: v1.13.5
* libnvidia-container: v1.13.5


### ZFS

ZFS is now supported as Talos System Extension. Requires Talos v1.5.0 or later.


### Contributors

* Andrey Smirnov
* Noel Georgi
* Markus Reiter
* Roee Klinger
* Andrei Kvapil
* Andrey Smirnov
* Caleb Woodbine
* Igor Rzegocki
* beau trepp

### Changes
<details><summary>23 commits</summary>
<p>

* [`67ee9e3`](https://github.com/siderolabs/extensions/commit/67ee9e3b3ea9d34136505ea368e121d0733509a3) feat: microcode updates
* [`7ca8a0f`](https://github.com/siderolabs/extensions/commit/7ca8a0f04aa74bedaa034f1275f585d31e28768f) fix(docs): readability for Tailscale docs
* [`45ef4c0`](https://github.com/siderolabs/extensions/commit/45ef4c0019637382a16cc2a9943d9eb21bce1c0d) release(v1.5.0-beta.0): prepare release
* [`d4d42e5`](https://github.com/siderolabs/extensions/commit/d4d42e52d954998211d0f83d0a081da8384407fd) feat: use wolfi as base for nvidia
* [`fdfc633`](https://github.com/siderolabs/extensions/commit/fdfc63329598dfa28bf78445edc4da80c8f22f63) feat: update extension spec allowlist for opengl
* [`a8f88a9`](https://github.com/siderolabs/extensions/commit/a8f88a9ee4ee9f184363fbef0480b575e6dafbaa) chore: bump dependencies
* [`ed19c45`](https://github.com/siderolabs/extensions/commit/ed19c453dfc2b1edb68d35a8974a90158eb529e4) release(v1.5.0-alpha.3): prepare release
* [`1fdca1a`](https://github.com/siderolabs/extensions/commit/1fdca1a892054036c9661351d9740ce9e35eb2b3) feat: add thunderbolt/USB4 module
* [`14c9ec6`](https://github.com/siderolabs/extensions/commit/14c9ec6c9af143f663865d91b9188db0aa3f4e7b) feat: add 'zfs' extension
* [`cca830e`](https://github.com/siderolabs/extensions/commit/cca830ec2f0f29d2a0cf604dd7680bfa9d2a5d69) release(v1.5.0-alpha.2): prepare release
* [`44b53b8`](https://github.com/siderolabs/extensions/commit/44b53b8da53fa25646612ca32944089fc166597e) fix: ci blob upload
* [`6366b17`](https://github.com/siderolabs/extensions/commit/6366b171c75e678a4acf5dd791a4e906ed3ccf04) chore: use machined for shutdown calls
* [`048de33`](https://github.com/siderolabs/extensions/commit/048de338160553383e9e202478281ba14e7355bc) chore: bump dependencies
* [`b98fed7`](https://github.com/siderolabs/extensions/commit/b98fed77b3a9b7891c82a89fe94ce7cd6dc455fc) fix: use correct exit status in `nut-client` patch
* [`1934a5b`](https://github.com/siderolabs/extensions/commit/1934a5b12bfad6915bb8ff7f02c82ce6448c09ce) feat: add `qemu-guest-agent` extension
* [`6c502e1`](https://github.com/siderolabs/extensions/commit/6c502e1095448178b7ff04ebb97cde12fc9b6be8) feat: tailscale extension
* [`30f24da`](https://github.com/siderolabs/extensions/commit/30f24da0ce678b08705fbb9d95b85e44a5f1a353) release(v1.5.0-alpha.1): prepare release
* [`cfee4f6`](https://github.com/siderolabs/extensions/commit/cfee4f6d14c1130496bfdc1baa3c9b4d4958c9bf) chore: bump deps
* [`e814607`](https://github.com/siderolabs/extensions/commit/e8146076896e0b370ce1e1cb02d97d7dd559b0b9) docs: remove the belkin_sa from readme
* [`4cee34c`](https://github.com/siderolabs/extensions/commit/4cee34c5859e17264f899717bf843bbdccff4a4e) feat: add usb modem drivers
* [`f05c997`](https://github.com/siderolabs/extensions/commit/f05c9975c92a15c36f11dce87d05ffa0d7164e10) release(v1.5.0-alpha.0): prepare release
* [`0855dd7`](https://github.com/siderolabs/extensions/commit/0855dd71e7831c51ded46192845a85f4ba019c41) chore: bump dependencies
* [`c06874c`](https://github.com/siderolabs/extensions/commit/c06874c102fe9fc6ceb93a48be77434194f8940c) chore: add make targets to automate image signing
</p>
</details>

### Changes since v1.5.0-beta.0
<details><summary>2 commits</summary>
<p>

* [`67ee9e3`](https://github.com/siderolabs/extensions/commit/67ee9e3b3ea9d34136505ea368e121d0733509a3) feat: microcode updates
* [`7ca8a0f`](https://github.com/siderolabs/extensions/commit/7ca8a0f04aa74bedaa034f1275f585d31e28768f) fix(docs): readability for Tailscale docs
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.4.0](https://github.com/siderolabs/extensions/releases/tag/v1.4.0)

## [Talos System Extensions 1.5.0-beta.0](https://github.com/siderolabs/extensions/releases/tag/v1.5.0-beta.0) (2023-08-02)

Welcome to the v1.5.0-beta.0 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.5/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### QEMU Guest Agent

QEMU Guest Agent is now supported as Talos System Extension. Requires Talos v1.5.0 or later.


### Tailscale

Tailscale is now supported as Talos System Extension. Requires Talos v1.5.0 or later.


### Thunderbolt

Thunderbolt drivers is now supported as Talos System Extension. Requires Talos v1.5.0 or later.


### Component Updates

* Linux firmware: 20230625
* DRBD: 9.2.4
* Intel ucode: 20230613
* Open iSCSI: 2.1.9
* NVIDIA drivers: 535.54.03
* nvidia-container-toolkit: v1.13.5
* libnvidia-container: v1.13.5


### ZFS

ZFS is now supported as Talos System Extension. Requires Talos v1.5.0 or later.


### Contributors

* Andrey Smirnov
* Noel Georgi
* Markus Reiter
* Roee Klinger
* Andrei Kvapil
* Igor Rzegocki
* beau trepp

### Changes
<details><summary>20 commits</summary>
<p>

* [`d4d42e5`](https://github.com/siderolabs/extensions/commit/d4d42e52d954998211d0f83d0a081da8384407fd) feat: use wolfi as base for nvidia
* [`fdfc633`](https://github.com/siderolabs/extensions/commit/fdfc63329598dfa28bf78445edc4da80c8f22f63) feat: update extension spec allowlist for opengl
* [`a8f88a9`](https://github.com/siderolabs/extensions/commit/a8f88a9ee4ee9f184363fbef0480b575e6dafbaa) chore: bump dependencies
* [`ed19c45`](https://github.com/siderolabs/extensions/commit/ed19c453dfc2b1edb68d35a8974a90158eb529e4) release(v1.5.0-alpha.3): prepare release
* [`1fdca1a`](https://github.com/siderolabs/extensions/commit/1fdca1a892054036c9661351d9740ce9e35eb2b3) feat: add thunderbolt/USB4 module
* [`14c9ec6`](https://github.com/siderolabs/extensions/commit/14c9ec6c9af143f663865d91b9188db0aa3f4e7b) feat: add 'zfs' extension
* [`cca830e`](https://github.com/siderolabs/extensions/commit/cca830ec2f0f29d2a0cf604dd7680bfa9d2a5d69) release(v1.5.0-alpha.2): prepare release
* [`44b53b8`](https://github.com/siderolabs/extensions/commit/44b53b8da53fa25646612ca32944089fc166597e) fix: ci blob upload
* [`6366b17`](https://github.com/siderolabs/extensions/commit/6366b171c75e678a4acf5dd791a4e906ed3ccf04) chore: use machined for shutdown calls
* [`048de33`](https://github.com/siderolabs/extensions/commit/048de338160553383e9e202478281ba14e7355bc) chore: bump dependencies
* [`b98fed7`](https://github.com/siderolabs/extensions/commit/b98fed77b3a9b7891c82a89fe94ce7cd6dc455fc) fix: use correct exit status in `nut-client` patch
* [`1934a5b`](https://github.com/siderolabs/extensions/commit/1934a5b12bfad6915bb8ff7f02c82ce6448c09ce) feat: add `qemu-guest-agent` extension
* [`6c502e1`](https://github.com/siderolabs/extensions/commit/6c502e1095448178b7ff04ebb97cde12fc9b6be8) feat: tailscale extension
* [`30f24da`](https://github.com/siderolabs/extensions/commit/30f24da0ce678b08705fbb9d95b85e44a5f1a353) release(v1.5.0-alpha.1): prepare release
* [`cfee4f6`](https://github.com/siderolabs/extensions/commit/cfee4f6d14c1130496bfdc1baa3c9b4d4958c9bf) chore: bump deps
* [`e814607`](https://github.com/siderolabs/extensions/commit/e8146076896e0b370ce1e1cb02d97d7dd559b0b9) docs: remove the belkin_sa from readme
* [`4cee34c`](https://github.com/siderolabs/extensions/commit/4cee34c5859e17264f899717bf843bbdccff4a4e) feat: add usb modem drivers
* [`f05c997`](https://github.com/siderolabs/extensions/commit/f05c9975c92a15c36f11dce87d05ffa0d7164e10) release(v1.5.0-alpha.0): prepare release
* [`0855dd7`](https://github.com/siderolabs/extensions/commit/0855dd71e7831c51ded46192845a85f4ba019c41) chore: bump dependencies
* [`c06874c`](https://github.com/siderolabs/extensions/commit/c06874c102fe9fc6ceb93a48be77434194f8940c) chore: add make targets to automate image signing
</p>
</details>

### Changes since v1.5.0-alpha.3
<details><summary>3 commits</summary>
<p>

* [`d4d42e5`](https://github.com/siderolabs/extensions/commit/d4d42e52d954998211d0f83d0a081da8384407fd) feat: use wolfi as base for nvidia
* [`fdfc633`](https://github.com/siderolabs/extensions/commit/fdfc63329598dfa28bf78445edc4da80c8f22f63) feat: update extension spec allowlist for opengl
* [`a8f88a9`](https://github.com/siderolabs/extensions/commit/a8f88a9ee4ee9f184363fbef0480b575e6dafbaa) chore: bump dependencies
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.4.0](https://github.com/siderolabs/extensions/releases/tag/v1.4.0)

## [Talos System Extensions 1.5.0-alpha.3](https://github.com/siderolabs/extensions/releases/tag/v1.5.0-alpha.3) (2023-07-25)

Welcome to the v1.5.0-alpha.3 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.5/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### QEMU Guest Agent

QEMU Guest Agent is now supported as Talos System Extension. Requires Talos v1.5.0 or later.


### Tailscale

Tailscale is now supported as Talos System Extension. Requires Talos v1.5.0 or later.


### Thunderbolt

Thunderbolt drivers is now supported as Talos System Extension. Requires Talos v1.5.0 or later.


### Component Updates

* Linux firmware: 20230625
* DRBD: 9.2.4
* Intel ucode: 20230613
* Open iSCSI: 2.1.9


### ZFS

ZFS is now supported as Talos System Extension. Requires Talos v1.5.0 or later.


### Contributors

* Andrey Smirnov
* Noel Georgi
* Markus Reiter
* Roee Klinger
* Andrei Kvapil
* Igor Rzegocki
* beau trepp

### Changes
<details><summary>16 commits</summary>
<p>

* [`1fdca1a`](https://github.com/siderolabs/extensions/commit/1fdca1a892054036c9661351d9740ce9e35eb2b3) feat: add thunderbolt/USB4 module
* [`14c9ec6`](https://github.com/siderolabs/extensions/commit/14c9ec6c9af143f663865d91b9188db0aa3f4e7b) feat: add 'zfs' extension
* [`cca830e`](https://github.com/siderolabs/extensions/commit/cca830ec2f0f29d2a0cf604dd7680bfa9d2a5d69) release(v1.5.0-alpha.2): prepare release
* [`44b53b8`](https://github.com/siderolabs/extensions/commit/44b53b8da53fa25646612ca32944089fc166597e) fix: ci blob upload
* [`6366b17`](https://github.com/siderolabs/extensions/commit/6366b171c75e678a4acf5dd791a4e906ed3ccf04) chore: use machined for shutdown calls
* [`048de33`](https://github.com/siderolabs/extensions/commit/048de338160553383e9e202478281ba14e7355bc) chore: bump dependencies
* [`b98fed7`](https://github.com/siderolabs/extensions/commit/b98fed77b3a9b7891c82a89fe94ce7cd6dc455fc) fix: use correct exit status in `nut-client` patch
* [`1934a5b`](https://github.com/siderolabs/extensions/commit/1934a5b12bfad6915bb8ff7f02c82ce6448c09ce) feat: add `qemu-guest-agent` extension
* [`6c502e1`](https://github.com/siderolabs/extensions/commit/6c502e1095448178b7ff04ebb97cde12fc9b6be8) feat: tailscale extension
* [`30f24da`](https://github.com/siderolabs/extensions/commit/30f24da0ce678b08705fbb9d95b85e44a5f1a353) release(v1.5.0-alpha.1): prepare release
* [`cfee4f6`](https://github.com/siderolabs/extensions/commit/cfee4f6d14c1130496bfdc1baa3c9b4d4958c9bf) chore: bump deps
* [`e814607`](https://github.com/siderolabs/extensions/commit/e8146076896e0b370ce1e1cb02d97d7dd559b0b9) docs: remove the belkin_sa from readme
* [`4cee34c`](https://github.com/siderolabs/extensions/commit/4cee34c5859e17264f899717bf843bbdccff4a4e) feat: add usb modem drivers
* [`f05c997`](https://github.com/siderolabs/extensions/commit/f05c9975c92a15c36f11dce87d05ffa0d7164e10) release(v1.5.0-alpha.0): prepare release
* [`0855dd7`](https://github.com/siderolabs/extensions/commit/0855dd71e7831c51ded46192845a85f4ba019c41) chore: bump dependencies
* [`c06874c`](https://github.com/siderolabs/extensions/commit/c06874c102fe9fc6ceb93a48be77434194f8940c) chore: add make targets to automate image signing
</p>
</details>

### Changes since v1.5.0-alpha.2
<details><summary>2 commits</summary>
<p>

* [`1fdca1a`](https://github.com/siderolabs/extensions/commit/1fdca1a892054036c9661351d9740ce9e35eb2b3) feat: add thunderbolt/USB4 module
* [`14c9ec6`](https://github.com/siderolabs/extensions/commit/14c9ec6c9af143f663865d91b9188db0aa3f4e7b) feat: add 'zfs' extension
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.4.0](https://github.com/siderolabs/extensions/releases/tag/v1.4.0)

## [Talos System Extensions 1.5.0-alpha.2](https://github.com/siderolabs/extensions/releases/tag/v1.5.0-alpha.2) (2023-07-20)

Welcome to the v1.5.0-alpha.2 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.5/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### QEMU Guest Agent

QEMU Guest Agent is now supported as Talos System Extension. Requires Talos v1.5.0 or later.


### Tailscale

Tailscale is now supported as Talos System Extension. Requires Talos v1.5.0 or later.


### Component Updates

* Linux firmware: 20230625
* DRBD: 9.2.4
* Intel ucode: 20230613
* Open iSCSI: 2.1.9


### Contributors

* Andrey Smirnov
* Noel Georgi
* Markus Reiter
* Roee Klinger
* beau trepp

### Changes
<details><summary>13 commits</summary>
<p>

* [`44b53b8`](https://github.com/siderolabs/extensions/commit/44b53b8da53fa25646612ca32944089fc166597e) fix: ci blob upload
* [`6366b17`](https://github.com/siderolabs/extensions/commit/6366b171c75e678a4acf5dd791a4e906ed3ccf04) chore: use machined for shutdown calls
* [`048de33`](https://github.com/siderolabs/extensions/commit/048de338160553383e9e202478281ba14e7355bc) chore: bump dependencies
* [`b98fed7`](https://github.com/siderolabs/extensions/commit/b98fed77b3a9b7891c82a89fe94ce7cd6dc455fc) fix: use correct exit status in `nut-client` patch
* [`1934a5b`](https://github.com/siderolabs/extensions/commit/1934a5b12bfad6915bb8ff7f02c82ce6448c09ce) feat: add `qemu-guest-agent` extension
* [`6c502e1`](https://github.com/siderolabs/extensions/commit/6c502e1095448178b7ff04ebb97cde12fc9b6be8) feat: tailscale extension
* [`30f24da`](https://github.com/siderolabs/extensions/commit/30f24da0ce678b08705fbb9d95b85e44a5f1a353) release(v1.5.0-alpha.1): prepare release
* [`cfee4f6`](https://github.com/siderolabs/extensions/commit/cfee4f6d14c1130496bfdc1baa3c9b4d4958c9bf) chore: bump deps
* [`e814607`](https://github.com/siderolabs/extensions/commit/e8146076896e0b370ce1e1cb02d97d7dd559b0b9) docs: remove the belkin_sa from readme
* [`4cee34c`](https://github.com/siderolabs/extensions/commit/4cee34c5859e17264f899717bf843bbdccff4a4e) feat: add usb modem drivers
* [`f05c997`](https://github.com/siderolabs/extensions/commit/f05c9975c92a15c36f11dce87d05ffa0d7164e10) release(v1.5.0-alpha.0): prepare release
* [`0855dd7`](https://github.com/siderolabs/extensions/commit/0855dd71e7831c51ded46192845a85f4ba019c41) chore: bump dependencies
* [`c06874c`](https://github.com/siderolabs/extensions/commit/c06874c102fe9fc6ceb93a48be77434194f8940c) chore: add make targets to automate image signing
</p>
</details>

### Changes since v1.5.0-alpha.1
<details><summary>6 commits</summary>
<p>

* [`44b53b8`](https://github.com/siderolabs/extensions/commit/44b53b8da53fa25646612ca32944089fc166597e) fix: ci blob upload
* [`6366b17`](https://github.com/siderolabs/extensions/commit/6366b171c75e678a4acf5dd791a4e906ed3ccf04) chore: use machined for shutdown calls
* [`048de33`](https://github.com/siderolabs/extensions/commit/048de338160553383e9e202478281ba14e7355bc) chore: bump dependencies
* [`b98fed7`](https://github.com/siderolabs/extensions/commit/b98fed77b3a9b7891c82a89fe94ce7cd6dc455fc) fix: use correct exit status in `nut-client` patch
* [`1934a5b`](https://github.com/siderolabs/extensions/commit/1934a5b12bfad6915bb8ff7f02c82ce6448c09ce) feat: add `qemu-guest-agent` extension
* [`6c502e1`](https://github.com/siderolabs/extensions/commit/6c502e1095448178b7ff04ebb97cde12fc9b6be8) feat: tailscale extension
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.4.0](https://github.com/siderolabs/extensions/releases/tag/v1.4.0)

## [Talos System Extensions 1.5.0-alpha.1](https://github.com/siderolabs/extensions/releases/tag/v1.5.0-alpha.1) (2023-06-22)

Welcome to the v1.5.0-alpha.1 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.5/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

* Linux firmware: 20230515
* DRBD: 9.2.4
* Intel ucode: 20230613


### Contributors

* Andrey Smirnov
* Roee Klinger
* Noel Georgi

### Changes
<details><summary>6 commits</summary>
<p>

* [`cfee4f6`](https://github.com/siderolabs/extensions/commit/cfee4f6d14c1130496bfdc1baa3c9b4d4958c9bf) chore: bump deps
* [`e814607`](https://github.com/siderolabs/extensions/commit/e8146076896e0b370ce1e1cb02d97d7dd559b0b9) docs: remove the belkin_sa from readme
* [`4cee34c`](https://github.com/siderolabs/extensions/commit/4cee34c5859e17264f899717bf843bbdccff4a4e) feat: add usb modem drivers
* [`f05c997`](https://github.com/siderolabs/extensions/commit/f05c9975c92a15c36f11dce87d05ffa0d7164e10) release(v1.5.0-alpha.0): prepare release
* [`0855dd7`](https://github.com/siderolabs/extensions/commit/0855dd71e7831c51ded46192845a85f4ba019c41) chore: bump dependencies
* [`c06874c`](https://github.com/siderolabs/extensions/commit/c06874c102fe9fc6ceb93a48be77434194f8940c) chore: add make targets to automate image signing
</p>
</details>

### Changes since v1.5.0-alpha.0
<details><summary>3 commits</summary>
<p>

* [`cfee4f6`](https://github.com/siderolabs/extensions/commit/cfee4f6d14c1130496bfdc1baa3c9b4d4958c9bf) chore: bump deps
* [`e814607`](https://github.com/siderolabs/extensions/commit/e8146076896e0b370ce1e1cb02d97d7dd559b0b9) docs: remove the belkin_sa from readme
* [`4cee34c`](https://github.com/siderolabs/extensions/commit/4cee34c5859e17264f899717bf843bbdccff4a4e) feat: add usb modem drivers
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.4.0](https://github.com/siderolabs/extensions/releases/tag/v1.4.0)

## [Talos System Extensions 1.5.0-alpha.0](https://github.com/siderolabs/extensions/releases/tag/v1.5.0-alpha.0) (2023-05-19)

Welcome to the v1.5.0-alpha.0 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.5/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

* Linux firmware: 20230515
* DRBD: 9.2.3
* Intel ucode: 20230512


### Contributors

* Andrey Smirnov

### Changes
<details><summary>2 commits</summary>
<p>

* [`0855dd7`](https://github.com/siderolabs/extensions/commit/0855dd71e7831c51ded46192845a85f4ba019c41) chore: bump dependencies
* [`c06874c`](https://github.com/siderolabs/extensions/commit/c06874c102fe9fc6ceb93a48be77434194f8940c) chore: add make targets to automate image signing
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.4.0](https://github.com/siderolabs/extensions/releases/tag/v1.4.0)

## [Talos System Extensions 1.4.0-alpha.4](https://github.com/siderolabs/extensions/releases/tag/v1.4.0-alpha.4) (2023-03-31)

Welcome to the v1.4.0-alpha.4 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.4/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

* Gvisor: 20231214.0
* Linux firmware: 20230310
* Intel ucode: 20230214
* nvidia-container-toolkit: v1.12.1
* NVIDIA driver: 530.41.03
* nvidia-fabricmanager: 525.85.12


### Contributors

* Noel Georgi
* Andrey Smirnov
* Brandon McNama
* Jori Huisman
* Spencer Smith
* Utku Ozdemir

### Changes
<details><summary>24 commits</summary>
<p>

* [`3874e3d`](https://github.com/siderolabs/extensions/commit/3874e3d2bf1e53b972306ddf1aa756a25624c90f) chore: bump deps
* [`e3e4012`](https://github.com/siderolabs/extensions/commit/e3e4012ea21957e323fc1e848211bedcbe3055a9) fix: nvidia modules autoload
* [`666e073`](https://github.com/siderolabs/extensions/commit/666e073929aaa8f1da756d081b9301c5f7fb1ba8) release(v1.4.0-alpha.3): prepare release
* [`130ebd5`](https://github.com/siderolabs/extensions/commit/130ebd5798af180908e501b4ead3494421a43026) chore: bump deps
* [`1ceb958`](https://github.com/siderolabs/extensions/commit/1ceb95857579157a13589f396bc4683f05d55065) docs: fix minor typo
* [`75cf535`](https://github.com/siderolabs/extensions/commit/75cf5350ffc8b08f1167e291b8d7e93295c2ff38) feat: update Go 1.20.2
* [`58cf294`](https://github.com/siderolabs/extensions/commit/58cf29467048e56fd71fc8fa6647263e3c75c0e6) chore: use azure blob storage for builds
* [`29859fa`](https://github.com/siderolabs/extensions/commit/29859fad8e81da83b13e951b0d1b67450ef26883) release(v1.4.0-alpha.2): prepare release
* [`be10780`](https://github.com/siderolabs/extensions/commit/be107808f4c7cff8ef4a986081433f3228a4d6d0) chore: re-enable gvisor cgroup support
* [`7cdf5e7`](https://github.com/siderolabs/extensions/commit/7cdf5e7df4519c6a2010082e5a2fd7bde5ee6b8d) chore: use standard `PKGS` variable
* [`1f10906`](https://github.com/siderolabs/extensions/commit/1f1090606f030b6615d78dfa6ed6e54a369486b9) fix: drone artifact path
* [`53db8a8`](https://github.com/siderolabs/extensions/commit/53db8a825156a903862bb0287bb3eb5b73a594cf) feat: add drone promote e2e stage
* [`85e727c`](https://github.com/siderolabs/extensions/commit/85e727c172e9b5303d231af2b24756eb73da7fcf) chore: make `PKGS_VERSION` a variable
* [`370a093`](https://github.com/siderolabs/extensions/commit/370a093e2f41477d11e2b7fe7219f17b6be5cb8d) fix: renovate regex
* [`8cb8014`](https://github.com/siderolabs/extensions/commit/8cb8014ce27bf3fb3b3cde89f419241d468d5396) chore: bump deps
* [`1d9465c`](https://github.com/siderolabs/extensions/commit/1d9465c5b8c5e3cb540c34938b0e1543cd9b5a34) feat: add i915 microcode
* [`b378a46`](https://github.com/siderolabs/extensions/commit/b378a465fe7d3a78c068b20f97a2f5e43e6227e2) feat: add mellanox ofed drivers extension
* [`2126f28`](https://github.com/siderolabs/extensions/commit/2126f28338b63442a8ced83d388cce7bdcbda3bb) release(v1.4.0-alpha.1): prepare release
* [`f5eefa7`](https://github.com/siderolabs/extensions/commit/f5eefa721ebf1d7d945f1bcd39a072e6ad56b32b) chore: bump dependencies
* [`8a55387`](https://github.com/siderolabs/extensions/commit/8a5538704273ce02ae4bb233d7db3d54feda17f3) chore: disable provenance in buildx
* [`bcbbf43`](https://github.com/siderolabs/extensions/commit/bcbbf4337b07fafce73c56bd98a2458252fcce45) chore: use default symlinks from base
* [`932a49e`](https://github.com/siderolabs/extensions/commit/932a49e12072ece4966ffff066f72d8c0f43b289) feat: update releases
* [`2261aa4`](https://github.com/siderolabs/extensions/commit/2261aa42065380d1a25000fa2d7d201fe035baa0) fix: iscsi-tools paths
* [`a72fd6c`](https://github.com/siderolabs/extensions/commit/a72fd6c7804dd3ff5e97bf78068ab02b2346efb5) fix: iscsi-tools extension
</p>
</details>

### Changes since v1.4.0-alpha.3
<details><summary>2 commits</summary>
<p>

* [`3874e3d`](https://github.com/siderolabs/extensions/commit/3874e3d2bf1e53b972306ddf1aa756a25624c90f) chore: bump deps
* [`e3e4012`](https://github.com/siderolabs/extensions/commit/e3e4012ea21957e323fc1e848211bedcbe3055a9) fix: nvidia modules autoload
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.3.6](https://github.com/siderolabs/extensions/releases/tag/v1.3.6)

## [Talos System Extensions 1.4.0-alpha.3](https://github.com/siderolabs/extensions/releases/tag/v1.4.0-alpha.3) (2023-03-23)

Welcome to the v1.4.0-alpha.3 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.4/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

* Gvisor: 20231214.0
* Linux firmware: 20230310
* Intel ucode: 20230214
* nvidia-container-toolkit: v1.12.1
* NVIDIA driver: 530.30.02
* nvidia-fabricmanager: 525.85.12


### Contributors

* Noel Georgi
* Andrey Smirnov
* Brandon McNama
* Jori Huisman
* Spencer Smith
* Utku Ozdemir

### Changes
<details><summary>21 commits</summary>
<p>

* [`130ebd5`](https://github.com/siderolabs/extensions/commit/130ebd5798af180908e501b4ead3494421a43026) chore: bump deps
* [`1ceb958`](https://github.com/siderolabs/extensions/commit/1ceb95857579157a13589f396bc4683f05d55065) docs: fix minor typo
* [`75cf535`](https://github.com/siderolabs/extensions/commit/75cf5350ffc8b08f1167e291b8d7e93295c2ff38) feat: update Go 1.20.2
* [`58cf294`](https://github.com/siderolabs/extensions/commit/58cf29467048e56fd71fc8fa6647263e3c75c0e6) chore: use azure blob storage for builds
* [`29859fa`](https://github.com/siderolabs/extensions/commit/29859fad8e81da83b13e951b0d1b67450ef26883) release(v1.4.0-alpha.2): prepare release
* [`be10780`](https://github.com/siderolabs/extensions/commit/be107808f4c7cff8ef4a986081433f3228a4d6d0) chore: re-enable gvisor cgroup support
* [`7cdf5e7`](https://github.com/siderolabs/extensions/commit/7cdf5e7df4519c6a2010082e5a2fd7bde5ee6b8d) chore: use standard `PKGS` variable
* [`1f10906`](https://github.com/siderolabs/extensions/commit/1f1090606f030b6615d78dfa6ed6e54a369486b9) fix: drone artifact path
* [`53db8a8`](https://github.com/siderolabs/extensions/commit/53db8a825156a903862bb0287bb3eb5b73a594cf) feat: add drone promote e2e stage
* [`85e727c`](https://github.com/siderolabs/extensions/commit/85e727c172e9b5303d231af2b24756eb73da7fcf) chore: make `PKGS_VERSION` a variable
* [`370a093`](https://github.com/siderolabs/extensions/commit/370a093e2f41477d11e2b7fe7219f17b6be5cb8d) fix: renovate regex
* [`8cb8014`](https://github.com/siderolabs/extensions/commit/8cb8014ce27bf3fb3b3cde89f419241d468d5396) chore: bump deps
* [`1d9465c`](https://github.com/siderolabs/extensions/commit/1d9465c5b8c5e3cb540c34938b0e1543cd9b5a34) feat: add i915 microcode
* [`b378a46`](https://github.com/siderolabs/extensions/commit/b378a465fe7d3a78c068b20f97a2f5e43e6227e2) feat: add mellanox ofed drivers extension
* [`2126f28`](https://github.com/siderolabs/extensions/commit/2126f28338b63442a8ced83d388cce7bdcbda3bb) release(v1.4.0-alpha.1): prepare release
* [`f5eefa7`](https://github.com/siderolabs/extensions/commit/f5eefa721ebf1d7d945f1bcd39a072e6ad56b32b) chore: bump dependencies
* [`8a55387`](https://github.com/siderolabs/extensions/commit/8a5538704273ce02ae4bb233d7db3d54feda17f3) chore: disable provenance in buildx
* [`bcbbf43`](https://github.com/siderolabs/extensions/commit/bcbbf4337b07fafce73c56bd98a2458252fcce45) chore: use default symlinks from base
* [`932a49e`](https://github.com/siderolabs/extensions/commit/932a49e12072ece4966ffff066f72d8c0f43b289) feat: update releases
* [`2261aa4`](https://github.com/siderolabs/extensions/commit/2261aa42065380d1a25000fa2d7d201fe035baa0) fix: iscsi-tools paths
* [`a72fd6c`](https://github.com/siderolabs/extensions/commit/a72fd6c7804dd3ff5e97bf78068ab02b2346efb5) fix: iscsi-tools extension
</p>
</details>

### Changes since v1.4.0-alpha.2
<details><summary>4 commits</summary>
<p>

* [`130ebd5`](https://github.com/siderolabs/extensions/commit/130ebd5798af180908e501b4ead3494421a43026) chore: bump deps
* [`1ceb958`](https://github.com/siderolabs/extensions/commit/1ceb95857579157a13589f396bc4683f05d55065) docs: fix minor typo
* [`75cf535`](https://github.com/siderolabs/extensions/commit/75cf5350ffc8b08f1167e291b8d7e93295c2ff38) feat: update Go 1.20.2
* [`58cf294`](https://github.com/siderolabs/extensions/commit/58cf29467048e56fd71fc8fa6647263e3c75c0e6) chore: use azure blob storage for builds
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.3.0](https://github.com/siderolabs/extensions/releases/tag/v1.3.0)

## [Talos System Extensions 1.4.0-alpha.2](https://github.com/siderolabs/extensions/releases/tag/v1.4.0-alpha.2) (2023-02-28)

Welcome to the v1.4.0-alpha.2 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.2/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

* Gvisor: 20231214.0
* Linux firmware: 20230210
* Intel ucode: 20230214
* nvidia-container-toolkit: v1.12.0
* nvidia driver: 525.89.02
* nvidia-fabricmanager: 525.85.12


### Contributors

* Noel Georgi
* Andrey Smirnov
* Brandon McNama
* Utku Ozdemir

### Changes
<details><summary>16 commits</summary>
<p>

* [`be10780`](https://github.com/siderolabs/extensions/commit/be107808f4c7cff8ef4a986081433f3228a4d6d0) chore: re-enable gvisor cgroup support
* [`7cdf5e7`](https://github.com/siderolabs/extensions/commit/7cdf5e7df4519c6a2010082e5a2fd7bde5ee6b8d) chore: use standard `PKGS` variable
* [`1f10906`](https://github.com/siderolabs/extensions/commit/1f1090606f030b6615d78dfa6ed6e54a369486b9) fix: drone artifact path
* [`53db8a8`](https://github.com/siderolabs/extensions/commit/53db8a825156a903862bb0287bb3eb5b73a594cf) feat: add drone promote e2e stage
* [`85e727c`](https://github.com/siderolabs/extensions/commit/85e727c172e9b5303d231af2b24756eb73da7fcf) chore: make `PKGS_VERSION` a variable
* [`370a093`](https://github.com/siderolabs/extensions/commit/370a093e2f41477d11e2b7fe7219f17b6be5cb8d) fix: renovate regex
* [`8cb8014`](https://github.com/siderolabs/extensions/commit/8cb8014ce27bf3fb3b3cde89f419241d468d5396) chore: bump deps
* [`1d9465c`](https://github.com/siderolabs/extensions/commit/1d9465c5b8c5e3cb540c34938b0e1543cd9b5a34) feat: add i915 microcode
* [`b378a46`](https://github.com/siderolabs/extensions/commit/b378a465fe7d3a78c068b20f97a2f5e43e6227e2) feat: add mellanox ofed drivers extension
* [`2126f28`](https://github.com/siderolabs/extensions/commit/2126f28338b63442a8ced83d388cce7bdcbda3bb) release(v1.4.0-alpha.1): prepare release
* [`f5eefa7`](https://github.com/siderolabs/extensions/commit/f5eefa721ebf1d7d945f1bcd39a072e6ad56b32b) chore: bump dependencies
* [`8a55387`](https://github.com/siderolabs/extensions/commit/8a5538704273ce02ae4bb233d7db3d54feda17f3) chore: disable provenance in buildx
* [`bcbbf43`](https://github.com/siderolabs/extensions/commit/bcbbf4337b07fafce73c56bd98a2458252fcce45) chore: use default symlinks from base
* [`932a49e`](https://github.com/siderolabs/extensions/commit/932a49e12072ece4966ffff066f72d8c0f43b289) feat: update releases
* [`2261aa4`](https://github.com/siderolabs/extensions/commit/2261aa42065380d1a25000fa2d7d201fe035baa0) fix: iscsi-tools paths
* [`a72fd6c`](https://github.com/siderolabs/extensions/commit/a72fd6c7804dd3ff5e97bf78068ab02b2346efb5) fix: iscsi-tools extension
</p>
</details>

### Changes since v1.4.0-alpha.1
<details><summary>9 commits</summary>
<p>

* [`be10780`](https://github.com/siderolabs/extensions/commit/be107808f4c7cff8ef4a986081433f3228a4d6d0) chore: re-enable gvisor cgroup support
* [`7cdf5e7`](https://github.com/siderolabs/extensions/commit/7cdf5e7df4519c6a2010082e5a2fd7bde5ee6b8d) chore: use standard `PKGS` variable
* [`1f10906`](https://github.com/siderolabs/extensions/commit/1f1090606f030b6615d78dfa6ed6e54a369486b9) fix: drone artifact path
* [`53db8a8`](https://github.com/siderolabs/extensions/commit/53db8a825156a903862bb0287bb3eb5b73a594cf) feat: add drone promote e2e stage
* [`85e727c`](https://github.com/siderolabs/extensions/commit/85e727c172e9b5303d231af2b24756eb73da7fcf) chore: make `PKGS_VERSION` a variable
* [`370a093`](https://github.com/siderolabs/extensions/commit/370a093e2f41477d11e2b7fe7219f17b6be5cb8d) fix: renovate regex
* [`8cb8014`](https://github.com/siderolabs/extensions/commit/8cb8014ce27bf3fb3b3cde89f419241d468d5396) chore: bump deps
* [`1d9465c`](https://github.com/siderolabs/extensions/commit/1d9465c5b8c5e3cb540c34938b0e1543cd9b5a34) feat: add i915 microcode
* [`b378a46`](https://github.com/siderolabs/extensions/commit/b378a465fe7d3a78c068b20f97a2f5e43e6227e2) feat: add mellanox ofed drivers extension
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.3.0](https://github.com/siderolabs/extensions/releases/tag/v1.3.0)

## [Talos System Extensions 1.4.0-alpha.1](https://github.com/siderolabs/extensions/releases/tag/v1.4.0-alpha.1) (2023-01-26)

Welcome to the v1.4.0-alpha.1 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.2/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Component Updates

* Gvisor: 20230109.0
* Linux firmware: 20221214


### Contributors

* Noel Georgi
* Andrey Smirnov
* Utku Ozdemir

### Changes
<details><summary>6 commits</summary>
<p>

* [`f5eefa7`](https://github.com/siderolabs/extensions/commit/f5eefa721ebf1d7d945f1bcd39a072e6ad56b32b) chore: bump dependencies
* [`8a55387`](https://github.com/siderolabs/extensions/commit/8a5538704273ce02ae4bb233d7db3d54feda17f3) chore: disable provenance in buildx
* [`bcbbf43`](https://github.com/siderolabs/extensions/commit/bcbbf4337b07fafce73c56bd98a2458252fcce45) chore: use default symlinks from base
* [`932a49e`](https://github.com/siderolabs/extensions/commit/932a49e12072ece4966ffff066f72d8c0f43b289) feat: update releases
* [`2261aa4`](https://github.com/siderolabs/extensions/commit/2261aa42065380d1a25000fa2d7d201fe035baa0) fix: iscsi-tools paths
* [`a72fd6c`](https://github.com/siderolabs/extensions/commit/a72fd6c7804dd3ff5e97bf78068ab02b2346efb5) fix: iscsi-tools extension
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.3.0](https://github.com/siderolabs/extensions/releases/tag/v1.3.0)

## [Talos System Extensions 1.3.0-alpha.1](https://github.com/siderolabs/extensions/releases/tag/v1.3.0-alpha.1) (2022-10-31)

Welcome to the v1.3.0-alpha.1 release of Talos System Extensions!  
*This is a pre-release of Talos System Extensions*

See [Talos Linux documentation](https://www.talos.dev/v1.2/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Linbit DRDB driver

Extensions now publish the [DRBD driver](https://linbit.com/drbd/)


### Coral.ai TPU gasket driver

Extensions now publish the gasket driver for [Coral.ai](https://coral.ai/) PCIe TPU modules.


### Component Updates

* Gvisor: 20220919.0
* Linux firmware: 20220913
* NVIDIA container-toolkit: v1.11.0
* NVIDIA libnvidia-container: v1.11.0
* nvidia-container-toolkit system extension: v1.11.0
* Open iSCSI: 2.1.7
* Open iSNS: 0.102
* iscsi-tools system extension: v0.1.2


### Contributors

* Andrey Smirnov
* DJAlPee
* Tim Jones

### Changes
<details><summary>3 commits</summary>
<p>

* [`0ea902e`](https://github.com/siderolabs/extensions/commit/0ea902e326091246e38b490660a15850cec7d933) chore: update dependencies
* [`a9f42bb`](https://github.com/siderolabs/extensions/commit/a9f42bb207df64e9ed598c5394c19ca9ff9b3e1a) feat: add 'drbd' extension
* [`eff6a5d`](https://github.com/siderolabs/extensions/commit/eff6a5d048cb50984492b620864c4e669bc4faa5) feat: update releases
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.3.0-alpha.0](https://github.com/siderolabs/extensions/releases/tag/v1.3.0-alpha.0)

## [Talos System Extensions 1.3.0-alpha.0](https://github.com/siderolabs/extensions/releases/tag/v1.3.0-alpha.0) (2022-09-29)

Welcome to the v1.3.0-alpha.0 release of Talos System Extensions!

See [Talos Linux documentation](https://www.talos.dev/v1.2/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Coral.ai TPU gasket driver

Extensions now publish the gasket driver for [Coral.ai](https://coral.ai/) PCIe TPU modules.


### Component Updates

* Gvisor: 20220919.0
* Linux firmware: 20220913
* NVIDIA container-toolkit: v1.11.0
* NVIDIA libnvidia-container: v1.11.0
* nvidia-container-toolkit system extension: v1.11.0
* Open iSCSI: 2.1.7
* Open iSNS: 0.102
* iscsi-tools system extension: v0.1.2


### Contributors

* Branden Cash
* Noel Georgi

### Changes
<details><summary>2 commits</summary>
<p>

* [`d428c1f`](https://github.com/siderolabs/extensions/commit/d428c1f81d3252793c1c3c5fa047bc92f68079f0) feat: add gasket driver
* [`b4edb73`](https://github.com/siderolabs/extensions/commit/b4edb73cd4dd1f2cc06f9357ae67305213ae2537) chore: bump deps
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.2.3](https://github.com/siderolabs/extensions/releases/tag/v1.2.3)

## [Talos System Extensions 1.2.3](https://github.com/siderolabs/extensions/releases/tag/v1.2.3) (2022-09-20)

Welcome to the v1.2.3 release of Talos System Extensions!

See [Talos Linux documentation](https://www.talos.dev/v1.2/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Contributors

* Noel Georgi

### Changes
<details><summary>1 commit</summary>
<p>

* [`0991e6c`](https://github.com/siderolabs/extensions/commit/0991e6c8a06f158ada10ae98150f15801ff755b3) fix: drone release pipeline
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.2.2](https://github.com/siderolabs/extensions/releases/tag/v1.2.2)

## [Talos System Extensions 1.2.2](https://github.com/siderolabs/extensions/releases/tag/v1.2.2) (2022-09-13)

Welcome to the v1.2.2 release of Talos System Extensions!

See [Talos Linux documentation](https://www.talos.dev/v1.2/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Power management

Support for Network UPS Tools client system extension to handle node graceful shutdown on power events from supported UPS's.


### Contributors

* Daniel Quinlan

### Changes
<details><summary>1 commit</summary>
<p>

* [`47bd65c`](https://github.com/siderolabs/extensions/commit/47bd65c61bb38b1512c6b90d4b704622fad4b588) feat: add nut-client
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.2.1](https://github.com/siderolabs/extensions/releases/tag/v1.2.1)

## [Talos System Extensions 1.2.1](https://github.com/siderolabs/extensions/releases/tag/v1.2.1) (2022-09-07)

Welcome to the 1.2.1 release of Talos System Extensions!

See [Talos Linux documentation](https://www.talos.dev/v1.2/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Updates

Update to support Talos v1.2.1


### Contributors

* Noel Georgi

### Changes
<details><summary>1 commit</summary>
<p>

* [`b5be6a9`](https://github.com/siderolabs/extensions/commit/b5be6a9ce178b6ef7d9f3653a9d9e2abfe5b29e5) chore: fix changelog
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.2.0](https://github.com/siderolabs/extensions/releases/tag/v1.2.0)

## [Talos System Extensions 1.2.0](https://github.com/siderolabs/extensions/releases/tag/v1.2.0) (2022-09-01)

Welcome to the 1.2.0 release of Talos System Extensions!

See [Talos Linux documentation](https://www.talos.dev/v1.0/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Talos Linux Compatibility

System extensions are compatible with Talos v1.0.x.


### Contributors

* Noel Georgi
* Andrey Smirnov
* Andrew Rynhard
* Philipp Sauter

### Changes
<details><summary>23 commits</summary>
<p>

* [`051dc04`](https://github.com/siderolabs/extensions/commit/051dc043ee2d91dc94a3ebf53ff36696a97bc98c) release(v1.2.0): prepare release
* [`12070a7`](https://github.com/siderolabs/extensions/commit/12070a7f018e56691d34171dcf2df87e01f75e93) release(v1.2.0-beta.2): prepare release
* [`186d372`](https://github.com/siderolabs/extensions/commit/186d37219835eeb35597700b89cebe488a54139a) chore: fix regex for `vars.yaml`
* [`eac3211`](https://github.com/siderolabs/extensions/commit/eac3211468a2f9cac7f3d967fb8507e39ba81e13) feat: enable renovate bot
* [`036b63f`](https://github.com/siderolabs/extensions/commit/036b63f4bb24aa767414e6d97c6a2ba72e65e8b1) chore: bump intel ucode to 20220809
* [`0a5d92b`](https://github.com/siderolabs/extensions/commit/0a5d92bb7f923849200525b95577295a8b362839) fix: nvidia pkg versioning
* [`e77f347`](https://github.com/siderolabs/extensions/commit/e77f3477ee5633f259a71504ee514ed240b472c8) feat: publish nvidia modules and toolkit
* [`adbfba9`](https://github.com/siderolabs/extensions/commit/adbfba979118e04b9eb70d315d18155fe1326569) feat: allow modules to be loaded via extension
* [`93a7a0d`](https://github.com/siderolabs/extensions/commit/93a7a0df54362a4279eb5cf9fc83c1f3023e9648) chore: bump nvidia drivers to 515.65.01
* [`fece6ed`](https://github.com/siderolabs/extensions/commit/fece6ed56fc8119dc672088de69533c1137900b3) chore: update extension spec
* [`6c412b0`](https://github.com/siderolabs/extensions/commit/6c412b03c4435014e3e85935e9ba3855ec7ddaed) fix: parsing pidfile with newlines
* [`14946ee`](https://github.com/siderolabs/extensions/commit/14946ee3afe3090bd8f0da80125f05f8d243eaf2) chore: update Go to 1.18.4
* [`b5de7b4`](https://github.com/siderolabs/extensions/commit/b5de7b49e8b39a9ade689b0ed89fda592f86ab2c) chore: bump nvidia drivers to 515.43.04
* [`82b41ad`](https://github.com/siderolabs/extensions/commit/82b41adcff44310f3832efd59ea57767750ece4a) chore: bump golang to 1.18.3
* [`925af3b`](https://github.com/siderolabs/extensions/commit/925af3b45c7cf2c6131dc8187075a5c37e33e8b3) chore: update pkgs to 1.1.0
* [`ef860ab`](https://github.com/siderolabs/extensions/commit/ef860abc71665385467e9c63f0076b2ec44ce9c0) chore: stable source date epoch
* [`e0b1465`](https://github.com/siderolabs/extensions/commit/e0b1465c5ce60aa6c761b2a75ea54a8b69f130f6) chore: add iscsi extra perms
* [`7cf2843`](https://github.com/siderolabs/extensions/commit/7cf2843cd73aa807d72151ec64bb0dc913492d63) chore: nvidia-persistenced as an extension service
* [`3ccc1b5`](https://github.com/siderolabs/extensions/commit/3ccc1b54a919ac32c26195df26afe6dc0372dbca) fix: copy the hello world extension spec to the correct place
* [`7c92e63`](https://github.com/siderolabs/extensions/commit/7c92e637ff6c6ab49ba851ba6c6859817107b737) feat: update Interl microcode to 20220510
* [`00a8b53`](https://github.com/siderolabs/extensions/commit/00a8b53b1fdad57a670896d71e35f0221ebd6e43) chore: use golang.org/x/sys over syscall
* [`dead35b`](https://github.com/siderolabs/extensions/commit/dead35b5b8714a46a1cc999472fc9db76c79d071) chore: move iscsi extension into storage category
* [`182c3d2`](https://github.com/siderolabs/extensions/commit/182c3d2cf7f5bd0c915e39b3e8f3c78024f06410) feat: add open-iscsi system extension
</p>
</details>

### Dependency Changes

This release has no dependency changes

Previous release can be found at [v1.0.0](https://github.com/siderolabs/extensions/releases/tag/v1.0.0)


## [Talos System Extensions 1.0.0](https://github.com/siderolabs/extensions/releases/tag/v1.0.0) (2022-04-25)

Welcome to the v1.0.0 release of Talos System Extensions!

See [Talos Linux documentation](https://www.talos.dev/v1.0/talos-guides/configuration/system-extensions/) for information on using system extensions.

Please try out the release binaries and report any issues at
https://github.com/siderolabs/extensions/issues.

### Talos Linux Compatibility

System extensions are compatible with Talos v1.0.x.


### Contributors

* Andrey Smirnov
* Noel Georgi
* Spencer Smith
* Andrew Rynhard
* Andrew Rynhard

### Changes
<details><summary>23 commits</summary>
<p>

* [`b09dcb8`](https://github.com/siderolabs/extensions/commit/b09dcb832355f0103fccff9c04a315dd77c86328) docs: provide a minimal extension catalog
* [`4b5bac7`](https://github.com/siderolabs/extensions/commit/4b5bac703665aaea9f5c7cdddb2b1e2e91e7e6c0) feat: update Intel microcode to 20220419
* [`cdc0dcf`](https://github.com/siderolabs/extensions/commit/cdc0dcf7fb6512a279e1e6080dff4f6796a8045b) chore: bump linux-firmware to 20220411
* [`ed63195`](https://github.com/siderolabs/extensions/commit/ed63195910d1fba1bc534d85693768e660c982e6) refactor: clean up extensions versioning
* [`5b1a5d7`](https://github.com/siderolabs/extensions/commit/5b1a5d75735d0b7e6bda07e306e2f6348e52fe37) refactor: use `base` image, bump bldr, update versions
* [`3182ab8`](https://github.com/siderolabs/extensions/commit/3182ab8dd72a99b69429fa69eb5f2e837cd38cfa) chore: bump nvidia drivers to 510.60.02
* [`215aa82`](https://github.com/siderolabs/extensions/commit/215aa82134f8dcd2ae542586585a80c20185b76d) feat: add nvidia-container-runtime
* [`495cabb`](https://github.com/siderolabs/extensions/commit/495cabbf75760a58295e11d24aa17684296ae451) feat: allow hardlinks in the rootfs
* [`c2ace06`](https://github.com/siderolabs/extensions/commit/c2ace0627bb0eaa84344172461020c1445ceacd4) feat: update spec to relax service restrictions
* [`80f8f04`](https://github.com/siderolabs/extensions/commit/80f8f041ab800e004930a64a0268fff7cf6742c6) chore: bump tools
* [`a05f558`](https://github.com/siderolabs/extensions/commit/a05f558f20bc42d38fe0b86c6e4ee6edce80d5a1) feat: add example extension hello world service
* [`0757dc6`](https://github.com/siderolabs/extensions/commit/0757dc672b9bbdf2c6b7507605a3e4f19a2948a6) chore: bump golang from tools to 1.17.7
* [`119fab1`](https://github.com/siderolabs/extensions/commit/119fab1ddd40da9770fed93f4ac1cd628c284b05) chore: provider better folder structure
* [`049b9f9`](https://github.com/siderolabs/extensions/commit/049b9f96cd260d5cd00956e0498a7b714ce42ee0) feat: update intel microcode to 20220207
* [`33f613e`](https://github.com/siderolabs/extensions/commit/33f613e69158155b3065bfc2ee94d1109277d188) feat: add broadcom netextreme 2 (bnx2/bnx2x) extension
* [`d4628b6`](https://github.com/siderolabs/extensions/commit/d4628b6e1d6a9ad3acbb28eebd0584eb74cc239e) feat: add amd-ucode extension
* [`54b831d`](https://github.com/siderolabs/extensions/commit/54b831de7ee9f75ac53962fce95514190dddd6ad) chore: fix version requirement for intel-ucode
* [`933cdb8`](https://github.com/siderolabs/extensions/commit/933cdb8c0a7e0766c8bae9f7cad7a4d89cf163a3) docs: update extension spec
* [`33082a2`](https://github.com/siderolabs/extensions/commit/33082a29bac46ef43d5b280363f02cc2fb9c775a) feat: update gvisor extension after testing
* [`c927b54`](https://github.com/siderolabs/extensions/commit/c927b544aaad0e16c7adad0f44417109cc1326f6) feat: add extension for intel-ucode
* [`97eb468`](https://github.com/siderolabs/extensions/commit/97eb4683a69e22acfaa3a0284fe0c4b11932a4ce) feat: add README
* [`81b2fd3`](https://github.com/siderolabs/extensions/commit/81b2fd3cc324ee66d9c7666fa473c60ce3642614) feat: add gvisor
* [`a46b3f2`](https://github.com/siderolabs/extensions/commit/a46b3f24d158614d582da5e6e7e34b596d10cb8e) Initial commit
</p>
</details>

### Dependency Changes

This release has no dependency changes

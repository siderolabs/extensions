# Talos Linux System Extensions

This repo serves as a central place for publishing extensions to Talos Linux.
Extensions enable additional functionality beyond the default Talos Linux capabilities.
Things like gVisor, GPU support, etc. are good candidates for extensions.

## Using Extensions

Extensions in this repo are published as container images.
These images can be added to Talos Linux [boot asset](https://docs.siderolabs.com/talos/latest/platform-specific-installations/boot-assets) to produce a final boot asset containing a base Talos `initramfs` and
a set of [system extensions](https://docs.siderolabs.com/talos/latest/build-and-extend-talos/custom-images-and-development/system-extensions) appended to it.

The extension image is composed of a `manifest.yaml` file that provides information and compatibility information, as well as a `rootfs` that contains things like compiled binaries that are bind-mounted into the system.

## Installing Extensions

In order to find a container reference for a system extension compatible with your Talos Linux version, you can use the following command:

```bash
crane export ghcr.io/siderolabs/extensions:v<talos-version> | tar x -O image-digests | grep <extension-name>
```

For example, to find a compatible version of the `gasket-driver` extension for Talos v1.5.3, you can run:

```bash
$ crane export ghcr.io/siderolabs/extensions:v1.5.3 | tar x -O image-digests | grep gasket-driver
ghcr.io/siderolabs/gasket-driver:97aeba58-v1.5.3@sha256:c786edb356edae3b451cb82d5322f94e54ea0710195181b93ae37ccc8e7ba908
```

Please always use the pinned digest when referencing an extension image.

All extensions are signed with Google Accounts OIDC issuer matching `@siderolabs.com` domain, so the image signatures can be verified, for example:

```bash
cosign verify --certificate-identity-regexp '@siderolabs\.com$' --certificate-oidc-issuer https://accounts.google.com ghcr.io/siderolabs/extensions:v1.5.3
cosign verify --certificate-identity-regexp '@siderolabs\.com$' --certificate-oidc-issuer https://accounts.google.com ghcr.io/siderolabs/gasket-driver:97aeba58-v1.5.3@sha256:c786edb356edae3b451cb82d5322f94e54ea0710195181b93ae37ccc8e7ba908
```

## Extension Catalog

### Official Extension Tiers

Talos Linux provides several official system extensions, which are split into the following
tiers based on support level:

| Tier | :green_square: core | :yellow_square: extra | :white_large_square: contrib |
| --- | --- | --- | --- |
| Description | Extensions fully supported by Sidero Labs | Some level of support, might vary per extension | Supported by the community |
| Supported by Sidero Labs | 🟢 | ✔️ (best effort) | ❌ |
| Support Channel | GitHub [Issues](https://github.com/siderolabs/extensions/issues), [Discussions](https://github.com/siderolabs/extensions/discussions), [Sidero Labs commercial support](https://www.siderolabs.com/support/) | GitHub [Issues](https://github.com/siderolabs/extensions/issues) and [Discussions](https://github.com/siderolabs/extensions/discussions) | GitHub [Discussions in “contrib” section](https://github.com/siderolabs/extensions/discussions/categories/contrib) |
| Updates managed by Sidero Labs | 🟢 | 🟢 | ✔️ (best effort) |
| Documentation | 🟢 | ✔️ (best effort) | ❌ |
| Automated tests | 🟢 (or no automated tests required, e.g. firmware) | ✔️ (best effort) | ❌ |
| SBOMs | 🟢 (or not required, e.g. firmware) | ✔️ (best effort) | ❌ (community might provide some, but not required) |
| CVE Scan | 🟢 | ✔️ (scan is done, but CVEs don’t block the release) | ❌ |
| Compatibility/Build issues | 🟢 | ✔️ (best effort) | ❌ (extension will be disabled if it fails to build) |

<!-- ### BEGIN GENERATED CONTENT -->
### Container Runtimes

| Name | Tier | Image | Version | Description |
| ---- | ---- | ----- | ------- | ----------- |
| [acr-credential-provider](container-runtime/acr-credential-provider) | :yellow_square: extra | [ghcr.io/siderolabs/acr-credential-provider](https://github.com/siderolabs/extensions/pkgs/container/acr-credential-provider) | `v1.37.6` |  This system extension provides a binary which implements Kubelet's CredentialProvider API to authenticate against Azure Container Registry and pull images. |
| [crun](container-runtime/crun) | :yellow_square: extra | [ghcr.io/siderolabs/crun](https://github.com/siderolabs/extensions/pkgs/container/crun) | `1.31` |  This system extension provides crun using containerd's runtime handler. |
| [ecr-credential-provider](container-runtime/ecr-credential-provider) | :yellow_square: extra | [ghcr.io/siderolabs/ecr-credential-provider](https://github.com/siderolabs/extensions/pkgs/container/ecr-credential-provider) | `v1.37.1` |  This system extension provides a binary which implements Kubelet's CredentialProvider API to authenticate against AWS' Elastic Container Registry and pull images. |
| [gvisor](container-runtime/gvisor) | :green_square: core | [ghcr.io/siderolabs/gvisor](https://github.com/siderolabs/extensions/pkgs/container/gvisor) | `20261207.1` |  This system extension provides gVisor using containerd's runtime handler. |
| [gvisor-debug](container-runtime/gvisor-debug) | :yellow_square: extra | [ghcr.io/siderolabs/gvisor-debug](https://github.com/siderolabs/extensions/pkgs/container/gvisor-debug) | `v1.0.0` |  This system extension enables gVisor debug logging. |
| [harbor-credential-provider](container-runtime/harbor-credential-provider) | :yellow_square: extra | [ghcr.io/siderolabs/harbor-credential-provider](https://github.com/siderolabs/extensions/pkgs/container/harbor-credential-provider) | `v0.3.0` |  This system extension provides a binary which implements Kubelet's CredentialProvider API to authenticate against Harbor / 8gears Container Registry via Workload Identity Federation using short-lived Service Account tokens instead of static pull secrets. |
| [kata-containers](container-runtime/kata-containers) | :yellow_square: extra | [ghcr.io/siderolabs/kata-containers](https://github.com/siderolabs/extensions/pkgs/container/kata-containers) | `4.4.0` |  This system extension provides kata-container using containerd's runtime handler. |
| [kata-containers-nvidia-gpu-snp](container-runtime/kata-containers-nvidia-gpu-snp) | :yellow_square: extra | [ghcr.io/siderolabs/kata-containers-nvidia-gpu-snp](https://github.com/siderolabs/extensions/pkgs/container/kata-containers-nvidia-gpu-snp) | `4.4.0` |  This system extension provides the kata-qemu-nvidia-gpu-snp containerd runtime handler: Kata Containers AMD SEV-SNP confidential VMs with NVIDIA GPU VFIO passthrough (the GPU driver runs inside the encrypted guest, never on the host). Requires the kata-containers and kata-containers-snp extensions from the same release on the same node. |
| [kata-containers-snp](container-runtime/kata-containers-snp) | :yellow_square: extra | [ghcr.io/siderolabs/kata-containers-snp](https://github.com/siderolabs/extensions/pkgs/container/kata-containers-snp) | `4.4.0` |  This system extension provides AMD SEV-SNP confidential VMs for Kata Containers (Confidential Containers), using containerd's runtime handlers kata-qemu-snp and kata-qemu-coco-dev. Requires the kata-containers extension. |
| [kubelet-credential-provider-vault](container-runtime/kubelet-credential-provider-vault) | :white_large_square: contrib | [ghcr.io/siderolabs/kubelet-credential-provider-vault](https://github.com/siderolabs/extensions/pkgs/container/kubelet-credential-provider-vault) | `v0.0.3` |  This system extension provides a binary which implements Kubelet's CredentialProvider API to read image registry credentials from HashiCorp Vault or OpenBao, authenticating with the pod's Service Account token through Vault's Kubernetes auth method. |
| [soci-snapshotter](container-runtime/soci-snapshotter) | :yellow_square: extra | [ghcr.io/siderolabs/soci-snapshotter](https://github.com/siderolabs/extensions/pkgs/container/soci-snapshotter) | `v0.16.1` |  This system extension provides AWS SOCI Snapshotter using containerd's runtime handler. |
| [spin](container-runtime/spin) | :yellow_square: extra | [ghcr.io/siderolabs/spin](https://github.com/siderolabs/extensions/pkgs/container/spin) | `v0.28.0` |  This system extension provides support for spin runtime (WebAssembly) containers. |
| [stargz-snapshotter](container-runtime/stargz-snapshotter) | :green_square: core | [ghcr.io/siderolabs/stargz-snapshotter](https://github.com/siderolabs/extensions/pkgs/container/stargz-snapshotter) | `v0.19.1` |  This system extension provides Stargz Snapshotter using containerd's runtime handler. |
| [wasmedge](container-runtime/wasmedge) | :yellow_square: extra | [ghcr.io/siderolabs/wasmedge](https://github.com/siderolabs/extensions/pkgs/container/wasmedge) | `v0.6.1` |  This system extension provides support for WasmEdge runtime (WebAssembly) containers. |
| [youki](container-runtime/youki) | :white_large_square: contrib | [ghcr.io/siderolabs/youki](https://github.com/siderolabs/extensions/pkgs/container/youki) | `0.8.0` |  This system extension provides youki using containerd's runtime handler. |

### Hypervisors

| Name | Tier | Image | Version | Description |
| ---- | ---- | ----- | ------- | ----------- |
| [libvirtd](hypervisors/libvirtd) | :green_square: core | [ghcr.io/siderolabs/libvirtd](https://github.com/siderolabs/extensions/pkgs/container/libvirtd) | `12.10.0` |  This system extension provides the libvirt virtualization daemon. |

### Firmware

| Name | Tier | Image | Version | Description |
| ---- | ---- | ----- | ------- | ----------- |
| [amd-ucode](firmware/amd-ucode) | :green_square: core | [ghcr.io/siderolabs/amd-ucode](https://github.com/siderolabs/extensions/pkgs/container/amd-ucode) | `20261124` |  This system extension provides AMD microcode binaries. |
| [bnx2-bnx2x](firmware/bnx2-bnx2x) | :green_square: core | [ghcr.io/siderolabs/bnx2-bnx2x](https://github.com/siderolabs/extensions/pkgs/container/bnx2-bnx2x) | `20261124` | This system extension provides bnx2 and bnx2x binaries. |
| [chelsio-firmware](firmware/chelsio) | :white_large_square: contrib | [ghcr.io/siderolabs/chelsio-firmware](https://github.com/siderolabs/extensions/pkgs/container/chelsio-firmware) | `20261124` |  This system extension provides Chelsio NIC firmware binaries. |
| [intel-ice-firmware](firmware/intel-ice-firmware) | :green_square: core | [ghcr.io/siderolabs/intel-ice-firmware](https://github.com/siderolabs/extensions/pkgs/container/intel-ice-firmware) | `20261124` |  This system extension provides Intel Ice firmware binaries. |
| [intel-ucode](firmware/intel-ucode) | :green_square: core | [ghcr.io/siderolabs/intel-ucode](https://github.com/siderolabs/extensions/pkgs/container/intel-ucode) | `20261110` |  This system extension provides Intel microcode binaries. |
| [qlogic-firmware](firmware/qlogic-firmware) | :green_square: core | [ghcr.io/siderolabs/qlogic-firmware](https://github.com/siderolabs/extensions/pkgs/container/qlogic-firmware) | `20261124` |  This system extension provides firmware for QLogic devices. |
| [realtek-firmware](firmware/realtek-firmware) | :green_square: core | [ghcr.io/siderolabs/realtek-firmware](https://github.com/siderolabs/extensions/pkgs/container/realtek-firmware) | `20261124` |  This system extension provides realtek firmware binaries. |
| [revpi-firmware](firmware/revpi-firmware) | :white_large_square: contrib | [ghcr.io/siderolabs/revpi-firmware](https://github.com/siderolabs/extensions/pkgs/container/revpi-firmware) | `v1.0.0` |  This system extension provides tools e.g. udev rules for the RevolutionPi platform. |

### Direct Rendering Manager (DRM)

| Name | Tier | Image | Version | Description |
| ---- | ---- | ----- | ------- | ----------- |
| [amd-npu](drm/amd-npu) | :white_large_square: contrib | [ghcr.io/siderolabs/amd-npu](https://github.com/siderolabs/extensions/pkgs/container/amd-npu) | `20261124-VERSION` |  This system extension provides AMD NPU (XDNA) firmware binaries and kernel modules. |
| [amdgpu](drm/amdgpu) | :green_square: core | [ghcr.io/siderolabs/amdgpu](https://github.com/siderolabs/extensions/pkgs/container/amdgpu) | `20261124-VERSION` |  This system extension provides AMDGPU firmware binaries and kernel modules. |
| [i915](drm/i915) | :green_square: core | [ghcr.io/siderolabs/i915](https://github.com/siderolabs/extensions/pkgs/container/i915) | `20261124-VERSION` |  This system extension provides Intel GPU microcode binaries and kernel modules. |
| [intel-npu](drm/intel-npu) | :white_large_square: contrib | [ghcr.io/siderolabs/intel-npu](https://github.com/siderolabs/extensions/pkgs/container/intel-npu) | `20261124-VERSION` |  This system extension provides Intel NPU firmware binaries and kernel modules. |
| [panfrost](drm/panfrost) | :white_large_square: contrib | [ghcr.io/siderolabs/panfrost](https://github.com/siderolabs/extensions/pkgs/container/panfrost) | `20261124-VERSION` |  This system extension provides ARM Mali Midgard, Bifrost, and Valhall firmware binaries and kernel modules. |
| [qaic](drm/qaic) | :white_large_square: contrib | [ghcr.io/siderolabs/qaic](https://github.com/siderolabs/extensions/pkgs/container/qaic) | `20261124-VERSION` |  This system extension provides Qualcomm Cloud AI accelerator firmware binaries and kernel modules. |
| [rockchip-rknn](drm/rockship-rknn) | :white_large_square: contrib | [ghcr.io/siderolabs/rockchip-rknn](https://github.com/siderolabs/extensions/pkgs/container/rockchip-rknn) | `VERSION` |  This system extension provides kernel modules for the RKNN NPU found in Rockchip SBCs like the RK3588. |
| [vc4](drm/vc4) | :yellow_square: extra | [ghcr.io/siderolabs/vc4](https://github.com/siderolabs/extensions/pkgs/container/vc4) | `VERSION` |  This system extension provides kernel modules for Broadcom VideoCore GPU. |
| [xe](drm/xe) | :green_square: core | [ghcr.io/siderolabs/xe](https://github.com/siderolabs/extensions/pkgs/container/xe) | `20261124-VERSION` |  This system extension provides Intel GPU microcode binaries and kernel modules. |

### Drivers

| Name | Tier | Image | Version | Description |
| ---- | ---- | ----- | ------- | ----------- |
| [amazon-ena](drivers/amazon-ena) | :green_square: core | [ghcr.io/siderolabs/amazon-ena](https://github.com/siderolabs/extensions/pkgs/container/amazon-ena) | `2.19.0-VERSION` |  This system extension provides Amazon ENA kernel modules built against a specific Talos version. ENA is a networking interface designed to make good use of modern CPU features and system architectures. |
| [aws-neuron](drivers/aws-neuron) | :yellow_square: extra | [ghcr.io/siderolabs/aws-neuron](https://github.com/siderolabs/extensions/pkgs/container/aws-neuron) | `2.32.27-VERSION` |  AWS Neuron driver (neuron) kernel module built against a specific Talos version. Required for AWS Inferentia and Trainium accelerators (Inf2, Trn1, Trn2, Trn3 instances). |
| [chelsio-drivers](drivers/chelsio) | :yellow_square: extra | [ghcr.io/siderolabs/chelsio-drivers](https://github.com/siderolabs/extensions/pkgs/container/chelsio-drivers) | `VERSION` |  This system extension provides Chelsio network drivers. |
| [gasket-driver](drivers/gasket) | :yellow_square: extra | [ghcr.io/siderolabs/gasket-driver](https://github.com/siderolabs/extensions/pkgs/container/gasket-driver) | `5815ee3-VERSION` |  This system extension provides google gasket driver kernel modules built against a specific Talos version. This driver is required for PCIe and M.2 Google Coral accelerators. There are 2 kernel modules ("gasket" and "apex") required to enable this driver. |
| [gpio-pinctrl](drivers/gpio-pinctrl) | :yellow_square: extra | [ghcr.io/siderolabs/gpio-pinctrl](https://github.com/siderolabs/extensions/pkgs/container/gpio-pinctrl) | `VERSION` |  Intel Apollo Lake GPIO/Pinctrl drivers. Provides pinctrl-intel and pinctrl-broxton kernel modules for GPIO access on Intel Apollo Lake platforms (INT3452 ACPI device). |
| [hailort](drivers/hailort) | :yellow_square: extra | [ghcr.io/siderolabs/hailort](https://github.com/siderolabs/extensions/pkgs/container/hailort) | `4.24.0` |  Driver (hailo_pci) for the Hailo-8 family of AI accelerators (Hailo-8, Hailo-8L, Hailo-8R) over PCIe and M.2. Based on hailort-drivers v4.x. |
| [hailort-v5](drivers/hailort/v5) | :yellow_square: extra | [ghcr.io/siderolabs/hailort-v5](https://github.com/siderolabs/extensions/pkgs/container/hailort-v5) | `5.5.0` |  Driver (hailo1x_pci) for the Hailo-10 and Hailo-15 family of AI accelerators (Hailo-10H, Hailo-15H, Hailo-15L) over PCIe and M.2. Based on hailort-drivers v5.x. Ships Hailo-10H firmware; Hailo-15 firmware must be side-loaded. |
| [intel-hd-audio](drivers/intel-hd-audio) | :white_large_square: contrib | [ghcr.io/siderolabs/intel-hd-audio](https://github.com/siderolabs/extensions/pkgs/container/intel-hd-audio) | `VERSION` |  This system extension provides ALSA Audio kernel modules enabling onboard intel hd audio. Only x86_64/amd64 architecture is supported, because the chipset is specific to Intel platforms. |
| [joydev](drivers/joydev) | :yellow_square: extra | [ghcr.io/siderolabs/joydev](https://github.com/siderolabs/extensions/pkgs/container/joydev) | `VERSION` |  This system extension provides the joydev kernel module built against a specific Talos version. This kernel module provides the Linux joystick interface (/dev/input/js*) for the Gamepad API. It is required for game streaming software like Sunshine to expose gamepad input to applications that use the legacy joystick API or the browser Gamepad API via evdev-to-joydev translation. |
| [mei](drivers/mei) | :green_square: core | [ghcr.io/siderolabs/mei](https://github.com/siderolabs/extensions/pkgs/container/mei) | `VERSION` |  This system extension provides Intel Management Engine drivers kernel modules built against a specific Talos version. This driver enables the Intel Management Engine, a prerequisite for Intel Arc discrete GPUs. |
| [mellanox-mstflint](drivers/mellanox-mstflint) | :white_large_square: contrib | [ghcr.io/siderolabs/mellanox-mstflint](https://github.com/siderolabs/extensions/pkgs/container/mellanox-mstflint) | `4.34.1-4-VERSION` |  This system extension provides mstflint. |
| [nvidia-tegra-nvgpu](drivers/nvidia-tegra-nvgpu) | :yellow_square: extra | [ghcr.io/siderolabs/nvidia-tegra-nvgpu](https://github.com/siderolabs/extensions/pkgs/container/nvidia-tegra-nvgpu) | `39.2.2-VERSION` |  This system extension provides the NVIDIA Jetson Orin (Tegra234, GA10B) GPU kernel modules and firmware. |
| [tenstorrent](drivers/tenstorrent) | :yellow_square: extra | [ghcr.io/siderolabs/tenstorrent](https://github.com/siderolabs/extensions/pkgs/container/tenstorrent) | `2.13.0` |  Driver for Tenstorrent AI processing hardware |
| [thunderbolt](drivers/thunderbolt) | :yellow_square: extra | [ghcr.io/siderolabs/thunderbolt](https://github.com/siderolabs/extensions/pkgs/container/thunderbolt) | `VERSION` |  This system extension provides Thunderbolt/USB4 drivers kernel modules built against a specific Talos version. It enables support for Thunderbolt/USB4 devices, including those used for networking. WARNING: This extension automatically authorizes all Thunderbolt devices during system boot, which poses potential security risks. Use at your own discretion. |
| [uhid](drivers/uhid) | :yellow_square: extra | [ghcr.io/siderolabs/uhid](https://github.com/siderolabs/extensions/pkgs/container/uhid) | `VERSION` |  This system extension provides the uhid kernel module built against a specific Talos version. This kernel module provides user-space HID device support. Applications can create virtual HID devices (such as gamepads and controllers) via /dev/uhid, which is required for game streaming software like Sunshine to emulate gamepad input from Moonlight clients. |
| [uinput](drivers/uinput) | :yellow_square: extra | [ghcr.io/siderolabs/uinput](https://github.com/siderolabs/extensions/pkgs/container/uinput) | `VERSION` |  This system extension provides the uinput kernel module built against a specific Talos version. This kernel module makes it possible to emulate input devices from userspace. By writing to /dev/uinput (or /dev/input/uinput) device, a process can create a virtual input device with specific capabilities. Once this virtual device is created, the process can send events through it, that will be delivered to userspace and in-kernel consumers. |
| [usb-audio-drivers](drivers/usb-audio-drivers) | :white_large_square: contrib | [ghcr.io/siderolabs/usb-audio-drivers](https://github.com/siderolabs/extensions/pkgs/container/usb-audio-drivers) | `VERSION` |  This system extension provides ALSA USB Audio kernel modules built against a specific Talos version. This enables USB audio interfaces (class-compliant sound cards, headsets, DACs) on Talos Linux. |
| [usb-modem-drivers](drivers/usb-modem) | :yellow_square: extra | [ghcr.io/siderolabs/usb-modem-drivers](https://github.com/siderolabs/extensions/pkgs/container/usb-modem-drivers) | `VERSION` |  This system extension provides USB modem drivers kernel modules built against a specific Talos version. This driver is required for USB modems to function. This extension includes all the drivers needed to operate any USB modem under Linux, but your device might not require all of them. Read your device's docs to learn which drivers you need, or just enable them all as a starting point. |
| [v4l-uvc-drivers](drivers/v4l-uvc) | :yellow_square: extra | [ghcr.io/siderolabs/v4l-uvc-drivers](https://github.com/siderolabs/extensions/pkgs/container/v4l-uvc-drivers) | `VERSION` |  This system extension provides the Video4Linux kernel modules required for USB Video Class devices built against a specific Talos version. This driver enables Video4Linux devices such as webcams. |
| [xdma-driver](drivers/xdma-driver) | :yellow_square: extra | [ghcr.io/siderolabs/xdma-driver](https://github.com/siderolabs/extensions/pkgs/container/xdma-driver) | `a918c51-VERSION` |  Xilinx DMA Driver |

### Digital Video Broadcasting (DVB)

| Name | Tier | Image | Version | Description |
| ---- | ---- | ----- | ------- | ----------- |
| [dvb-cx23885](dvb/cx23885) | :white_large_square: contrib | [ghcr.io/siderolabs/dvb-cx23885](https://github.com/siderolabs/extensions/pkgs/container/dvb-cx23885) | `VERSION` |  This system extension provides the dvb kernel modules required for Hauppage WinTV-quadHD PCIe tuner built against a specific Talos version. Includes the firmware required. |
| [dvb-m88ds3103](dvb/dvb-m88ds3103) | :white_large_square: contrib | [ghcr.io/siderolabs/dvb-m88ds3103](https://github.com/siderolabs/extensions/pkgs/container/dvb-m88ds3103) | `VERSION` |  This system extension provides the dvb-demod-m88ds3103.fw firmware for DVB-S/S2 PCIe cards like DVBSky S952. It is intended to be used as a dependency on existing DVB driver extension dvb-cx23885 that provides the necessary kernel modules. |
| [dvb-pt3](dvb/pt3) | :white_large_square: contrib | [ghcr.io/siderolabs/dvb-pt3](https://github.com/siderolabs/extensions/pkgs/container/dvb-pt3) | `VERSION` |  This system extension provides the dvb kernel modules required for the Earthsoft PT3 ISDB-T/S PCIe tuner built against a specific Talos version. No firmware is required by this card. |
| [dvb-usb-dvbsky](dvb/dvb-usb-dvbsky) | :white_large_square: contrib | [ghcr.io/siderolabs/dvb-usb-dvbsky](https://github.com/siderolabs/extensions/pkgs/container/dvb-usb-dvbsky) | `VERSION` |  This system extension provides the dvb kernel modules required for DVBSky USB DVB devices built against a specific Talos version. Includes the firmware required. |

### Miscellaneous

| Name | Tier | Image | Version | Description |
| ---- | ---- | ----- | ------- | ----------- |
| [binfmt-misc](misc/binfmt-misc) | :yellow_square: extra | [ghcr.io/siderolabs/binfmt-misc](https://github.com/siderolabs/extensions/pkgs/container/binfmt-misc) | `VERSION` |  This system extension provides kernel module driver for binfmt-misc built against a specific Talos version. |
| [glibc](misc/glibc) | :green_square: core | [ghcr.io/siderolabs/glibc](https://github.com/siderolabs/extensions/pkgs/container/glibc) | `2.44` | This system extension provides glibc. |

### Network

| Name | Tier | Image | Version | Description |
| ---- | ---- | ----- | ------- | ----------- |
| [bird2](network/bird2) | :white_large_square: contrib | [ghcr.io/siderolabs/bird2](https://github.com/siderolabs/extensions/pkgs/container/bird2) | `2.18` |  bird2 routing daemon for Talos. bird2cl can be used to interface with the daemon (lightweight CLI only!). More info: https://bird.network.cz/ |
| [cloudflared](network/cloudflared) | :white_large_square: contrib | [ghcr.io/siderolabs/cloudflared](https://github.com/siderolabs/extensions/pkgs/container/cloudflared) | `2026.12.0` |  Cloudflare Tunnel securely connects resources to Cloudflare without a public IP. A lightweight daemon (cloudflared) creates outbound-only connections to Cloudflare, allowing safe access to services like HTTP, SSH, remote desktops, and other protocols. More info: https://github.com/cloudflare/cloudflared/ |
| [lldpd](network/lldpd) | :yellow_square: extra | [ghcr.io/siderolabs/lldpd](https://github.com/siderolabs/extensions/pkgs/container/lldpd) | `1.0.23` |  LLDP adds a LLDP discovery service to Talos. LLDP cli can be used to interface with the daemon. |
| [nebula](network/nebula) | :white_large_square: contrib | [ghcr.io/siderolabs/nebula](https://github.com/siderolabs/extensions/pkgs/container/nebula) | `1.12.0` |  A scalable overlay networking tool with a focus on performance, simplicity and security |
| [netbird](network/netbird) | :white_large_square: contrib | [ghcr.io/siderolabs/netbird](https://github.com/siderolabs/extensions/pkgs/container/netbird) | `0.85.0` |  NetBird combines a WireGuard®-based overlay network with Zero Trust Network Access, providing a unified open source platform for reliable and secure connectivity. |
| [newt](network/newt) | :white_large_square: contrib | [ghcr.io/siderolabs/newt](https://github.com/siderolabs/extensions/pkgs/container/newt) | `1.22.1` |  Newt is a fully user space WireGuard tunnel client and TCP/UDP proxy, designed to securely expose private resources controlled by Pangolin. By using Newt, you don't need to manage complex WireGuard tunnels and NATing. More info: https://github.com/fosrl/newt |
| [tailscale](network/tailscale) | :yellow_square: extra | [ghcr.io/siderolabs/tailscale](https://github.com/siderolabs/extensions/pkgs/container/tailscale) | `1.106.4` |  Tailscale connects your team's devices and development environments for easy access to remote resources. |
| [zerotier](network/zerotier) | :white_large_square: contrib | [ghcr.io/siderolabs/zerotier](https://github.com/siderolabs/extensions/pkgs/container/zerotier) | `1.16.2` |  Connect your Talos cluster into a zerotier network |

### Storage

| Name | Tier | Image | Version | Description |
| ---- | ---- | ----- | ------- | ----------- |
| [btrfs](storage/btrfs) | :yellow_square: extra | [ghcr.io/siderolabs/btrfs](https://github.com/siderolabs/extensions/pkgs/container/btrfs) | `VERSION` |  This system extension provides kernel module driver and userspace tools for BTRFS built against a specific Talos version. |
| [cachefilesd](storage/cachefilesd) | :white_large_square: contrib | [ghcr.io/siderolabs/cachefilesd](https://github.com/siderolabs/extensions/pkgs/container/cachefilesd) | `0.10.10-VERSION` |  This system extension provides cachefilesd (FS-Cache caching backend daemon) and the cachefiles kernel module built against a specific Talos version. |
| [drbd](storage/drbd) | :yellow_square: extra | [ghcr.io/siderolabs/drbd](https://github.com/siderolabs/extensions/pkgs/container/drbd) | `9.3.5-VERSION` |  This system extension provides kernel module driver for DRBD built against a specific Talos version. |
| [erofs](storage/erofs) | :yellow_square: extra | [ghcr.io/siderolabs/erofs](https://github.com/siderolabs/extensions/pkgs/container/erofs) | `VERSION` |  This system extension provides kernel module driver for EROFS built against a specific Talos version. |
| [fuse3](storage/fuse3) | :green_square: core | [ghcr.io/siderolabs/fuse3](https://github.com/siderolabs/extensions/pkgs/container/fuse3) | `3.18.3` |  This system extension provides fuse3 functionality. |
| [iscsi-tools](storage/iscsi-tools) | :green_square: core | [ghcr.io/siderolabs/iscsi-tools](https://github.com/siderolabs/extensions/pkgs/container/iscsi-tools) | `v0.2.0` |  This system extension provides iscsi-tools. |
| [mdadm](storage/mdadm) | :warning: deprecated | [ghcr.io/siderolabs/mdadm](https://github.com/siderolabs/extensions/pkgs/container/mdadm) | `v4.6` |  This system extension is no-op, for backward compatibility. |
| [multipath-tools](storage/multipath-tools) | :green_square: core | [ghcr.io/siderolabs/multipath-tools](https://github.com/siderolabs/extensions/pkgs/container/multipath-tools) | `v0.1.0` |  This system extension provides multipath-tools. |
| [nfs-server](storage/nfs-server) | :white_large_square: contrib | [ghcr.io/siderolabs/nfs-server](https://github.com/siderolabs/extensions/pkgs/container/nfs-server) | `v0.1.0` |  This system extension provides the nfs-utils server-side daemons, turning the node into an NFS server serving NFSv3, v4.0, v4.1 and v4.2.  exportfs syncs the kernel export table from /etc/exports. rpc.mountd services NFSv3 mount requests and the kernel's export upcalls. nfsdcld tracks NFSv4 clients so they can reclaim state after a server restart. rpc.nfsd starts the kernel NFS server threads.  Requires the nfsd kernel module from the `nfsd` extension, and the `nfs-utils` extension for rpcbind and rpc.statd. |
| [nfs-utils](storage/nfs-utils) | :green_square: core | [ghcr.io/siderolabs/nfs-utils](https://github.com/siderolabs/extensions/pkgs/container/nfs-utils) | `v0.1.1` |  This system extension provides rpcbind and rpc.statd for NFSv3 file locking support.  rpcbind is a server that converts RPC program numbers into universal addresses. rpc.statd is the NSM (Network Status Monitor) service daemon that notifies NFS peers of restarts.  These services are required for NFSv3 mounts with file locking support. |
| [nfsd](storage/nfsd) | :yellow_square: extra | [ghcr.io/siderolabs/nfsd](https://github.com/siderolabs/extensions/pkgs/container/nfsd) | `VERSION` |  This system extension provides kernel module driver for NFSD built against a specific Talos version. |
| [nfsrahead](storage/nfsrahead) | :white_large_square: contrib | [ghcr.io/siderolabs/nfsrahead](https://github.com/siderolabs/extensions/pkgs/container/nfsrahead) | `2.8.4` |  This system extension provides nfsrahead, a tool to configure the readahead for NFS mounts. |
| [px-fuse](storage/px-fuse) | :yellow_square: extra | [ghcr.io/siderolabs/px-fuse](https://github.com/siderolabs/extensions/pkgs/container/px-fuse) | `ade24402935aed444937be42becb9f032281cd70-VERSION` |  This system extension provides kernel module driver for Portworx px-fuse built against a specific Talos version. |
| [tlshd](storage/tlshd) | :yellow_square: extra | [ghcr.io/siderolabs/tlshd](https://github.com/siderolabs/extensions/pkgs/container/tlshd) | `v1.5.0` |  This system extension provides tlshd from ktls-utils, the user-space TLS handshake agent for in-kernel TLS consumers such as NFS over TLS (xprtsec=tls, xprtsec=mtls).  Requires the tls kernel module to be listed in machine.kernel.modules. The service starts once /etc/tlshd/config is supplied with an ExtensionServiceConfig. |
| [trident-iscsi-tools](storage/trident-iscsi-tools) | :white_large_square: contrib | [ghcr.io/siderolabs/trident-iscsi-tools](https://github.com/siderolabs/extensions/pkgs/container/trident-iscsi-tools) | `v0.0.1` |  This system extension provides the tools and binaries used by the NetApp Trident CSI for iSCSI. It contains lsscsi, ls, free, pgrep, cat and dd. |
| [zfs](storage/zfs) | :yellow_square: extra | [ghcr.io/siderolabs/zfs](https://github.com/siderolabs/extensions/pkgs/container/zfs) | `2.4.5-VERSION` |  This system extension provides the ZFS kernel module, the ZFS utilities, and a service to import all ZFS pools on start and unmount all pools on stop. |

### Power

| Name | Tier | Image | Version | Description |
| ---- | ---- | ----- | ------- | ----------- |
| [nut-client](power/nut-client) | :white_large_square: contrib | [ghcr.io/siderolabs/nut-client](https://github.com/siderolabs/extensions/pkgs/container/nut-client) | `2.8.5` |  This system extension provides the network-ups-tools upsmon service. |

### Guest Agents

| Name | Tier | Image | Version | Description |
| ---- | ---- | ----- | ------- | ----------- |
| [hyperv-guest-agent](guest-agents/hyperv-guest-agent) | :yellow_square: extra | [ghcr.io/siderolabs/hyperv-guest-agent](https://github.com/siderolabs/extensions/pkgs/container/hyperv-guest-agent) | `7.3` |  This system extension provides the Hyper-V guest integration daemons: hv_kvp_daemon, which reports the guest IP, hostname, and OS to the host (populating Get-VMNetworkAdapter), and hv_vss_daemon, for application-consistent checkpoints. |
| [metal-agent](guest-agents/metal-agent) | :green_square: core | [ghcr.io/siderolabs/metal-agent](https://github.com/siderolabs/extensions/pkgs/container/metal-agent) | `v0.1.7` |  This system extension provides talos-metal-agent |
| [qemu-guest-agent](guest-agents/qemu-guest-agent) | :yellow_square: extra | [ghcr.io/siderolabs/qemu-guest-agent](https://github.com/siderolabs/extensions/pkgs/container/qemu-guest-agent) | `11.2.0` |  This system extension provides the QEMU Guest Agent service. |
| [vmtoolsd-guest-agent](guest-agents/vmtoolsd-guest-agent) | :yellow_square: extra | [ghcr.io/siderolabs/vmtoolsd-guest-agent](https://github.com/siderolabs/extensions/pkgs/container/vmtoolsd-guest-agent) | `v1.5.2` |  This system extension provides talos-vmtoolsd |
| [xen-guest-agent](guest-agents/xen-guest-agent) | :yellow_square: extra | [ghcr.io/siderolabs/xen-guest-agent](https://github.com/siderolabs/extensions/pkgs/container/xen-guest-agent) | `0.4.0-g5c274e6` |  xen-guest-agent communicates information and metrics with the Xen host. |

### NVIDIA GPU

| Name | Tier | Image | Version | Description |
| ---- | ---- | ----- | ------- | ----------- |
| [nonfree-kmod-nvidia-production](nvidia-gpu/nonfree/kmod-nvidia/production) | :green_square: core | [ghcr.io/siderolabs/nonfree-kmod-nvidia-production](https://github.com/siderolabs/extensions/pkgs/container/nonfree-kmod-nvidia-production) | `595.112.13-VERSION` |  This system extension provides nvidia proprietary kernel modules built against a specific Talos version. |
| [nvidia-container-toolkit-lts](nvidia-gpu/nvidia-container-toolkit/lts) | :green_square: core | [ghcr.io/siderolabs/nvidia-container-toolkit-lts](https://github.com/siderolabs/extensions/pkgs/container/nvidia-container-toolkit-lts) | `620.70.10` |  This system extension provides NVIDIA driver userspace and the persistence daemon. |
| [nvidia-container-toolkit-new-feature](nvidia-gpu/nvidia-container-toolkit/new-feature) | :green_square: core | [ghcr.io/siderolabs/nvidia-container-toolkit-new-feature](https://github.com/siderolabs/extensions/pkgs/container/nvidia-container-toolkit-new-feature) | `615.71.10` |  This system extension provides NVIDIA driver userspace and the persistence daemon. |
| [nvidia-container-toolkit-production](nvidia-gpu/nvidia-container-toolkit/production) | :green_square: core | [ghcr.io/siderolabs/nvidia-container-toolkit-production](https://github.com/siderolabs/extensions/pkgs/container/nvidia-container-toolkit-production) | `595.112.13` |  This system extension provides NVIDIA driver userspace and the persistence daemon. |
| [nvidia-fabricmanager-lts](nvidia-gpu/nvidia-fabricmanager/lts) | :green_square: core | [ghcr.io/siderolabs/nvidia-fabricmanager-lts](https://github.com/siderolabs/extensions/pkgs/container/nvidia-fabricmanager-lts) | `620.70.10` |  This system extension provides the Nvidia fabricmanager for GPUs that need NVLink support. |
| [nvidia-fabricmanager-new-feature](nvidia-gpu/nvidia-fabricmanager/new-feature) | :green_square: core | [ghcr.io/siderolabs/nvidia-fabricmanager-new-feature](https://github.com/siderolabs/extensions/pkgs/container/nvidia-fabricmanager-new-feature) | `615.71.10` |  This system extension provides the Nvidia fabricmanager for GPUs that need NVLink support. |
| [nvidia-fabricmanager-production](nvidia-gpu/nvidia-fabricmanager/production) | :green_square: core | [ghcr.io/siderolabs/nvidia-fabricmanager-production](https://github.com/siderolabs/extensions/pkgs/container/nvidia-fabricmanager-production) | `595.112.13` |  This system extension provides the Nvidia fabricmanager for GPUs that need NVLink support. |
| [nvidia-gdrdrv-device](nvidia-gpu/nvidia-gdrdrv-device) | :yellow_square: extra | [ghcr.io/siderolabs/nvidia-gdrdrv-device](https://github.com/siderolabs/extensions/pkgs/container/nvidia-gdrdrv-device) | `v2.7` |  This system extension provides NVIDIA GPUDirect RDMA (gdrcopy) device file. The gdrdrv kernel module enables low-latency GPU memory access for RDMA operations. |
| [nvidia-open-gpu-kernel-modules-lts](nvidia-gpu/nvidia-modules/lts) | :green_square: core | [ghcr.io/siderolabs/nvidia-open-gpu-kernel-modules-lts](https://github.com/siderolabs/extensions/pkgs/container/nvidia-open-gpu-kernel-modules-lts) | `620.70.10-VERSION` |  This system extension provides nvidia open source driver kernel modules built against a specific Talos version. |
| [nvidia-open-gpu-kernel-modules-new-feature](nvidia-gpu/nvidia-modules/new-feature) | :green_square: core | [ghcr.io/siderolabs/nvidia-open-gpu-kernel-modules-new-feature](https://github.com/siderolabs/extensions/pkgs/container/nvidia-open-gpu-kernel-modules-new-feature) | `615.71.10-VERSION` |  This system extension provides nvidia open source driver kernel modules built against a specific Talos version. |
| [nvidia-open-gpu-kernel-modules-production](nvidia-gpu/nvidia-modules/production) | :green_square: core | [ghcr.io/siderolabs/nvidia-open-gpu-kernel-modules-production](https://github.com/siderolabs/extensions/pkgs/container/nvidia-open-gpu-kernel-modules-production) | `595.112.13-VERSION` |  This system extension provides nvidia open source driver kernel modules built against a specific Talos version. |

### Tools

| Name | Tier | Image | Version | Description |
| ---- | ---- | ----- | ------- | ----------- |
| [ctr](tools/ctr) | :green_square: core | [ghcr.io/siderolabs/ctr](https://github.com/siderolabs/extensions/pkgs/container/ctr) | `v2.3.8` |  This extension provides ctr containerd helper binary |
| [nvme-cli](tools/nvme-cli) | :white_large_square: contrib | [ghcr.io/siderolabs/nvme-cli](https://github.com/siderolabs/extensions/pkgs/container/nvme-cli) | `v2.14` |  This system extension provides the NVMe command line interface. |
| [util-linux-tools](tools/util-linux) | :green_square: core | [ghcr.io/siderolabs/util-linux-tools](https://github.com/siderolabs/extensions/pkgs/container/util-linux-tools) | `2.42.4` |  This system extension provides a minimal util-linux package. |

<!-- ### END GENERATED CONTENT -->

## Building Extensions

In the current form, building extensions requires the use of our [bldr](https://github.com/siderolabs/bldr) tool.
It is highly recommended to take a look at an existing extension as a template for building your own.
The rough flow should look like the following:

- Create a `manifest.yaml` file that contains information about your system extension. See instructions below for this file.
- Create a `pkg.yaml` file that details the full flow of downloading, building, and installing your application.
- Once you have these, add your extension to the `TARGETS` list in the `Makefile`.
- You can now build your extension using make like `make <extension-name> PLATFORM=linux/amd64`
- If you wish to output the contents of the image and validate your install, you can issue `make local-<extension-name> PLATFORM=linux/amd64 DEST=_out`. The contents will then be present in the `_out` directory.

### Local testing and development

> **macOS:** some targets (e.g. `descriptions.yaml`) need GNU tar.

To build and push an extension to a local registry use:

```bash
make <extension-name> PUSH=true REGISTRY=127.0.0.1:5005 USERNAME=<username> PUSH=true
```

Instructions on how to set up the builder can be found [here](https://docs.siderolabs.com/talos/latest/build-and-extend-talos/custom-images-and-development/developing-talos#prepare)

#### Building the Extensions Catalog Locally

The `extensions` target builds the catalog image (the `image-digests` and `descriptions.yaml` of all `TARGETS`).

You can build the catalog scoping it with `TARGETS`/`NONFREE_TARGETS` with:

```bash
make extensions PUSH=true REGISTRY=host.docker.internal:5005 USERNAME=<your-name> \
  TARGETS="<extension-name>" NONFREE_TARGETS= PUSH=true TAG=<target-talos-version>
```


### Creating `manifest.yaml`

The `manifest.yaml` file should match the following format:

```yaml
version: v1alpha1
metadata:
  name: <extension name>
  version: <version of the package the extension installs>-<version of the extensions repo (tracks with talos version)>
  author: Andrew Rynhard
  description: |
    <detailed description of the extension/package>
  ## The compatibility section is "optional" but highly recommended to specify a Talos version that
  ## has been tested and known working for this extension.
  compatibility:
    talos:
      version: ">= v1.0.0"
```

### Creating `pkg.yaml`

Creating a `pkg.yaml` file is the normal process from bldr.
See instructions [here](https://github.com/siderolabs/bldr#pkgyaml) for details and examples on this format.
Using other existing extensions in this repo for tips is also highly recommended.
One important note is that the final directory tree of the generated package should look like this example from the `gvisor` package:

```bash
├── manifest.yaml
└── rootfs
    ├── etc
    │   └── cri
    │       └── conf.d
    │           └── gvisor.part
    └── usr
        └── local
            └── bin
                ├── containerd-shim-runsc-v1
                └── runsc

```

Note that the `manifest.yaml` file lives at the root, while all installed files live under `/rootfs` with the full tree of where they should live on the eventual Talos Linux install.

### `rootfs` Restrictions

The following restrictions are applied to the contents of the `rootfs` of the system extension:

- no special files (FIFOs, devices, etc.)
- no world-writeable files or directories

Any paths in the `rootfs` should be contained within the following hierarchies:

- `/etc/cri/conf.d/`
- `/usr/lib/firmware/`
- `/usr/lib/modules/`
- `/usr/lib/ld-linux-x86-64.so.2` (glibc)
- `/usr/lib/ld-linux-aarch64.so.1` (glibc)
- `/usr/bin/ldconfig` (glibc)
- `/etc/ld.so.conf` (glibc)
- `/etc/ld.so.cache` (glibc)
- `/usr/bin/nvidia-modprobe` (nvidia)
- `/usr/bin/nvidia-pcc` (nvidia)
- `/usr/bin/nvidia-smi` (nvidia)
- `/usr/bin/nvidia-ctk` (nvidia)
- `/usr/bin/nvidia-cdi-hook` (nvidia)
- `/usr/bin/nvme` (standard path tools expect this)
- `/usr/lib/udev/rules.d/`
- `/usr/local/`
- `/usr/share/glvnd/`
- `/usr/share/egl/`
- `/etc/vulkan/`

## Dependency Diagram

![Dependency Diagram](/deps.svg)

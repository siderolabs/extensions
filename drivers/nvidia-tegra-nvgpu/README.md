# nvidia-tegra-nvgpu extension

This extension provides the GPU kernel modules and the GA10B firmware for NVIDIA Jetson Orin modules (AGX Orin, Orin NX, Orin Nano; Tegra234 with the GA10B GPU).
The modules are built from NVIDIA's Jetson Linux sources.

The CUDA userspace libraries are not part of this extension.

## Installation

See [Installing Extensions](https://github.com/siderolabs/extensions#installing-extensions).

## Usage

Load the modules with the following machine configuration documents:

```yaml
---
apiVersion: v1alpha1
kind: KernelModuleConfig
name: ivc_ext
---
apiVersion: v1alpha1
kind: KernelModuleConfig
name: tegra_hv
---
apiVersion: v1alpha1
kind: KernelModuleConfig
name: host1x
---
apiVersion: v1alpha1
kind: KernelModuleConfig
name: host1x_nvhost
---
apiVersion: v1alpha1
kind: KernelModuleConfig
name: host1x_fence
---
apiVersion: v1alpha1
kind: KernelModuleConfig
name: nvhwpm
---
apiVersion: v1alpha1
kind: KernelModuleConfig
name: tegra_drm
---
apiVersion: v1alpha1
kind: KernelModuleConfig
name: nvmap
---
apiVersion: v1alpha1
kind: KernelModuleConfig
name: mc_utils
---
apiVersion: v1alpha1
kind: KernelModuleConfig
name: nvgpu
---
apiVersion: v1alpha1
kind: KernelModuleConfig
name: governor_pod_scaling
```

`host1x` and `tegra_drm` replace the in-tree modules of the same name.

## Verifying

The modules are loaded:

```bash
$ talosctl read /proc/modules | grep -E 'nvgpu|tegra_drm|host1x'
```

The DRM render node exists:

```bash
$ talosctl ls /dev/dri
```

The kernel reports silicon (not a pre-silicon platform):

```bash
$ talosctl read /sys/devices/soc0/revision
Silicon A01
```

# nvdriver extension

This extension provides the [QuixiAI/nvdriver](https://github.com/QuixiAI/nvdriver) (`nvidia_rs.ko`) open-source `#![no_std]` Rust Linux kernel driver for NVIDIA GPUs, along with the companion `nvidia_rs_uvm_bridge.ko` and `nvidia_rs_modeset_bridge.ko` bridge modules, built against a specific Talos kernel version.

## Installation

See [Installing Extensions](https://github.com/siderolabs/extensions#installing-extensions).

## Usage

```yaml
machine:
  kernel:
    modules:
      - name: nvidia_rs
        parameters:
          - pci_target=*
          - runtime_engines=1
      - name: nvidia_rs_uvm_bridge
      - name: nvidia_rs_modeset_bridge
```

## Verifying

```bash
talosctl read /proc/modules | grep nvidia_rs
talosctl dmesg | grep -i nvidia_rs
talosctl ls -l /dev/nvidia*
```

# solarflare-onload extension

This extension provides the AMD out-of-tree `sfc` network driver and the
[Onload](https://www.amd.com/en/products/ethernet-adapters/onload.html) kernel modules for AMD Solarflare
network adapters:

- `sfc` - AMD Solarflare network driver (replaces the in-tree `sfc` driver)
- `sfc_char` - character device used by `ef_vi`
- `sfc_resource` - resource manager used by Onload and `ef_vi`
- `onload` - Onload kernel module

The modules are installed into `extras/`, so they take precedence over the
in-tree `sfc` driver.

## Installation

See [Installing Extensions](https://github.com/siderolabs/extensions#installing-extensions).

## Usage

Load the modules with the following machine configuration patch:

```yaml
machine:
  kernel:
    modules:
      - name: sfc
      - name: onload
```

The `onload` module loads `sfc_char` and `sfc_resource` as dependencies.

The Onload user space (`libonload.so`, `onload_cp_server`, `ef_vi`) is not part
of this extension. It must be provided by the workload containers, and its
version must match the version of this extension.

## Verifying

Check that the AMD `sfc` driver is loaded instead of the in-tree one:

```bash
talosctl read /sys/module/sfc/version
talosctl read /proc/modules | grep -E 'sfc|onload'
```

The Onload devices should be present:

```bash
talosctl ls -l /dev/onload /dev/onload_epoll /dev/sfc_char
```

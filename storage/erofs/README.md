# erofs

This extension provides the kernel module needed to support [EROFS](https://erofs.docs.kernel.org/) (Enhanced Read-Only File System) filesystems.

Only the kernel driver is shipped, userspace tools (`erofs-utils`) are not included.

## Installation

See [Installing Extensions](https://github.com/siderolabs/extensions#installing-extensions).

## Usage

Enable the module in Talos machine config:

```yaml
machine:
  kernel:
    modules:
      - name: erofs
```

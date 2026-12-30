# kms-tang

This extension runs a [Talos KMS](https://docs.siderolabs.com/talos/latest/configure-your-talos-cluster/storage-and-disk-management/disk-encryption) server on the node, backed by a [Tang](https://github.com/latchset/tang) server.
The server listens on `127.0.0.1:4050`.
It is configured with kernel arguments, so it starts before the machine configuration is loaded and can unlock the `STATE` volume.

## Installation

Use a schematic with the extension and the kernel arguments:

```yaml
customization:
  extraKernelArgs:
    - kms_tang.endpoint=http://tang.example.com
    - kms_tang.thumbprint=<thumbprint>
  systemExtensions:
    officialExtensions:
      - siderolabs/kms-tang
```

- `kms_tang.endpoint`: Tang server `http://` URL.
- `kms_tang.thumbprint`: thumbprint of a Tang signing key, as printed by `tang-show-keys`.

The boot media used for installation and every upgrade image must be built from this schematic.
Without the extension and kernel arguments, the node cannot unlock its volumes.

## Usage

Configure volume encryption with the KMS endpoint:

```yaml
apiVersion: v1alpha1
kind: VolumeConfig
name: STATE
encryption:
  provider: luks2
  keys:
    - slot: 0
      kms:
        endpoint: grpc://127.0.0.1:4050
---
apiVersion: v1alpha1
kind: VolumeConfig
name: EPHEMERAL
encryption:
  provider: luks2
  keys:
    - slot: 0
      kms:
        endpoint: grpc://127.0.0.1:4050
```

The same `encryption` block applies to user volumes.

## Notes

- If Tang is unreachable, the node waits at boot until it is reachable.
  While `STATE` is locked, the Talos API is unavailable and logs are shown on the console only.
- If Tang or its keys are lost, volumes that only have a `kms` key cannot be unlocked.
  A second key slot, such as `tpm`, allows recovery, but also unlocks the volume without Tang.
- `STATE` is unlocked before the machine configuration network is set up, so Tang must be reachable with DHCP or the `ip=` kernel argument.
  Other volumes are unlocked later, so Tang must also be reachable on the configured network.
- Changing the kernel arguments only affects new key slots.
  Keep rotated Tang keys until all key slots sealed with them are replaced.
- Anyone with access to the disk and the Tang server can unlock the volumes.

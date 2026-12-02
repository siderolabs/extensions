# aws-neuron extension

This extension provides the [AWS Neuron](https://github.com/aws-neuron/aws-neuron-driver) driver for Talos Linux.
The driver exposes AWS Inferentia and Trainium accelerators to the Neuron runtime as `/dev/neuron*` character devices.

The driver is already built and installed in this extension, so ignore the DKMS build instructions in the upstream documentation.

## Installation

See [Installing Extensions](https://github.com/siderolabs/extensions#installing-extensions).

## Usage

The `neuron` module is not loaded automatically, so it must be listed in the machine configuration:

```yaml
---
apiVersion: v1alpha1
kind: KernelModuleConfig
name: neuron
```

The Neuron runtime and tools (`neuron-ls`, `neuron-top`, the Neuron Kubernetes device plugin) run in containers and only need access to the `/dev/neuron*` devices.

## Verifying

You can verify the module is loaded by reading `/proc/modules`:

```bash
❯ talosctl read /proc/modules | grep neuron
```

On an Inferentia or Trainium instance, there should be one `/dev/neuronN` device per Neuron device:

```bash
❯ talosctl ls -l /dev/ | grep neuron
```

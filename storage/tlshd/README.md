# tlshd

This extension runs `tlshd` from [ktls-utils](https://github.com/oracle/ktls-utils), the user-space daemon
that performs TLS handshakes for the kernel. NFS over TLS (`xprtsec=tls` and `xprtsec=mtls`) needs it.

## Usage

Load the `tls` kernel module in the machine config. Without it the handshake succeeds, but the mount fails:

```yaml
machine:
  kernel:
    modules:
      - name: tls
```

The service waits for its configuration, which has to be supplied with an `ExtensionServiceConfig`.
The client certificate and key are only needed for mTLS:

```yaml
apiVersion: v1alpha1
kind: ExtensionServiceConfig
name: tlshd
configFiles:
  - mountPath: /etc/tlshd/config
    content: |
      [authenticate.client]
      x509.truststore= /etc/tlshd/ca.pem
      x509.certificate= /etc/tlshd/client.pem
      x509.private_key= /etc/tlshd/client.key
  - mountPath: /etc/tlshd/ca.pem
    content: |
      -----BEGIN CERTIFICATE-----
      ...
  - mountPath: /etc/tlshd/client.pem
    content: |
      -----BEGIN CERTIFICATE-----
      ...
  - mountPath: /etc/tlshd/client.key
    content: |
      -----BEGIN PRIVATE KEY-----
      ...
```

To verify servers against the Talos CA bundle instead of a private CA, set `x509.truststore` to
`/etc/ssl/certs/ca-certificates.crt`.

## Known limitations

`tlshd` has to run on a kernel at least as new as the headers it was built with. Built with Linux 7.3 headers, it
fails on Linux 6.18 (Talos 1.14) with `setsockopt (TLS_TX_MAX_PAYLOAD_LEN): Protocol not available`.

`tlshd` logs `add_key: Operation not permitted` because the service cannot use the kernel keyring.
TLS and mTLS mounts work without it.

It also logs `expected mode 600` for the private key, because Talos writes extension config files with
their own mode. The key is still loaded.

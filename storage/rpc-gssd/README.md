# rpc-gssd

This extension runs `rpc.gssd` from nfs-utils with MIT Kerberos. NFS mounts with `sec=krb5`, `sec=krb5i` or
`sec=krb5p` need it.

## Usage

The service waits for its configuration, which has to be supplied with an `ExtensionServiceConfig`.
A keytab is binary and the configuration can only contain text, so it has to be base64-encoded
(`base64 < krb5.keytab`):

```yaml
apiVersion: v1alpha1
kind: ExtensionServiceConfig
name: rpc-gssd
configFiles:
  - mountPath: /etc/krb5.conf
    content: |
      [libdefaults]
        default_realm = EXAMPLE.COM
      [realms]
        EXAMPLE.COM = {
          kdc = kdc.example.com
        }
  - mountPath: /etc/krb5.keytab.b64
    content: |
      ...
```

The keytab needs a machine principal, such as `host/<hostname>@EXAMPLE.COM` or `nfs/<hostname>@EXAMPLE.COM`.

Options of `rpc.gssd` can be set by adding `/etc/nfs.conf` with a `[gssd]` section.

## How It Works

The service starts a small launcher, which mounts `rpc_pipefs`, decodes the keytab and then runs `rpc.gssd`.
The decoded keytab and the credential cache are kept in `/run/rpc-gssd`, which is not written to disk.

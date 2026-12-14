# Netbird

Adds https://netbird.io network interfaces as system extensions.
This means you can access your talos nodes from machines you have configured
with netbird

## Installation

See [Installing Extensions](https://github.com/siderolabs/extensions#installing-extensions).

## Usage

Configure the extension via `ExtensionServiceConfig` document.

```yaml
---
apiVersion: v1alpha1
kind: ExtensionServiceConfig
name: netbird
environment:
  - NB_SETUP_KEY=<peer setup key>
```

or if you are selfhosting it with something like :

```yaml
---
apiVersion: v1alpha1
kind: ExtensionServiceConfig
name: netbird
environment:
  - NB_SETUP_KEY=<peer setup key>
  - NB_MANAGEMENT_URL=https://netbird.selfhosted:443
  - NB_ADMIN_URL=https://netbird.selfhosted:443
```

Then apply the patch to your node's MachineConfigs
```bash
talosctl patch mc -p @netbird-config.yaml
```

You will then be able to verify that it is in place with the following command
```bash
talosctl get extensionserviceconfigs

NODE          NAMESPACE   TYPE                     ID           VERSION
mynode   runtime     ExtensionServiceConfig   netbird   1
```
## Configuration

The extension includes iptables-nft (`iptables`/`ip6tables` using the nf_tables kernel API)
in the NetBird service container. NetBird uses it for any rule it adds to an iptables-managed
table such as `ip filter`, instead of writing native nftables rules there. This keeps those
tables usable by other iptables-nft users such as Cilium and kube-proxy.

NetBird picks its firewall backend each time it starts:

* if an iptables `filter` table already exists (created by kubelet, kube-proxy or the CNI),
  it uses its nftables backend;
* otherwise it uses its iptables backend.

The first start after a node boot often happens before Kubernetes components create that
table, so the backend may differ between that start and later restarts. Both backends work
alongside iptables-nft components.

### Talos ingress firewall

If the Talos [ingress firewall](https://docs.siderolabs.com/talos/latest/networking/ingress-firewall)
is enabled with `ingress: block`, don't rely on NetBird to open the Talos firewall for traffic
arriving over the NetBird interface. Its iptables backend doesn't touch the Talos firewall table,
and Talos recreates that table's chains whenever it reconciles the firewall. Instead, allow the
NetBird peer range (`100.64.0.0/10` by default) for the ports that peers need to reach:

```yaml
---
apiVersion: v1alpha1
kind: NetworkRuleConfig
name: netbird-apid
portSelector:
  ports:
    - 50000
  protocol: tcp
ingress:
  - subnet: 100.64.0.0/10
```

For more configuration options please reffer to docs https://docs.netbird.io/

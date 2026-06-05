# k3s v1.35.5+k3s1 Offline Assets

This directory contains the platform-bundled Linux amd64 k3s assets for v1.35.5+k3s1:

- `k3s-linux-amd64`
- `k3s-airgap-images-amd64.tar.zst` optional, recommended for fully air-gapped first boot

The Linux control-plane and worker install scripts install k3s from this directory or from the control-plane asset route `/assets/k3s/v1.35.5+k3s1/`. They do not call the upstream `get.k3s.io` installer.

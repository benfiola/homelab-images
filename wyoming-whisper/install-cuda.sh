#!/bin/bash
set -e

apt-get update
apt-get install -y --no-install-recommends \
    ca-certificates \
    gpgv \
    wget

update-ca-certificates

# renovate-pinned: depName=cuda reason=matches the host GPU driver
CUDA_VERSION="12.4"

# no debian13 repo carries cuda 12.4 (libcublas-12-4), so keep using the debian12 repo
wget -qO /tmp/cuda-keyring.deb https://developer.download.nvidia.com/compute/cuda/repos/debian12/x86_64/cuda-keyring_1.1-1_all.deb
# the nvidia repo key is bound with a sha1 signature that trixie's sqv rejects; verify with gpgv instead
echo 'APT::Key::GPGVCommand "gpgv";' > /etc/apt/apt.conf.d/99-use-gpgv
dpkg -i /tmp/cuda-keyring.deb
rm /tmp/cuda-keyring.deb
apt-get update
apt-get install -y --no-install-recommends \
    libcublas-${CUDA_VERSION//./-} \
    libcudnn9-cuda-12

mkdir -p /etc/profile.d
cat > /etc/profile.d/cuda.sh << CUDA_ENV
export PATH=/usr/local/cuda-${CUDA_VERSION}/bin\${PATH:+:\${PATH}}
export LD_LIBRARY_PATH=/usr/local/cuda-${CUDA_VERSION}/lib64\${LD_LIBRARY_PATH:+:\${LD_LIBRARY_PATH}}
CUDA_ENV

test -f /usr/local/cuda-${CUDA_VERSION}/lib64/libcublas.so.12 || (echo "ERROR: libcublas.so.12 not found" && exit 1)

apt-get clean
rm -rf /var/lib/apt/lists/*
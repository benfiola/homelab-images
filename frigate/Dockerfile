ARG FRIGATE_VERSION=0.18.4@sha256:8fb6d291e58e6ace8bf597a88090b54a4227f01f52573f3c7aec421e3de9821b
ARG MODEL_SIZE=s
ARG IMG_SIZE=320

FROM python:3.11@sha256:1829edfddfa93b381f575e89221003055b9a0b6cf03dfe786edd798bb6817e83 AS model-prep

ARG MODEL_SIZE
ARG IMG_SIZE
# renovate: datasource=pypi depName=onnx
ARG ONNX_VERSION=1.23.2
# renovate: datasource=git-refs depName=https://github.com/WongKinYiu/yolov9 branch=main
ARG YOLOV9_COMMIT=5b1ea9a8b3f0ffe4fe0e203ec6232d788bb3fcff

RUN <<'EOF'
set -e
apt-get update
apt-get install --no-install-recommends -y cmake libgl1
rm -rf /var/lib/apt/lists/*
EOF
COPY --from=ghcr.io/astral-sh/uv:0.13.13@sha256:b22461f453ec935bce4a4c3f81f6a0b108868936a28d19ba268187a561bb27af /uv /bin/
COPY extract-coco-labels.py /

RUN <<'EOF'
set -e
mkdir -p /models /yolo
cd /yolo
git clone https://github.com/WongKinYiu/yolov9.git .
git checkout ${YOLOV9_COMMIT}
curl -fsSL -o yolov9-${MODEL_SIZE}-converted.pt https://github.com/WongKinYiu/yolov9/releases/download/v0.1/yolov9-${MODEL_SIZE}-converted.pt
/bin/uv pip install --system -r requirements.txt onnx==${ONNX_VERSION} onnxruntime onnxsim onnxscript
sed -i "s/ckpt = torch.load(attempt_download(w), map_location='cpu')/ckpt = torch.load(attempt_download(w), map_location='cpu', weights_only=False)/g" models/experimental.py
python3 export.py --weights ./yolov9-${MODEL_SIZE}-converted.pt --imgsz ${IMG_SIZE} --simplify --include onnx
mv yolov9-${MODEL_SIZE}*.onnx /models/yolov9-${MODEL_SIZE}-${IMG_SIZE}.onnx
python3 /extract-coco-labels.py data/coco.yaml /models/coco.txt
rm -rf /yolo
EOF

FROM ghcr.io/blakeblackshear/frigate:${FRIGATE_VERSION}

ARG MODEL_SIZE
ARG IMG_SIZE

RUN <<'EOF'
rm -rf /openvino-model/
EOF

COPY patches/ /tmp/patches/

RUN <<'EOF'
set -e
apt-get update
apt-get install -y --no-install-recommends patch
for p in /tmp/patches/*.patch; do patch -p1 -d /opt/frigate < "$p"; done
apt-get purge -y patch
rm -rf /var/lib/apt/lists/* /tmp/patches
EOF

COPY --from=model-prep /models/yolov9-${MODEL_SIZE}-${IMG_SIZE}.onnx /models/yolov9-${MODEL_SIZE}-${IMG_SIZE}.onnx
COPY --from=model-prep /models/coco.txt /models/coco.txt

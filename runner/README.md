# runner

Base image for the Forgejo CI runner. Built on `node:24-trixie` (Node is required by JavaScript-based actions) with the extra tools workflows commonly expect: `ca-certificates`, `curl`, `git`, `sudo` and `xz-utils`.

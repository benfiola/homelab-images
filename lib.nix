# derivations for the dev shell. versions, urls and hashes live in pins.json so
# `just pins` can refresh them.
{ pkgs, system }:
let
  pins = builtins.fromJSON (builtins.readFile ./pins.json);

  platforms = {
    x86_64-linux = "linux-amd64";
    aarch64-linux = "linux-arm64";
    x86_64-darwin = "darwin-amd64";
    aarch64-darwin = "darwin-arm64";
  };
  platform = platforms.${system};
  parts = pkgs.lib.splitString "-" platform;

  # installs a prebuilt release binary
  mkTool =
    pname: pin:
    pkgs.stdenvNoCC.mkDerivation {
      inherit pname;
      inherit (pin) version;
      src = pkgs.fetchurl {
        url =
          builtins.replaceStrings
            [ "\${version}" "\${os}" "\${arch}" ]
            [ pin.version (builtins.elemAt parts 0) (builtins.elemAt parts 1) ]
            pin.url;
        hash = pin.hashes.${platform};
      };
      dontUnpack = true;
      installPhase = ''
        install -Dm755 $src $out/bin/${pin.bin or pname}
      '';
    };
in
{
  tools = builtins.mapAttrs mkTool pins;
}

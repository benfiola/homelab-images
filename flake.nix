{
  description = "homelab-images development environment";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { nixpkgs, ... }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forAllSystems = nixpkgs.lib.genAttrs systems;
    in
    {
      devShells = forAllSystems (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};

          # derivations live in lib.nix
          tools = (import ./lib.nix { inherit pkgs system; }).tools;
        in
        {
          default = pkgs.mkShell {
            packages = with pkgs; [
              tools.controller-gen
              gh
              just
              git
              go_1_27
              kubernetes-helm
              nixfmt
              prettier
              tea
              renovate
            ];
          };
        }
      );
    };
}

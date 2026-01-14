{
  description = "Lens - Screenshot and recording tool for Wayland";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in {
        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            go
            gopls
            gotools
            golangci-lint
            grim
            slurp
            satty
            wf-recorder
            wl-clipboard
          ];
        };

        packages.default = pkgs.buildGoModule {
          pname = "lens";
          version = "0.1.0";
          src = ./.;
          vendorHash = null;
        };
      });
}

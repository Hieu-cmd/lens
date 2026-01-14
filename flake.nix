{
  description = "Lens - Screenshot and recording CLI for Wayland";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};

        lens = pkgs.buildGoModule {
          pname = "lens";
          version = "0.1.0";
          src = ./.;

          vendorHash = null;

          ldflags = [
            "-s" "-w"
            "-X github.com/Hieu-cmd/lens/internal/adapter/cli.Version=0.1.0"
            "-X github.com/Hieu-cmd/lens/internal/adapter/cli.Commit=${self.shortRev or "dirty"}"
          ];

          meta = with pkgs.lib; {
            description = "Screenshot and recording CLI for Wayland";
            homepage = "https://github.com/Hieu-cmd/lens";
            license = licenses.mit;
            platforms = platforms.linux;
          };
        };
      in
      {
        packages = {
          default = lens;
          lens = lens;
        };

        apps.default = {
          type = "app";
          program = "${lens}/bin/lens";
        };

        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            # Go toolchain
            go
            gopls
            gotools
            golangci-lint
            delve

            # Wayland tools
            grim
            slurp
            satty
            wf-recorder
            wl-clipboard

            # Build tools
            just
            watchexec
          ];

          shellHook = ''
            echo "Lens development environment"
            echo "Go: $(go version)"
            echo ""
            echo "Commands:"
            echo "  just build    - Build lens"
            echo "  just test     - Run tests"
            echo "  nix build     - Build with Nix"
          '';
        };
      });
}

{
  description = "Golang development shell"; # USE THIS FLAKE WITH DIRENV "use flake path:$(cd "$(git rev-parse --show-toplevel)/.." && pwd -P)"

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    go-overlay.url = "github:purpleclay/go-overlay";
  };

  outputs = {
    self,
    nixpkgs,
    go-overlay,
  }: let
    supportedSystems = ["x86_64-linux"]; # "aarch64-linux" ...
    forEachSystem = nixpkgs.lib.genAttrs supportedSystems;
  in {
    devShells = forEachSystem (
      system: let
        pkgs = import nixpkgs {
          inherit system;
          overlays = [go-overlay.overlays.default];
        };
      in {
        default = pkgs.mkShell {
          packages = with pkgs; [
            go-bin.versions."1.27.4"

            # utils
            lazygit
          ];

          shellHook = ''
            export GOBIN=$HOME/go/bin
            export PATH=$GOBIN:$PATH

            echo "🚀 Golang development environment active."
            echo "Go: $(go version)"
          '';
        };
      }
    );
  };
}

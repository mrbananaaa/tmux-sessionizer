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
    packages = forEachSystem (
      system: let
        pkgs = import nixpkgs {
          inherit system;
          overlays = [go-overlay.overlays.default];
        };

        go = pkgs.go-bin.versions."1.27.4";

        buildGoModule = pkgs.buildGoModule.override {
          inherit go;
        };
      in {
        default = buildGoModule {
          pname = "tmux-sessionizer";
          version = "0.1.0";
          src = self;
          vendorHash = "sha256-dqsJcLpvGzwswoKOfhrcwceBR6EnY2SYyHMSDeYoq3g=";

          nativeBuildInputs = [
            pkgs.makeWrapper
          ];

          postInstall = ''
            wrapProgram $out/bin/tmux-sessionizer \
              --prefix PATH : ${
              pkgs.lib.makeBinPath [
                pkgs.fzf
                pkgs.tmux
              ]
            }
          '';

          meta = {
            description = "A fuzzy tmux session switcher";
            homepage = "https://github.com/mrbananaaa/tmux-sessionizer";
            mainProgram = "tmux-sessionizer";
            platforms = pkgs.lib.platforms.linux;
          };
        };
      }
    );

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

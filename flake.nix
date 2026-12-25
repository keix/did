{
  description = "did — Dating Intelligence Daemon, an AI-native runtime for matching services";

  # One input. did has no Go dependencies and no linked libraries; the build
  # side stays as thin as the daemon.
  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs =
    { self, nixpkgs }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];

      # Avoid flake-utils: genAttrs is all this needs.
      forAllSystems =
        f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});

      version = "0.1.0-dev";
    in
    {
      packages = forAllSystems (pkgs: rec {
        did = pkgs.buildGoModule {
          pname = "did";
          inherit version;

          src = self;

          # The standard library is the whole dependency tree, so there is no
          # module cache to pin.
          vendorHash = null;

          ldflags = [
            "-s"
            "-w"
            "-X main.version=${version}"
          ];

          meta = {
            description = "An AI-native backend for matching services";
            homepage = "https://github.com/keix/did";
            license = nixpkgs.lib.licenses.lgpl21Only;
            mainProgram = "did";
            platforms = nixpkgs.lib.platforms.unix;
          };
        };

        default = did;
      });

      apps = forAllSystems (pkgs: rec {
        did = {
          type = "app";
          program = "${self.packages.${pkgs.system}.did}/bin/did";
        };
        default = did;
      });

      devShells = forAllSystems (pkgs: {
        default = pkgs.mkShell {
          name = "did";

          packages = [
            pkgs.go
            pkgs.gopls
            pkgs.gotools
            pkgs.postgresql
          ];

          # A throwaway cluster under the working tree, so a dev database is
          # `make db` away and never touches the system's PostgreSQL.
          shellHook = ''
            export GOPATH="$PWD/.go"
            export PGDATA="$PWD/.pg/data"
            export PGHOST="$PWD/.pg"
            export PGDATABASE="did"
            export DID_DATABASE_URL="postgres:///did?host=$PGHOST"
            echo "did devShell — $(go version | cut -d' ' -f3), postgresql $(postgres --version | cut -d' ' -f3)"
          '';
        };
      });

      formatter = forAllSystems (pkgs: pkgs.nixfmt-rfc-style);
    };
}

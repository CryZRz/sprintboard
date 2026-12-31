{
  description = "Go dev environment with migrate and sqlc";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = import nixpkgs { inherit system; };
        go-migrate-pg = pkgs.go-migrate.overrideAttrs (old: {
          tags = [ "postgres" ];
        });
      in
      {
        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            go
            sqlc
            go-migrate-pg
          ];
        };
      });
}
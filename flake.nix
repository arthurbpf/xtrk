{
  description = "xtrk - expense tracker for couples";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs = {
    self,
    nixpkgs,
  }: let
    forAllSystems = nixpkgs.lib.genAttrs ["x86_64-linux" "aarch64-linux" "aarch64-darwin"];
    pkgsFor = system: import nixpkgs {inherit system;};
  in {
    packages = forAllSystems (
      system: let
        pkgs = pkgsFor system;
      in {
        default = pkgs.buildGoModule {
          pname = "xtrk";
          version = "0.1.0";
          src = ./.;
          vendorHash = "sha256-6HeUTg8YjDTgpHj0ZCIyikr4yMg2YdVjqC5ddbnrK3M=";
          subPackages = ["cmd/xtrk"];
          meta = with pkgs.lib; {
            description = "Expense tracker for couples";
            homepage = "https://github.com/arthurbpf/xtrk";
            license = licenses.mit;
            mainProgram = "xtrk";
          };
        };
      }
    );

    devShells = forAllSystems (
      system: let
        pkgs = pkgsFor system;
      in {
        default = pkgs.mkShell {
          buildInputs = with pkgs; [
            go
            gopls
            delve
          ];
        };
      }
    );
  };
}

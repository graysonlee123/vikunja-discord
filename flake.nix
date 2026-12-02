{
  description = "Relay Vikunja webhooks to Discord";

  inputs.nixpkgs.url = "github:nixos/nixpkgs?ref=nixos-26.05";

  outputs = {
    self,
    nixpkgs,
  }: let
    systems = ["x86_64-linux" "aarch64-linux"];
    forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
  in {
    packages = forAllSystems (pkgs: {
      default = pkgs.buildGoModule {
        pname = "vikunja-discord";
        version = "0.1.0";
        src = pkgs.lib.cleanSource ./.;
        vendorHash = null;
        ldflags = ["-s" "-w"];
        meta = {
          description = "Relay Vikunja webhooks to Discord";
          mainProgram = "vikunja-discord";
          license = pkgs.lib.licenses.mit;
        };
      };
    });

    devShells = forAllSystems (pkgs: {
      default = pkgs.mkShell {packages = [pkgs.go pkgs.gopls];};
    });

    overlays.default = final: _prev: {
      vikunja-discord = self.packages.${final.stdenv.hostPlatform.system}.default;
    };

    nixosModules.default = import ./module.nix self;
  };
}

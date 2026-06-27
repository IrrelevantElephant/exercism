{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs =
    { self, nixpkgs }:
    let
      system = "x86_64-linux";
      pkgs = import nixpkgs {
        inherit system;
        config = {
          allowUnfree = true;
        };
      };
      allowUnfree = true;
    in
    {
      devShells.${system}.default = pkgs.mkShell {
        name = "exercism-shell";

        packages = with pkgs; [
          go
          exercism
        ];

        shellHook = "";
      };
    };
}

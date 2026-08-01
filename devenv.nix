{pkgs, ...}: {
  languages.go.enable = true;

  packages = with pkgs; [
    git
    gotools
  ];

  git-hooks = {
    enable = true;
    hooks = {
      go-fmt = {
        enable = true;
        entry = "gofmt -w";
        files = "\\.go$";
        pass_filenames = true;
      };
      go-vet = {
        enable = true;
        entry = "go vet ./...";
        files = "\\.go$";
        pass_filenames = false;
      };
    };
  };
}

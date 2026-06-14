{
  pkgs,
  config,
  ...
}: {
  languages.go.enable = true;
  languages.go.version = "1.21";
  languages.go.delve.enable = true;
  languages.go.lsp.enable = true;
}

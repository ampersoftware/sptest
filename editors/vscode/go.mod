// This go.mod keeps the VS Code extension out of the sptest Go module: with it,
// ./... patterns skip this directory (and any .go files npm puts under
// node_modules), and the extension is left out of the module zip `go get`
// downloads. There is no Go code here.
module github.com/ampersoftware/sptest/editors/vscode

go 1.27

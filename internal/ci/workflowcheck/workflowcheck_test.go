package workflowcheck

import (
	"strings"
	"testing"
)

const good = `
name: ok
on: [push, pull_request]
permissions: {}
jobs:
  build:
    runs-on: ubuntu-latest
    permissions:
      contents: read
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
      - uses: ./.github/actions/local
      - run: echo ${{ secrets.GITHUB_TOKEN }}
  matrix:
    strategy:
      matrix:
        os: [ubuntu-latest, windows-latest]
    runs-on: ${{ matrix.os }}
    permissions: {}
    steps:
      - run: echo hi
`

func TestGoodWorkflow(t *testing.T) {
	f, err := Check("good.yml", []byte(good))
	if err != nil {
		t.Fatal(err)
	}
	if len(f) != 0 {
		t.Fatalf("unerwartete Befunde: %v", f)
	}
}

func TestViolations(t *testing.T) {
	cases := map[string]string{
		"Tag statt SHA": `on: push
jobs:
  a:
    runs-on: ubuntu-latest
    permissions: {}
    steps:
      - uses: actions/checkout@v4`,
		"kurzer SHA": `on: push
jobs:
  a:
    runs-on: ubuntu-latest
    permissions: {}
    steps:
      - uses: actions/checkout@3d3c42e`,
		"self-hosted": `on: push
jobs:
  a:
    runs-on: [self-hosted, linux]
    permissions: {}
    steps: [{run: x}]`,
		"Runner-Gruppe": `on: push
jobs:
  a:
    runs-on: {group: intern}
    permissions: {}
    steps: [{run: x}]`,
		"fremdes Label": `on: push
jobs:
  a:
    runs-on: my-box
    permissions: {}
    steps: [{run: x}]`,
		"ohne permissions": `on: push
jobs:
  a:
    runs-on: ubuntu-latest
    steps: [{run: x}]`,
		"Secret bei pull_request": `on: [pull_request]
jobs:
  a:
    runs-on: ubuntu-latest
    permissions: {}
    steps: [{run: "echo ${{ secrets.NVD_API_KEY }}"}]`,
		"Reusable ohne SHA": `on: push
jobs:
  a:
    permissions: {}
    uses: org/repo/.github/workflows/x.yml@main`,
	}
	for name, wf := range cases {
		t.Run(name, func(t *testing.T) {
			f, err := Check("x.yml", []byte(wf))
			if err != nil {
				t.Fatal(err)
			}
			if len(f) == 0 {
				t.Fatalf("Verstoß nicht erkannt")
			}
			for _, x := range f {
				if !strings.HasPrefix(x.String(), "x.yml") {
					t.Fatalf("Befund ohne Datei: %v", x)
				}
			}
		})
	}
}

# Contributing to ip

Thanks for helping! ip is BinX's package for addresses of IPv4 and IPv6, networks, and sets and tables of them.

## Reporting a problem or an idea

Questions and open-ended ideas go to the [discussions board](https://github.com/orgs/binx-lang/discussions), shared by every BinX repository. For a bug or a concrete change, use the issue forms: they ask for what's needed to act on it (the address or the network, what you expected, `binx --version`). Search the issues first; it may already be there. A security problem (an address that is read as another one, a private one that counts as public, a crash or a hang on a hostile text) goes to GitHub's private [Report a vulnerability](https://github.com/binx-packages/ip/security/advisories/new) form, never a public issue.

## Pull requests

Every change comes with a test, and `./test.sh` passes: it runs the tests and requires every line of the package to run. Format with `binx fmt`, and say what changed in the README.

Two rules come before all others. **An address is read as every other program reads it, or not at all**: programs decide with this package who may come in and where a server may connect, and a difference is a hole. And **the package needs no permission**: `binx check --permissions ip.bx` says that nothing reaches the network.

- A change to how texts are read, to sets or to tables also runs against more cases than the repository has: `(cd tools/compare/go && go run . 200000 7) > tests/data/go.txt`, then `binx test tests/go_test.bx --timeout 60000`, and back to the file that was there. `tools/compare/python.py` and `tools/compare/hosts.mjs` do the same with Python and Node.
- IANA adds a special network now and then: `tools/special.py` says at its top how to take the newest lists.
- A change that touches speed comes with the numbers of `bench/run.sh` before and after.

`special/table.bx` and the files of `tests/data/` are written by the programs in `tools/`. Don't edit them by hand.

For anything bigger than a fix, open an issue first. One pull request per change.

Everything else (how to behave, what makes a good change) is in the [BinX contributing guide](https://github.com/binx-lang/compiler/blob/main/CONTRIBUTING.md).

## License of contributions

This repository is licensed under the [Apache License, Version 2.0](LICENSE). By sending a pull request, you agree that your contribution is licensed the same way (section 5 of the license), including its patent grant. Only send code you wrote yourself, or code whose license allows it.

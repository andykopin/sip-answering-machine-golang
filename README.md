# sip-answering-machine-golang
SIP Answering Machine written in Go.

## Usage

A `Makefile` is used for convenience.

### Build
To build the executable file, run:
```bash
make build
```
The binary will be placed in the `bin/` directory.

### Testing
To run the tests, use:
```bash
make test
```

### Linting
To check the code with a linter:
```bash
make lint
```

### SIPp UAC test
To send a test INVITE via [SIPp](https://sipp.sourceforge.net/) UAC scenario:
```bash
make sipp-uac
```
Sends one call (`-m 1`) to `127.0.0.1:5060`. Requires `sipp` to be installed.

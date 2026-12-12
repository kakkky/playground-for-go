# Playground for Go with go-linux

A web playground that compiles a Go program and runs it on a real Linux kernel embedded in the server process with [go-linux](https://github.com/goccy/go-linux).

This project is not affiliated with the Go project or Google.

![Screenshot](docs/screenshot.png)

## Development

```sh
make gen   # generate templ and mock code
make test
make run   # http://localhost:8080
```

## License

The code in this repository is under the MIT license ([LICENSE](LICENSE)).

A server binary built from it is not: go-linux depends on [github.com/goccy/linuxwasm2go](https://github.com/goccy/linuxwasm2go), the Linux kernel and BusyBox translated into Go, which are under GPL-2.0-only. Running the server as a network service carries no obligations, but distributing a built binary does: it has to be distributed on the terms of the GPL-2.0, including the complete corresponding source. See the License section of [go-linux's README](https://github.com/goccy/go-linux#license).

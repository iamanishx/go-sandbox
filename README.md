# contained

A tiny Linux container sandbox built in Go.

## Commands

```bash
# build
go build -o contained ./cmd/contained

# run
sudo ./contained -m ./testroot -u 0 -- /bin/bash

# leave the sandbox
exit
```

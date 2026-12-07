# portcheck

Small command line tool to see which TCP ports are open on a machine. I made it because I kept
opening a full scanner just to check one or two things on my own boxes.

Only use it on machines you own or have permission to test.

## Download

Grab the file for your system from the [Releases](../../releases) page:

- `portcheck-linux-amd64` (works on Kali and most other distros)
- `portcheck-windows-amd64.exe`

On Linux you need to make it executable first:

```
chmod +x portcheck-linux-amd64
```

## Usage

```
./portcheck-linux-amd64 -host 192.168.1.10
./portcheck-linux-amd64 -host scanme.nmap.org -p 20-100
./portcheck-linux-amd64 -host 192.168.1.10 -p 22,80,443 -t 500
```

On Windows:

```
portcheck-windows-amd64.exe -host 192.168.1.10 -p 1-1000
```

| flag    | what it does                          | default  |
|---------|---------------------------------------|----------|
| `-host` | host or IP to check                   | required |
| `-p`    | ports: `80`, `1-1000`, `22,80,443`    | 1-1024   |
| `-t`    | timeout per port in ms                | 800      |
| `-w`    | number of checks running at once      | 100      |

Example output:

```
22/tcp open
80/tcp open

checked 1024 ports in 1.3s
```

## Build it yourself

You need Go 1.21 or newer.

```
go build -o portcheck .
```

## Notes

- TCP connect only, no UDP and no fancy stealth stuff.
- If you get lots of false "closed" results on a slow network, raise `-t`.

## License

MIT

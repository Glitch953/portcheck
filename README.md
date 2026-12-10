# portcheck

A small command line tool that checks which TCP ports are open on a host.
It runs as a single file on Linux and Windows. No install needed.
You can pick the ports, the timeout, and how many checks run at once.

Only use it on machines you own or have permission to test.

## Download

Get the file for your system from the Releases page:

- `portcheck-linux-amd64`
- `portcheck-windows-amd64.exe`

On Linux make it executable first: `chmod +x portcheck-linux-amd64`

## Run

```
./portcheck-linux-amd64 -host 192.168.1.10
./portcheck-linux-amd64 -host 192.168.1.10 -p 22,80,443 -t 500
./portcheck-linux-amd64 -host 192.168.1.10 -p 1-1000 -json
```

On Windows:

```
portcheck-windows-amd64.exe -host 192.168.1.10 -p 1-1000
```

| flag    | what it does                        | default  |
|---------|-------------------------------------|----------|
| `-host` | host or IP to check                 | required |
| `-p`    | ports: `80`, `1-1000`, `22,80,443`  | 1-1024   |
| `-t`    | timeout per port in ms              | 800      |
| `-w`    | how many checks run at once         | 100      |
| `-json` | print the result as JSON            | off      |

## What you see

Open ports are printed from the lowest number to the highest.
If the port is a common one, the service name is printed next to it.
At the end it shows how many ports were checked and how long it took.

```
22/tcp open  ssh
80/tcp open  http
8081/tcp open

checked 1024 ports in 1.3s
```

With `-json` you get the host, the number of ports checked, the time, and the list of open ports.
Each open port has its number, and a service name if it is a known one.

```
{
  "checked": 1024,
  "host": "192.168.1.10",
  "open": [
    { "port": 22, "service": "ssh" },
    { "port": 8081 }
  ],
  "seconds": 1.3
}
```

The service name is only a guess from the port number. The program does not look at what is really running there.


## Notes

- TCP connect only. No UDP.
- If you get many false "closed" results on a slow network, raise `-t`.

## License

MIT

## author

Ahmad Alhalawani

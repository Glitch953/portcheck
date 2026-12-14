# portcheck

Its a smaill cli tool based on go.

## Description

portcheck its a tool based on go its a small too tell you the openports you scan them
on the ip you have its work on linux windows and a one folder install it and run 
you can pick the port and there a timeout after it will be stop working
the result can be printed output a json or a palin text

Only use it on machines you own or have permission to test.

## Screenshots

![portcheck output](screenshots/portcheck.png)

## Getting Started

* Linux or Windows (64 bit)
* Nothing else if you use the release files
* Go 1.21 or newer, only if you want to build it yourself

### Downloading

* Go to the Releases page and download the file for your system:
    * `portcheck-linux-amd64`
    * `portcheck-windows-amd64.exe`
* On Linux:

```
chmod +x portcheck-linux-amd64
```

* Or build it from the source:

```
git clone https://github.com/Glitch953/portcheck.git
cd portcheck
go build -o portcheck .
```

### Executing program

* Check the default ports (1-1024):

```
./portcheck-linux-amd64 -host 192.168.1.10
```

* Check only some ports, with a shorter timeout:

```
./portcheck-linux-amd64 -host 192.168.1.10 -p 22,80,443 -t 500
```

* Check only the common ports (much faster):

```
./portcheck-linux-amd64 -host 192.168.1.10 -p top
```

* Try again 2 times when a port times out (good for slow networks):

```
./portcheck-linux-amd64 -host 192.168.1.10 -p 1-1000 -retry 2
```

* Read banners and save the result to a file:

```
./portcheck-linux-amd64 -host 192.168.1.10 -p top -banner -o result.txt
```

* Print the result as JSON:

```
./portcheck-linux-amd64 -host 192.168.1.10 -p 1-1000 -json
```

On Windows:

```
portcheck-windows-amd64.exe -host 192.168.1.10 -p 1-1000
```

| flag      | what it does                                         | default  |
|-----------|------------------------------------------------------|----------|
| `-host`   | host name or IP to check                             | required |
| `-p`      | ports: `80`, `1-1000`, `22,80,443`, or `top`         | 1-1024   |
| `-t`      | timeout per port in ms                               | 800      |
| `-w`      | how many checks run at once                          | 100      |
| `-retry`  | extra tries when a port times out                    | 0        |
| `-json`   | print the result as JSON                             | off      |
| `-o`      | save the open ports to a text file                   | off      |
| `-banner` | try to read a short banner from open ports           | off      |

Open ports are printed from the lowest number to the highest.
If the port is a common one, the service name is printed next to it.
At the end it shows how many ports were checked and how long it took.

```
22/tcp open  ssh
80/tcp open  http
8081/tcp open

checked 1024 ports in 1.3s
```

A few things to know:

* If you give a name like scanme.nmap.org, it prints the IP it found before it starts.
  If the name can't be found, it stop working.
* `-p top` checks only the common ports that have a service name.
* `-banner` waits up to half a second for each open port. Many services
  (like web servers) say nothing, so there is no banner for them.
* `-retry` only tries again when the connection times out. If the port refuses the
  connection it is really closed, so it is not tried again.
* `-o` saves one open port per line. The messages about the IP and the saved file
  go to stderr, so they don't mix with the JSON.
* The service name is only a guess from the port number. The program does not look
  at what is really running there.

## Help

* To see the list of flags:

```
./portcheck-linux-amd64 -h
```

* Many false "closed" results on a slow network? Raise `-t`, or use `-retry 2`.
* The scan is slow? Raise `-w`, or use `-p top`.
* "couldn't find that host" means the name could not be resolved. Check the spelling
  or try the IP.
* "Permission denied" on Linux means you forgot `chmod +x`.
* This tool does TCP connect only. There is no UDP.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Author

Ahmad Alhalawani

# Installation & Building

## Prerequisites
- [Go](https://go.dev/) (1.18 or later recommended)
- [MongoDB](https://www.mongodb.com/) (running instance)

## Installation

To install `gothctl` to your `$GOPATH/bin`:

```bash
go install github.com/ayush00git/gothctl@latest
```

## Building from Source

To build the binary locally:

```bash
git clone https://github.com/ayush00git/gothctl.git
cd gothctl
go build -o gothctl
```

Make sure your `$GOPATH/bin` is in your system's `PATH`.

## Usage

Run `gothctl` to see available commands:

```bash
gothctl
```

### Start the Server

To start the goth server:

```bash
gothctl serve
```

**Flags:**
- `-p, --port string`: Port on which the goth server listens (default "8080").

Example:
```bash
gothctl serve --port 9090
```

### User Management

`gothctl` allows you to manage users via the `user` command.

#### Create a User

To create a new user interactively:

```bash
gothctl user create
```

You will be prompted to enter:
- **Username** (min 5 chars)
- **Email**
- **Role** (user, admin, super-admin)
- **Password** (min 7 chars)

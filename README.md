# Crash Tester

[![CI](https://github.com/WilliamN06/crash-tester/actions/workflows/ci.yml/badge.svg)](https://github.com/WilliamN06/crash-tester/actions/workflows/ci.yml)

If a command dies halfway and someone runs it again, does the system end up right?

Crash Tester is a Linux command-line tool, written in Go, that answers that question for any command. It kills the command before each change it makes, runs it again, and compares the result with a clean run. You don't write any tests.

It is meant for installers, backups, database migrations, scheduled jobs and setup scripts.

## Example

This script adds a setting once, then leaves a marker so that it won't add it again:

```bash
test -f done || {
  echo "limit=1" >> app.conf
  touch done
}
```

Running it twice is fine. But if it dies between the two steps, the setting is written and the marker is not. The next run adds the setting again and reports success, and nobody is told that `app.conf` is now wrong.

Crash Tester is designed to find that gap by trying every step, including the ones nobody thinks to test.

## How it works

1. **Learn the right result.** Run the command cleanly three times on a throwaway layer over the filesystem. Anything that differs between those runs, such as a timestamp, is not compared.
2. **Check a plain second run.** This separates damage caused by a crash from commands that were never safe to run twice.
3. **Crash at every step.** A step is anything that changes what the next run will find, such as creating, writing, renaming or deleting a file. For each one, start fresh and kill the command and its children just before it.
4. **Run it again and compare.** Check the name, type, content and permissions of every file that changed.
5. **Repeat each finding** five times and report how often it happens.

The real system is never changed, and the network is off unless you turn it on.

## Verdicts

| Verdict | After the second run |
| --- | --- |
| **Wrong** | It says it worked, but a file is missing or different |
| **Stuck** | It fails or hangs until someone cleans up by hand |
| **Leftovers** | The result is right, with extra files left behind |
| **Refuses** | It fails, but the result is already right |
| **Never rerunnable** | The same damage appears without any crash |
| **Right** | It matches the clean run |

Only *wrong* and *stuck* count as problems. The rest are shown as notes or not at all.

## Usage

The interface is designed to need nothing but the command. The [roadmap](#roadmap) shows which parts are in place.

```bash
crashtest run -- ./install.sh
```

| Option | Purpose |
| --- | --- |
| `--setup CMD` | Prepare the starting point once, before any run |
| `--service CMD` | Start a service, such as Postgres, beside each run |
| `--probe CMD` | Compare this command's output too, to see inside a database |
| `--json` | Print the result for a build or another tool |

| Exit code | Meaning |
| --- | --- |
| 0 | Nothing found |
| 1 | The command can end up wrong or stuck |
| 2 | The command could not be tested |

## Roadmap

- [x] Command-line entry point, tests and CI
- [ ] Trace a command and kill it at a chosen step
- [ ] Run on a throwaway filesystem layer
- [ ] Compare endings and give a verdict
- [ ] `crashtest run`
- [ ] Databases, lost replies and Ctrl-C
- [ ] Reports with a standalone script that reproduces the problem

## Building

You need Linux and Go 1.27 or newer.

```bash
git clone https://github.com/WilliamN06/crash-tester.git
cd crash-tester
go build -o bin/crashtest ./cmd/crashtest
go test ./...
```

## Limits

- Linux on x86-64 comes first.
- It simulates a process dying, not a power cut. Data that was written but not yet saved to disk is out of scope.
- Changes made through memory-mapped files can't be seen, so those files are listed instead of judged.

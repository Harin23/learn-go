# Setup

About 15 minutes. You need Go, an editor and Git. Claude Code is optional, and gives you code reviews.

## 1. Go

Get the installer from <https://go.dev/dl/>, then check it in a **new** terminal:

```bash
go version
```

You need **1.26 or later**. Package managers such as `apt` often carry an older version. If yours is 1.21 or later, that's fine: Go sees which version this course needs, and downloads it the first time you run something.

## 2. An editor

- **VS Code or Cursor:** install the **Go** extension (by the Go team at Google), open any `.go` file, and say yes when it offers to install its tools.
- **GoLand** works without setup.

Check that saving a file formats it. That one setting saves you from every formatting complaint in this course.

Open the **course folder** itself, not a folder inside it. The editor needs to see `go.mod`.

## 3. The race detector (needed from Module 8)

`go test -race` needs a C compiler, except on macOS:

| System | What to install |
|---|---|
| macOS | Nothing |
| Ubuntu or Debian | `sudo apt install build-essential` |
| Windows | A recent MinGW-w64 GCC, or use WSL and follow the Ubuntu line |

Without it, the grader still works. It says so, and only catches races by their effects.

## 4. Claude Code (optional, for reviews)

The first 70 points of each module need only Go. The other 30 come from a review, by Claude Code, a teacher or a friend with the rubric. Claude Code needs a paid Claude plan or an API account.

```bash
curl -fsSL https://claude.ai/install.sh | bash     # macOS, Linux, WSL
irm https://claude.ai/install.ps1 | iex            # Windows PowerShell
```

These commands come from the [official quickstart](https://code.claude.com/docs/en/quickstart), so look there if they've changed. Then start it **from the course folder**, or it won't find `/grade`:

```bash
cd learn-go
claude
```

It asks whether you trust the folder. Say yes, or some of the course's settings won't load. In this folder, Claude is a teacher: it can't edit your coursework, and it won't give you solutions.

## 5. Check that it all works

```bash
go run ./modules/01-hello-values/lab1-welcome
go run ./grade 1
```

The first prints some empty lines, because you haven't written anything yet. The second shows a row of ✘ and `Autograder 0/70`. Perfect: that's your starting point.

## 6. Keep your work in Git

```bash
git init
git add .
git commit -m "Start learn-go"
```

Commit after every lab. If the repo is on GitHub, every push to `main` is graded there too: see [Scores on GitHub](grading.md#scores-on-github).

## If something's wrong

| You see | Try |
|---|---|
| `go: command not found` | Open a new terminal. If that doesn't help, Go's `bin` folder isn't on your `PATH`: see <https://go.dev/doc/install> |
| `go: cannot find main module` | You're outside the course folder |
| `grade: run this from inside the course folder` | The same |
| The editor marks every import red | Open the folder that contains `go.mod` |
| `-race requires cgo` | Step 3 |
| Claude Code says every command is blocked | It can't find Go. Check that `go version` works in the same terminal, then restart Claude Code |
| `/grade` isn't found | Leave Claude Code, `cd` to the course folder, and start it again |

**Next:** [Module 1](../modules/01-hello-values/README.md)

# Module 9: Channels, select and context

**Time:** about 3 hours · **Notes:** [notes.md](notes.md) · **Video:** [3 minutes](https://github.com/Harin23/learn-go/releases/download/lectures/go-09-channels-select-and-context.mp4) · **Before this:** Module 8

> **Day 9.** Prizes travel on conveyor belts, several staff serve one queue, and customers who've waited too long walk off. Time to let goroutines talk to each other.

This is the hardest module of the course. Take your time with the notes, and draw boxes and arrows if it helps.

## You'll be able to

- Send values between goroutines with channels, and know who closes them
- Wait for whichever happens first with `select`
- Add timeouts, and cancel work with `context`
- Limit how much runs at once with a worker pool

## Lab 1: The conveyor belt (`lab1-conveyor/`)

```bash
go run ./modules/09-channels/lab1-conveyor
```

- [ ] `Load` puts items on a belt, then closes it
- [ ] `Unload` takes everything off until the belt is closed
- [ ] `Merge` combines several belts into one

## Lab 2: The service desk (`lab2-service-desk/`)

- [ ] `WaitForCoin` gives up when the customer is out of patience
- [ ] `Fastest` returns the first answer and tells everyone else to stop, like `Promise.race` with clean-up
- [ ] `ServeAll` handles a queue with a fixed number of workers

If a test says **"deadlock: main bubble goroutine has exited but blocked goroutines remain"**, one of your goroutines is stuck on a channel that nobody is using any more. That's a leak. See notes §6.

## Check your work

```bash
go test -race ./modules/09-channels/...
go run ./grade 9
```

Then [answers.md](answers.md) and `/grade 9`.

## Review rubric (30 points)

| Points | What earns them |
|---|---|
| 5 | Only the sending side closes a channel, and exactly once |
| 5 | Channel directions (`<-chan`, `chan<-`) are used in function signatures |
| 5 | `cancel` is always called, normally with `defer` |
| 15 | [answers.md](answers.md): 5 points per question |

## Exit criteria

- [ ] You can say what happens when you send to, receive from, and close: an open channel, a closed one, and a nil one
- [ ] You can explain how `Fastest` avoids leaking goroutines
- [ ] `go run ./grade 9` shows at least 50/70

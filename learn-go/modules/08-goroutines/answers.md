# Module 8 answers

Two to four sentences each, in your own words.

**1. `count++` is safe in Node but not when 1000 goroutines do it. Why?**

Your answer:

**2. In `RunAll`, every goroutine writes to the same slice, but there's no mutex. Why is that safe? What change would make it unsafe?**

Your answer:

**3. Suppose `Transfer` called `Withdraw` and then `Deposit`, and each one locks properly. The race detector is silent. What's still wrong?**

Your answer:

package main

import (
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// synctest.Test runs its function with a fake clock: time.Sleep returns at once,
// but time.Now moves forward as if you had waited. It also fails if a goroutine
// is left behind.

func TestRunAllResults(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var machines []func() int
		var want []int
		for i := range 20 {
			want = append(want, i*10)
			machines = append(machines, func() int {
				time.Sleep(time.Duration(20-i) * time.Millisecond) // the first finishes last
				return i * 10
			})
		}
		if got := RunAll(machines); !slices.Equal(got, want) {
			t.Errorf("got  %v\nwant %v", got, want)
		}
		if got := RunAll(nil); len(got) != 0 {
			t.Errorf("RunAll(nil) = %v, want an empty result", got)
		}
	})
}

func TestRunAllAtTheSameTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		machine := func() int { time.Sleep(time.Second); return 1 }
		start := time.Now()
		got := RunAll([]func() int{machine, machine, machine, machine, machine})
		if !slices.Equal(got, []int{1, 1, 1, 1, 1}) {
			t.Errorf("got %v, want [1 1 1 1 1] (did you wait for everyone?)", got)
		}
		if took := time.Since(start); took != time.Second {
			t.Errorf("five 1-second machines took %v, want 1s", took)
		}
	})
}

func TestBootAll(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		errFuse, errMouse := errors.New("blown fuse"), errors.New("mouse in the wiring")
		booted := make(chan string, 10)
		boot := func(name string) error {
			time.Sleep(time.Second)
			booted <- name
			switch name {
			case "B":
				time.Sleep(time.Second)
				return errFuse
			case "D":
				return errMouse
			}
			return nil
		}

		if err := BootAll([]string{"A", "C"}, boot); err != nil {
			t.Errorf("everything worked, but got error: %v", err)
		}
		start := time.Now()
		err := BootAll([]string{"A", "B", "C", "D"}, boot)
		if !errors.Is(err, errFuse) || !errors.Is(err, errMouse) {
			t.Fatalf("got %v, want both errors (wrapped with %%w)", err)
		}
		if want := "B: blown fuse\nD: mouse in the wiring"; err.Error() != want {
			t.Errorf("error text\n got:\n%s\nwant:\n%s", err, want)
		}
		if took := time.Since(start); took != 2*time.Second {
			t.Errorf("took %v, want 2s: everything should boot at the same time", took)
		}
		if n := len(booted); n != 6 {
			t.Errorf("%d machines were booted in total, want 6: a failure shouldn't stop the others", n)
		}
	})
}

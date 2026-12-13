package database

import "testing"

func TestPipeNameFromInfo(t *testing.T) {
	stopped := "Instance pipe name:\r\nState: Stopped\r\n"
	if got := pipeNameFromInfo(stopped); got != "" {
		t.Fatalf("stopped pipe = %q", got)
	}

	running := "State: Running\r\nInstance pipe name: np:\\\\.\\pipe\\LOCALDB#ABC\\tsql\\query\r\n"
	got := pipeNameFromInfo(running)
	if got != `np:\\.\pipe\LOCALDB#ABC\tsql\query` {
		t.Fatalf("pipe = %q", got)
	}
}

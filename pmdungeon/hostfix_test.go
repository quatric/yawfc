package main

import "testing"

func TestDropExtraHosts(t *testing.T) {
	in := "POST /ac HTTP/1.1\r\nHost: naswii.pokewii.net\r\nUser-Agent: RVL SDK/1.0\r\nHost: naswii.pokewii.net:81\r\nContent-Length: 4\r\n\r\nbody"
	want := "POST /ac HTTP/1.1\r\nHost: naswii.pokewii.net\r\nUser-Agent: RVL SDK/1.0\r\nContent-Length: 4\r\n\r\nbody"
	if got := string(dropExtraHosts([]byte(in))); got != want {
		t.Errorf("got %q", got)
	}
	if got := string(dropExtraHosts([]byte("GET / HTTP/1.1\r\n"))); got != "GET / HTTP/1.1\r\n" {
		t.Errorf("incomplete head changed: %q", got)
	}
}

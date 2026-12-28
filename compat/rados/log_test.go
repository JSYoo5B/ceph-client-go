package rados

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/JSYoo5B/ceph-client-go/compat/common/log"
)

type closingSession struct {
	session
	err error
}

func (s closingSession) Close() error { return s.err }

func TestShutdownLogging(t *testing.T) {
	defer log.SetWarnf(nil)
	defer log.SetDebugf(nil)
	var warning, debug string
	c := &Conn{client: closingSession{err: errors.New("private details")}}
	log.SetWarnf(func(format string, v ...interface{}) {
		c.Shutdown()
		log.SetWarnf(nil)
		warning = fmt.Sprintf(format, v...)
	})
	log.SetDebugf(func(format string, v ...interface{}) { debug = fmt.Sprintf(format, v...) })
	c.Shutdown()
	if warning == "" || strings.Contains(warning, "private") || debug != "" {
		t.Fatal(warning, debug)
	}
	c.Shutdown()
	if debug != "" {
		t.Fatal(debug)
	}
	c.client = closingSession{}
	c.Shutdown()
	if debug == "" {
		t.Fatal("missing close event")
	}
}

func TestConcurrentLogReplacement(t *testing.T) {
	defer log.SetDebugf(nil)
	var group sync.WaitGroup
	for range 10 {
		group.Go(func() {
			log.SetDebugf(func(string, ...interface{}) {})
			c := &Conn{client: closingSession{}}
			c.Shutdown()
			log.SetDebugf(nil)
		})
	}
	group.Wait()
}

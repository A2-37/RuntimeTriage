package rules

import (
	"github.com/CristianFPS101/RuntimeTriage/internal/config"
	"github.com/CristianFPS101/RuntimeTriage/internal/probe"
	"testing"
)

func TestParallelBunLockfiles(t *testing.T) {
	var c config.Config
	c.Add("bun.lock", nil)
	expect(t, Managers(c, probe.Snapshot{}), "JS004", Pass)
	c.Add("bun.lockb", nil)
	expect(t, Managers(c, probe.Snapshot{}), "JS004", Warning)
}

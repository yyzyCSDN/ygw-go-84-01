package flood

import (
	"sort"
	"strconv"
	"strings"

	"github.com/cespare/xxhash/v2"
)

type GateCommand struct {
	GateID  string
	Opening int
}

func buildSequence(gateIDs []string, target int) []GateCommand {
	ids := append([]string{}, gateIDs...)
	sort.Strings(ids)
	count := target
	if count < 0 {
		count = 0
	}
	if count > len(ids) {
		count = len(ids)
	}
	cmds := make([]GateCommand, 0, len(ids))
	for i, id := range ids {
		opening := 0
		if i < count {
			opening = 100
		}
		cmds = append(cmds, GateCommand{GateID: id, Opening: opening})
	}
	return cmds
}

func sequenceHash(cmds []GateCommand) uint64 {
	var b strings.Builder
	for _, c := range cmds {
		b.WriteString(c.GateID)
		b.WriteByte(0)
		b.WriteString(strconv.Itoa(c.Opening))
		b.WriteByte(1)
	}
	return xxhash.Sum64String(b.String())
}

package machine

import (
	"encoding/binary"
	"fmt"

	"github.com/panochko/cpu/internal/isa"
)

// Direct-mapped cache parameters.
const (
	cacheLines  = 64
	lineWords   = 4
	memoryDelay = 10 // cycles per word
)

type cacheLine struct {
	valid bool
	tag   uint32
	data  [lineWords]uint32
}

// CacheStats holds access counters.
type CacheStats struct {
	ReadHits, ReadMisses, Writes, StallTicks int
}

// cache is the cache controller together with a single-port memory.
// Write policy: write-through, no write-allocate.
type cache struct {
	enabled bool
	mem     []byte
	lines   [cacheLines]cacheLine
	wait    int // cycles already spent on the current access
	filling bool
	stats   CacheStats
}

// split divides an address into tag, line index and word index within the line.
func split(addr uint32) (uint32, uint32, uint32) {
	return addr >> 10, addr >> 4 & 0x3F, addr >> 2 & 0x3
}

func (c *cache) check(addr uint32) error {
	if addr%isa.WordSize != 0 || addr > isa.MemorySize-isa.WordSize {
		return fmt.Errorf("invalid address %#x", addr)
	}
	return nil
}

func (c *cache) load(addr uint32) uint32 { return binary.LittleEndian.Uint32(c.mem[addr:]) }

// read performs one read cycle. ready=false means the CPU must wait.
// It returns the value, a ready flag and an event description.
func (c *cache) read(addr uint32) (uint32, bool, string) {
	if !c.enabled {
		c.wait++
		if c.wait < memoryDelay {
			c.stats.StallTicks++
			return 0, false, fmt.Sprintf("MEM read %d/%d", c.wait, memoryDelay)
		}
		c.wait = 0
		return c.load(addr), true, "MEM read done"
	}
	tag, index, word := split(addr)
	line := &c.lines[index]
	if !c.filling && line.valid && line.tag == tag {
		c.stats.ReadHits++
		return line.data[word], true, fmt.Sprintf("HIT line %d", index)
	}
	if !c.filling {
		c.filling, line.valid, c.wait = true, false, 0
		c.stats.ReadMisses++
	}
	c.wait++
	c.stats.StallTicks++
	n := (c.wait - 1) / memoryDelay // index of the word being loaded
	event := fmt.Sprintf("MISS line %d: word %d, tick %d/%d", index, n, (c.wait-1)%memoryDelay+1, memoryDelay)
	if c.wait%memoryDelay == 0 {
		base := addr &^ uint32(lineWords*isa.WordSize-1)
		line.data[n] = c.load(base + uint32(n)*isa.WordSize)
	}
	if c.wait == lineWords*memoryDelay {
		line.valid, line.tag, c.filling, c.wait = true, tag, false, 0
		// the next access will find the line, but it is the same read
		c.stats.ReadHits--
	}
	return 0, false, event
}

// write performs one write cycle.
func (c *cache) write(addr, value uint32) (bool, string) {
	c.wait++
	if c.wait < memoryDelay {
		c.stats.StallTicks++
		return false, fmt.Sprintf("WRITE-THROUGH %d/%d", c.wait, memoryDelay)
	}
	c.wait = 0
	c.stats.Writes++
	binary.LittleEndian.PutUint32(c.mem[addr:], value)
	tag, index, word := split(addr)
	if line := &c.lines[index]; c.enabled && line.valid && line.tag == tag {
		line.data[word] = value
		return true, fmt.Sprintf("WRITE done, line %d updated", index)
	}
	return true, "WRITE done"
}

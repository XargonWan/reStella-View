package main

// -trace: CPU byte/word reads and DMAs in a frame window, from the RetroXR/snes9x fork's read trace
// (retro_restella_trace_*). One PC reading a long run of ROM is a text printer or decompressor.

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/XargonWan/reStella-View/client/internal/libretro"
)

var (
	traceSpec  string
	traceFrom  = -1
	traceTo    = -1
	traceLo    uint32
	traceHi    uint32 = 0xFFFFFF
	traceOut   *bufio.Writer
	traceFile  *os.File
	traceStats = map[uint32]*pcStat{}
)

type pcStat struct {
	n        int
	min, max uint32 // ROM offsets
}

func init() {
	flag.StringVar(&traceSpec, "trace", "", "record CPU/DMA reads F1-F2[:LO-HI] (frames, hex bus range) to trace.tsv + trace-summary.txt; needs the RetroXR/snes9x fork with retro_restella_trace_*")
	startHooks = append(startHooks, func(*libretro.Core) {
		if traceSpec == "" {
			return
		}
		if err := parseTrace(traceSpec); err != nil {
			fmt.Println(err)
			os.Exit(2)
		}
	})
	beforeHooks = append(beforeHooks, traceStart)
	afterHooks = append(afterHooks, func(c *libretro.Core, i int, out string, _ bool) { traceDrain(c, i, out) })
}

// parseTrace reads "F1-F2[:LO-HI]" (frames, hex 24-bit bus addresses).
func parseTrace(spec string) error {
	fr, ar, hasAddr := strings.Cut(spec, ":")
	a, b, ok := strings.Cut(fr, "-")
	f1, e1 := strconv.Atoi(a)
	f2, e2 := strconv.Atoi(b)
	if !ok || e1 != nil || e2 != nil || f2 < f1 {
		return fmt.Errorf("bad -trace frames %q (want F1-F2)", fr)
	}
	traceFrom, traceTo = f1, f2
	if hasAddr {
		lo, hi, ok := strings.Cut(ar, "-")
		l, e1 := strconv.ParseUint(lo, 16, 32)
		h, e2 := strconv.ParseUint(hi, 16, 32)
		if !ok || e1 != nil || e2 != nil || h < l {
			return fmt.Errorf("bad -trace range %q (want LO-HI hex)", ar)
		}
		traceLo, traceHi = uint32(l), uint32(h)
	}
	return nil
}

func traceStart(c *libretro.Core, i int, out string) {
	if i != traceFrom {
		return
	}
	if err := c.TraceSet(traceLo, traceHi, true); err != nil {
		fmt.Println("trace:", err)
		traceFrom, traceTo = -1, -1
		return
	}
	traceFile, _ = os.Create(filepath.Join(out, "trace.tsv"))
	traceOut = bufio.NewWriter(traceFile)
	fmt.Fprintln(traceOut, "frame\tkind\tpc\taddr\trom_off")
}

func traceDrain(c *libretro.Core, i int, out string) {
	if traceOut == nil {
		return
	}
	recs, lost, _ := c.TraceTake()
	if lost > 0 {
		fmt.Printf("frame %d trace: %d records lost (ring full; narrow the range)\n", i, lost)
	}
	for _, r := range recs {
		off := "-"
		if r.Off != 0xFFFFFFFF {
			off = fmt.Sprintf("%06X", r.Off)
		}
		if r.Kind&3 == 2 {
			fmt.Fprintf(traceOut, "%d\tdma21%02X\t%d\t%06X\t%s\n", i, r.Kind>>8&0xFF, r.PC, r.Addr, off)
			continue
		}
		fmt.Fprintf(traceOut, "%d\t%s\t%06X\t%06X\t%s\n", i, map[uint32]string{0: "rb", 1: "rw"}[r.Kind&3], r.PC, r.Addr, off)
		if r.Off != 0xFFFFFFFF {
			st := traceStats[r.PC]
			if st == nil {
				st = &pcStat{min: r.Off, max: r.Off}
				traceStats[r.PC] = st
			}
			st.n++
			st.min, st.max = min(st.min, r.Off), max(st.max, r.Off)
		}
	}
	if i >= traceTo {
		_ = c.TraceSet(0, 0, false)
		traceOut.Flush()
		traceFile.Close()
		traceOut = nil
		writeTraceSummary(filepath.Join(out, "trace-summary.txt"))
	}
}

// writeTraceSummary lists, per reading instruction, how many ROM bytes it read and the ROM offset span.
func writeTraceSummary(path string) {
	pcs := make([]uint32, 0, len(traceStats))
	for pc := range traceStats {
		pcs = append(pcs, pc)
	}
	sort.Slice(pcs, func(a, b int) bool { return traceStats[pcs[a]].n > traceStats[pcs[b]].n })
	f, err := os.Create(path)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintln(f, "pc\treads\trom_min\trom_max")
	for _, pc := range pcs {
		st := traceStats[pc]
		fmt.Fprintf(f, "%06X\t%d\t%06X\t%06X\n", pc, st.n, st.min, st.max)
	}
}

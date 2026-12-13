# Signal accounting for the three schemes

Every signal has exactly one source. Notation: **DP** = datapath.svg, **CU** = control_unit.svg, **CA** = cache.svg.
Microinstruction fields (the only source of most control signals): `a, b, alu, latch, reg, spec, dr, mem, out, seq, addr`.

## 1. Control signals (red dashed): 35 rows

| # | Signal | Source (one) | Destination | Seen on | Meaning |
|---|--------|--------------|-------------|---------|---------|
| 1 | sel_a | field `a` | mux a | DP | 0 / registers / pc / dr |
| 2 | sel_b | field `b` | mux b | DP | dr / br / 0 / 4 / neutral |
| 3 | alu_op | field `alu` | ALU | DP | add / sub / "by opcode" (then ir.opcode picks the operation) |
| 4 | sel_reg | field `reg` | rsel | DP | spec.reg / 6 (sp) / ir.spec1.reg |
| 5 | sel_bus | field `dr` | bus mux | DP | alu / read data / input port |
| 6 | wr_reg | latch bit lReg | registers | DP | write register file |
| 7 | wr_dr | latch bit lDR | dr | DP | |
| 8 | wr_ar | latch bit lAR | ar | DP, CA (ar is drawn on both) | |
| 9 | wr_br | latch bit lBR | br | DP | |
| 10 | wr_flags | latch bit lFlags | nzvc | DP | |
| 11 | inc_pc | latch bit lPCInc | pc mux select (DP) and 3rd input of `or` (CU) | DP, CU | pc <- pc+4 |
| 12 | wr_pc | `or` gate in CU (= pc_load or inc_pc or (pc_cond and taken)) | pc | DP, CU | write pc |
| 13 | rd | field `mem` = read | cache fsm | DP (as "rd, wr"), CA | memory read request |
| 14 | wr | field `mem` = write | cache fsm | DP (as "rd, wr"), CA | memory write request |
| 15 | in | port read (field `dr` = port) | input port | DP | |
| 16 | out | field `out` | output port | DP | writes br to the port |
| 17 | ready | cache fsm | mpc clock enable (CU); also output of cache block (DP) | CA, DP, CU | answer is ready, microprogram may continue |
| 18 | wr_ir | latch bit lIR | ir | CU | |
| 19 | sel_spec | field `spec` | spec mux | CU | ir.spec1 / ir.spec2 / dr[31:24] |
| 20 | wr_spec | latch bit lSpec | spec | CU | |
| 21 | wr_cnt | latch bit lCntLoad | cnt | CU | cnt <- spec |
| 22 | dec_cnt | latch bit lCntDec | cnt | CU | cnt <- cnt - 1 |
| 23 | pc_cond | latch bit lPCCond | `and` | CU | "load pc if condition holds" |
| 24 | pc_load | latch bit lPC | `or` | CU | unconditional load of pc |
| 25 | kind | next address logic | dispatch rom | CU | which table: opcode / src / dst |
| 26 | sel_next | next address logic | next mux | CU | which of the 4 inputs |
| 27 | wr_ra | next address logic (seq = src or dst: a call) | mra | CU | mra <- mpc+1 |
| 28 | we_tag | cache fsm | tag store | CA | write valid=1 and tag on a fill |
| 29 | we_data | cache fsm | data | CA | write one word of the line |
| 30 | fill | cache fsm | both muxes in CA (fword mux and data-in mux) | CA | 1 = line fill is running |
| 31 | mem_rd | cache fsm | memory | CA | |
| 32 | mem_wr | cache fsm | memory | CA | |
| 33 | mem_done | memory | cache fsm | CA | word transferred (10 ticks) |
| 34 | next_word | cache fsm | word cnt | CA | count up |
| 35 | last | word cnt | cache fsm | CA | counter reached word 3 |

(35 rows = every red label on the three schemes; "rd, wr" on DP is rows 13 and 14.)

The red bundle "control signals to datapath and cache" on CU is the set of rows 1-11, 13-16 coming from the microinstruction fields. Nothing else leaves the fields except `seq`, `addr`, `pc_cond`, `pc_load`, `inc_pc` (drawn separately) and the latch bits of rows 18-22.

## 2. Data nets (black, named): one source, every name is the same net on each scheme

| Net | Source | Destinations | Seen on |
|-----|--------|--------------|---------|
| alu | ALU output | registers, pc mux, bus mux, ar (DP); ir (CU); ar (CA) | DP, CU, CA |
| dr | dr register | mux a, mux b, cache write data (DP); dr[31:24] to spec mux (CU); write data (CA) | DP, CU (top byte), CA |
| br | br register | mux b, output port | DP |
| ar | ar register | cache (address) | DP, CA (tag/index/word fields) |
| read data | word mux of the cache | bus mux (then dr or br) | DP, CA |
| nzvc | flags register | condition check | DP, CU |
| ir.opcode | ir opcode field | alu_op decode and neutral (DP); dispatch rom, condition (CU) | DP, CU |
| ir.spec1.reg | register field of ir.spec1 | rsel | CU -> DP |
| spec.reg | register field of spec | rsel | CU -> DP |
| flags, carry in | ALU / nzvc | nzvc / ALU | DP only (internal) |
| spec, spec.mode | spec register | dispatch rom (mode), next address logic, cnt | CU only |
| cnt | cnt register | next address logic | CU only |
| addr | field `addr` | next mux (jump) | CU only |
| seq | field `seq` | next address logic | CU only |

## 3. Elements

**Datapath:** rsel (picks the register number), registers (r0-r5, sp, fp), mux pc (alu / pc+4), pc, +4 (own incrementer, so fetch can advance pc while the ALU is busy), bus mux (alu / read data / input port), dr, ar, br, mux a, mux b, neutral (0 for addn, 1 for muln, by ir.opcode), ALU, nzvc, cache+memory block, input port, output port.

**Why pc goes into mux a:** it is not for jumps (a jump loads pc from br). It is used twice: `AR<-PC` at the start of the fetch (the address of the next instruction) and `DR<-PC` in `call` (the return address is pushed to the stack).

**Control unit:** ir (opcode, spec1, spec2), spec mux, spec, cnt, dispatch rom, next mux, mra, +1, mpc, microprogram memory, microinstruction fields, next address logic, condition check, and, or.

**Cache:** ar fields (tag, index, word), tag store, data, comparator `=`, and, word mux 4:1, cache fsm, word cnt, fword mux, fill mux (data-in), memory, dr.

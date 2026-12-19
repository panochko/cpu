# Lab Assignment No. 4. Experiment

- Panochko Anton Vasilyevich, P3211
- Variant:

```text
lisp | cisc | neum | mc | stream | port | pstr | cache | alg3
```

Implemented in Go (agreed with the instructor), standard library only, no multithreading. Code comments are in English.

## Backus-Naur Form

Syntax of the input language (extended Backus-Naur form); semantics and primitives are in the [Language](#language) section.

```ebnf
program  ::= { form }
form     ::= defun | expr
defun    ::= "(" "defun" symbol "(" { symbol } ")" expr { expr } ")"
expr     ::= number | char | string | symbol | list
list     ::= "(" "setq" symbol expr ")"
           | "(" "if" expr expr [ expr ] ")"
           | "(" "while" expr { expr } ")"
           | "(" "progn" { expr } ")"
           | "(" "let" "(" { "(" symbol expr ")" } ")" { expr } ")"
           | "(" "array" number ")"
           | "(" operator { expr } ")"
           | "(" symbol { expr } ")"          ; function call
operator ::= "+" | "-" | "*" | "/" | "mod" | "mulh" | "shr"
           | "logand" | "logior" | "logxor"
           | "=" | "/=" | "<" | "<=" | ">" | ">=" | "and" | "or" | "not"
           | "load" | "store" | "add64" | "sub64" | "read-char" | "print-char"
number   ::= [ "-" ] digit { digit } | "0x" hexdigit { hexdigit }
char     ::= "#\\" ( symbolchar | "newline" | "space" | "tab" )
string   ::= '"' { stringchar | "\\n" | '\\"' | "\\\\" } '"'
comment  ::= ";" { any } newline
symbol   ::= symbolchar { symbolchar | digit }
digit    ::= "0" | ... | "9"
hexdigit ::= digit | "a" | ... | "f" | "A" | ... | "F"
```

## Contents

1. [Backus-Naur Form](#backus-naur-form)
2. [Quick start](#quick-start)
3. [How it all works](#how-it-all-works)
4. [Language](#language)
5. [Memory organization](#memory-organization)
6. [Instruction set](#instruction-set)
7. [Translator](#translator)
8. [Processor model and diagrams](#processor-model)
9. [Microcode](#microcode)
10. [Testing](#testing)
11. [Weak spots and how they are handled](#weak-spots-and-how-they-are-handled)

## Quick start

```sh
go build ./...                                     # build
go test -v -run '^TestGolden$' .                   # golden tests, one line per test
go test ./...                                      # all tests
go run ./cmd/translator examples/factorial.lisp /tmp/f.bin     # Lisp -> binary + listing /tmp/f.bin.lst
go run ./cmd/machine /tmp/f.bin                    # run the model; program output to stdout, summary to stderr
go run ./cmd/machine -log run.log -head 50 -tail 20 /tmp/f.bin # tick log
go run ./cmd/machine -no-cache /tmp/f.bin          # same without the cache (for comparison)
go run ./cmd/machine -microcode                    # print the microprogram memory
```

If the program reads input: `go run ./cmd/machine prog.bin input.txt`.

### Running your own programs locally

Any `.lisp` file is translated and run like this (program output goes to the terminal, assembly to the `.lst` file):

```sh
go run ./cmd/translator examples/prime.lisp /tmp/p.bin && go run ./cmd/machine /tmp/p.bin
cat /tmp/p.bin.lst                       # generated assembly: address, machine words, mnemonic, source expression
go run ./cmd/machine -log /tmp/p.log -head 40 /tmp/p.bin   # tick log (microinstructions, registers, cache)
```

Examples to experiment with: [square](examples/square.lisp) (square), [prime](examples/prime.lisp) (is the number prime), [gcd](examples/gcd.lisp) (GCD, recursion), [sum](examples/sum.lisp) (sum of 1..100 in a loop), [factorial](examples/factorial.lisp), [echo_sq](examples/echo_sq.lisp) (reads a number from `echo_sq.txt` and prints its square: `go run ./cmd/machine /tmp/e.bin examples/echo_sq.txt`).

## How it all works

```text
 examples/x.lisp --translator--> x.bin (memory: code + data) + x.bin.lst (listing)
                                     |
 input.txt ------------------------> machine (Tick() tick by tick) --> stdout (port 1), log, summary
```

| Directory / file | What it does |
|---|---|
| [cmd/translator](cmd/translator/main.go) | translator CLI: `translator <source.lisp> <target.bin>` |
| [cmd/machine](cmd/machine/main.go) | model CLI: `machine [flags] <code.bin> [input.txt]` |
| [internal/isa](internal/isa/isa.go) | ISA description: opcodes, addressing modes, registers, instruction encoding and decoding |
| [internal/translator/parser.go](internal/translator/parser.go) | text to S-expressions |
| [internal/translator/translator.go](internal/translator/translator.go) | collecting functions and variables, inserting the needed functions from `prelude.lisp`, linking |
| [internal/translator/codegen.go](internal/translator/codegen.go) | tree walk, instruction generation (`genExpr`, `genCall`, `genIf`, `genWhile`, etc.) |
| [internal/translator/prelude.lisp](internal/translator/prelude.lisp) | standard library written in the language itself: `print-str`, `read-line`, `read-int`, `print-int`, `print-hex` |
| [internal/machine/machine.go](internal/machine/machine.go) | `DataPath` and `Control Unit`: `Tick()`, `latch()`, `sequence()`, `alu()` |
| [internal/machine/microcode.go](internal/machine/microcode.go) | microprogram memory (`buildROM`) and dispatch tables |
| [internal/machine/cache.go](internal/machine/cache.go) | cache and memory: `read()`, `write()` with bitwise address decoding |
| [internal/machine/run.go](internal/machine/run.go), [trace.go](internal/machine/trace.go) | simulation loop and tick log |
| [golden/](golden) | reference outputs: one YAML per test |
| [golden_test.go](golden_test.go), [yaml_test.go](yaml_test.go) | golden test runner (and `-update`) and a mini YAML parser |
| [docs/](docs) | diagrams (`datapath.svg`, `control_unit.svg`, `cache.svg`), microcode, language description |

The three diagrams are connected as follows: the **Control Unit** reads a microinstruction and issues signals to the **DataPath** and the **cache controller**; the DataPath gives the Control Unit `IR`, `DR[31:24]` and the `NZVC` flags; the cache gives `ready` (the clock enable for `mPC` and all registers) and the word that was read. There are no signals that appear "out of nowhere" in the diagrams: every arrow is labeled and described in the signal table below.

## Language

The grammar is given at the beginning of the document. A Lisp-like language: everything is an expression, there are no types (a single 32-bit word), recursion and top-level functions are supported, strings are `pstr`. The same information is in [docs/language.md](docs/language.md).

### Semantics

- **Evaluation strategy:** strict (call-by-value), arguments are evaluated left to right. `if`, `and`, `or` evaluate only the branches they need.
- **Everything is an expression** and has a value:
  - `setq` and `store` return the assigned value;
  - `if` without a third argument gives 0 in the false branch;
  - `progn`, `let` and a function return the value of the last expression;
  - `while` returns the value of the body on the last iteration, or 0;
  - `and` returns 0 or the value of the last argument, `or` returns the first nonzero value or 0;
  - comparisons and `not` return 1 or 0.
- **Scoping:** lexical. Locals are function parameters and names bound by `let` (which binds sequentially, like `let*`). Any other name that has a `setq` is a global variable with initial value 0.
- **Typing:** none, everything is a 32-bit word. Numbers, characters and addresses are not distinguished, and array bounds are not checked.
- **Literals:** integers (decimal and `0x`), characters (`#\a`), strings (the value is the address of a `pstr`).
- **Functions:** top level only, recursion is supported, functions are not values.
- `(+ a b c …)` and `(* a b c …)` accept up to 255 arguments.

Library written in the language itself ([prelude.lisp](internal/translator/prelude.lisp)): `print-str`, `read-line`, `read-int`, `print-int`, `print-hex`. Only the functions that are called end up in the binary.

`read-int` consumes the delimiter after the number, so the last number in the input must be followed by a newline.

## Memory organization

```text
       Registers                      Memory (64 KiB, shared, von Neumann)
+----------------------+        +----------------------------------+
| R0     result        |        | 0000 : main code, then halt      |
| R1     second operand|        |      : function code             |
| R2-R5  free          |        |      : global variables          |
| SP     stack top     |        |      : pstr strings and arrays   |
| FP     function frame|        |              ...                 |
+----------------------+        |      : stack (grows down)        |
                                | FFFF :                           |
                                +----------------------------------+
```

| Object | Where it lives and how it is used |
|---|---|
| Numeric and character literal | directly in the instruction (immediate addressing), no separate cell |
| String literal | data section, `pstr`: length, then one character per word; the instruction holds the address |
| Array `(array N)` | data section, `N` zero words; each occurrence in the source is a separate array |
| Constants | no separate construct, literals are used |
| Global variable | static memory, absolute addressing `[addr]` |
| Parameter | stack, `[fp+8+4*(n-1-i)]` |
| Local variable (`let`) | stack, `[fp-4*k]`; space is reserved in the prologue |
| Temporary values | `R0`, `R1`; saved on the stack in nested expressions |
| Procedures | placed after `main`; called with `call`/`ret`, result in `R0` |
| Interrupts | none (variant `stream`) |

Variables are not mapped to registers: registers are used only to evaluate expressions, so running out of registers cannot happen.

Function frame (arguments are pushed left to right and removed by the caller):

```text
[fp+8+4*(n-1)]  argument 0
[fp+8]          argument n-1
[fp+4]          return address
[fp+0]          saved FP
[fp-4] ...      local variables
below           temporary values
```

### Expression mapping

CISC instructions take "simple" operands (a literal or a variable) directly from the instruction or memory:

| Source code | Machine code |
|---|---|
| `(+ x 5)` | `mov [x], r0` · `add #5, r0` |
| `(+ a (f))` | evaluate `a` into `r0` · `push r0` · evaluate `(f)` · `mov r0, r1` · `pop r0` · `add r1, r0` |
| `(setq x (+ x y))` | `add y, x` (memory destination) · `mov x, r0` |
| `(+ a b c)` | `addn r0, 3, a, b, c` |
| `(+ (f) (g) (h))` | three `push`es, then `addn r0, 3, [sp+8], [sp+4], [sp+0]` |
| `(add64 d s)` | `add [r1], [r0]` · `adc [r1+4], [r0+4]` |

## Instruction set

CISC architecture: variable-length instructions, arithmetic directly on memory, microcoded Control Unit.

### Machine word and memory

- 32-bit word, byte addressing, little-endian byte order, accesses aligned to 4 bytes.
- Von Neumann: a shared single-port 64 KiB memory for code and data.
- Layout: code from address `0`, followed by static data; the stack grows down from the end of memory.
- `pstr` strings: a length word, then one character per word.

### Registers

| Register | Code | Purpose |
|---|---|---|
| `R0`–`R5` | 0–5 | general purpose |
| `SP` | 6 | stack pointer |
| `FP` | 7 | frame pointer |
| `PC` | – | program counter |
| `IR` | – | header of the current instruction |
| `AR` | – | memory access address |
| `DR` | – | memory data |
| `BR` | – | source operand buffer |
| `SPEC` | – | descriptor of the operand being decoded (8 bits) |
| `CNT` | – | `addn`/`muln` operand counter |
| `NZVC` | – | flags |

### Instruction format

```
 31      24 23      16 15       8 7        0
+----------+----------+----------+----------+
+----------+----------+----------+----------+   + 0..N extension words
+----------+----------+----------+----------+
spec = mode (4 bits) | register (4 bits)
```

- `spec1` is the source, `spec2` is the destination, `spec3` is the port number (informational field, not used by the model).
- Extension words follow in operand order: the source first, then the destination.

| Code | Mode | Syntax | Extension word |
|---|---|---|---|
| 0 | no operand | | none |
| 1 | register | `r1` | none |
| 2 | immediate | `#5` | value |
| 3 | absolute | `[100]` | address |
| 4 | indirect | `[r1]` | none |
| 5 | base + offset | `[fp-4]` | signed offset |

### Instructions

| Opcode | Mnemonic | Action |
|---|---|---|
| `00` | `halt` | stop |
| `01` | `mov src, dst` | `dst ← src` |
| `02` | `add src, dst` | `dst ← dst + src` |
| `03` | `adc src, dst` | `dst ← dst + src + C` |
| `04` | `sub src, dst` | `dst ← dst - src` |
| `05` | `sbc src, dst` | `dst ← dst - src - C` (`C` is borrow) |
| `06` | `mul src, dst` | low 32 bits of the product |
| `07` | `mulh src, dst` | high 32 bits of the unsigned product |
| `08` | `div src, dst` | `dst ← dst / src` (signed) |
| `09` | `mod src, dst` | remainder of `dst / src` |
| `0A` | `and src, dst` | bitwise AND |
| `0B` | `or src, dst` | bitwise OR |
| `0C` | `xor src, dst` | exclusive OR |
| `0D` | `cmp src, dst` | flags from `dst - src` |
| `0E` | `addn rd, N, a1…aN` | `rd ← a1 + … + aN` |
| `0F` | `muln rd, N, a1…aN` | `rd ← a1 · … · aN` |
| `10` | `jmp src` | `PC ← src` |
| `11` | `jz src` | jump if `Z` |
| `12` | `jnz src` | jump if `!Z` |
| `13` | `jl src` | jump if `N ≠ V` |
| `14` | `jle src` | jump if `Z` or `N ≠ V` |
| `15` | `jg src` | jump if `!Z` and `N = V` |
| `16` | `jge src` | jump if `N = V` |
| `17` | `jc src` | jump if `C` |
| `18` | `call src` | `push PC; PC ← src` |
| `19` | `ret` | `pop PC` |
| `1A` | `push src` | `SP ← SP - 4; [SP] ← src` |
| `1B` | `pop dst` | `dst ← [SP]; SP ← SP + 4` |
| `1C` | `in port, dst` | `dst ← port` |
| `1D` | `out src, port` | `port ← src` |
| `1E` | `shr src, dst` | logical right shift of `dst` by `src` |

Arithmetic sets all `NZVC` flags; logical operations, multiplication and division clear `V` and `C`; `mov` and jumps leave the flags unchanged. The destination cannot be immediate. Ports: `0` is input, `1` is output. Reading from empty input stops the simulation.

### Encoding of `addn` and `muln`

In the header, `spec1` is the destination register and `spec2` is the operand count `N` (1–255). Then each operand has a descriptor word (`spec` in the high byte) and, if its mode requires it, an extension word. The destination register cannot be one of the operands (checked by the translator).

### Encoding examples

| Instruction | Machine words |
|---|---|
| `add r1, r2` | `02111200` |
| `add [fp-4], r1` | `02571100 FFFFFFFC` |
| `addn r0, 3, r1, #5, [fp-4]` | `0E100300 11000000 20000000 00000005 57000000 FFFFFFFC` |

### Cycles

One microinstruction takes one cycle unless it waits for memory. In the tables below each memory access is counted as 1 cycle: every read miss adds another 40 cycles, every write another 9. The numbers are checked by the test `internal/machine/machine_test.go`.

**Header fetch:** 3 cycles (`AR←PC`; `DR←mem[AR], PC←PC+4`; `IR←DR`).

**Operand decoding:** 1 cycle to load `SPEC`, then:

| Mode | Source value in `BR` | Destination address in `AR` |
|---|---|---|
| register | 1 | 0 |
| immediate | 3 | – |
| absolute | 5 | 3 |
| indirect | 3 | 1 |
| base + offset | 5 | 3 |

**Execution:**

| Instructions | Cycles after operand decoding |
|---|---|
| ALU operations | register destination: 1; memory: 3 |
| `mov` | register: 1; memory: 2 |
| `cmp` | register: 1; memory: 2 |
| jumps | 1 (independent of whether the jump is taken) |
| `call` | 5 |
| `ret` | 4 |
| `push` | 4 |
| `pop` | 4 before decoding the destination, then as `mov` |
| `in` | 1 before decoding the destination, then as `mov` |
| `out` | 1 |
| `halt` | 1 |

**`addn` / `muln`:** `3 + 2 + Σ(5 + t_src)`, where `t_src` is the number from the source column.

| Example | Calculation | Cycles |
|---|---|---|
| `add r1, r2` | 3 + (1+1) + (1+0) + 1 | 7 |
| `add [fp-4], r1` | 3 + (1+5) + (1+0) + 1 | 11 |
| `add r1, [fp-4]` | 3 + (1+1) + (1+3) + 3 | 12 |
| `jmp #label` | 3 + (1+3) + 1 | 8 |
| `addn r0, 3, r1, #5, [fp-4]` | 3 + 2 + 6 + 8 + 10 | 29 |

### Cache

- Shared by instructions and data, direct-mapped, 64 lines of 4 words (1 KiB).
- Address: `tag [15:10] \| index [9:4] \| word [3:2] \| 00`.
- Read hit: 1 cycle.
- Read miss: 40 cycles to load the line (10 per word), then 1 cycle for the read.
- Write: write-through with no allocation, always 10 cycles. On a hit the cache line is updated too.

### Why the cache has 64 lines

Originally there were 16 lines (256 bytes). The code of larger programs takes 1–2.5 KiB and, together with the stack, evicted itself: `sort`, `power_many`, `glob_match` and `linear_filter` ran **slower** than without the cache (for example, `sort`: 101,527 cycles vs 92,262). A miss costs 41 cycles vs 10 without the cache, so the cache pays off only when the miss rate is below 22.5% (`1 + 40·m < 10`). With 64 lines every program benefits.

## Translator

```sh
go run ./cmd/translator <source.lisp> <target.bin>
```

Produces the binary memory image `target.bin` (little-endian words: code, then data) and the listing `target.bin.lst` with lines `<address> - <HEXCODE> - <mnemonic> ; <source expression>`.

Stages:

1. [parser.go](internal/translator/parser.go): text to an S-expression tree.
2. [translator.go](internal/translator/translator.go): collecting functions and global variables.
3. [codegen.go](internal/translator/codegen.go): tree walk, instructions with labels instead of addresses. Starts from `main`; called functions are added to a queue.
4. Linking: label addresses, data layout after the code, encoding. Instruction length does not depend on the address value, so two passes are enough.


## Processor model

```sh
go run ./cmd/machine [flags] <code.bin> [input.txt]
```

| Flag | Purpose |
|---|---|
| `-log file` | tick log |
| `-head N`, `-tail N` | keep only the first and last `N` ticks |
| `-limit N` | tick limit |
| `-no-cache` | disable the cache for comparison |
| `-microcode` | print the microprogram memory |

Program output goes to stdout; the summary (cycles, cache statistics) goes to stderr. If `code.bin.lst` exists next to `code.bin`, the log shows source expressions. The simulation stops at `halt` or when reading from empty input. `Machine.Tick()` executes exactly one cycle.

### Notation in the diagrams

Solid black lines are data and addresses, dashed red lines are control signals. A dot is a wire junction, an arc is a crossing without a connection. A rectangle is a register, memory or block, a trapezoid is a multiplexer, the ALU has two inputs and one output, "and", "or", "=" are logic gates. An arrow with a name (`alu`, `dr`, `ar`, `read data`, `nzvc`, `ir.opcode`, `spec.reg`, `ready`, ...) leaves one block and arrives at a block in another diagram under the same name. Red signals without a drawn wire (`wr_ir`, `sel_spec`, `wr_spec`, `wr_cnt`, `dec_cnt` and the signals of the "control signals to datapath and cache" bus) are bits of the microinstruction fields. A full account of every signal (source, destination, size) is in [docs/signals.md](docs/signals.md).

### DataPath

![DataPath](docs/datapath.svg)

- `rsel` selects the register number: `spec.reg` (from SPEC), `6` (sp) or `ir.spec1.reg` (the `addn`/`muln` destination). `registers` (r0–r5, sp, fp) are read into multiplexer `a`.
- `pc`: a multiplexer (`alu` or `+4`); `+4` is a separate adder so that fetch advances `pc` in parallel with the ALU. `pc` feeds `+4` and multiplexer `a` (for `AR←PC` during fetch and `DR←PC` in `call`).
- `bus` (`alu`, `read data`, input port) fills `dr` and `br`; `ar` is loaded only from `alu`.
- Multiplexer `a`: `0`, registers, `pc`, `dr`. Multiplexer `b`: `dr`, `br`, `0`, `4`, `neutral` (0 for `addn`, 1 for `muln`, selected by `ir.opcode`).
- The ALU computes the result `alu` and `flags` (register `nzvc`, the carry is fed back into the ALU). `ir.opcode` together with `alu_op` selects the operation.
- The cache receives `ar` (address) and `dr` (write data) and returns `read data` and `ready`. The output port always writes `br`.

### Control Unit

![Control Unit](docs/control_unit.svg)

- `ir` (32 bits) is split into `opcode`, `spec1`, `spec2`; it is loaded from `alu`.
- `spec` (8 bits): a multiplexer selects `spec1`, `spec2` or `dr[31:24]`. `spec` holds the description of one operand: the mode [7:4] goes to the dispatch rom, the register number [3:0] goes to `rsel` as `spec.reg`. At the start of `addn`/`muln` the argument count (`spec2`) passes through `spec` for one cycle and is copied into `cnt`.
- `dispatch rom` receives `opcode` (from `ir`), `mode` (from `spec`) and `kind` (which table to read: opcodes, source modes, destination modes) and outputs a microinstruction address.
- Multiplexer `next` (4 inputs): `addr` (jump), `dispatch rom`, `mra` (return), `mpc+1`. The choice is `sel_next`. Reset sets `mpc = 0`; fetching the next instruction is an ordinary `jump` to address 0.
- `next address logic` produces `kind`, `sel_next` and `wr_ra` from `seq`, `spec.mode` and `cnt`. `mra` holds `mpc+1` and serves as the return address from the operand-decoding microsubroutine.
- `wr_pc = pc_load or inc_pc or (pc_cond and taken)`; `taken` is produced by `condition check` from `ir.opcode` and `nzvc`.
- `ready` from the cache is the clock enable of `mpc`.

### Cache

![Cache](docs/cache.svg)

The cache is shared by instructions and data, direct-mapped, 64 lines of 4 words (1 KiB). The address `ar` is split into `tag` [15:10], `index` [9:4], `word` [3:2].

- `tag store` (valid + tag, 64×7 bits) and `data` (64×128 bits) are read by `index`. A comparator compares `tag` with `stored tag`; `and` with `valid` gives `hit`.
- `word mux 4:1` selects the line word by `ar.word`: on a hit `read data` goes straight to the DataPath and `cache fsm` only raises `ready`.
- On a miss `cache fsm` loads 4 words from memory: `mem_rd`, waits for `mem_done` (10 cycles per word), writes the word into `data` (`we_data`), `next_word` advances `word cnt`; on the last word (`last`) it writes `valid` and the tag (`we_tag`) and raises `ready`.
- `fword mux` selects the word number: `ar.word` (normal access) or `word cnt` (line fill); the mode is set by `fill`. `fword` goes to `data` (which word to write) and to memory (the low address bits); the memory address is `tag`, `index` from `ar` plus `fword`.
- The multiplexer at the `data` input (`fill`): a word from memory (fill) or `dr` (write hit). The write is write-through: `dr` is always written to memory (`mem_wr`).
- `data` is a fast copy of 64 lines, `memory` is the 64 KiB main memory (10 cycles per word) that holds all the contents.

### Signals

There are 35 control signals in total (16 in the DataPath, 13 in the Control Unit, 12 in the cache, 6 of them shared). A detailed table is in [docs/signals.md](docs/signals.md); a short one:

| Signal | From | To | Action |
|---|---|---|---|
| `sel_a`, `sel_b`, `alu_op` | fields `a`, `b`, `alu` | DataPath | ALU inputs and operation |
| `sel_reg` | field `reg` | DataPath | register number: `spec.reg`, `sp`, `ir.spec1.reg` |
| `sel_bus`, `in` | field `dr` | DataPath | what to load into `dr` and `br`: ALU, cache, port |
| `wr_reg`, `wr_ar`, `wr_dr`, `wr_br`, `wr_flags` | field `latch` | DataPath (`wr_ar` also the cache) | latches |
| `inc_pc` | field `latch` | DataPath, `or` in CU | `PC ← PC+4` |
| `wr_pc` | `or` in CU | DataPath | write `PC` |
| `pc_cond`, `pc_load` | field `latch` | `and`, `or` in CU | conditional and unconditional `PC` load |
| `wr_ir`, `sel_spec`, `wr_spec`, `wr_cnt`, `dec_cnt` | microinstruction fields | Control Unit | CU latches and selection |
| `kind`, `sel_next`, `wr_ra` | `next address logic` | dispatch rom, `next`, `mra` | table selection, address selection and return-address write |
| `rd`, `wr` | field `mem` | `cache fsm` | read or write request at `ar` |
| `out` | field `out` | output port | output `br` |
| `ready` | `cache fsm` | `mpc` | while 0, `mpc` and the registers are not latched |
| `we_tag`, `we_data`, `fill`, `next_word` | `cache fsm` | arrays, multiplexers, `word cnt` | line fill |
| `mem_rd`, `mem_wr` | `cache fsm` | memory | read, write-through |
| `mem_done`, `last` | memory, `word cnt` | `cache fsm` | word received, fourth word |

## Microcode

Microprograms live in a separate memory ([microcode.go](internal/machine/microcode.go)); on every cycle the model reads a microinstruction at `mPC` and interprets its fields. Microinstruction format (38 bits):

| Field | `a` | `b` | `alu` | `latch` | `reg` | `spec` | `dr` | `mem` | `out` | `seq` | `addr` |
|---|---|---|---|---|---|---|---|---|---|---|---|
| Bits | 2 | 3 | 2 | 12 | 2 | 2 | 2 | 2 | 1 | 3 | 7 |

`latch` is one-hot encoded (one bit per signal); in the model the fields are stored in a Go struct.

| `seq` | Next address |
|---|---|
| next | `mPC+1` |
| jump | `addr` |
| by opcode | opcode table |
| call src | source mode table, `mRA ← mPC+1` |
| dst | register destination: `addr`; otherwise the destination mode table, `mRA ← mPC+1` |
| return | `mRA` |
| cnt loop | `addr` while `CNT ≠ 0` after the decrement, otherwise 0 |
| halt | stop |

Operand fetch (`call src`, `dst`) consists of microsubroutines shared by all instructions. After `dst` the "memory destination" path follows directly, and the "register destination" path is reached through `addr`; so both fetches return to `mPC+1` and only one incrementer is needed. No separate cycle is spent checking "register or memory".

<details>
<summary>Microprogram memory (docs/microcode.txt)</summary>

```text
00  AR<-PC                     next
01  DR<-mem[AR], PC<-PC+4      next
02  IR<-DR                     by opcode
03  BR<-reg                    return
04  AR<-PC                     next
05  DR<-mem[AR], PC<-PC+4      next
06  BR<-DR                     return
07  AR<-PC                     next
08  DR<-mem[AR], PC<-PC+4      next
09  AR<-DR                     next
10  DR<-mem[AR]                next
11  BR<-DR                     return
12  AR<-reg                    next
13  DR<-mem[AR]                next
14  BR<-DR                     return
15  AR<-PC                     next
16  DR<-mem[AR], PC<-PC+4      next
17  AR<-reg+DR                 next
18  DR<-mem[AR]                next
19  BR<-DR                     return
20  AR<-PC                     next
21  DR<-mem[AR], PC<-PC+4      next
22  AR<-DR                     return
23  AR<-reg                    return
24  AR<-PC                     next
25  DR<-mem[AR], PC<-PC+4      next
26  AR<-reg+DR                 return
27  SPEC<-IR.spec1             call src
28  SPEC<-IR.spec2             dst
29  DR<-mem[AR]                next
30  DR<-DR op BR               next
31  mem[AR]<-DR                jump 00
32  reg<-reg op BR             jump 00
33  SPEC<-IR.spec1             call src
34  SPEC<-IR.spec2             dst
35  DR<-mem[AR]                next
36  NZVC<-DR-BR                jump 00
37  NZVC<-reg-BR               jump 00
38  SPEC<-IR.spec1             call src
39  SPEC<-IR.spec2             dst
40  DR<-BR                     next
41  mem[AR]<-DR                jump 00
42  reg<-BR                    jump 00
43  SPEC<-IR.spec2, rd<-neutral next
44  CNT<-SPEC                  next
45  AR<-PC                     next
46  DR<-mem[AR], PC<-PC+4      next
47  SPEC<-DR[31:24]            call src
48  rd<-rd op BR               next
49  CNT<-CNT-1                 cnt loop 45
50  SPEC<-IR.spec1             call src
51  if cond: PC<-BR            jump 00
52  SPEC<-IR.spec1             call src
53  SP<-SP-4                   next
54  AR<-SP                     next
55  DR<-PC                     next
56  mem[AR]<-DR                next
57  PC<-BR                     jump 00
58  AR<-SP                     next
59  DR<-mem[AR]                next
60  PC<-DR                     next
61  SP<-SP+4                   jump 00
62  halt                       halt
63  SPEC<-IR.spec1             call src
64  SP<-SP-4                   next
65  AR<-SP                     next
66  DR<-BR                     next
67  mem[AR]<-DR                jump 00
68  AR<-SP                     next
69  DR<-mem[AR]                next
70  BR<-DR                     next
71  SP<-SP+4                   next
72  SPEC<-IR.spec2             dst
73  DR<-BR                     next
74  mem[AR]<-DR                jump 00
75  reg<-BR                    jump 00
76  BR<-port                   next
77  SPEC<-IR.spec2             dst
78  DR<-BR                     next
79  mem[AR]<-DR                jump 00
80  reg<-BR                    jump 00
81  SPEC<-IR.spec1             call src
82  port<-BR                   jump 00

opcode -> mPC:
  halt  62
  mov   38
  add   27
  adc   27
  sub   27
  sbc   27
  mul   27
  mulh  27
  div   27
  mod   27
  and   27
  or    27
  xor   27
  cmp   33
  addn  43
  muln  43
  jmp   50
  jz    50
  jnz   50
  jl    50
  jle   50
  jg    50
  jge   50
  jc    50
  call  52
  ret   58
  push  63
  pop   68
  in    76
  out   81
  shr   27

mode -> mPC (src, dst):
  reg    03  -
  imm    04  -
  abs    07  20
  ind    12  23
  based  15  24
```

</details>

## Testing

A golden test is a single YAML file in [golden/](golden): source code, input, machine code with mnemonics and data, output, summary figures and the log (the beginning and end of the run). The test takes the source from `examples/NAME.lisp` and the input from `examples/NAME.txt` (if there is no such file, the input is empty), translates it, runs the model and compares everything with the reference.

| Test | What it shows |
|---|---|
| [hello](golden/hello.yml) | static `pstr`, output through a port |
| [cat](golden/cat.yml) | endless input, stop on an empty buffer |
| [hello_user_name](golden/hello_user_name.yml) | reading a string into an array |
| [sort](golden/sort.yml) | input of a number list with its length, insertion sort |
| [double_precision](golden/double_precision.yml) | `add`+`adc`, `sub`+`sbc`, `mulh`, 20! |
| [power_many](golden/power_many.yml) | the variant's algorithm, overflow gives `0xCCCCCCCC` |
| [glob_match](golden/glob_match.yml) | the variant's algorithm, recursion with backtracking |
| [linear_filter](golden/linear_filter.yml) | cache behavior: misses, hits, waiting in the log |
| [expressions](golden/expressions.yml) | features of `lisp` and `cisc`: everything is an expression, recursion, `addn`, `muln` |
| [factorial](golden/factorial.yml) | instructor's task: recursive factorial of 4 |

Additionally, [machine_test.go](internal/machine/machine_test.go) checks instruction cycles and cache timing.

```sh
go test -v -run '^TestGolden$' .   # shows each golden test: --- PASS: TestGolden/factorial
go test ./...                      # everything
go test -update .                  # overwrite the references after intentional changes
```

**How it looks in CI.** [ci.yml](.github/workflows/ci.yml) runs the steps in order: `gofmt`, `golangci-lint` with all linters (the exclusions are justified in [.golangci.yml](.golangci.yml)), a separate **Golden tests** step (`go test -v -run '^TestGolden$'`, each test on its own line in the log), unit tests with coverage, and a **Golden report** step that prints the golden test summary on the run page (Summary).

### Effect of the cache

| Program | Cycles with cache | Without cache | Speedup | Read miss rate |
|---|---|---|---|---|
| hello | 3616 | 7609 | 2.10× | 3.9 % |
| cat | 1060 | 2273 | 2.14× | 3.2 % |
| hello_user_name | 12415 | 25477 | 2.05× | 4.3 % |
| sort | 67447 | 92262 | 1.37× | 12.6 % |
| double_precision | 33936 | 74110 | 2.18× | 2.9 % |
| power_many | 72745 | 127711 | 1.76× | 7.5 % |
| glob_match | 31595 | 52736 | 1.67× | 7.9 % |
| linear_filter | 38576 | 64531 | 1.67× | 7.7 % |
| expressions | 160606 | 247444 | 1.54× | 9.4 % |
| factorial | 2741 | 3590 | 1.31× | 13.7 % |


## Weak spots and how they are handled

| Situation | What happens | Cost |
|---|---|---|
| Read cache miss | `ready = 0`, the controller loads the 4 words of the line at 10 cycles each, then a hit | 41 cycles instead of 1 |
| Write | write-through with no allocation: always 10 cycles, the line is updated only on a hit | 10 cycles |
| Cache conflict (code and data on the same line) | the lines evict each other; for example data at `0x2000` and code on line 0 give 91 cycles instead of 11 | up to ×8 per access |
| Cache not beneficial | with a miss rate above 22.5% the cache is slower than memory (`1 + 40·m > 10`); hence 64 lines rather than 16 | see the section "Why the cache has 64 lines" |
| Operand does not fit in the instruction | the immediate value and address are in separate words after the header, so instruction length is variable; values wider than 32 bits do not exist | +1 word = +1 read |
| Access to an unaligned address or beyond 64 KiB | model error `invalid address`, the simulation stops | — |
| Unknown opcode, invalid operand mode (`imm` as a destination) | error `unknown opcode` or `invalid source/destination mode` | — |
| Division by 0 | error `division by zero` | — |
| Read from empty input | `ErrInputEmpty`: a normal stop at the end of input | — |
| Stack overflow, array out of bounds | not checked (no types and no memory protection) | — |
| Arithmetic overflow | 32-bit with `NZVC` flags; 64-bit arithmetic via `add`+`adc`, `sub`+`sbc` | — |
| `read-int` | consumes the delimiter after the number; the last number must be followed by a newline | — |

## Usage example

```console
$ go run ./cmd/translator examples/hello_user_name.lisp hello.bin
$ go run ./cmd/machine -log run.log hello.bin examples/hello_user_name.txt
What is your name?
Hello, Alice!

stop: halt
```

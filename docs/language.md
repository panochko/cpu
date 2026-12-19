# Programming language

Syntax, semantics and primitives of the input language (Lisp-like). A short summary is in the [README](../README.md#language).

## Programming language

## Syntax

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
```

## Semantics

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

| Primitive | Action |
|---|---|
| `(array N)` | address of a static array of `N` words, `N` is a literal |
| `(load a)`, `(store a v)` | read and write a word at an address |
| `(add64 d s)`, `(sub64 d s)` | 64-bit `d ← d ± s`; arguments are addresses of `[low, high]` pairs; returns `d` |
| `(mulh a b)` | high 32 bits of the unsigned product |
| `(read-char)`, `(print-char c)` | byte input and output |

Library written in the language itself ([prelude.lisp](internal/translator/prelude.lisp)): `print-str`, `read-line`, `read-int`, `print-int`, `print-hex`. Only the functions that are called end up in the binary.

`read-int` consumes the delimiter after the number, so the last number in the input must be followed by a newline.

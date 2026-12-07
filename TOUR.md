# A tour of hyacinth

hyacinth is a systems language with no garbage collector. It's meant to do anything Rust can do (kernels, servers, SIMD, calling C) without making you fight it in everyday code. Most of the hard parts happen out of sight: the compiler decides whether a value is moved or copied, which errors a function can throw, and whether a refcount needs to be atomic. When something does cost you, it shows up in the code or in a compiler report.

This tour teaches the language from the top down, using the spec in [`example.hyc`](example.hyc). The cheat sheet at the top of that file is the full reference. This page explains the ideas behind it.

> **Status:** the compiler is still being built (the lexer is done). The code here shows how hyacinth is designed to work. You can't run it yet.

---

## Contents

1. [Hello, hyacinth](#1-hello-hyacinth)
2. [Names and values](#2-names-and-values)
3. [Basic types and literals](#3-basic-types-and-literals)
4. [Lists, arrays, maps, tuples](#4-lists-arrays-maps-tuples)
5. [Control flow](#5-control-flow)
6. [Functions and closures](#6-functions-and-closures)
7. [Structs, enums and methods](#7-structs-enums-and-methods)
8. [Named types and types that keep rules](#8-named-types-and-types-that-keep-rules)
9. [Optionals and errors](#9-optionals-and-errors)
10. [Pattern matching](#10-pattern-matching)
11. [How values behave: moves, copies, cleanup](#11-how-values-behave-moves-copies-cleanup)
12. [Views: borrowing without copying](#12-views-borrowing-without-copying)
13. [Sharing one thing between many places](#13-sharing-one-thing-between-many-places)
14. [Generics, interfaces, iterators](#14-generics-interfaces-iterators)
15. [Comptime and attributes](#15-comptime-and-attributes)
16. [Concurrency](#16-concurrency)
17. [Tests and benchmarks](#17-tests-and-benchmarks)
18. [Going faster: levels 1 to 3](#18-going-faster-levels-1-to-3)
19. [Packages, visibility, tooling](#19-packages-visibility-tooling)
20. [Putting it together](#20-putting-it-together)

---

## 1. Hello, hyacinth

```hyacinth
pkg main

fn main() {
    print("hello, hyacinth")
}
```

```
$ hyacinth run
hello, hyacinth
```

Every file starts with a `pkg` line. One folder is one package. If a file uses other packages, all of its imports go in one block at the top, even when there's only one:

```hyacinth
pkg main

import (
    "std/io"
    "std/time"
    png "std/img/png"        // import under a different name
)
```

Some basics:

- A new line ends a statement. There are no semicolons.
- `// comment` runs to the end of the line. `/* comment */` can nest.
- There's one way to format code, and `hyacinth fmt` applies it. It has no options. The compiler never rejects code for its style: if you write a long form like `id: id` or `{ return x }`, `fmt` rewrites it into the short form.

**Naming** follows one rule, with no exceptions:

| what | style | examples |
|---|---|---|
| types | PascalCase | `Point`, `Map`, `UploadError` |
| primitives | lowercase | `int`, `str`, `u8` |
| constants | SCREAMING_CASE | `MAX_UPLOAD`, `THUMB_SIZE` |
| everything else | camelCase | `readFile`, `jobTx`, `tooLarge` |

A name's case never decides whether it's visible to other packages. Only `pub` does that ([§19](#19-packages-visibility-tooling)).

---

## 2. Names and values

```hyacinth
let x = 1            // can't change
var y = 1            // can change
const MB = 1 << 20   // worked out at compile time
```

Every binding has an `=`. To start at a zero value, you write the zero value: `var counts = [24]int{}`.

Values know their own type, so you don't usually write one. Write a type only when the value can't tell the compiler on its own (an empty list, `none`), or when you're widening a value to an interface:

```hyacinth
let p = Point{x: 1}          // not: let p Point = .{x: 1}
let t = Ms(1500)             // not: let t Ms = 1500
let xs []int = []            // [] can't name its own type
let e Encoder = PngEncoder{} // widening to an interface
```

Unpack a tuple, assign several names at once, or ignore something with `_`:

```hyacinth
let (lo, hi) = minMax(sizes)
(a, b) = (b, a + b)          // the right side is worked out first
for _ in 0..8 { ... }
```

---

## 3. Basic types and literals

| type | what it is |
|---|---|
| `int` | 64-bit signed integer. This is the default, and lengths are ints |
| `i8 i16 i32 i64` / `u8 u16 u32 u64` | integers of a fixed size, for when the size matters (file formats, C, SIMD) |
| `f32 f64` | floating-point numbers |
| `bool` | `true` or `false` |
| `byte` | one byte. It's the same type as `u8`. `[]byte` is raw binary data |
| `char` | one Unicode character |
| `str` | text: UTF-8 bytes that can grow |
| `void` | no value |

Converting between number types is always explicit: `i32(x)`, `u64(b)`, `f64(n)`.

**Number literals:** `1`, `0xFF`, `0b101`, `0o17`, `1.5`, `1e9`, `int.max`.

**Durations** are literals too: `1500ms`, `5s`, `2h`.

**Ranges:** `0..10` goes from 0 to 9. `0..=10` goes from 0 to 10.

**Strings.** A `str` is always valid UTF-8. `s.len` counts bytes and `s[i]` is a byte. To walk the characters, use `s.chars()`. Appending with `s += "x"` happens in place. A string literal costs nothing until you store or change it.

```hyacinth
let name = "jerren"
print("hi {name}")             // interpolation
print("{price:.2}")            // with a format: 2 decimal places
print("{p:?}")                 // debug form: Point{x: 1.0, y: 2.0}
print("a literal {{ brace")    // {{ is a literal {
let body = `{"id": "{id}"}`    // raw: no interpolation, no escapes, may span lines
let magic = b"\x89PNG"         // a []byte
let space = b' '               // one byte
```

`s.split(sep)` and `s.lines()` give you views into the original string, so they don't allocate for each piece.

---

## 4. Lists, arrays, maps, tuples

```hyacinth
let sizes = [64, 128, 256]                 // []int: a list that can grow
var counts = [24]int{}                     // [24]int: exactly 24 ints, stored inline
var byType = Map[str, int]{"png": 0}       // a map
let pair = (1, "a")                        // a tuple. pair.1 is "a"
```

- `xs.len` is a read-only **field**, not a method.
- `xs[i]` indexes from 0. `xs[1..]` and `xs[a..b]` are **slices**: views into the list, not copies.
- Reading a map gives you an optional, because a missing key is ordinary data, not a bug:

```hyacinth
let gifs = byType["gif"] ?? 0     // none if missing, so fall back to 0
byType["webp"] += 1               // op= on a missing key starts from the zero value
```

---

## 5. Control flow

`if` is an expression, so hyacinth has no ternary operator:

```hyacinth
const EXE_SUFFIX = if os.target == .windows { ".exe" } else { "" }
```

Loops:

```hyacinth
for x in xs { }              // once per item
for i, x in xs { }           // with an index
for mut x in xs { x += 1 }   // change each item in place
for i in 0..10 { }           // over a range
while c { }
while true { }               // until break or return
```

To leave an outer loop, put a label on it:

```hyacinth
outer: for a in sizes {
    for b in sizes {
        if a + b == 384 { break outer }
    }
}
```

`defer stmt` runs a statement when the block ends. You'll rarely need it for cleanup, because values clean themselves up ([§11](#11-how-values-behave-moves-copies-cleanup)):

```hyacinth
fn appendLog(line str) ^void {
    let start = time.now()
    defer print("log write took {time.now() - start}")

    var f = try io.open("uploads.log", .append)
    try f.write("{line}\n")
}   // f closes here, then the deferred print runs
```

`assert c` crashes the program if `c` is false. Tests use it to check results.

---

## 6. Functions and closures

```hyacinth
fn area(w int, h int) int {
    let a = w * h
    return a
}

fn double(x int) int => x * 2     // a body that's one returned expression uses =>
```

If the whole body is a single returned expression, write it with `=>`. Anything else gets a block.

### How a function takes its parameters

This is the most important table in the language. The function's signature says what it does with each argument:

| signature | meaning | the call looks like |
|---|---|---|
| `fn f(x T)` | **borrows** `x`, read-only (the default) | `f(x)` |
| `fn f(mut x T)` | can **change** `x` | `f(mut x)` |
| `fn f(take x T)` | **keeps** `x`, so the caller gives it away | `f(x)` |

```hyacinth
fn bump(mut xs []int, n int) {
    for mut x in xs { x += n }       // mut params are aliases: x += n, never *x += n
}

var a = [1, 2, 3]
bump(mut a, 10)                      // the call site says this call may change a
```

For a plain borrow, the compiler decides whether to pass a copy or a pointer. A `mut` argument can't also be reached through another argument of the same call, so `f(mut a, a)` is a compile error. The upside is that the compiler can promise LLVM that parameters never overlap, which lets loops vectorize.

### Defaults and named arguments

A parameter with a default is only ever passed by name. A parameter without one is only ever passed by position. So every call to a function reads the same way:

```hyacinth
fn thumbName(id str, width int = THUMB_SIZE, format Format = .webp) str =>
    "{id}_{width}.{format}"

thumbName("cat")                     // cat_256.webp
thumbName("cat", format: .png)       // cat_256.png
```

### Closures

```hyacinth
x => x * 2
(a, b) => a + b
() => f()
x => { ... }

let doubled = sizes.map(x => x * 2)
let big     = sizes.filter(x => x > 100)
```

The keyword `fn` is only for declarations and function types (`fn(int) str`). A closure *escapes* when it's returned, stored, or passed to a `take` parameter, and the signature shows when that happens:

```hyacinth
fn map(f fn(T) U)          // f is only used during the call
fn onClick(take f fn())    // f is kept: it escapes
```

A closure that doesn't escape is inlined, borrows what it uses, and can change local variables. A closure that escapes owns everything it captures, so it can't change the locals it came from. If it needs state that lasts between calls, capture a `shared mut` ([§13](#13-sharing-one-thing-between-many-places)).

---

## 7. Structs, enums and methods

### Structs

```hyacinth
pub struct Point {
    pub x f64
    pub y f64

    pub fn length(self) f64 => math.sqrt(self.x*self.x + self.y*self.y)

    pub fn scale(mut self, by f64) {        // mut self: changes the receiver
        self.x *= by
        self.y *= by
    }

    pub fn +(self, o Point) Point => .{x: self.x + o.x, y: self.y + o.y}
}
```

- A type's methods go **in its body**, so there's one place to look for them.
- `mut self` methods don't need `mut` at the call site: `p.scale(2)`.
- Operators are methods, written `fn +(self, o T) T`. If you define `<`, the type gets all four comparisons.
- The compiler orders fields in memory to waste the least space. The order you write them in is for people.

Fields can have defaults. Any field you leave out of a literal gets its default, or its zero value if it has none:

```hyacinth
struct JpegEncoder {
    quality int = 90
}

JpegEncoder{}                 // quality 90
JpegEncoder{quality: 80}
```

Some shortcuts for writing literals:

```hyacinth
Thumb{id, bytes}              // short for Thumb{id: id, bytes: bytes}
return .{x: 1, y: 2}          // .{..} when the type is already known (param, field, return, send)
Stats{}                       // every field at its default or zero
```

When a struct literal appears in an `if`, `for`, `while` or `match` header, it needs parentheses: `if p == (.{x: 1}) { }`.

### Composition with `use`

`use` lifts another struct's fields and methods onto this one:

```hyacinth
pub struct Image {
    use size Size             // image.w, image.h and image.area() all work
    pub format Format
    pub pixels []byte
}
```

The struct's own names win over lifted ones. If two lifted names clash, you only get an error at the place you use that name, and you pick one by writing the full path (`image.size.w`). Lifted methods count toward interfaces too.

### Enums

```hyacinth
pub enum Format {
    png
    jpeg
    webp

    pub fn mime(self) str => match self {
        .png  => "image/png"
        .jpeg => "image/jpeg"
        .webp => "image/webp"
    }
}

pub enum Job {                         // variants can carry data
    thumbnail{id str, path str}
    resize{id str, path str, width int}
    shutdown
}

let f = Format.png
let j = Job.resize{id: "a", path: "a.png", width: 64}
```

When the enum's type is already known, write just the variant: `.png`, `.resize{id, path, width: 64}`.

Structs, enums and tuples automatically get `Eq` (`==`) and `Hash` (so they can be map keys) when all their fields have them. `Ord` is never automatic.

---

## 8. Named types and types that keep rules

### `type A B`: a new type with the same layout

```hyacinth
type UserId  str
type ImageId str

fn deleteImage(owner UserId, image ImageId) { ... }

let u = UserId("jerren")
let i = ImageId("a8f3c2")
deleteImage(u, i)          // ✓
deleteImage(i, u)          // ✗ expected UserId, got ImageId
let raw = str(u)           // converting is explicit and free
```

A named type keeps its base type's methods (`u.len` works). Bare literals take on the named type wherever it's expected, so `deleteImage("jerren", "a8f3c2")` works. That means the check protects you from mixing up *values*, not literals.

Named types can have methods of their own:

```hyacinth
type Ms int {
    pub fn seconds(self) f64 => f64(self) / 1000
}
```

### Ranged integers

```hyacinth
type Hour u8  in 0..24
type Port u16 in 1..=65535

let https = Port(443)                        // a constant: checked at compile time
let bad   = Port(0)                          // ✗ compile error
let port  = try Port(os.env("PORT")?.parseInt() ?? 8080)   // runtime: gives ^Port
```

Once a value is a `Hour`, the compiler knows its range wherever it goes. `counts[u.hour]` on a `[24]int` needs no bounds check, and a `?Hour` is still 1 byte, because `none` is stored in a value a Hour can never hold.

### Types that keep rules

Anyone can write `UserId(x)`, so a named type can't guarantee anything about its contents. When a type does need guarantees (a validated email, a sanitized path), use a struct with a **private field that has no default**. Outside its package, that struct can only be made through its own functions:

```hyacinth
pub struct Email {
    value str                                 // private, no default

    pub fn parse(s str) EmailError^Email {
        let (user, domain) = s.splitOnce("@") ?? throw .invalid
        if user.len == 0 || !domain.contains(".") { throw .invalid }
        return .{value: s}
    }

    pub fn text(self) str => self.value
}
```

From another package, `Email{value: "x"}`, `Email{}` and `email.value` are all compile errors. Every `Email` in the program went through `parse`. In memory, it's still just a `str`.

---

## 9. Optionals and errors

### Optionals: `?T`

A `?T` holds a `T`, or `none`.

```hyacinth
fn sniff(data []byte) ?Format {
    if data.startsWith(b"\x89PNG") { return .png }
    return none
}

let mime = sniff(data)?.mime() ?? "application/octet-stream"   // ?. chains, ?? falls back
if let some(f) = sniff(data) { print("format: {f}") }
let f = sniff(data) ?? return                                   // unwrap, or leave the function
```

`return`, `throw`, `break` and `continue` are expressions, so the fallback after `??` can be a way out of the function or loop.

When there's a value `T` can never hold, `none` is stored there, so the optional costs no extra bytes. A `?shared T` is one pointer, and a `?Hour` is one byte.

### Declaring errors

An `error` is an enum you can throw. Each variant has a message written for people, and a variant can carry data that its message uses:

```hyacinth
pub error UploadError {
    empty                "File was empty."
    tooLarge(size int)   "File was too large ({size / MB} MB, max {MAX_UPLOAD / MB} MB)."
    badFormat            "Unrecognized image format."
    unreadable(path str, cause Error)  "Couldn't read {path}."
}
```

A field of type `Error` holds the **cause**. When you print the error, the cause prints underneath it, and patterns can match through it.

### Functions that can fail: `^T`

```hyacinth
fn decodeUpload(data []byte) ^Image {
    if data.len == 0         { throw .empty }
    if data.len > MAX_UPLOAD { throw .tooLarge(data.len) }
    let format = sniff(data) ?? throw .badFormat
    return try img.decode(data, format)
}
```

`^Image` means "an Image, or an error". You don't list the errors: the compiler works out the set from the body (here, `UploadError | img.DecodeError`).

The error types, from most specific to least:

| type | meaning | where it goes |
|---|---|---|
| `^T` | a T, or one of the errors inferred from the code | a function's return type, or a fn-type param |
| `E^T` | a T, or an error of type `E` | anywhere |
| `Error^T` | a T, or any error at all | interface methods, fields, channels |
| `Error` | any error by itself | holding one, e.g. as a cause |

A bare `^T` needs code to infer from. In an interface method, a field or a channel there's no code, so a bare `^T` there is a compile error. Use `Error^T` or `E^T` instead. An inferred `^T` fits anywhere an `Error^T` is wanted.

### Handling errors

| you write | it means |
|---|---|
| `try f()` | if `f` fails, return its error from this function |
| `f() catch e { ... }` | if it fails, run the block, with the error as `e` |
| `f() ?? v` | if it fails (or is `none`), use `v` instead |
| `f() note "msg"` | if it fails, attach a note to the error as it passes through |
| `throw .x` | fail with error `x` |

```hyacinth
let data = io.readFile(path) catch e {
    print("couldn't read {path}: {e}")
    return
}

let retries = os.env("RETRIES")?.parseInt() ?? 3      // ?? covers the none AND the parse error

fn readUpload(path str) ^Image =>
    try decodeUpload(io.readFile(path)) note "reading {path}"
```

The rules:

- **One `try` covers the whole expression.** `try g(f())` is enough, because a `try` already covers every failing call inside it. The `try` stops at a block, though: `try scope { try f() }` is fine.
- **Errors leave a function only through `try` and `throw`.** `return` takes the plain value, so you write `return try f()`, never `return f()`. The same goes for `=>` bodies and closures: `e => try e.encode(i)`.
- **You can't ignore a `^T`.** Leaving one unused is a compile error. Passing one along as a value is fine: `results <- makeThumb(..)`.
- **There's no bare `catch { }`.** If you don't need the error, that's what `??` is for.
- When callers need to *match* on what went wrong, wrap the error in your own variant instead of adding a note:

```hyacinth
fn readBytes(path str) UploadError^[]byte =>
    io.readFile(path) catch e { throw .unreadable(path, e) }
```

**What errors cost:** a `^T` is a tag stored next to the value, returned in registers when it's small, the same as Rust's `Result`. A `note` only allocates when an error actually happens.

### Panics are for bugs

A failed `assert`, an out-of-bounds index, or overflow in a debug build is a **panic**. A panic means the code is wrong, so it ends the program immediately and prints where. There's no unwinding and no recover. The standard library never panics on bad *input*: a missing map key is `none`, and a bad parse is an error.

---

## 10. Pattern matching

`match` must cover every case, or it won't compile. Arms are tried from top to bottom, and the first one that fits wins.

```hyacinth
fn describe(s Size) str => match s {
    {w: 0, ..} | {h: 0, ..}     => "empty"
    {w, h} if w == h            => "{w}px square"
    {w: 0..=256, h: 0..=256}    => "small"
    _                           => "{s.w}x{s.h}"
}

fn route(job Job) str => match job {
    .thumbnail{id, ..}          => "thumbnail {id}"
    .resize{width: 0..=64, ..}  => "tiny resize"
    .resize{id, width, ..}      => "resize {id} to {width}px"
    .shutdown                   => "shutdown"
}

fn summarize(xs []int) str => match xs {
    []                => "nothing"
    [x]               => "just {x}"
    [a, b]            => "{a} and {b}"
    [first, .., last] => "{first} to {last}"
}
```

Patterns nest through optionals and errors:

```hyacinth
fn status(res UploadError^?Thumb) str => match res {
    ok(some(t)) if t.bytes.len > MB => "{t.id}: large"
    ok(some(t))                     => "{t.id}: ok"
    ok(none)                        => "skipped"
    err(.tooLarge(n))               => "too large ({n / MB} MB)"
    err(e)                          => "failed: {e}"
}
```

| pattern | matches |
|---|---|
| `_` | anything |
| `n` | anything, and calls it `n` |
| `0..=9`, `1 \| 2` | a range, either pattern |
| `.png`, `.resize{id, ..}` | an enum variant, pulling out fields |
| `{w, h}` | a struct |
| `[a, b]`, `[first, .., last]`, `[]` | lists |
| `some(x)`, `none` | optionals |
| `ok(x)`, `err(e)`, `err(.tooLarge(n))` | results |
| `pat if cond` | a pattern with a guard |

`if let` takes the same patterns: `if let .resize{width, ..} = job { return width }`.

When you match on errors from "any error", or from another project's `pub` function, you can't list every error, so you need an `err(e)` arm.

---

## 11. How values behave: moves, copies, cleanup

This section covers what Rust's borrow checker and C++'s copy rules are for, and it's short on purpose.

**Every value has one owner.** There's no garbage collector, no hidden refcount, and no copy-on-write.

**Plain values copy freely.** These are numbers, bools, and structs, tuples, enums and arrays built only from those (no heap memory and no `drop`). Handles (`shared`, `locked`, `Sender`, ...) also copy freely: copying a handle bumps its refcount.

**Everything else** (a `str`, a list, a map, anything that holds one, anything with a `drop`) follows two rules:

1. **Giving away something you own moves it.** That covers `let b = a`, a `take` param, storing in a field, sending on a channel, and returning. Using the value afterwards is a compile error that points at the move:

   ```hyacinth
   let image = Image{size: .{w: 800, h: 600}, format: .png, pixels: []}
   archive(image)        // fn archive(take image Image): moved in, zero copies
   print(image.w)        // ✗ `image` was moved into `archive` above
                         //   help: `archive(image.copy())` to keep using it
   ```

2. **Storing something you only borrow copies it, right there.** A borrowed value is a param, a loop item, `xs[i]`, or a view:

   ```hyacinth
   fn firstPng(paths []str) ?str {
       for p in paths {
           if p.endsWith(".png") { return p }   // p is borrowed, so returning it copies it
       }
       return none
   }
   ```

   That's the same work as Rust's `.clone()`, but you don't type it. `hyacinth build --explain-costs` lists every copy like this, and a plain build already warns about heap copies inside loops (help: make the param `take`).

So whether a line moves or copies depends only on that line, never on code further down. Passing a value to a plain param just borrows it. To make a copy on purpose, use `x.copy()`. A loop never moves something from outside the loop.

### Cleanup with `drop`

```hyacinth
struct TempFile {
    pub path str

    fn drop(mut self) {
        io.remove(self.path) ?? {}       // drop can't fail, so it handles its own errors
    }
}

fn tempDemo() ^void {
    let tmp = TempFile{path: "/tmp/upload_{time.now().unixNanos()}"}
    try io.writeFile(tmp.path, b"scratch")
}   // tmp is dropped here, so the file is removed
```

- Values are dropped at the **end of their block**, newest first, unless they were moved out. A temporary is dropped at the end of its statement. So a lock guard lives exactly as long as its block, however you use it:

  ```hyacinth
  fn exclusiveJob() ^void {
      let lock = try sync.fileLock("/tmp/thumbs.lock")
      try regenerateAll()
  }   // released here
  ```

- To end a value sooner, give it away (`f.close()`, which is a `take self` method) or put it in an inner block.
- A type with `drop` can't be copied, and neither can anything that holds one. Where rule 2 would copy one, you get a compile error instead (help: take it).
- Drops and `defer`s run together, newest first.

---

## 12. Views: borrowing without copying

A **view** borrows part of something without copying it. Slices (`xs[a..b]`, `s[a..b]`) are views, and so is anything a `view` function returns:

```hyacinth
pub struct Gallery {
    pub images []Image

    pub fn largest(self) ?view Image => self.images.maxBy(i => i.area())
}
```

- With `self`, the view borrows from `self`.
- With no `self`, the view borrows from every param whose type could hold it. `longer(a, b) view str` keeps both `a` and `b` borrowed.
- `view(a) T` says the result only ever comes from `a`, so the other params are free again as soon as the call returns:

```hyacinth
pub fn trimPrefix(s str, prefix str) view(s) str =>
    if s.startsWith(prefix) { s[prefix.len..] } else { s }
```

You can bind a view with `let`, read it, pass it to params, and return it as another view. If you *store* it (in a field, list, map or channel) or return it as a plain `T`, it gets copied, just like storing anything else you only borrow. While a view is alive, the thing it borrows from can't change. And there are no lifetime annotations: those only appear when a struct stores a reference ([§18](#18-going-faster-levels-1-to-3)).

Slicing a temporary keeps the temporary alive as long as the view: `let args = os.args()[1..]`.

---

## 13. Sharing one thing between many places

Values have one owner, so two variables never see each other's changes. That's almost always what you want. When you *do* want one thing that several places see and change (a tree with parent links, a graph, a cache, a callback's state), you say so:

| wrapper | what it is |
|---|---|
| `shared x` | refcounted and read-only |
| `shared mut x` | refcounted and changeable, within **one** task |
| `locked x` | refcounted and changeable **across** tasks, only inside a `lock` ([§16](#16-concurrency)) |
| `weak T` | a link to a `shared mut` or `locked` that doesn't keep it alive |

A handle works like a Go pointer. `.`, operators and `"{x}"` all see through it. `*x` is the value itself. `x = y` points the handle somewhere else, which needs `var`.

```hyacinth
pub struct Node {
    pub name     str
    pub children []shared mut Node
    pub parent   weak Node                // empty for the root
}

fn addChild(parent shared mut Node, name str) shared mut Node {
    let child = shared mut Node{name, parent: weak(parent)}
    parent.children.append(child)
    return child
}

fn path(node shared mut Node) str {
    if let some(p) = node.parent { return "{path(p)}/{node.name}" }   // a weak reads like ?T
    return node.name
}
```

- Each access to a `shared mut` is exclusive while it lasts. A read borrows for its statement, or for a whole loop. It costs one flag check (like Rust's `RefCell`), never a lock. Overlapping accesses, such as appending to `node.children` while a loop is reading it, are a compile error where the compiler can see them and a panic where it can't.
- Links that point back (to parents, owners, observers) should be `weak`, so they don't form cycles. Debug builds report anything still alive at exit, along with the line that made it.
- Whether a `shared` refcount is atomic is decided for you: it's atomic only if the value reaches another task.
- `==` compares values. `a.same(b)` asks whether two handles point to the same object.

Here's a closure that keeps state between calls:

```hyacinth
fn makeCounter() fn() int {
    let n = shared mut 0
    return () => {
        n += 1
        return *n          // *n is the int; plain n is the handle
    }
}
```

---

## 14. Generics, interfaces, iterators

### Generics

```hyacinth
fn largest[T: Ord](xs []T) ?view T {
    if xs.len == 0 { return none }
    var best = 0
    for i in 1..xs.len {
        if xs[i] > xs[best] { best = i }
    }
    return xs[best]
}
```

A generic is checked once, against its bounds. The built-in interfaces are `Eq` (`==` `!=`), `Ord` (`<` `>` `<=` `>=`) and `Hash` (what a map key needs). Floats have `Eq` and `Ord` but no `Hash`, because of NaN.

### Interfaces

Interfaces are structural, like Go's: any type with the right methods fits.

```hyacinth
pub interface Encoder {
    fn encode(self, image Image) Error^[]byte
    fn format(self) Format
}

struct PngEncoder {
    pub fn encode(self, image Image) ^[]byte => try img.png.encode(image.pixels, image.w, image.h)
    pub fn format(self) Format => .png
}
```

How you use an interface decides what it costs:

- **As a bound, it's static.** `fn save[E: Encoder](enc E, ...)` is specialized for each type, so calls are direct and can be inlined.
- **As a plain type, it's dynamic.** `let encoders []Encoder = [...]` makes one vtable call per use. Storing one boxes the value on the heap (one allocation each, which `--explain-costs` lists). Passing one to a param doesn't box it.

### Closures that may fail

A function-type param written `fn(T) ^U` takes its errors from whatever closure is passed in. So `map` can fail exactly when the closure can:

```hyacinth
let doubled = sizes.map(x => x * 2)                        // can't fail: a plain []int, no try
let encoded = try encoders.map(e => try e.encode(image))   // can fail: ^[][]byte
```

`map`, `filter`, `parMap` and similar functions stop at the first error.

### Adding methods to other types

`extend` adds methods to a type from *another* package, including built-ins. Your own types get their methods in their own body.

```hyacinth
extend []byte {
    pub fn crc32(self) u32 { ... }
}
```

An extension is only seen by its own package and by packages that import it. The type's own methods win over extensions. Operators and `Eq`/`Ord`/`Hash` can't come from an extension, so a map's keys behave the same in every package.

### Iterators

`yield` turns a function into an `Iter[T]`. It compiles to a small state machine: no heap allocation, no threads, and it inlines like a hand-written loop.

```hyacinth
fn fib() Iter[u64] {
    var a u64 = 0
    var b u64 = 1
    while true {
        yield a
        (a, b) = (b, a + b)
    }
}

fn chunks(data []byte, size int) Iter[[]byte] {
    var i = 0
    while i < data.len {
        yield data[i..math.min(i + size, data.len)]   // views: no copies
        i += size
    }
}
```

Chains are lazy, and they fuse into one loop at compile time:

```hyacinth
let first10 = fib().take(10).collect()
let evenSum = fib().filter(x => x % 2 == 0).take(5).sum()
```

`Iter[T]` is also an interface: anything with `fn next(mut self) ?T` is one. Write a struct instead of a `yield` function when the iterator needs more methods (`peek`, `remaining`, `reset`). A `for` over an iterator held in a `var` advances that variable in place.

---

## 15. Comptime and attributes

### Compile-time code

```hyacinth
const CRC_TABLE = comptime {
    var t = [256]u32{}
    for i in 0..256 {
        var c = u32(i)
        for _ in 0..8 {
            c = if c & 1 != 0 { 0xEDB88320 ^ (c >> 1) } else { c >> 1 }
        }
        t[i] = c
    }
    return t
}
```

- `comptime { }` runs at compile time, and its result is baked into the binary.
- `comptime if c { }` keeps only the branch that's true.
- `comptime for f in T.fields { }` repeats once per field, so reflection costs nothing at runtime.
- `T.name`, `T.fields`, `x.[f.name]` (the field whose name is `f.name`).

```hyacinth
fn debug[T](x T) {
    print("{T.name} {{")
    comptime for f in T.fields {
        print("  {f.name} = {x.[f.name]}")
    }
    print("}}")
}
```

`T.fields` only lists fields that are visible where the code is written, so reflection can't reach private fields.

### Attributes

An attribute is typed data attached to a field, struct or function. It does nothing by itself. Only comptime code that asks for it ever sees it. A package declares one like a function:

```hyacinth
pub attr query(key str) on .field
pub attr omit on .field

struct Search {
    @query("q")
    text  str
    page  int = 1
    @omit
    cache ?str
}

fn toQuery[T](x T) str {
    var parts []str = []
    comptime for f in T.fields {
        comptime if f.attr(omit) == none {
            let key = f.attr(query)?.key ?? f.name
            parts.append("{key}={x.[f.name]}")
        }
    }
    return parts.join("&")
}
```

`std/json` is built the same way, with no derive macros and no tag strings:

```hyacinth
@json.case(.snake)
pub struct User {
    pub id        u64
    pub email     ?str             // missing from the JSON: none
    pub tags      []str = []       // missing: the default
    @json.name("avatar")
    pub avatarUrl ?str
    @json.skip
    pub session   ?str
}

fn loadUser(data []byte) ^User => try json.decode[User](data)
```

Bare `@x` attributes belong to the compiler (`@inline`, `@noAlloc`). `@pkg.x` attributes come from packages. A misspelled attribute, a wrong argument type, or an attribute in the wrong place is a compile error.

---

## 16. Concurrency

hyacinth has lightweight tasks (M:N scheduled, like goroutines) and no async/await. A blocking call just parks the task, so any function can run anywhere.

### Scopes and tasks

`spawn` only works inside a `scope`, and a scope waits for all of its tasks:

```hyacinth
fn fetchAll(urls []str) ^void {
    try scope(timeout: 5s) {
        for url in urls {
            spawn fetch(url)
        }
    }
}
```

- If a task fails, its siblings are cancelled and the error comes out of the scope. A scope whose tasks can fail is a `^void` like any other, so it needs `try`, `catch` or `??`.
- `scope(timeout: 5s)` cancels whatever is still running after 5 seconds. `scope(shielded: true)` ignores cancellation from outside, for work that must finish.
- A cancelled task gets `.cancelled` from its next blocking call. CPU-heavy loops check in themselves with `try ctx.check()`.
- `spawn f(a, b)` passes arguments exactly like the call `f(a, b)`. There are no special rules to learn.

To get a value back from a task, keep its handle:

```hyacinth
scope {
    let a = spawn readUpload("a.png")
    let b = spawn readUpload("b.png")
    let (ia, ib) = try (a.wait(), b.wait())
}
```

A task whose handle you keep hands its error to `wait()` instead of to the scope. If the task can fail, dropping the handle without waiting on it is a compile error, so an error can never silently disappear.

For simple data parallelism, you don't need to write tasks at all: `files.parMap(f => f.crc32())`.

### Data races are compile errors

Tasks can **read** anything from outside their scope. They can't **change** it, and while they're reading it, the scope's own body can't change it either. To share changes between tasks, use one of these:

**Channels**, which move data between tasks:

```hyacinth
let (tx, rx) = chan[Job](cap: 64)
tx <- job                 // send: the value moves into the channel
for job in rx { }         // receive until the channel closes
tx.close()
```

A channel closes when every `Sender` has been closed or dropped. If you wait on a receive loop while still holding an open `Sender` for it, the loop could never end, so that's a compile error (help: `tx.close()` first).

**`locked`**, a value behind a mutex that you can only reach inside `lock`:

```hyacinth
let cache = locked Map[str, int]{}
lock cache as mut c {
    if !c.contains(name) { c[name] = name.len }    // check-then-insert can't race
}

lock alice as mut a, bob as mut b {               // two at once, always taken in one fixed order:
    a -= 10                                       // no deadlocks
    b += 10
}
```

Taking a second lock while you're already holding one is a compile error where the compiler can see it and a panic where it can't. It's never a silent deadlock.

**`sync.Atomic[T]`**, for a single counter or flag:

```hyacinth
let hits = sync.Atomic[int]{}
hits.add(1, order: .relaxed)     // the default order is .seqCst
```

There's no `sync.Mutex`, because `locked` *is* the mutex. And a `shared mut` can't be captured by `spawn` or sent on a channel. The compiler will tell you to use `locked` instead.

### `select`

`select` waits for whichever of several channel operations happens first:

```hyacinth
select {
    let name = <-heartbeats => print("{name} is alive")
    <-time.after(5s)        => return
    <-ctx.done()            => return
}
```

### Context

Every task carries a context (a deadline, a cancellation signal, and typed values), and anything it spawns inherits it. You never pass it as a parameter. The built-in `ctx` is the only way in:

```hyacinth
const REQUEST_ID = task.newKey[str]("request_id")

fn handle(req http.Request) ^http.Response {
    with REQUEST_ID = req.header("X-Request-Id") ?? newRequestId() {
        return try handleUpload(req)        // everything in here sees REQUEST_ID
    }
}

fn log(msg str) {
    let id = ctx.get(REQUEST_ID) ?? "-"
    print("[{id}] {msg}")
}
```

`ctx.check()`, `ctx.done()`, `ctx.deadline()` and `ctx.get(KEY)` are everything you can do with it. Each call to `task.newKey` makes a new key, so two packages' `"request_id"` keys never clash.

---

## 17. Tests and benchmarks

Tests and benchmarks live next to the code:

```hyacinth
test "crc32" {
    assert b"123456789".crc32() == 0xCBF43926
}

bench "crc32, 1 MB" b => {
    let data = []byte.filled(MB, 0xAB)
    b.bytes(MB)                     // report throughput
    b.loop(() => data.crc32())
}
```

`hyacinth test` runs tests in parallel, each in its own process. A panic only takes down its own test, and the runner reports it and moves on. `hyacinth bench` runs the benchmarks.

---

## 18. Going faster: levels 1 to 3

None of this is needed for correct code. It's for when you want the last 2x. Features are grouped into **levels**, and you can lock a package to a level with `@level(.simple) pkg main`:

| level | name | adds |
|---|---|---|
| 0 | simple | everything above, sharing included |
| 1 | tuned | `region` blocks |
| 2 | refs | structs that store references |
| 3 | metal | `unsafe`, raw pointers, SIMD, `@noAlloc`, C, volatile, `asm`, layout control |

### Level 0 speed you get for free

- **Bounds checks are proven away, not turned off.** One `assert dst.len == src.len` before a loop removes the checks inside it.
- **Integer overflow** panics in debug builds and wraps in release builds, like Rust. When you mean it, say so, and it behaves the same in every build: `+% -% *%` wrap, `+| -| *|` saturate, and `a.checkedAdd(b)` gives `?T`.
- **`cpu.has(.pclmul)`** checks the running CPU once at startup, so one binary is fast on new CPUs and still correct on old ones.

### Level 1: regions

Everything allocated inside a `region`, including by the functions it calls, is freed all at once when the block ends:

```hyacinth
fn handleUpload(req http.Request) ^http.Response {
    region {
        let form  = try req.parseMultipart()
        let file  = form["file"] ?? throw .noFile
        let image = try decodeUpload(file)
        let bytes = try JpegEncoder{}.encode(image)
        return .{status: 200, body: bytes.copy()}     // the one way out: .copy()
    }
}
```

The region's result has to be `.copy()`'d out. Anything a call stores into state outside the region (a cache, a channel) goes on the normal heap automatically.

### Level 2: stored references

This is the **only** place lifetimes appear:

```hyacinth
pub struct Words['src] {
    text &'src str

    pub fn all(self) Iter[&'src str] { ... yield &self.text[start..pos] ... }
}
```

`.` sees through references. Write `*w` when you want the value itself, for example to keep it after the borrow ends.

### Level 3: metal

```hyacinth
unsafe { mem.set(buf.ptr, 0, buf.len) }            // raw pointer: you promise it's valid
unsafe { *p = v }                                  // raw pointers never auto-deref

mem.volatileStore(mem.at[u32](0x10000000), u32(c)) // device memory

var acc = f32x8.splat(0)                           // SIMD: 8 f32s per instruction
acc += f32x8.load(a[i..]) * f32x8.load(b[i..])

@noAlloc                                           // compile error if this or anything it calls allocates
fn sumLengths(chunks [][]byte) int { ... }

@layout(.c) @packed                                // exact layout for file formats and devices
struct BmpHeader {
    magic    [2]byte
    size     u32
    reserved u32
    offset   u32
}

@align(64)                                         // own cache line: no false sharing
struct CoreCounter {
    hits sync.Atomic[u64]
}
```

**Calling C:** import a header directly. Calling into C is `unsafe`.

```hyacinth
import (
    @link("z") zlib "zlib.h"
)

fn zlibCrc(data []byte) u32 =>
    u32(unsafe { zlib.crc32(0, data.ptr, u32(data.len)) })

@export("C")
pub fn thumbSize() int => THUMB_SIZE       // callable from C
```

---

## 19. Packages, visibility, tooling

**Packages:** one folder is one package. Imports are paths (`"std/io"`, `"github.com/someone/lib"`), and remote imports are pinned in a lockfile. Import cycles aren't allowed. Each package compiles to a summary (its public types, inferred error sets, and whether it allocates), and importers read that summary instead of re-checking the code.

**Visibility:**

| keyword | visible to |
|---|---|
| *(nothing)* | this package only |
| `pub` | anyone who imports the package |
| `pub(mod)` | every package in this project, but not outside users |

Visibility applies to fields and methods too. Outside its package, a struct can only be built if every private field has a default.

**Package attributes** go on the `pkg` line: `@level(.simple)`, `@noRuntime` (no task scheduler, so `spawn` uses OS threads), `@allocator(.system)`.

**Tooling:** one binary, like `go`.

| command | does |
|---|---|
| `hyacinth run` | build and run |
| `hyacinth build` | build. Debug builds use a fast backend with every check on. Release builds always use LLVM with whole-program and link-time optimization |
| `hyacinth build --explain-costs` | list every implicit copy, refcount, heap allocation and bounds check, by line |
| `hyacinth build --profile` | add profile-guided optimization |
| `hyacinth test` / `hyacinth bench` | run tests and benchmarks |
| `hyacinth fmt` | format: one style, no options |
| `hyacinth doc` | generate documentation |

Programs ship with a fast general-purpose allocator (mimalloc-class) instead of the system `malloc`.

---

## 20. Putting it together

Here's a parallel thumbnail generator: `thumbs cat.png dog.jpg ...`. It uses most of the language: channels, scopes, a worker per core, errors passed along as values, and a collector that needs no mutex.

```hyacinth
fn worker[E: Encoder](jobs Receiver[Job], take results Sender[Error^Thumb], enc E) {
    for job in jobs {
        match job {
            .thumbnail{id, path}     => results <- makeThumb(id, path, THUMB_SIZE, enc)
            .resize{id, path, width} => results <- makeThumb(id, path, width, enc)
            .shutdown                => return
        }
    }
}

fn makeThumb[E: Encoder](id str, path str, width int, enc E) ^Thumb {
    let image = try readUpload(path)
    let small = img.resize(image, width, image.h * width / image.w)
    return .{id, format: enc.format(), bytes: try enc.encode(small)}
}

struct Stats {
    ok     int
    failed int
    errors []str
}

fn main() ^void {
    let paths = os.args()[1..]
    if paths.len == 0 {
        print("usage: thumbs <images...>")
        return
    }

    let (jobTx, jobRx) = chan[Job](cap: 64)
    let (resTx, resRx) = chan[Error^Thumb](cap: 64)
    var stats = Stats{}
    let start = time.now()

    try scope(timeout: 60s) {
        for _ in 0..os.cpuCount() {
            spawn worker(jobRx, resTx, JpegEncoder{quality: 85})
        }
        resTx.close()       // only the workers hold one now, so resRx closes when they finish

        spawn {
            for i, path in paths {
                jobTx <- .thumbnail{id: "thumb_{i}", path}
            }
            jobTx.close()
        }

        for res in resRx {  // the scope body runs alongside its tasks
            match res {
                ok(t) => {
                    try io.writeFile(thumbPath(t.id, t.format), t.bytes)
                    stats.ok += 1
                }
                err(e) => {
                    stats.failed += 1
                    stats.errors.append("{e}")
                }
            }
        }
    }

    print("{stats.ok} ok, {stats.failed} failed in {time.now() - start:.2}")
    for e in stats.errors {
        print("  - {e}")
    }
}
```

---

## Where to next

- The **cheat sheet** at the top of [`example.hyc`](example.hyc) lists every construct on one line each (part 1) and every rule (part 2).
- The numbered sections in `example.hyc` (1 to 13) are longer, commented examples of each topic in this tour.

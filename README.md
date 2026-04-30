# Monkey Interpreter

A tree-walking interpreter for the **Monkey programming language**, written in Go. Monkey is a dynamically typed, expression-oriented language that supports functions as first-class citizens, closures, and common data structures like strings, arrays, and hashes.

This project follows the design outlined in Thorsten Ball's *Writing An Interpreter In Go*.

## The Monkey Language

Monkey supports the following features:

- Integer, boolean, string, array, and hash data types
- Arithmetic, comparison, and logical operators
- Variable bindings with `let`
- First-class functions and closures
- Higher-order functions
- Implicit and explicit `return`
- `if`/`else` expressions (they return values)
- Built-in functions: `len`, `first`, `rest`, `push`
- Index expressions for arrays and hashes
- No loops -- iteration is done via recursion

### Syntax Examples

**Variables and Arithmetic**

```
let x = 5;
let y = 10;
x + y * 2;
```

**Functions and Closures**

```
let add = fn(a, b) { a + b; };
add(2, 3);

let newAdder = fn(x) {
  fn(y) { x + y; }
};
let addFive = newAdder(5);
addFive(10);
```

**Conditionals**

```
if (x > 10) { "big" } else { "small" }
```

**Strings**

```
let greeting = "Hello" + " " + "World!";
len(greeting);
```

**Arrays**

```
let arr = [1, 2, 3, 4];
arr[0];
first(arr);
rest(arr);
push(arr, 5);
```

**Hashes**

```
let people = {"name": "Monkey", "age": 1};
people["name"];
```

### Built-in Functions

| Function       | Description                                      |
|----------------|--------------------------------------------------|
| `len(arg)`     | Returns the length of a string or array          |
| `first(array)` | Returns the first element of an array            |
| `rest(array)`  | Returns a new array with the first element removed |
| `push(array, val)` | Returns a new array with `val` appended      |

## Project Structure

```
monkey/
├── main.go          # Entry point -- launches the REPL
├── token/           # Token type definitions
├── lexer/           # Lexical analysis (tokenizer)
├── parser/          # Recursive descent parser (Pratt parsing)
├── ast/             # Abstract Syntax Tree node definitions
├── object/          # Runtime object system and environment
├── evaluator/       # Tree-walking evaluator
└── repl/            # Interactive Read-Eval-Print Loop
```

**Interpretation pipeline:**

```
Source Code → Lexer → Tokens → Parser → AST → Evaluator → Result
```

## Getting Started

### Prerequisites

- Go 1.22+

### Run the REPL

```sh
go run main.go
```

You'll see:

```
Hello! This is the Monkey programming language!
>> 
```

### Run Tests

```sh
go test ./...
```

## License

This project is for educational purposes, built following *Writing An Interpreter In Go* by Thorsten Ball.
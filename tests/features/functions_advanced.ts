// Default arguments
function greet(name: string = "World"): string {
    return "Hello, " + name;
}

if (greet() != "Hello, World") { throw "default arg fail 1"; }
if (greet("Vort") != "Hello, Vort") { throw "default arg fail 2"; }

// Arrow functions (lambdas)
let add = (a: number, b: number): number => a + b;
if (add(2, 3) != 5) { throw "lambda fail"; }

let multiply = (a: number, b: number): number => {
    return a * b;
};
if (multiply(4, 5) != 20) { throw "lambda block fail"; }

// Nested functions and closures
function outer(x: number) {
    function inner(y: number): number {
        return x + y;
    }
    return inner(10);
}
if (outer(5) != 15) { throw "nested function fail"; }

// Higher order functions
function apply(f: any, v: number): number {
    return f(v);
}
let res = apply((n: number) => n * 2, 21);
if (res != 42) { throw "HOF fail"; }

console.log("Advanced functions passed");

// Function expressions and closures
const makeAdder = function(a: number): any {
    return function(b: number): number {
        return a + b;
    };
};

let add5 = makeAdder(5);
if (add5(3) != 8) { throw "function expression fail"; }

// Immediately-invoked function expression
let res = (function(x: number, y: number): number {
    return x * y;
})(6, 7);

if (res != 42) { throw "iife fail"; }

console.log("Function expressions passed");

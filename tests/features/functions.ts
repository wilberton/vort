// Function declaration
function add(a: number, b: number): number {
    return a + b
}

// Verify function call
let sum: number = add(10, 20)
if (sum != 30) {
    throw "Function add failed: expected 30, got " + sum
}

// Test with different values
let sum2 = add(5, 7)
if (sum2 != 12) {
    throw "Function add failed: expected 12, got " + sum2
}

// Arrow function
const greet = (name: string): string => {
    return "Hello " + name
}

// Verify arrow function
let greeting: string = greet("World")
if (greeting != "Hello World") {
    throw "Arrow function greet failed: expected 'Hello World', got " + greeting
}

// modifying params
function modify(a: number, b: number): number {
    a = a + 1
    b = b + 1
    return a + b
}

let sum3 = modify(10, 20)
if (sum3 != 32) {
    throw "Function modify failed: expected 32, got " + sum3
}

function modify2(a, b) {
    if(a > 10)
    {
        a = a + 1
    }
    if(b > 10)
    {
        b = b + 1
    }
    return a + b
}

let sum4 = modify2(10, 20)
if (sum4 != 31) {
    throw "Function modify failed: expected 31, got " + sum4
}
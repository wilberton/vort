// 1. Type mismatch in variable declaration
let n: number = "hello"; // ERROR: Type mismatch: cannot assign string to number

// 2. Type mismatch in assignment
let s: string = "hi";
s = 42; // ERROR: Type mismatch in assignment: cannot assign number to string

// 3. Undefined variable
x = 10; // ERROR: Variable x not defined

// 4. Return type mismatch
function add(a: number, b: number): number {
    return "result"; // ERROR: Return type mismatch: expected number, got string
}

// 5. Arrow function return type mismatch
let sub = (a: number, b: number): number => {
    return "wrong"; // ERROR: Return type mismatch: expected number, got string
};

// 6. Assignment to undefined variable (repeating to be sure)
y = "test"; // ERROR: Variable y not defined

// 7. Using variable before declaration (if scoping is handled)
// Vort handles hoisting or not? Currently resolver is basic.
z = 1; // ERROR: Variable z not defined
let z: number; // This might pass or fail depending on how it's checked

// 8. Implicit any mismatch if enforced (not yet enforced)
// function foo(a: number) {}
// foo("bar"); 

console.log("Error tests passed");

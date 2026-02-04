// Missing closing parenthesis in function call
function add(a: number, b: number): number {
    return a + b;
}

let x = add(1, 2; // ERROR: Expected ')', got ';'

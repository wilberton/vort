// Multi-line comment test
/*
  This is a multi-line comment.
  It should be ignored by the lexer.
*/

// Operator precedence tests
let a = 2 + 3 * 4; // Should be 14
if (a != 14) {
    throw "Precedence failure: expected 14, got " + a;
}

let b = (2 + 3) * 4; // Should be 20
if (b != 20) {
    throw "Grouping failure: expected 20, got " + b;
}

// Conditionals
let result = 0;
if (true) {
    result = 1;
} else {
    result = 2; 
}

if (false) {
    result = 3;
}

if (result == 1) {
    // OK
} else {
   throw "Conditional logic failure: result should be 1, got " + result;
}

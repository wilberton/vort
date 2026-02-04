let a = 1;
let b = 2;
let c = 3;

// && vs || precedence
if (!(a == 1 || b == 2 && c == 4)) { throw "precedence logic fail"; }

// Bitwise vs equality
let mask = 1 | 2 & 0;
if (mask != 1) { throw "precedence bitwise fail"; }

// Relational vs equality
if (!((a + b) > 2 == true)) { throw "precedence relational fail"; }

console.log("Precedence mix passed");

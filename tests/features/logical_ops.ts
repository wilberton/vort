let a = 1;
let b = 2;

if (!(a < b && b >= 2)) { throw "logical && fail"; }
if (!(a < b || b < 0)) { throw "logical || fail"; }

if (!(a == 1)) { throw "equality fail"; }
if (!(a != b)) { throw "inequality fail"; }
if (!(a === 1)) { throw "strict equality fail"; }
if (!(a !== b)) { throw "strict inequality fail"; }

// Prefix not
let flag = false;
if (!flag != true) { throw "prefix ! fail"; }

console.log("Logical ops passed");

// Conditionals
let cx = 10;
let cy = 20;
let cRes = "";

if (cx > cy) {
    cRes = "x is bigger";
} else if (cx < cy) {
    cRes = "y is bigger";
} else {
    cRes = "equal";
}

if (cRes != "y is bigger") { throw "if-else fail"; }

// While loop
let cCount = 0;
while (cCount < 5) {
    cCount = cCount + 1;
}
if (cCount != 5) { throw "while fail"; }

// For loop
let cSum = 0;
for (let i = 0; i < 10; i = i + 1) {
    cSum = cSum + i;
}

if (cSum != 45) { throw "for fail"; }

// single statement bodies
cSum = 0;
for (let i = 0; i < 10; i = i + 1)
    cSum = cSum + i;

if (cSum != 45) throw "for fail";
cCount = 0;
while (cCount < 5)
    cCount = cCount + 1;
if (cCount != 5) throw "while fail";

// Scoping
let shadowVal = 1;
{
    let shadowVal = 2;
    if (shadowVal != 2) { 
        throw "inner access fail";
    }

    {
        let shadowVal = "a string";
        if (shadowVal != "a string") { throw "inner access fail"; }
    }
}
if (shadowVal != 1) { throw "outer restoration fail"; }

// switch statement
let switchVal = 1;
switch (switchVal) {
    case 1:
        switchVal = 2;
        break;
    case 2:
        switchVal = 3;
        break;
    default:
        switchVal = 4;
        break;
}
if (switchVal != 2) { throw "switch fail"; }

console.log("Control flow passed");

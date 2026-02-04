// for loop variants
let sum = 0;
let i = 0;
for (; i < 4; i = i + 1) {
    sum = sum + i;
}
if (sum != 6) { throw "for missing init fail"; }

let j = 0;
sum = 0;
for (j = 0; j < 4; j = j + 1) {
    sum = sum + j;
}
if (sum != 6) { throw "for assignment init fail"; }

console.log("For variants passed");

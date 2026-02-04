let result = 0;
for (let i = 0; i < 10; i = i + 1) 
{
    result = result + 1;
}

if (result != 10) {
    throw "Description: expected 10, got " + result;
}

result = 0
for(let i = 5; i >= 0; i--)
{
    result = result + i;
}

if (result != 15) {
    throw "Description: expected 15, got " + result;
}


// while loop
let count = 0;
while (count < 5) {
    count = count + 1;
}
if (count != 5) {
    throw "while loop fail";
}

// continue and break
count = 0;
while (count < 10) {
    count = count + 1;
    if (count == 3) {
        continue;
    }
    if (count == 4) {
        break;
    }
}
if (count != 4) {
    throw "continue/break loop fail";
}

console.log("Loops passed");
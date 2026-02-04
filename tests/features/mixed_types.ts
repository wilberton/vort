function addExplicit(a: number, b: number): number {
    return a + b;
}

function addMixed(a, b: number) { // a is any
    return a + b;
}

let x: number = 10;
let y = 20; // inferred number

let res1 = addExplicit(x, y);
if (res1 != 30) { throw "explicit add fail"; }

let res2 = addMixed(x, y);
if (res2 != 30) { throw "mixed add fail 1"; }

let res3 = addMixed("hello ", y);
if (res3 != "hello 20") { throw "mixed add fail 2"; }

class Data {
    val; // any
    name: string;

    constructor(v, n: string) {
        this.val = v;
        this.name = n;
    }
}

let d1 = new Data(42, "answer");
if (d1.val != 42) { throw "mixed class fail 1"; }

let d2 = new Data("world", "hello");
if (d2.val != "world") { throw "mixed class fail 2"; }

console.log("Mixed types passed");

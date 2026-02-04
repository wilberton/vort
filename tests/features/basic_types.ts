// Basic types: number, string, boolean
let n: number = 42;
let s: string = "hello";
let b: boolean = true;

if (n != 42) { throw "number fail"; }
if (s != "hello") { throw "string fail"; }
if (b != true) { throw "boolean fail"; }

// Type inference
let ni = 100;
let si = "world";
let bi = false;

if (ni != 100) { throw "number inference fail"; }
if (si != "world") { throw "string inference fail"; }
if (bi != false) { throw "boolean inference fail"; }

// const, let
const c = 3.14;
if (c != 3.14) { throw "const fail"; }

let lVal = 1;
{
    let lVal = 2; // let is block-scoped
}
if (lVal != 1) { throw "let scope fail"; }

// null and undefined
let nu: any = null;
let un: any = undefined;

if (nu !== null) { throw "null fail"; }
if (un !== undefined) { throw "undefined fail"; }

console.log("Basic types passed");

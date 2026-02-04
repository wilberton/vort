class Point {
    x: number;
    y: number;

    constructor(x: number, y: number) {
        this.x = x;
        this.y = y;
    }

    sum(): number {
        return this.x + this.y;
    }

    move(dx: number, dy: number) {
        this.x = this.x + dx;
        this.y = this.y + dy;
    }
}

let p = new Point(10, 20);
if (p.x != 10) { throw "class prop x fail"; }
if (p.y != 20) { throw "class prop y fail"; }
if (p.sum() != 30) { throw "class method sum fail"; }

p.move(5, 5);
if (p.x != 15) { throw "class move x fail"; }
if (p.y != 25) { throw "class move y fail"; }

// passing class as arg
function testArg(p: Point) {
    if (p.x != 15 || p.y != 25) { throw "class arg fail"; }
}
testArg(p);

// class with method shorthand
class Point2 {
    x: number;
    y: number;

    constructor(x: number, y: number) {
        this.x = x;
        this.y = y;
    }

    sum() { return this.x + this.y; }
}

let p2 = new Point2(10, 20);
if (p2.x != 10) { throw "class prop x fail"; }
if (p2.y != 20) { throw "class prop y fail"; }
if (p2.sum() != 30) { throw "class method sum fail"; }

// object with class members
const obj2 = { p: p2 };
if (obj2.p.x != 10) { throw "object class member fail"; }
if (obj2.p.y != 20) { throw "object class member fail"; }
if (obj2.p.sum() != 30) { throw "object class method fail"; }

const obj = { p: new Point2(45, -89) };
if (obj.p.x != 45) { throw "object class member fail"; }
if (obj.p.y != -89) { throw "object class member fail"; }
if (obj.p.sum() != -44) { throw "object class method fail"; }

console.log("Classes passed");

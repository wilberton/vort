// basic objects
let obj = { x: 1, y: 2 };
if (obj.x != 1 || obj.y != 2) { throw "object fail"; }

// dynamic objects
const obj2 = {}
obj2.x = 1
obj2.y = 2
if (obj2.x != 1 || obj2.y != 2) { throw "object fail"; }

// string keys
if (obj["x"] != 1 || obj2["y"] != 2) { throw "object fail"; }

// js enum
const Easing = 
{
	Linear: 0,
	EaseIn: 1,
	EaseOut: 2,
	EaseInOut: 3,
	EaseInBack: 4,
	EaseOutBack: 5,
	EaseKick: 6,
	EaseOutBounce: 7,
	EaseOutElastic: 8,
}

if (Easing.Linear != 0) { throw "enum fail"; }
if (Easing.EaseInBack != 4) { throw "enum fail"; }
if (Easing.EaseOutElastic != 8) { throw "enum fail"; }

// object with methods
const obj3 = { 
    x: 1, 
    y: 2,
    sum: function() { return this.x + this.y; } 
};
if (obj3.sum() != 3) { throw "object fail"; }

// object with method shorthand
const obj4 = { 
    x: 1, 
    y: 2,
    sum() { return this.x + this.y; } 
};
if (obj4.sum() != 3) { throw "object fail"; }

// object with method shorthand and default parameters
const obj5 = { 
    x: 1, 
    y: 2,
    sum(a: number = 1, b: number = 2) { return this.x + this.y + a + b; } 
};
if (obj5.sum() != 6) { throw "object fail"; }

// object with method shorthand and default parameters and return type
const obj6 = { 
    x: 1, 
    y: 2,
    sum(a: number = 1, b: number = 2): number { return this.x + this.y + a + b; } 
};
if (obj6.sum() != 6) { throw "object fail"; }

console.log("Objects passed");

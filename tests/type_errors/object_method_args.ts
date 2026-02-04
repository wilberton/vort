const obj = {
    sum: function(a: number, b: number): number {
        return a + b;
    }
};

obj.sum(1); // ERROR: Function obj.sum expects at least 2 arguments, got 1
obj.sum(1, 2, 3); // ERROR: Function obj.sum expects at most 2 arguments, got 3
obj.sum("1", 2); // ERROR: Argument 1 of obj.sum expects number, got string

const obj2 = {
    mul: (a: number, b: number): number => a * b
};

obj2.mul(1, "2"); // ERROR: Argument 2 of obj2.mul expects number, got string

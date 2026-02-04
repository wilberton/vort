class Box {
    value: number;

    constructor(v: number) {
        this.value = v;
    }

    set(v: number) {
        this.value = v;
    }

    add(a: number, b: number): number {
        return a + b;
    }
}

let b = new Box(1);
b.set(); // ERROR: Function b.set expects at least 1 arguments, got 0
b.add(1); // ERROR: Function b.add expects at least 2 arguments, got 1
b.add(1, 2, 3); // ERROR: Function b.add expects at most 2 arguments, got 3
b.add("1", 2); // ERROR: Argument 1 of b.add expects number, got string

let b2: Box = new Box(2);
b2.add(1, "2"); // ERROR: Argument 2 of b2.add expects number, got string

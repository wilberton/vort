function sum(a: number, b: number): number {
    return a + b;
}

sum(1); // ERROR: Function sum expects at least 2 arguments, got 1
sum(1, 2, 3); // ERROR: Function sum expects at most 2 arguments, got 3
sum("1", 2); // ERROR: Argument 1 of sum expects number, got string
sum(1, "2"); // ERROR: Argument 2 of sum expects number, got string

function greet(name: string, title: string = "Mr."): string {
    return title + " " + name;
}

greet(); // ERROR: Function greet expects at least 1 arguments, got 0
greet("Ada", "Dr.", "Extra"); // ERROR: Function greet expects at most 2 arguments, got 3

const multiply = (a: number, b: number): number => a * b;
multiply(1); // ERROR: Function multiply expects at least 2 arguments, got 1
multiply(1, "2"); // ERROR: Argument 2 of multiply expects number, got string

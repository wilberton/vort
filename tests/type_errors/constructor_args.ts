class User {
    id: number;
    name: string;

    constructor(id: number, name: string) {
        this.id = id;
        this.name = name;
    }
}

let u1 = new User(); // ERROR: Constructor User expects at least 2 arguments, got 0
let u2 = new User(1); // ERROR: Constructor User expects at least 2 arguments, got 1
let u3 = new User(1, "Ada", "extra"); // ERROR: Constructor User expects at most 2 arguments, got 3
let u4 = new User("1", "Ada"); // ERROR: Argument 1 of User expects number, got string
let u5 = new User(1, 2); // ERROR: Argument 2 of User expects string, got number

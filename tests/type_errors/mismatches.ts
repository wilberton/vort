let x: number = "hello" // ERROR: Type mismatch: cannot assign string to number

interface Item {
    id: number
}

let item: Item = { id: "wrong" } // ERROR: Type mismatch: cannot assign any to Item

function square(n: number): number {
    return "not a number" // ERROR: Return type mismatch: expected number, got string
}

var y = 10;
y = "not a number" // ERROR: cannot assign string to number

const z = true;
z = false // ERROR: cannot assign boolean to const

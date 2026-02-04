// Array declaration and initialization
let counts: number[] = [1, 2, 3]
let names: string[] = ["alice", "bob"]

// Verify initial array contents
if (counts[0] != 1) {
    throw "Array access failed: expected counts[0] = 1, got " + counts[0]
}
if (counts[2] != 3) {
    throw "Array access failed: expected counts[2] = 3, got " + counts[2]
}

// Verify string array
if (names[0] != "alice") {
    throw "String array access failed: expected names[0] = 'alice', got " + names[0]
}
if (names[1] != "bob") {
    throw "String array access failed: expected names[1] = 'bob', got " + names[1]
}

// Verify array length
if (counts.length != 3) {
    throw "Array length failed: expected 3, got " + counts.length
}

// Test push operation
counts.push(4)
if (counts.length != 4) {
    throw "Array push failed: expected length 4, got " + counts.length
}
if (counts[3] != 4) {
    throw "Array push failed: expected counts[3] = 4, got " + counts[3]
}

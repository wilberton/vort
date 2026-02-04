
let i = 1;

if (i++ != 1) { throw "operators fail"; }
if (i != 2) { throw "operators fail"; }
if (++i != 3) { throw "operators fail"; }
if (i != 3) { throw "operators fail"; }
if (i-- != 3) { throw "operators fail"; }
if (i != 2) { throw "operators fail"; }
if (--i != 1) { throw "operators fail"; }
if (i != 1) { throw "operators fail"; }

// arithmetic
if ((i + 1) != 2) { throw "operators fail"; }
if ((i - 1) != 0) { throw "operators fail"; }
if ((i * 2) != 2) { throw "operators fail"; }
if ((i / 1) != 1) { throw "operators fail"; }
if ((i % 1) != 0) { throw "operators fail"; }

// bitwise
if ((i & 1) != 1) { throw "operators fail"; }
if ((i | 1) != 1) { throw "operators fail"; }
if ((i ^ 1) != 0) { throw "operators fail"; }

// shifts
if ((i << 1) != 2) { throw "operators fail"; }
if ((i >> 1) != 0) { throw "operators fail"; }
if ((i >>> 1) != 0) { throw "operators fail"; }

i += 5;
if (i != 6) { throw "operators fail"; }
i -= 2;
if (i != 4) { throw "operators fail"; }
i *= 2;
if (i != 8) { throw "operators fail"; }
i /= 2;
if (i != 4) { throw "operators fail"; }
i %= 3;
if (i != 1) { throw "operators fail"; }

console.log("Operators passed");


# DNA Encryption

A Go library for encoding and decoding text using DNA base pairs with Hamming error correction. This library converts text to binary, applies Hamming(12,8) error correction, and encodes the result using DNA nucleotide bases (A, T, C, G).

## Features

- Text to binary conversion
- Hamming(12,8) error correction coding
- DNA base pair encoding/decoding (A, T, C, G)
- Single-bit error detection and correction
- Chunk-based processing for arbitrary length messages

## Installation

```bash
go get github.com/vsjadeja/dna-encryption
```

## Usage

Here's a basic example of how to use the library:

```go
package main

import (
    de "dna-encryption"
    "fmt"
    "strings"
)

func main() {
    // Original text
    text := "Hello Go!"
    fmt.Println("Original text:", text)

    // Convert to binary
    bin := de.TextToBinary(text)
    fmt.Println("Binary:", bin)

    // Add Hamming parity bits
    hamming := de.ProcessBinary(bin)
    fmt.Println("Hamming code:", hamming)

    // Encode to DNA sequence
    dna := de.EncodeDNA(hamming)
    fmt.Println("DNA sequence:", dna)

    // Error correction demonstration
    errorDNA := []rune(dna)
    errorDNA[0] = 'G' // introduce an error
    fmt.Println("DNA with error:", string(errorDNA))

    // Decode and correct
    decodedBin := de.DecodeDNA(string(errorDNA))
    
    // Process each 12-bit chunk
    var result strings.Builder
    for i := 0; i < len(decodedBin); i += 12 {
        chunk := decodedBin[i:i+12]
        corrected := de.CorrectHamming(chunk)
        result.WriteString(corrected)
    }
    correctedBin := result.String()

    // Convert back to text
    var decodedText strings.Builder
    for i := 0; i < len(correctedBin); i += 8 {
        chunk := correctedBin[i:i+8]
        var val int
        fmt.Sscanf(chunk, "%08b", &val)
        decodedText.WriteRune(rune(val))
    }
    fmt.Println("Decoded text:", decodedText.String())
}
```

## How It Works

1. **Text to Binary**: Each character is converted to its 8-bit binary representation.

2. **Hamming(12,8) Encoding**: 
   - Takes 8 bits of data
   - Adds 4 parity bits (at positions 1,2,4,8)
   - Creates a 12-bit Hamming code that can detect and correct single-bit errors

3. **DNA Encoding**:
   - Binary pairs are mapped to DNA bases:
     * 00 → A
     * 01 → T
     * 10 → C
     * 11 → G

4. **Error Correction**:
   - Can detect and correct single-bit errors
   - Uses Hamming code syndrome calculation
   - Automatically corrects errors during decoding

## DNA Base Mapping

The library uses the following binary-to-DNA mapping:

| Binary | DNA Base |
|--------|----------|
| 00     | A        |
| 01     | T        |
| 10     | C        |
| 11     | G        |

## License

MIT License

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

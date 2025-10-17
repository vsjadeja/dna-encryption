package main

import (
	"fmt"
	"strings"

	de "github.com/vsjadeja/dna-encryption"
)

func main() {
	text := "Hello Go!"
	fmt.Println("Original text:", text)

	// Convert to binary
	bin := de.TextToBinary(text)
	fmt.Println("Binary:", bin)

	// Add Hamming parity
	hamming := de.ProcessBinary(bin)
	fmt.Println("Hamming code:", hamming)

	// Encode to DNA
	dna := de.EncodeDNA(hamming)
	fmt.Println("DNA sequence:", dna)

	// Simulate 1-bit error
	errorDNA := []rune(dna)
	errorDNA[0] = 'G' // introduce error
	fmt.Println("DNA with error:", string(errorDNA))

	// Decode DNA
	decodedBin := de.DecodeDNA(string(errorDNA))
	fmt.Println("Decoded binary:", decodedBin)

	// Process each 12-bit chunk
	var result strings.Builder
	for i := 0; i < len(decodedBin); i += 12 {
		chunk := decodedBin[i : i+12]
		corrected := de.CorrectHamming(chunk)
		result.WriteString(corrected)
	}
	correctedBin := result.String()
	fmt.Println("Corrected binary:", correctedBin)

	// Convert binary → text
	var decodedText strings.Builder
	for i := 0; i < len(correctedBin); i += 8 {
		chunk := correctedBin[i : i+8]
		var val int
		fmt.Sscanf(chunk, "%08b", &val)
		decodedText.WriteRune(rune(val))
	}
	fmt.Println("Decoded text:", decodedText.String())
}

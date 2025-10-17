package dnaencryption

import (
	"fmt"
	"strings"
)

// DNA mapping
var binToDNA = map[string]string{
	"00": "A",
	"01": "T",
	"10": "C",
	"11": "G",
}

var dnaToBin = map[string]string{
	"A": "00",
	"T": "01",
	"C": "10",
	"G": "11",
}

// Convert text to binary string
func TextToBinary(text string) string {
	var binary strings.Builder
	for _, c := range text {
		binary.WriteString(fmt.Sprintf("%08b", c))
	}
	return binary.String()
}

// ProcessBinary processes a binary string in 8-bit chunks
// and returns concatenated Hamming codes
func ProcessBinary(binary string) string {
	if len(binary)%8 != 0 {
		panic("Binary string length must be multiple of 8")
	}

	var result strings.Builder
	for i := 0; i < len(binary); i += 8 {
		chunk := binary[i : i+8]
		hamming := AddHammingParity(chunk)
		result.WriteString(hamming)
	}
	return result.String()
}

// Hamming(12,8) parity bits for 8-bit data
func AddHammingParity(data string) string {
	if len(data) != 8 {
		panic("Data must be 8 bits")
	}
	// positions: 1,2,4,8 are parity bits (1-based)
	h := make([]byte, 12)
	h[2] = data[0]  // position 3
	h[4] = data[1]  // pos5
	h[5] = data[2]  // pos6
	h[6] = data[3]  // pos7
	h[8] = data[4]  // pos9
	h[9] = data[5]  // pos10
	h[10] = data[6] // pos11
	h[11] = data[7] // pos12

	// Calculate parity bits
	h[0] = xor(h[2], h[4], h[6], h[8], h[10]) // p1
	h[1] = xor(h[2], h[5], h[6], h[9], h[10]) // p2
	h[3] = xor(h[4], h[5], h[6], h[11])       // p4
	h[7] = xor(h[8], h[9], h[10], h[11])      // p8

	return string(h)
}

// XOR helper
func xor(bits ...byte) byte {
	count := 0
	for _, b := range bits {
		if b == '1' {
			count++
		}
	}
	if count%2 == 0 {
		return '0'
	}
	return '1'
}

// Encode binary → DNA
func EncodeDNA(binary string) string {
	var dna strings.Builder
	if len(binary)%2 != 0 {
		binary += "0"
	}
	for i := 0; i < len(binary); i += 2 {
		dna.WriteString(binToDNA[binary[i:i+2]])
	}
	return dna.String()
}

// Decode DNA → binary
func DecodeDNA(dna string) string {
	var binary strings.Builder
	for _, base := range dna {
		binary.WriteString(dnaToBin[string(base)])
	}
	return binary.String()
}

// Correct single-bit error using Hamming(12,8)
func CorrectHamming(h string) string {
	if len(h) != 12 {
		panic("Hamming code must be 12 bits")
	}

	// Convert string to byte slice for manipulation
	hBytes := []byte(h)

	// Calculate syndrome
	s := []int{0, 0, 0, 0}
	s[0] = int(xor(hBytes[0], hBytes[2], hBytes[4], hBytes[6], hBytes[8], hBytes[10]))
	s[1] = int(xor(hBytes[1], hBytes[2], hBytes[5], hBytes[6], hBytes[9], hBytes[10]))
	s[2] = int(xor(hBytes[3], hBytes[4], hBytes[5], hBytes[6], hBytes[11]))
	s[3] = int(xor(hBytes[7], hBytes[8], hBytes[9], hBytes[10], hBytes[11]))

	// Syndrome → error position
	errorPos := s[0]*1 + s[1]*2 + s[2]*4 + s[3]*8
	if errorPos > 0 && errorPos <= 12 {
		// Flip bit at errorPos-1
		if hBytes[errorPos-1] == '0' {
			hBytes[errorPos-1] = '1'
		} else {
			hBytes[errorPos-1] = '0'
		}
	}

	// Extract original 8-bit data
	data := string([]byte{
		hBytes[2], hBytes[4], hBytes[5], hBytes[6],
		hBytes[8], hBytes[9], hBytes[10], hBytes[11],
	})
	return data
}

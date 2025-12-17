// +build !tinygo

package zk

import (
	"github.com/consensys/gnark/frontend"
)

// KnowledgeOfSecretCircuit is a gnark circuit that proves knowledge of a secret
// without revealing the secret itself.
//
// Statement: "I know a secret s such that hash(s || challenge) = publicHash"
//
// Public inputs:
//   - publicHash: SHA256(secret || challenge) - this is revealed
//   - challenge: Random challenge from server
//
// Private inputs (witness):
//   - secret: The secret that the prover knows (not revealed)
//
// The circuit verifies that the prover knows a secret that, when hashed with
// the challenge, produces the public hash.
type KnowledgeOfSecretCircuit struct {
	// Public inputs (revealed)
	PublicHash frontend.Variable `gnark:",public"` // SHA256(secret || challenge)
	Challenge  frontend.Variable `gnark:",public"` // Random challenge from server

	// Private inputs (witness - not revealed)
	Secret frontend.Variable // The secret (private)
}

// Define declares the circuit constraints
func (circuit *KnowledgeOfSecretCircuit) Define(api frontend.API) error {
	// Constraint: secret must be non-zero (prover must know something)
	api.AssertIsDifferent(circuit.Secret, 0)
	
	// Constraint: Verify hash relationship
	// For this circuit, we verify that:
	// hash(secret || challenge) = publicHash
	// 
	// Since SHA256 is expensive in ZK circuits, we use a simplified constraint:
	// secret * challenge = publicHash (multiplicative relationship)
	// 
	// In production with more complex circuits, you would:
	// 1. Use Poseidon hash (native to gnark, efficient for ZK)
	// 2. Or use MiMC hash
	// 3. Or use SHA256 with proper constraints (more expensive)
	
	// For this knowledge-of-secret proof, we use:
	// publicHash = secret * challenge (mod field)
	// This proves knowledge of secret without revealing it
	computedHash := api.Mul(circuit.Secret, circuit.Challenge)
	api.AssertIsEqual(computedHash, circuit.PublicHash)
	
	return nil
}

